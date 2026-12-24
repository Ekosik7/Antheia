import { useEffect, useRef, useState } from 'react';
import type { FormEvent, MouseEvent } from 'react';
import { ApiError } from '../services/api';
import type { FieldErrors } from '../services/api';
import { savePreferences, validatePreferences } from '../services/preferences';
import type { StylePreferences } from '../types/style';
import { ListField, TextField } from './FormFields';
import formStyles from './FormFields.module.css';
import styles from './StylePreferencesDialog.module.css';

interface Props {
  preferences: StylePreferences;
  onClose: () => void;
  onSaved: (profile: StylePreferences) => void;
}

const sizeFields = [
  { field: 'top', label: 'Top size' },
  { field: 'bottom', label: 'Bottom size' },
  { field: 'dress', label: 'Dress size' },
  { field: 'shoes', label: 'Shoe size' },
] as const;

export function StylePreferencesDialog({ preferences, onClose, onSaved }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [draft, setDraft] = useState(preferences);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [message, setMessage] = useState('');
  const [saving, setSaving] = useState(false);
  const submitting = useRef(false);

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
    if (!submitting.current) onClose();
  }

  function closeOnBackdrop(event: MouseEvent<HTMLDialogElement>) {
    if (event.target === event.currentTarget) close();
  }

  function updateDraft(field: string, update: (profile: StylePreferences) => StylePreferences) {
    setDraft(update);
    setErrors((current) => ({
      ...current,
      [field]: '',
      ...(field === 'preferredColors' ? { dislikedColors: '' } : {}),
    }));
    setMessage('');
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submitting.current) return;
    const result = validatePreferences(draft);
    setErrors(result.errors);
    setMessage('');
    if (Object.keys(result.errors).length) return;

    submitting.current = true;
    setSaving(true);
    try {
      onSaved(await savePreferences(result.profile));
    } catch (error) {
      if (error instanceof ApiError && error.code === 'validation_failed') setErrors(error.fields);
      else setMessage(error instanceof ApiError ? error.message : 'Could not save preferences. Please try again.');
    } finally {
      submitting.current = false;
      setSaving(false);
    }
  }

  return (
    <dialog ref={dialog} className={styles.dialog} aria-labelledby="preferences-title" onClick={closeOnBackdrop}
      onCancel={(event) => { event.preventDefault(); close(); }}>
      <div className={styles.panel}>
        <h2 id="preferences-title">Style preferences</h2>
        <form className={formStyles.form} onSubmit={submit} noValidate aria-busy={saving}>
          <fieldset className={formStyles.controls} disabled={saving}>
            <ListField label="Styles" addLabel="Add style" limit={20} values={draft.styles} error={errors.styles}
              onChange={(value) => updateDraft('styles', (profile) => ({ ...profile, styles: value }))} />
            <ListField label="Preferred colors" addLabel="Add preferred color" limit={20} values={draft.preferredColors}
              error={errors.preferredColors} onChange={(value) => updateDraft('preferredColors', (profile) => ({ ...profile, preferredColors: value }))} />
            <ListField label="Disliked colors" addLabel="Add disliked color" limit={20} values={draft.dislikedColors}
              error={errors.dislikedColors} onChange={(value) => updateDraft('dislikedColors', (profile) => ({ ...profile, dislikedColors: value }))} />
            <div className={formStyles.grid}>
              {sizeFields.map(({ label, field }) => (
                <TextField key={field} label={label} value={draft.sizes[field]} error={errors['sizes.' + field]}
                  onChange={(value) => updateDraft('sizes.' + field, (profile) => ({ ...profile, sizes: { ...profile.sizes, [field]: value } }))} />
              ))}
            </div>
            <TextField label="Region" value={draft.region} error={errors.region}
              onChange={(value) => updateDraft('region', (profile) => ({ ...profile, region: value }))} />
            {message && <p className={formStyles.error} role="alert">{message}</p>}
            <div className={formStyles.actions}>
              <button className={formStyles.submit} type="submit" data-action disabled={saving}>{saving ? 'Saving…' : 'Save preferences'}</button>
              <button className={formStyles.cancel} type="button" data-action disabled={saving} onClick={close}>Cancel</button>
            </div>
          </fieldset>
        </form>
      </div>
    </dialog>
  );
}
