export interface ChatMessage {
  id: string;
  author: 'user' | 'stylist';
  text: string;
}

export interface ChatReply {
  matches: RegExp;
  text: string;
}
