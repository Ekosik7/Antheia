import type { ClosetData } from '../types/closet';

export const closet: ClosetData = {
  uploaded: 7,
  goal: 20,
  progress: [
    { label: 'Tops', amount: 3, goal: 6 },
    { label: 'Bottoms', amount: 2, goal: 5 },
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
    { label: 'Upper Body', description: 'Shirts · T-shirts · Jackets', count: 4 },
    { label: 'Lower Body', description: 'Jeans · Pants · Shorts', count: 3 },
    { label: 'Shoes', description: 'Sneakers · Boots', count: 2 },
    { label: 'Accessories', description: 'Bags · Belts · Hats', count: 2 },
  ],
};
