export interface GuidanceCard {
  title: string;
  description: string;
}

export interface PaletteSwatch {
  label: string;
  color: string;
}

export interface ImageGuidance {
  title: string;
  description: string;
  cards: GuidanceCard[];
}
