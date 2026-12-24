import { createContext, useContext } from 'react';

interface UIActions {
  notify: (message: string) => void;
  favorites: string[];
  toggleFavorite: (id: string) => void;
  openAdd: () => void;
  addOpen: boolean;
  closetVersion: number;
}

export const UIContext = createContext<UIActions | null>(null);

export function useUI() {
  const ui = useContext(UIContext);
  if (!ui) throw new Error('The interface needs a UI provider.');
  return ui;
}
