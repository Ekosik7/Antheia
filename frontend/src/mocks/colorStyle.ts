import type { GuidanceCard, ImageGuidance, PaletteSwatch } from '../types/colorStyle';

export const journeySteps: GuidanceCard[] = [
  { title: '01  Color type', description: 'Start with an example appearance profile and preview its palette.' },
  { title: '02  Image goal', description: 'Choose which impression feels right for you.' },
  { title: '03  Styling advice', description: 'See concrete color pairings and outfit changes to try.' },
];

export const deepWinter: PaletteSwatch[] = [
  { label: 'Ink', color: '#241b35' },
  { label: 'Cobalt', color: '#36499e' },
  { label: 'Berry', color: '#9e2c61' },
  { label: 'Emerald', color: '#14685d' },
  { label: 'Ice', color: '#e8e3f1' },
];

export const calmGuidance: ImageGuidance = {
  title: 'Calm & polished',
  description: 'Keep the palette deep and cool. Repeat a few simple combinations to create a composed, consistent look.',
  cards: [
    { title: 'Build a dark base', description: 'Try ink or charcoal as your main color. Keep larger pieces in the same tonal family.' },
    { title: 'Add one crisp contrast', description: 'Frame your face with an ice-toned top or collar for a clean focal point.' },
    { title: 'Keep accents controlled', description: 'A small berry accent or silver jewelry can add definition without competing with the outfit.' },
  ],
};

export const boldGuidance: ImageGuidance = {
  title: 'Bold & expressive',
  description: 'Use the same cool, deep palette. Let one vivid element lead the look and keep the rest simple.',
  cards: [
    { title: 'Pick a statement color', description: 'Choose cobalt, emerald or berry as the main accent in a jacket, top or bag.' },
    { title: 'Use sharper contrast', description: 'Pair an ice-toned top with an ink base and structured layers.' },
    { title: 'Repeat the accent', description: 'Echo the statement color in one smaller detail, or use silver as a neutral accent.' },
  ],
};
