import { itemOptions } from '../mocks/addItem';
import type { ItemOption, ItemPreview } from '../types/addItem';
import type { Product } from '../types/shop';
import { getProducts } from './shop';

const maxBytes = 10 * 1024 * 1024;

export async function getItemOptions(): Promise<ItemOption[]> {
  return itemOptions;
}

export async function previewPhoto(file: File): Promise<ItemPreview> {
  if (!file.size || file.size > maxBytes) throw new Error('Choose an image up to 10 MB.');

  const isHeic = /\.heic$/i.test(file.name) || /^image\/heic$/i.test(file.type);
  const isBrowserImage = /\.(jpe?g|png)$/i.test(file.name) || /^image\/(jpeg|png)$/i.test(file.type);
  if (!isHeic && !isBrowserImage) throw new Error('Choose a JPG, PNG or HEIC image.');

  let blob: Blob = file;
  try {
    if (isHeic) {
      const { heicTo } = await import('heic-to/csp');
      blob = await heicTo({ blob: file, type: 'image/jpeg', quality: 0.9 });
    }
    const bitmap = await createImageBitmap(blob);
    bitmap.close();
  } catch {
    throw new Error('This image couldn’t be opened. Try a different JPG, PNG or HEIC file.');
  }
  return { kind: 'photo', name: file.name, blob };
}

export async function searchProducts(query: string): Promise<Product[]> {
  const terms = query.toLowerCase().trim().split(/\s+/);
  const products = await getProducts({ underBudget: false });
  return products.filter(({ name, brand, category }) => {
    const keywords = [name, brand, category].join(' ').toLowerCase();
    return terms.every((term) => keywords.includes(term));
  });
}

export async function findProductByLink(value: string): Promise<Product | undefined> {
  let link: URL;
  try {
    link = new URL(value);
    if (!['https:', 'http:'].includes(link.protocol)) throw new Error();
  } catch {
    throw new Error('Enter a valid product link starting with https:// or http://.');
  }

  const products = await getProducts({ underBudget: false });
  const path = link.pathname.toLowerCase();
  const domain = link.hostname.toLowerCase();
  return products.find(({ id }) => path.split(/[/_.-]/).includes(id))
    ?? products.find(({ store }) => store && domain.split('.').includes(store.toLowerCase()));
}
