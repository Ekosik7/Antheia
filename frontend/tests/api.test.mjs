import assert from 'node:assert/strict';
import { test } from 'node:test';

const firstGuest = 'a'.repeat(32);
const secondGuest = 'b'.repeat(32);
const guestKey = 'antheia:guest:/api/v1';

const browserStorage = new Map();
globalThis.sessionStorage = {
  getItem: (key) => browserStorage.get(key) ?? null,
  setItem: (key, value) => browserStorage.set(key, value),
  removeItem: (key) => browserStorage.delete(key),
  clear: () => browserStorage.clear(),
};

const json = (body, status = 200) => globalThis.Response.json(body, { status });
const invalidGuest = () => json({ error: { code: 'invalid_guest_id', message: 'Invalid guest' } }, 401);

function client(testCase) {
  return import('../src/services/api.ts?case=' + testCase);
}

test('registers one guest for concurrent requests and reuses it after reload', async (t) => {
  globalThis.sessionStorage.clear();
  const calls = [];
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    calls.push([path, options.method, options.headers.get('X-Guest-ID')]);
    return path.endsWith('/guests') ? json({ guestId: firstGuest }, 201) : json({});
  });

  const { guestRequest } = await client('concurrent');
  await Promise.all([guestRequest('/style-dna'), guestRequest('/closet/items')]);
  const reloaded = await client('reload');
  await reloaded.guestRequest('/style-dna');

  assert.deepEqual(calls, [
    ['/api/v1/guests', 'POST', null],
    ['/api/v1/style-dna', 'GET', firstGuest],
    ['/api/v1/closet/items', 'GET', firstGuest],
    ['/api/v1/style-dna', 'GET', firstGuest],
  ]);
});

test('replaces a guest rejected after a restart and retries only once', async (t) => {
  globalThis.sessionStorage.setItem(guestKey, firstGuest);
  const calls = [];
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    calls.push([path, options.headers.get('X-Guest-ID')]);
    return path.endsWith('/guests') ? json({ guestId: secondGuest }, 201) : invalidGuest();
  });

  const { guestRequest, ApiError } = await client('restart');
  await assert.rejects(guestRequest('/style-dna', { method: 'PUT', json: { styles: ['minimal'] } }),
    (error) => error instanceof ApiError && error.code === 'invalid_guest_id');
  assert.deepEqual(calls, [
    ['/api/v1/style-dna', firstGuest],
    ['/api/v1/guests', null],
    ['/api/v1/style-dna', secondGuest],
  ]);
});

test('surfaces validation fields and leaves network failures for the user to retry', async (t) => {
  globalThis.sessionStorage.setItem(guestKey, firstGuest);
  const fetch = t.mock.method(globalThis, 'fetch', async () => json({
    error: { code: 'validation_failed', message: 'some fields are invalid', fields: { colors: 'at least one color is required' } },
  }, 400));

  const { guestRequest, ApiError } = await client('validation');
  await assert.rejects(guestRequest('/closet/items', { method: 'POST', json: { category: 'top' } }),
    (error) => error instanceof ApiError && error.fields.colors === 'at least one color is required');
  fetch.mock.mockImplementation(async () => { throw new TypeError('network down'); });
  await assert.rejects(guestRequest('/closet/items', { method: 'POST', json: { category: 'top' } }),
    (error) => error instanceof ApiError && error.code === 'network_error');
  assert.equal(fetch.mock.callCount(), 2);
});

test('sends a photo as raw bytes and does not replay it for a new guest', async (t) => {
  globalThis.sessionStorage.setItem(guestKey, firstGuest);
  const image = new globalThis.Blob(['test bytes'], { type: 'image/png' });
  const calls = [];
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    calls.push(path);
    if (path.endsWith('/guests')) return json({ guestId: secondGuest }, 201);
    assert.equal(options.body, image);
    assert.equal(options.headers.get('Content-Type'), 'image/png');
    assert.equal(options.headers.get('X-Guest-ID'), firstGuest);
    return invalidGuest();
  });
  const { guestRequest } = await client('photo-restart');
  await assert.rejects(guestRequest('/photos', { method: 'POST', blob: image }), /Review photo consent/);
  assert.deepEqual(calls, ['/api/v1/photos', '/api/v1/guests']);
});
