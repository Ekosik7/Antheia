import type { ChatMessage, Guide } from '../types/chat';
import { ApiError, guestStream } from './api';

export async function streamStylistReply(message: string, onText: (text: string, guide?: Guide) => void,
  signal: AbortSignal, image?: string, kind = 'outfit', messages: ChatMessage[] = [], profile = '') {
  const history = messages.slice(-12).map(({ author, text }) => ({
    role: author === 'user' ? 'user' : 'assistant', content: Array.from(text).slice(0, 1600).join(''),
  }));
  const language = /[а-яё]/i.test(message) ? 'ru' : 'en';
  const response = await guestStream('/stylist/messages', { message, history, profile, language, ...(image ? { image, kind } : {}) }, signal);
  const reader = response.body?.pipeThrough(new TextDecoderStream()).getReader();
  if (!reader) throw new Error('The stylist returned an empty response.');

  let pending = '';
  let hasText = false;
  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      const lines = (pending + value).split('\n');
      pending = lines.pop() ?? '';
      for (const line of lines) {
        if (!line.trim()) continue;
        const event: { text?: string; guide?: Guide; done?: boolean; error?: boolean } = JSON.parse(line);
        if (event.error) throw new Error('The local model could not answer. Please try again.');
        if (typeof event.text === 'string' && event.text) {
          hasText ||= Boolean(event.text.trim());
          onText(event.text, event.guide);
        }
        if (event.done && hasText) return;
      }
    }
    throw new ApiError(200, 'incomplete_stream', 'The stylist response ended early. Please try again.');
  } finally {
    await reader.cancel().catch(() => {});
    reader.releaseLock();
  }
}

export async function prepareStylistPhoto(file: File, analyse?: (canvas: HTMLCanvasElement) => Promise<void>) {
  if (file.size > 10 * 1024 * 1024) throw new Error('Choose a photo up to 10 MiB.');
  if (!/^image\/(jpeg|png|webp)$/.test(file.type)) throw new Error('Choose a JPEG, PNG, or WebP photo.');
  const bitmap = await createImageBitmap(file).catch(() => { throw new Error('This photo could not be opened.'); });
  try {
    const canvas = document.createElement('canvas');
    const scale = Math.min(1, 1200 / Math.max(bitmap.width, bitmap.height));
    canvas.width = Math.max(1, Math.round(bitmap.width * scale));
    canvas.height = Math.max(1, Math.round(bitmap.height * scale));
    const context = canvas.getContext('2d');
    if (!context) throw new Error('Could not prepare the photo.');
    context.fillStyle = '#fff';
    context.fillRect(0, 0, canvas.width, canvas.height);
    context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    const image = canvas.toDataURL('image/jpeg', 0.82).split(',')[1];
    if (!image || image.length > 4 * Math.ceil((1024 * 1024) / 3)) throw new Error('Choose a smaller photo.');
    await analyse?.(canvas);
    return image;
  } finally {
    bitmap.close();
  }
}
