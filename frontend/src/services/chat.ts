import { defaultReply, demoConversation, replies } from '../mocks/chat';
import type { ChatMessage } from '../types/chat';

let conversation = [...demoConversation];

export async function getConversation(): Promise<ChatMessage[]> {
  return conversation;
}

export async function sendMessage(text: string): Promise<ChatMessage[]> {
  const id = crypto.randomUUID();
  const answer = replies.find((reply) => reply.matches.test(text))?.text ?? defaultReply;
  conversation = [
    ...conversation,
    { id: id + '-user', author: 'user', text },
    { id: id + '-stylist', author: 'stylist', text: answer },
  ];
  return conversation;
}
