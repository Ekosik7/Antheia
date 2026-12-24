import type { StylePreferences } from '../types/style';
import { guestRequest } from './api';
import type { FieldErrors } from './api';
import { listValues, normalizedValue, trimValue, validateList, validateText } from './fields';

export async function getPreferences(): Promise<StylePreferences> {
  return guestRequest<StylePreferences>('/style-dna');
}

export async function savePreferences(profile: StylePreferences): Promise<StylePreferences> {
  return guestRequest<StylePreferences>('/style-dna', { method: 'PUT', json: profile });
}

export function validatePreferences(draft: StylePreferences) {
  const profile: StylePreferences = {
    styles: listValues(draft.styles),
    preferredColors: listValues(draft.preferredColors),
    dislikedColors: listValues(draft.dislikedColors),
    sizes: {
      top: trimValue(draft.sizes.top),
      bottom: trimValue(draft.sizes.bottom),
      dress: trimValue(draft.sizes.dress),
      shoes: trimValue(draft.sizes.shoes),
    },
    region: trimValue(draft.region),
  };
  const errors: FieldErrors = {};
  validateList(errors, 'styles', profile.styles, 20);
  validateList(errors, 'preferredColors', profile.preferredColors, 20);
  validateList(errors, 'dislikedColors', profile.dislikedColors, 20);
  const preferred = new Set(profile.preferredColors.map(normalizedValue));
  if (!errors.dislikedColors && profile.dislikedColors.some((color) => preferred.has(normalizedValue(color)))) {
    errors.dislikedColors = 'A color cannot be both preferred and disliked.';
  }
  for (const [field, value] of Object.entries(profile.sizes)) validateText(errors, 'sizes.' + field, value, 16);
  validateText(errors, 'region', profile.region, 64);

  return { profile, errors };
}
