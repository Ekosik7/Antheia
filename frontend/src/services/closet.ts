import { closetLayout } from '../mocks/closet';
import type { ClosetItem, ClosetItemInput, ClosetLayout } from '../types/closet';
import { guestRequest } from './api';
import type { FieldErrors } from './api';
import { listValues, trimValue, validateList, validateText } from './fields';

export async function getClosetLayout(): Promise<ClosetLayout> {
  return closetLayout;
}

export async function getClosetItems(): Promise<ClosetItem[]> {
  const result = await guestRequest<{ items: ClosetItem[] }>('/closet/items');
  return result.items;
}

export async function createClosetItem(item: ClosetItemInput): Promise<ClosetItem> {
  return guestRequest<ClosetItem>('/closet/items', { method: 'POST', json: item });
}

export function validateClosetItem(draft: Omit<ClosetItemInput, 'category'> & { category: ClosetItemInput['category'] | '' }) {
  const category = draft.category;
  const colors = listValues(draft.colors);
  const size = trimValue(draft.size);
  const style = trimValue(draft.style);
  const errors: FieldErrors = {};
  if (!category) errors.category = 'Choose a category.';
  if (!colors.length) errors.colors = 'Enter at least one color.';
  else validateList(errors, 'colors', colors, 10);
  validateText(errors, 'size', size, 16);
  validateText(errors, 'style', style, 40);
  const item = category && !Object.keys(errors).length ? { category, colors, size, style } : null;

  return { item, errors };
}
