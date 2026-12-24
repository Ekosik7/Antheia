import type { Profile, StyleFeed } from '../types/style';

export const profile: Profile = {
  name: 'Amina S.',
  initials: 'AS',
  plan: 'Personal plan',
  savedCount: 12,
};

export const styleFeed: StyleFeed = {
  formula: [
    { icon: '▧', label: 'COLOR TYPE', value: 'Deep Winter palette', tone: 'peach' },
    { icon: '▤', label: 'STYLE PREFERENCES', value: 'Minimal · relaxed', tone: 'pink' },
    { icon: '◇', label: 'BODY TYPE', value: 'Balanced silhouette', tone: 'purple' },
  ],
  date: 'Today, October 18',
  weather: 'Astana · 8°C',
  outfits: [
    { id: 'astana', title: 'Astana Winter Ready', image: '/images/astana.jpg', items: 5, match: 97 },
    { id: 'indigo', title: 'Everyday Indigo Edit', image: '/images/indigo.jpg', items: 6, match: 94 },
    { id: 'minimalist', title: 'Tech Minimalist', image: '/images/minimalist.jpg', items: 4, match: 92 },
  ],
};
