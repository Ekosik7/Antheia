import { closetLayout } from '../mocks/closet';
import type { ClosetItem, ClosetLayout } from '../types/closet';
import { guestRequest } from './api';

export async function getClosetLayout(): Promise<ClosetLayout> {
  return closetLayout;
}

export async function getClosetItems(): Promise<ClosetItem[]> {
  const result = await guestRequest<{ items: ClosetItem[] }>('/closet/items');
  return result.items;
}
