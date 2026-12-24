export type FormulaTone = 'peach' | 'pink' | 'purple';

export interface FormulaDetail {
  icon: string;
  label: string;
  value: string;
  tone: FormulaTone;
}

export interface Outfit {
  id: string;
  title: string;
  image: string;
  items: number;
  match: number;
}

export interface StyleFeed {
  formula: FormulaDetail[];
  outfits: Outfit[];
  date: string;
  weather: string;
}

export interface Profile {
  name: string;
  initials: string;
  plan: string;
  savedCount: number;
}

export interface StylePreferences {
  styles: string[];
  preferredColors: string[];
  dislikedColors: string[];
  sizes: {
    top: string;
    bottom: string;
    dress: string;
    shoes: string;
  };
  region: string;
}
