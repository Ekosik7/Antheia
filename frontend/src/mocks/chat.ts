import type { ChatMessage, ChatReply } from '../types/chat';

export const demoConversation: ChatMessage[] = [
  { id: 'demo-prompt', author: 'user', text: 'I need an autumn look under 50 000 ₸' },
  {
    id: 'demo-answer',
    author: 'stylist',
    text: 'I found 12 matching items in Zara, Mango and Lamoda. The best combination is 47 680 ₸ and fits your Deep Winter palette.',
  },
];

export const replies: ChatReply[] = [
  { matches: /budget|under|₸|autumn/i, text: demoConversation[1]!.text },
  { matches: /color|palette|winter/i, text: 'Try a deep ink base with a crisp ice-toned layer. Cobalt, berry or emerald can make a single accent.' },
  { matches: /work|office|formal/i, text: 'Try straight trousers, a simple top and a structured blazer. Keep your shoes in the same dark tonal family.' },
  { matches: /shoe|sneaker|boot/i, text: 'Dark leather sneakers work with straight jeans and a simple blazer. For sharper contrast, add a light top.' },
];

export const defaultReply = 'Start with a dark base and add one cool accent. Tell me the occasion or your budget and I can suggest a combination.';
