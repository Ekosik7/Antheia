const storageKey = 'antheia:favorites';
let fallback: string[] = [];

export async function getFavorites(): Promise<string[]> {
  try {
    const saved: unknown = JSON.parse(localStorage.getItem(storageKey) ?? '[]');
    if (Array.isArray(saved)) return saved.filter((id): id is string => typeof id === 'string');
  } catch {
    return fallback;
  }
  return fallback;
}

export async function saveFavorites(favorites: string[]): Promise<void> {
  fallback = favorites;
  try {
    localStorage.setItem(storageKey, JSON.stringify(favorites));
  } catch {
    // The in-memory selection still works when storage is unavailable.
  }
}
