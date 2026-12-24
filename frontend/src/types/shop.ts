export type Category = 'Clothing' | 'Shoes' | 'Accessories' | 'Bags';
export type StoreName = 'amazon' | 'ZARA' | 'NIKE' | 'MANGO';

export interface Product {
  id: string;
  name: string;
  brand: string;
  price: number;
  match: number;
  category: Category;
  image: string;
  store?: StoreName;
}

export interface CatalogFilters {
  category?: Category;
  store?: StoreName;
  underBudget: boolean;
}
