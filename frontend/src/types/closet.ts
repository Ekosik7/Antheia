export type ClosetTab = 'Everyday' | 'Weekend' | 'Work';

export const closetCategories = ['top', 'bottom', 'dress', 'shoes'] as const;
export type ClosetCategory = typeof closetCategories[number];

export interface ClosetItemInput {
  category: ClosetCategory;
  colors: string[];
  size: string;
  style: string;
}

export interface ClosetItem extends ClosetItemInput {
  id: string;
}

export interface ClosetOutfit {
  id: string;
  name: string;
  pieces: string;
  itemCount: number;
  tab: ClosetTab;
}

type ClosetCard = { label: string; description: string } & (
  { category: ClosetCategory } | { demoCount: number }
);

export interface ClosetLayout {
  goal: number;
  progress: { label: string; category: ClosetCategory; goal: number }[];
  tabs: { name: ClosetTab; count: number }[];
  outfits: ClosetOutfit[];
  categories: ClosetCard[];
}
