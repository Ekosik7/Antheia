import type { Product } from './shop';

export type ItemMethod = 'upload' | 'camera' | 'search' | 'link';

export type ItemPreview =
  | { kind: 'photo'; name: string; blob: Blob }
  | { kind: 'product'; product: Product };

export interface ItemOption {
  method: ItemMethod;
  title: string;
  description: string;
  icon: string;
}
