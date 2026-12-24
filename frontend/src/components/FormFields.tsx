import { useId } from 'react';
import styles from './FormFields.module.css';

interface TextFieldProps {
  label: string;
  value: string;
  error?: string;
  onChange: (value: string) => void;
}

export function TextField({ label, value, error, onChange }: TextFieldProps) {
  const id = useId();
  return (
    <div className={styles.field}>
      <label htmlFor={id}>{label}</label>
      <input id={id} value={value} onChange={(event) => onChange(event.target.value)}
        aria-invalid={Boolean(error)} aria-describedby={error ? id + '-error' : undefined} />
      {error && <p role="alert" className={styles.error} id={id + '-error'}>{error}</p>}
    </div>
  );
}

interface ListFieldProps {
  label: string;
  addLabel: string;
  values: string[];
  limit: number;
  error?: string;
  onChange: (values: string[]) => void;
}

export function ListField({ label, addLabel, values, limit, error, onChange }: ListFieldProps) {
  const id = useId();
  const rows = values.length ? values : [''];

  return (
    <fieldset className={styles.list}>
      <legend>{label}</legend>
      {rows.map((value, index) => (
        <div className={styles.listRow} key={index}>
          <input aria-label={index ? label + ' ' + (index + 1) : label} value={value}
            aria-invalid={Boolean(error)} aria-describedby={error ? id + '-error' : undefined}
            onChange={(event) => onChange(rows.map((row, rowIndex) => rowIndex === index ? event.target.value : row))} />
          {rows.length > 1 && <button className={styles.remove} type="button"
            aria-label={'Remove ' + label.toLowerCase() + ' ' + (index + 1)}
            onClick={() => onChange(rows.filter((_, rowIndex) => rowIndex !== index))}>×</button>}
        </div>
      ))}
      {error && <p role="alert" className={styles.error} id={id + '-error'}>{error}</p>}
      {rows.length < limit && <button className={styles.addValue} type="button" data-action
        onClick={() => onChange([...rows, ''])}>{addLabel}</button>}
    </fieldset>
  );
}
