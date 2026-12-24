import { useId, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { ApiError } from '../services/api';
import type { FieldErrors } from '../services/api';
import { createClosetItem, updateClosetItem, validateClosetItem } from '../services/closet';
import { closetCategories } from '../types/closet';
import type { ClosetCategory, ClosetItem } from '../types/closet';
import { ListField, TextField } from './FormFields';
import styles from './FormFields.module.css';

export const categoryLabels: Record<ClosetCategory, string> = {
  top: 'Top',
  bottom: 'Bottom',
  dress: 'Dress',
  shoes: 'Shoes',
};

interface Props {
  item?: ClosetItem;
  saving: boolean;
  onSaving: (saving: boolean) => void;
  onSaved: () => void;
}

export function ClosetItemForm({ item: existing, saving, onSaving, onSaved }: Props) {
  const categoryId = useId();
  const [category, setCategory] = useState<ClosetCategory | ''>(existing?.category ?? '');
  const [colors, setColors] = useState<string[]>(existing?.colors ?? []);
  const [size, setSize] = useState(existing?.size ?? '');
  const [style, setStyle] = useState(existing?.style ?? '');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [message, setMessage] = useState('');
  const submitting = useRef(false);

  function changeField<T>(field: string, update: (value: T) => void, value: T) {
    update(value);
    setErrors((current) => ({ ...current, [field]: '' }));
    setMessage('');
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submitting.current) return;
    const { item, errors } = validateClosetItem({ category, colors, size, style });
    setErrors(errors);
    setMessage('');
    if (!item) return;

    submitting.current = true;
    onSaving(true);
    try {
      if (existing) await updateClosetItem(existing.id, item);
      else await createClosetItem(item);
      onSaved();
    } catch (error) {
      if (error instanceof ApiError && error.code === 'validation_failed') setErrors(error.fields);
      else setMessage(error instanceof ApiError ? error.message : 'Could not save the item. Please try again.');
    } finally {
      submitting.current = false;
      onSaving(false);
    }
  }

  return (
    <form className={styles.itemForm} onSubmit={submit} noValidate aria-busy={saving}>
      <fieldset className={styles.controls} disabled={saving}>
        <legend>Item details</legend>
        <div className={styles.field}>
          <label htmlFor={categoryId}>Category</label>
          <select id={categoryId} value={category} required aria-invalid={Boolean(errors.category)}
            aria-describedby={errors.category ? categoryId + '-error' : undefined}
            onChange={(event) => changeField('category', setCategory, closetCategories.find((value) => value === event.target.value) ?? '')}>
            <option value="">Choose a category</option>
            {closetCategories.map((value) => <option key={value} value={value}>{categoryLabels[value]}</option>)}
          </select>
          {errors.category && <p className={styles.error} role="alert" id={categoryId + '-error'}>{errors.category}</p>}
        </div>
        <ListField label="Colors" addLabel="Add color" limit={10} values={colors} onChange={(value) => changeField('colors', setColors, value)} error={errors.colors} />
        <div className={styles.grid}>
          <TextField label="Size" value={size} onChange={(value) => changeField('size', setSize, value)} error={errors.size} />
          <TextField label="Style" value={style} onChange={(value) => changeField('style', setStyle, value)} error={errors.style} />
        </div>
        {message && <p className={styles.error} role="alert">{message}</p>}
        <div className={styles.actions}>
          <button className={styles.submit} type="submit" data-action>{saving ? 'Saving…' : 'Save item'}</button>
        </div>
      </fieldset>
    </form>
  );
}
