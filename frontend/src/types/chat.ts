export interface ChatMessage {
  id: string;
  author: 'user' | 'stylist';
  text: string;
  guide?: Guide;
}

export interface ChatReply {
  matches: RegExp;
  text: string;
}

export interface Guide {
  items?: { name: string; image: string; url: string; query: string }[];
  palettes?: [string, [string, string][]][];
  steps?: [string, string][];
  cosmetics?: string[];
  pin?: string;
}
