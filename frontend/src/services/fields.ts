import type { FieldErrors } from './api';

export function trimValue(value: string) {
  return value.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, '');
}

export function listValues(entries: string[]) {
  return entries.map(trimValue).filter(Boolean);
}

export function normalizedValue(value: string) {
  return Array.from(value, (character) => character === 'İ' ? 'i' : character.toLowerCase()).join('');
}

export function validateText(errors: FieldErrors, field: string, value: string, maxLength: number) {
  if (Array.from(value).length > maxLength) errors[field] = 'Use at most ' + maxLength + ' characters.';
}

export function validateList(errors: FieldErrors, field: string, values: string[], maxItems: number) {
  if (values.length > maxItems) {
    errors[field] = 'Enter at most ' + maxItems + ' values.';
  } else if (values.some((value) => Array.from(value).length > 40)) {
    errors[field] = 'Use at most 40 characters per value.';
  } else if (new Set(values.map(normalizedValue)).size !== values.length) {
    errors[field] = 'Enter each value only once.';
  }
}
