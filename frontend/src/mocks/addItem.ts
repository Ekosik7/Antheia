import type { ItemOption } from '../types/addItem';

export const itemOptions: ItemOption[] = [
  { method: 'upload', title: 'Upload from computer', description: 'JPG, PNG or HEIC up to 10 MB', icon: '▧' },
  { method: 'camera', title: 'Take a photo', description: 'Use your camera for a quick capture', icon: '⌗' },
  { method: 'search', title: 'Search online', description: 'Find a product on the web', icon: '⌕' },
  { method: 'link', title: 'Paste product link', description: 'We’ll import product details automatically', icon: '↗' },
];
