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
