import { useCallback, useEffect, useRef, useState } from 'react';
import { useData } from '../app/useData';
import { deleteClosetItem, getClosetItem } from '../services/closet';
import type { ClosetItem } from '../types/closet';
import { ClosetItemForm, categoryLabels } from './ClosetItemForm';
import form from './FormFields.module.css';
import styles from './StylePreferencesDialog.module.css';
import local from './ClosetCategoryDialog.module.css';

interface Props {
  title: string;
  items: ClosetItem[] | null;
  failed: boolean;
  onReload: () => void;
  onClose: () => void;
  onChanged: (message: string) => void;
}

export function ClosetCategoryDialog({ title, items, failed, onReload, onClose, onChanged }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [selected, setSelected] = useState<string>();
  const [busy, setBusy] = useState(false);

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
    if (!busy) onClose();
  }

  return (
    <dialog ref={dialog} className={styles.dialog} aria-labelledby="closet-category-title"
      onCancel={(event) => { event.preventDefault(); close(); }}
      onClick={(event) => { if (event.target === event.currentTarget) close(); }}>
      <div className={styles.panel}>
        <h2 id="closet-category-title">{title}</h2>
        {selected ? (
          <ItemDetails key={selected} id={selected} busy={busy} onBusy={setBusy}
            onBack={() => setSelected(undefined)}
            onChanged={(message) => { setSelected(undefined); onChanged(message); }} />
        ) : (
          <div className={local.content}>
            {failed ? <>
              <p role="alert">Could not load items.</p>
              <button type="button" className={form.cancel} onClick={onReload}>Retry</button>
            </> : !items ? <p role="status">Loading…</p>
              : items.length === 0 ? <p role="status">No items in this category yet.</p>
              : <ul className={local.items}>{items.map((item) => (
                <li key={item.id}>
                  <button type="button" className={local.item} data-action onClick={() => setSelected(item.id)}>
                    <strong>{categoryLabels[item.category]} · {item.colors.join(', ')}</strong>
                    {(item.size || item.style) && <span>{[item.size, item.style].filter(Boolean).join(' · ')}</span>}
                  </button>
                </li>
              ))}</ul>}
            <button type="button" className={form.cancel} onClick={close}>Close</button>
          </div>
        )}
        <p role="status" className={local.visuallyHidden}>{busy ? 'Updating wardrobe…' : ''}</p>
      </div>
    </dialog>
  );
}

function ItemDetails({ id, busy, onBusy, onBack, onChanged }: {
  id: string;
  busy: boolean;
  onBusy: (busy: boolean) => void;
  onBack: () => void;
  onChanged: (message: string) => void;
}) {
  const load = useCallback(() => getClosetItem(id), [id]);
  const { data: item, failed, reload } = useData(load);
  const [view, setView] = useState<'details' | 'edit' | 'delete'>('details');
  const [error, setError] = useState('');
  const removing = useRef(false);

  async function remove() {
    if (removing.current) return;
    removing.current = true;
    onBusy(true);
    setError('');
    try {
      await deleteClosetItem(id);
      onChanged('Item deleted.');
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : 'Could not delete the item. Please try again.');
    } finally {
      removing.current = false;
      onBusy(false);
    }
  }

  return (
    <div className={local.content}>
      {!item ? <p role={failed ? 'alert' : 'status'}>{failed ? 'Could not load this item.' : 'Loading…'}</p>
        : view === 'edit' ? <ClosetItemForm item={item} saving={busy} onSaving={onBusy}
          onSaved={() => onChanged('Item updated.')} />
        : <>
          <dl className={local.details}>
            <dt>Category</dt><dd>{categoryLabels[item.category]}</dd>
            <dt>Colors</dt><dd>{item.colors.join(', ')}</dd>
            <dt>Size</dt><dd>{item.size || '—'}</dd>
            <dt>Style</dt><dd>{item.style || '—'}</dd>
          </dl>
          {view === 'delete' && <p>Delete this item from your wardrobe?</p>}
        </>}
      {error && <p className={form.error} role="alert">{error}</p>}
      <div className={form.actions}>
        {failed && <button type="button" className={form.cancel} onClick={reload}>Retry</button>}
        {item && view === 'details' && <>
          <button type="button" className={form.submit} onClick={() => setView('edit')}>Edit item</button>
          <button type="button" className={form.cancel} onClick={() => setView('delete')}>Delete item</button>
        </>}
        {view === 'delete' && <button type="button" className={form.submit} disabled={busy} onClick={() => void remove()}>
          {busy ? 'Deleting…' : 'Confirm deletion'}
        </button>}
        <button type="button" className={form.cancel} disabled={busy} onClick={() => {
          if (view === 'details') onBack();
          else { setError(''); setView('details'); }
        }}>{view === 'details' ? 'Back to items' : 'Cancel'}</button>
      </div>
    </div>
  );
}
