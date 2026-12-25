import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { useData } from '../app/useData';
import { ApiError } from '../services/api';
import { deletePhoto, getPhoto, getPhotoLibrary, setPhotoConsent, uploadPhoto, validatePhoto } from '../services/photos';
import type { StoredPhoto } from '../types/photos';
import form from './FormFields.module.css';
import dialogStyles from './StylePreferencesDialog.module.css';
import styles from './PhotoLibraryDialog.module.css';

function describe(photo: StoredPhoto) {
  return photo.format.toUpperCase() + ' · ' + photo.width + ' × ' + photo.height;
}

export function PhotoLibraryDialog({ onClose }: { onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const pending = useRef(false);
  const { data, failed, reload } = useData(getPhotoLibrary);
  const [file, setFile] = useState<File>();
  const [busy, setBusy] = useState('');
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const [detail, setDetail] = useState<StoredPhoto>();
  const [confirmDelete, setConfirmDelete] = useState<string>();

  useEffect(() => {
    const node = dialog.current;
    const overflow = document.body.style.overflow;
    node?.showModal();
    document.body.style.overflow = 'hidden';
    return () => {
      node?.close();
      document.body.style.overflow = overflow;
    };
  }, []);

  function close() {
    if (!pending.current) onClose();
  }

  async function run(label: string, work: () => Promise<void>) {
    if (pending.current) return;
    pending.current = true;
    setBusy(label);
    setError('');
    setMessage('');
    try {
      await work();
    } catch (failure) {
      if (failure instanceof ApiError && ['consent_required', 'invalid_guest_id', 'photo_not_found'].includes(failure.code)) {
        setDetail(undefined);
        setConfirmDelete(undefined);
        setFile(undefined);
        if (input.current) input.current.value = '';
        reload();
      }
      setError(failure instanceof Error ? failure.message : 'Could not complete this action.');
    } finally {
      pending.current = false;
      setBusy('');
    }
  }

  async function changeConsent(allowed: boolean) {
    await setPhotoConsent(allowed);
    if (!allowed) {
      setFile(undefined);
      if (input.current) input.current.value = '';
    }
    setMessage(allowed ? 'Photo consent saved.' : 'Photo consent withdrawn.');
    reload();
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!file || !data?.consent.photoProcessing) return;
    void run('Uploading photo…', async () => {
      await validatePhoto(file);
      await uploadPhoto(file);
      setFile(undefined);
      if (input.current) input.current.value = '';
      setMessage('Photo uploaded.');
      reload();
    });
  }

  return (
    <dialog ref={dialog} className={dialogStyles.dialog} aria-labelledby="photo-library-title"
      onCancel={(event) => { event.preventDefault(); close(); }}
      onClick={(event) => { if (event.target === event.currentTarget) close(); }}>
      <div className={dialogStyles.panel}>
        <h2 id="photo-library-title">Manage photos</h2>
        <div className={styles.content} aria-busy={Boolean(busy)}>
          <p>Photos you upload are stored in this guest session. Uploading a photo does not generate a palette. You can delete saved photos here.</p>
          {failed ? <div className={form.actions}>
            <p role="alert">Could not load your photos.</p>
            <button type="button" className={form.cancel} onClick={reload}>Retry</button>
          </div> : !data ? <p role="status">Loading photos…</p> : <>
            <div className={styles.consent}>
              <h3>Photo processing consent</h3>
              <p>{data.consent.photoProcessing ? 'Consent granted. Withdrawing consent stops new uploads. Delete existing photos separately.' : 'Give consent to allow ANTHEIA to receive and store your uploads.'}</p>
              <button type="button" className={form.cancel} disabled={Boolean(busy)}
                onClick={() => void run('Saving consent…', () => changeConsent(!data.consent.photoProcessing))}>
                {data.consent.photoProcessing ? 'Withdraw consent' : 'Allow photo processing'}
              </button>
            </div>
            {data.consent.photoProcessing && <form className={form.form} onSubmit={submit}>
              <label className={styles.file}>
                Choose a JPEG or PNG photo (up to 3 MiB)
                <input ref={input} type="file" accept="image/jpeg,image/png,.jpg,.jpeg,.png" disabled={Boolean(busy)}
                  onChange={(event) => { setFile(event.target.files?.[0]); setError(''); }} />
              </label>
              <button className={form.submit} type="submit" disabled={!file || Boolean(busy)}>Upload photo</button>
            </form>}
            <section aria-label="Saved photos" className={styles.content}>
              <h3>Saved photos</h3>
              {data.photos.length === 0 ? <p>No photos uploaded yet.</p> : (
                <ul className={styles.photos}>{data.photos.map((photo) => (
                  <li key={photo.id}>
                    <strong>{describe(photo)}</strong>
                    <div className={form.actions}>
                      <button type="button" className={form.cancel} disabled={Boolean(busy)} onClick={() => {
                        setConfirmDelete(undefined);
                        void run('Loading details…', async () => setDetail(await getPhoto(photo.id)));
                      }}>Details</button>
                      <button type="button" className={form.cancel} disabled={Boolean(busy)}
                        onClick={() => setConfirmDelete(photo.id)}>Delete photo</button>
                    </div>
                    {detail?.id === photo.id && <p>{detail.size.toLocaleString()} bytes · {new Date(detail.createdAt).toLocaleString()}</p>}
                    {confirmDelete === photo.id && <>
                      <p>Delete this photo from your guest session?</p>
                      <div className={form.actions}>
                        <button type="button" className={form.submit} disabled={Boolean(busy)}
                          onClick={() => void run('Deleting photo…', async () => {
                            await deletePhoto(photo.id);
                            setDetail(undefined);
                            setConfirmDelete(undefined);
                            setMessage('Photo deleted.');
                            reload();
                          })}>Confirm deletion</button>
                        <button type="button" className={form.cancel} disabled={Boolean(busy)}
                          onClick={() => setConfirmDelete(undefined)}>Cancel</button>
                      </div>
                    </>}
                  </li>
                ))}</ul>
              )}
            </section>
          </>}
          {(busy || message) && <p role="status">{busy || message}</p>}
          {error && <p role="alert" className={form.error}>{error}</p>}
          <button type="button" className={form.cancel} disabled={Boolean(busy)} onClick={close}>Close</button>
        </div>
      </div>
    </dialog>
  );
}
