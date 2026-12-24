import { useEffect, useRef, useState } from 'react';
import type { FormEvent, MouseEvent } from 'react';
import { useData } from '../app/useData';
import { findProductByLink, getItemOptions, previewPhoto, searchProducts } from '../services/addItem';
import type { ItemMethod, ItemPreview } from '../types/addItem';
import type { Product } from '../types/shop';
import { ClosetItemForm } from './ClosetItemForm';
import { LoadStatus } from './UI';
import styles from './AddItem.module.css';

type View = ItemMethod | 'options';

function PhotoPreview({ blob, name }: { blob: Blob; name: string }) {
  const [url, setUrl] = useState('');

  useEffect(() => {
    const objectUrl = URL.createObjectURL(blob);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [blob]);

  return <figure>{url && <img src={url} alt="Local item preview" />}<figcaption>{name}</figcaption></figure>;
}

function stopCamera(stream: MediaStream | null) {
  stream?.getTracks().forEach((track) => track.stop());
}

export function AddItem({ onClose, onSaved }: { onClose: () => void; onSaved: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  const fileInput = useRef<HTMLInputElement>(null);
  const video = useRef<HTMLVideoElement>(null);
  const liveStream = useRef<MediaStream | null>(null);
  const operation = useRef(0);
  const backdropPress = useRef(false);
  const { data: options, failed } = useData(getItemOptions);
  const [view, setView] = useState<View>('options');
  const [query, setQuery] = useState('');
  const [results, setResults] = useState<Product[] | null>(null);
  const [preview, setPreview] = useState<ItemPreview | null>(null);
  const [stream, setStream] = useState<MediaStream | null>(null);
  const [cameraReady, setCameraReady] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    const node = dialog.current;
    const overflow = document.body.style.overflow;
    node?.showModal();
    document.body.style.overflow = 'hidden';
    return () => {
      node?.close();
      document.body.style.overflow = overflow;
      operation.current += 1;
      stopCamera(liveStream.current);
      liveStream.current = null;
    };
  }, []);

  useEffect(() => {
    const element = video.current;
    if (!element || !stream) return;
    element.srcObject = stream;
    return () => { element.srcObject = null; };
  }, [stream]);

  function reset(next: View) {
    operation.current += 1;
    stopCamera(liveStream.current);
    liveStream.current = null;
    setStream(null);
    setCameraReady(false);
    setPreview(null);
    setQuery('');
    setResults(null);
    setError('');
    setBusy(false);
    setView(next);
  }

  async function openCamera() {
    reset('camera');
    const request = operation.current;
    setBusy(true);
    try {
      if (!navigator.mediaDevices?.getUserMedia) throw new Error('unavailable');
      const camera = await navigator.mediaDevices.getUserMedia({ video: { facingMode: { ideal: 'environment' } }, audio: false });
      if (operation.current !== request) {
        stopCamera(camera);
        return;
      }
      liveStream.current = camera;
      setStream(camera);
    } catch (failure) {
      if (operation.current !== request) return;
      setError(failure instanceof DOMException && failure.name === 'NotAllowedError'
        ? 'Camera access was denied. You can upload a photo instead.'
        : 'Camera unavailable. You can upload a photo instead.');
    } finally {
      if (operation.current === request) setBusy(false);
    }
  }

  function choose(method: ItemMethod) {
    if (method === 'upload') fileInput.current?.click();
    else if (method === 'camera') void openCamera();
    else reset(method);
  }

  async function openPhoto(file?: File) {
    if (!file) return;
    reset('upload');
    const request = operation.current;
    setBusy(true);
    try {
      const result = await previewPhoto(file);
      if (operation.current === request) setPreview(result);
    } catch (failure) {
      if (operation.current === request) {
        setError(failure instanceof Error ? failure.message : 'This image couldn’t be opened.');
      }
    } finally {
      if (operation.current === request) setBusy(false);
    }
  }

  function capturePhoto() {
    const source = video.current;
    if (!source?.videoWidth || !source.videoHeight) return;
    const request = operation.current;
    const canvas = document.createElement('canvas');
    canvas.width = source.videoWidth;
    canvas.height = source.videoHeight;
    canvas.getContext('2d')?.drawImage(source, 0, 0);
    canvas.toBlob((blob) => {
      if (operation.current !== request) return;
      if (!blob) {
        setError('Couldn’t capture a photo. Please try again.');
        return;
      }
      reset('camera');
      setPreview({ kind: 'photo', name: 'Camera photo', blob });
    }, 'image/jpeg', 0.92);
  }

  async function lookup(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const value = query.trim();
    if (!value || busy) return;
    const request = ++operation.current;
    setError('');
    setPreview(null);
    setResults(null);
    setBusy(true);
    try {
      if (view === 'link') {
        const product = await findProductByLink(value);
        if (operation.current === request) {
          if (product) setPreview({ kind: 'product', product });
          else setResults([]);
        }
      } else {
        const products = await searchProducts(value);
        if (operation.current === request) setResults(products);
      }
    } catch (failure) {
      if (operation.current === request) setError(failure instanceof Error ? failure.message : 'Unable to look up this item.');
    } finally {
      if (operation.current === request) setBusy(false);
    }
  }

  function closeFromBackdrop(event: MouseEvent<HTMLDialogElement>) {
    if (!saving && event.target === event.currentTarget && backdropPress.current) onClose();
  }

  const current = options?.find((option) => option.method === view);

  return (
    <dialog ref={dialog} className={styles.overlay + (preview ? ' ' + styles.withPreview : '')} aria-labelledby="add-item-title"
      onCancel={(event) => { event.preventDefault(); if (!saving) onClose(); }}
      onPointerDown={(event) => { backdropPress.current = event.target === event.currentTarget; }}
      onClick={closeFromBackdrop}>
      <div className={styles.shade} aria-hidden="true" />
      <section className={styles.panel}>
        <div className={styles.heading}>
          <h2 id="add-item-title">Add new Item</h2>
          <p>Choose the way that suits you best</p>
        </div>
        <input ref={fileInput} hidden type="file" disabled={saving} accept=".jpg,.jpeg,.png,.heic,image/jpeg,image/png,image/heic"
          onChange={(event) => {
            const file = event.currentTarget.files?.[0];
            event.currentTarget.value = '';
            void openPhoto(file);
          }} />
        {view === 'options' ? (
          <>
            <div className={styles.options}>
              {!options ? <LoadStatus failed={failed} /> : options.map(({ method, title, description, icon }) => (
                <button key={method} type="button" data-action className={styles.option} onClick={() => choose(method)}>
                  <span className={styles.methodIcon + ' symbol'} data-method={method} aria-hidden="true">{icon}</span>
                  <span><strong>{title}</strong><small>{description}</small></span>
                  <span className={styles.arrow + ' symbol'} aria-hidden="true">→</span>
                </button>
              ))}
            </div>
            <p className={styles.tip}>TIP · Use a clear photo on a plain background for the best analysis.</p>
          </>
        ) : (
          <div className={styles.detail}>
            <h3>{current?.title}</h3>
            {(view === 'link' || view === 'search') && (
              <form className={styles.lookup} onSubmit={lookup}>
                <input disabled={saving} type={view === 'link' ? 'url' : 'search'} value={query}
                  placeholder={view === 'link' ? 'https://…' : 'Search products'}
                  aria-label={view === 'link' ? 'Product link' : 'Search products'}
                  onChange={(event) => setQuery(event.target.value)} required />
                <button type="submit" disabled={busy || saving}>{view === 'link' ? 'Preview' : 'Search'}</button>
              </form>
            )}
            {view === 'camera' && stream && <>
              <video ref={video} autoPlay playsInline muted onLoadedData={() => setCameraReady(true)} aria-label="Camera preview" />
              <button className={styles.detailButton} type="button" disabled={!cameraReady} onClick={capturePhoto}>Capture photo</button>
            </>}
            {busy && <p className={styles.feedback} role="status">{view === 'camera' ? 'Opening camera…' : 'Loading…'}</p>}
            {error && <p className={styles.feedback} role="alert">{error}</p>}
            {results?.length === 0 && <p className={styles.feedback} role="status">No matching items.</p>}
            {results && results.length > 0 && !preview && (
              <div className={styles.results}>
                {results.map((product) => (
                  <button data-action key={product.id} type="button" onClick={() => setPreview({ kind: 'product', product })}>
                    <img src={product.image} width={48} height={44} alt="" />
                    <span>{product.name}<small>{product.brand}</small></span>
                  </button>
                ))}
              </div>
            )}
            {preview?.kind === 'photo' && <PhotoPreview blob={preview.blob} name={preview.name} />}
            {preview?.kind === 'product' && (
              <figure>
                <img src={preview.product.image} alt="" />
                <figcaption>{preview.product.name} · {preview.product.brand}</figcaption>
              </figure>
            )}
            {preview && <ClosetItemForm saving={saving} onSaving={setSaving} onSaved={onSaved} />}
            <div className={styles.detailActions}>
              {((view === 'camera' && error) || view === 'upload') && <button type="button" data-action disabled={saving}
                onClick={() => fileInput.current?.click()}>Choose a photo</button>}
              <button type="button" data-action disabled={saving} onClick={() => reset('options')}>Back</button>
            </div>
          </div>
        )}
      </section>
    </dialog>
  );
}
