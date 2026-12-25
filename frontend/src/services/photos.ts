import type { PhotoConsent, StoredPhoto } from '../types/photos';
import { guestRequest } from './api';

function photoPath(id: string) {
  return '/photos/' + encodeURIComponent(id);
}

export async function getPhotoLibrary() {
  const [consent, { photos }] = await Promise.all([
    guestRequest<PhotoConsent>('/photo-consent'),
    guestRequest<{ photos: StoredPhoto[] }>('/photos'),
  ]);
  return { consent, photos };
}

export function setPhotoConsent(photoProcessing: boolean) {
  return guestRequest<PhotoConsent>('/photo-consent', { method: 'PUT', json: { photoProcessing } });
}

export function uploadPhoto(file: File) {
  return guestRequest<StoredPhoto>('/photos', { method: 'POST', blob: file });
}

export function getPhoto(id: string) {
  return guestRequest<StoredPhoto>(photoPath(id));
}

export function deletePhoto(id: string) {
  return guestRequest<void>(photoPath(id), { method: 'DELETE' });
}

export async function validatePhoto(file: File) {
  if (!file.size || file.size > 3 * 1024 * 1024) throw new Error('Choose a photo up to 3 MiB.');
  if (!/^image\/(jpeg|png)$/i.test(file.type) && !(file.type === '' && /\.(jpe?g|png)$/i.test(file.name))) {
    throw new Error('Choose a JPEG or PNG photo.');
  }
  const image = await createImageBitmap(file).catch(() => {
    throw new Error('This photo could not be opened.');
  });
  try {
    if (image.width > 6000 || image.height > 6000) throw new Error('Photo dimensions must be at most 6000 × 6000 pixels.');
  } finally {
    image.close();
  }
}
