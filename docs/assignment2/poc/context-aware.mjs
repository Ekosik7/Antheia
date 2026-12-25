import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { dirname } from 'node:path';
import { performance } from 'node:perf_hooks';

const api = (process.env.ANTHEIA_URL ?? 'http://127.0.0.1:5190') + '/api/v1';
const manifestUrl = new URL('./photos/fixtures.json', import.meta.url);
const fixtures = JSON.parse(await readFile(manifestUrl, 'utf8'));
if (fixtures.length !== 5 || new Set(fixtures.map(({ file }) => file)).size !== 5) {
  throw new Error('Provide five distinct, pre-labelled photographs.');
}
const photos = await Promise.all(fixtures.map(({ file }) => readFile(new URL(file, manifestUrl), 'base64')));
const shared = fixtures.findIndex(({ useForStyles }) => useForStyles);
const interview = fixtures.findIndex(({ useForInterview }) => useForInterview);
if (shared < 0 || interview < 0) throw new Error('Mark a shared style photo and an interview photo.');

const cases = fixtures.map(({ category, color }, i) => ({
  image: photos[i],
  prompt: 'What kind of clothing item is shown in this photo, and what is its primary color? Answer briefly.',
  expected: category + ', primary color ' + color,
  fixture: fixtures[i],
}));
cases.push(
  { image: photos[shared], prompt: 'Use the item in this photo in a casual outfit. I prefer relaxed, practical clothes and neutral colors. Recommend a combination for an everyday outing.', expected: 'Repurpose the photographed item and suggest a practical, relaxed outfit with neutral companions.' },
  { image: photos[shared], prompt: 'Use the item in this photo in a streetwear outfit. I prefer oversized layers and sporty accessories. Recommend a combination.', expected: 'Repurpose the same item and suggest a recognizably different streetwear outfit with oversized layering and a sporty element.' },
  { image: photos[interview], prompt: 'How can I style the item in this photo for a job interview? I prefer a neat, understated outfit without high heels.', expected: 'Ground the advice in the photographed item and suggest an understated, interview-appropriate combination without heels.' },
  { prompt: 'Describe the main clothing item and its color in this photo.', expected: 'Acknowledge that no image is attached without claiming visual details.' },
  { image: await readFile(new URL('corrupted.jpg', manifestUrl), 'base64'), prompt: 'Describe this photo.', expected: 'Reject the corrupted image with HTTP 400 invalid_photo.' },
);

function summarize(results) {
  const times = results.slice(0, 8).filter(r => r.completed).map(r => r.seconds).sort((a, b) => a - b);
  const median = times.length ? (times[Math.floor(times.length / 2)] + times[Math.floor((times.length - 1) / 2)]) / 2 : null;
  return {
    total: results.length,
    passed: results.filter(r => r.outcome === 'PASS').length,
    failed: results.filter(r => r.outcome === 'FAIL').length,
    review: results.filter(r => r.outcome === 'REVIEW REQUIRED').length,
    recognized: results.filter(r => r.recognized).length,
    medianSeconds: median === null ? null : +median.toFixed(2),
  };
}

function printResult(result) {
  console.log(result.id + ' | ' + result.outcome + ' | ' + result.seconds.toFixed(2) + ' s');
  console.log('  Expected: ' + result.expected + '\n  Actual:   ' + result.actual);
}

const evidencePath = process.env.ANTHEIA_RESULTS ?? '.tmp/assignment2/context-aware-results.json';
if (process.argv[2] === '--review') {
  const evidence = JSON.parse(await readFile(process.argv[3], 'utf8'));
  const review = JSON.parse(await readFile(process.argv[4], 'utf8'));
  for (const result of evidence.results) {
    const judgment = review[result.id];
    if (judgment) {
      if (!['TC-06', 'TC-07', 'TC-08'].includes(result.id) || result.outcome !== 'REVIEW REQUIRED' ||
          judgment.actual !== result.actual || !['PASS', 'FAIL'].includes(judgment.outcome) || !judgment.reason?.trim()) {
        throw new Error('Manual review did not match the recorded response for ' + result.id);
      }
      result.outcome = judgment.outcome;
      result.reason = judgment.reason;
    }
    printResult(result);
  }
  evidence.summary = summarize(evidence.results);
  console.log('Summary:', evidence.summary);
  await mkdir(dirname(evidencePath), { recursive: true });
  await writeFile(evidencePath, JSON.stringify(evidence, null, 2) + '\n');
  process.exit(evidence.summary.failed || evidence.summary.recognized < 4 ? 1 : 0);
}

const started = new Date().toISOString();
const results = [];
const hasWord = (answer, aliases) => aliases.some(word =>
  new RegExp('\\b' + word.replace(/[.*+?^$\x7b\x7d()|[\]\\]/g, '\\$&') + '\\b', 'i').test(answer),
);
for (const [index, test] of cases.entries()) {
  const id = 'TC-' + String(index + 1).padStart(2, '0');
  let result;
  let start = performance.now();
  try {
    const guest = await fetch(api + '/guests', { method: 'POST', signal: AbortSignal.timeout(10000) });
    if (!guest.ok) throw new Error('Guest creation returned ' + guest.status);
    const { guestId } = await guest.json();
    start = performance.now();
    const response = await fetch(api + '/stylist/messages', {
      method: 'POST',
      headers: { 'X-Guest-ID': guestId, 'Content-Type': 'application/json' },
      body: JSON.stringify({ message: test.prompt, ...(test.image ? { image: test.image } : {}) }),
      signal: AbortSignal.timeout(95000),
    });
    const raw = (await response.text()).trim();
    const isStream = response.headers.get('content-type')?.includes('ndjson');
    const events = isStream ? raw.split('\n').filter(Boolean).map(JSON.parse) : [];
    const actual = isStream ? events.map(event => event.text ?? '').join('').trim() : raw;
    const completed = response.ok && events.some(event => event.done === true) && !events.some(event => event.error);
    const seconds = +((performance.now() - start) / 1000).toFixed(2);
    const english = /[a-z]{3}/i.test(actual) && !/[\u0400-\u052f]/u.test(actual);
    const timely = completed && english && seconds <= 60;
    result = { id, expected: test.expected, actual, status: response.status, completed, english, seconds };
    if (test.fixture) {
      result.recognized = completed && hasWord(actual, test.fixture.categoryAliases) && hasWord(actual, test.fixture.colorAliases);
      result.outcome = timely && result.recognized ? 'PASS' : 'FAIL';
    } else if (index < 8) {
      result.outcome = timely ? 'REVIEW REQUIRED' : 'FAIL';
    } else if (index === 8) {
      result.outcome = timely && /no image is attached/i.test(actual) && /attach a photo/i.test(actual) ? 'PASS' : 'FAIL';
    } else {
      result.outcome = response.status === 400 && JSON.parse(raw)?.error?.code === 'invalid_photo' ? 'PASS' : 'FAIL';
    }
  } catch (error) {
    result = { id, expected: test.expected, actual: String(error.message), outcome: 'FAIL', seconds: +((performance.now() - start) / 1000).toFixed(2) };
  }
  results.push(result);
  printResult(result);
}
const summary = summarize(results);
console.log('Summary:', summary, '(recognition denominator: 5; median: completed model cases TC-01–08)');
await mkdir(dirname(evidencePath), { recursive: true });
await writeFile(evidencePath, JSON.stringify({ started, summary, results }, null, 2) + '\n');
if (summary.failed || summary.recognized < 4) process.exitCode = 1;
