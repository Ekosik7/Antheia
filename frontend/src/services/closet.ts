import { closet } from '../mocks/closet';
import type { ClosetData } from '../types/closet';

export async function getCloset(): Promise<ClosetData> {
  return closet;
}
