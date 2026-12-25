export interface PhotoConsent {
  photoProcessing: boolean;
  updatedAt: string | null;
}

export interface StoredPhoto {
  id: string;
  format: 'jpeg' | 'png';
  width: number;
  height: number;
  size: number;
  createdAt: string;
}
