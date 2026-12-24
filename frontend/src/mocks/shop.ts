import type { Product, StoreName } from '../types/shop';

export const stores: StoreName[] = ['amazon', 'ZARA', 'NIKE', 'MANGO'];

export const products: Product[] = [
  { id: 'merino', name: 'Merino polo', brand: 'RUBINACCI', price: 155245, match: 96, category: 'Clothing', image: '/images/merino.jpg' },
  { id: 'jeans', name: 'Straight jeans', brand: 'RRL', price: 150155, match: 94, category: 'Clothing', image: '/images/jeans.jpg' },
  { id: 'blazer', name: 'Soft blazer', brand: 'ZARA', price: 42990, match: 91, category: 'Clothing', image: '/images/blazer.jpg', store: 'ZARA' },
  { id: 'sneaker', name: 'Leather sneaker', brand: 'ECCO', price: 68900, match: 89, category: 'Shoes', image: '/images/sneaker.jpg' },
];
