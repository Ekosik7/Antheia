export type ClosetTab = 'Everyday' | 'Weekend' | 'Work';

export interface ClosetOutfit {
  id: string;
  name: string;
  pieces: string;
  itemCount: number;
  tab: ClosetTab;
}

export interface ClosetData {
  uploaded: number;
  goal: number;
  progress: { label: string; amount: number; goal: number }[];
  tabs: { name: ClosetTab; count: number }[];
  outfits: ClosetOutfit[];
  categories: { label: string; description: string; count: number }[];
}
