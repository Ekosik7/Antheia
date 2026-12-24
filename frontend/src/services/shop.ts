import { products, stores } from '../mocks/shop';
import type { CatalogFilters, Product, StoreName } from '../types/shop';

export async function getStores(): Promise<StoreName[]> {
  return stores;
}

export async function getProducts(filters: CatalogFilters): Promise<Product[]> {
  const { category, store, underBudget } = filters;
  return products.filter((item) =>
    (!category || item.category === category) &&
    (!store || item.store === store) &&
    (!underBudget || item.price < 50000),
  );
}
