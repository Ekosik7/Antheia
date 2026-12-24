import type { ClosetLayout } from '../types/closet';

export const closetLayout: ClosetLayout = {
  goal: 20,
  progress: [
    { label: 'Tops', category: 'top', goal: 6 },
    { label: 'Bottoms', category: 'bottom', goal: 5 },
  ],
  tabs: [
    { name: 'Everyday', count: 3 },
    { name: 'Weekend', count: 2 },
    { name: 'Work', count: 4 },
  ],
  outfits: [
    { id: 'cream', name: 'Cream tailored set', pieces: 'Blazer · trousers · sneakers', itemCount: 4, tab: 'Everyday' },
  ],
  categories: [
    { label: 'Upper Body', description: 'Shirts · T-shirts · Jackets', category: 'top' },
    { label: 'Lower Body', description: 'Jeans · Pants · Shorts', category: 'bottom' },
    { label: 'Shoes', description: 'Sneakers · Boots', category: 'shoes' },
    { label: 'Accessories', description: 'Bags · Belts · Hats', demoCount: 2 },
  ],
};
