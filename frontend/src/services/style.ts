import { profile, styleFeed } from '../mocks/style';
import type { Profile, StyleFeed } from '../types/style';

export async function getProfile(): Promise<Profile> {
  return profile;
}

export async function getStyleFeed(): Promise<StyleFeed> {
  return styleFeed;
}
