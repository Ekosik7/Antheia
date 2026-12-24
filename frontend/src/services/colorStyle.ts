import { boldGuidance, calmGuidance, deepWinter, journeySteps } from '../mocks/colorStyle';
import type { GuidanceCard, ImageGuidance, PaletteSwatch } from '../types/colorStyle';

export async function getJourneySteps(): Promise<GuidanceCard[]> {
  return journeySteps;
}

export async function getDeepWinterPalette(): Promise<PaletteSwatch[]> {
  return deepWinter;
}

export async function getCalmGuidance(): Promise<ImageGuidance> {
  return calmGuidance;
}

export async function getBoldGuidance(): Promise<ImageGuidance> {
  return boldGuidance;
}
