import type { CSSProperties, ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { useData } from '../app/useData';
import { useUI } from '../app/useUI';
import { getProfile } from '../services/style';
import styles from './UI.module.css';

type Tone = 'paper' | 'dark' | 'purple' | 'pink' | 'green' | 'coral' | 'primary' | 'secondary';

interface ControlProps {
  children: ReactNode;
  tone?: Tone;
  width?: number;
  className?: string;
}

type ActionProps = ControlProps & {
  to?: string;
  onClick?: () => void;
  arrow?: boolean;
  ariaLabel?: string;
  pressed?: boolean;
  pill?: boolean;
};

export function Action({ children, tone = 'paper', width, className = '', to, onClick, arrow, ariaLabel, pressed, pill }: ActionProps) {
  const { notify } = useUI();
  const classes = [pill ? styles.pill : styles.action, styles[tone], arrow && styles.withArrow, className].filter(Boolean).join(' ');
  const style = { '--control-width': width === undefined ? 'auto' : width + 'px' } as CSSProperties;
  const content = <>{children}{arrow && <span className={styles.arrow + ' symbol'} aria-hidden="true">→</span>}</>;
  return to ? (
    <Link data-action className={classes} style={style} to={to}>{content}</Link>
  ) : (
    <button data-action className={classes} style={style} type="button" aria-label={ariaLabel} aria-pressed={pressed}
      onClick={onClick ?? (() => notify('Coming soon'))}>{content}</button>
  );
}

export function Pill({ children, tone = 'paper', width, className = '' }: ControlProps) {
  const style = { '--control-width': width === undefined ? 'auto' : width + 'px' } as CSSProperties;
  return <span className={[styles.pill, styles[tone], className].join(' ')} style={style}>{children}</span>;
}

export function PageHeader({ title, subtitle, children }: { title: string; subtitle: string; children?: ReactNode }) {
  const { data: profile } = useData(getProfile);
  const { favorites } = useUI();
  const count = (profile?.savedCount ?? 0) + favorites.length;
  return (
    <header className={styles.header}>
      <Pill tone="purple" width={132}>AI PERSONALIZED</Pill>
      <h1>{title}</h1>
      <p>{subtitle}</p>
      <div className={styles.headerActions}>
        {children}
        {profile && <Action pill width={92} ariaLabel={'Favorites, ' + count + ' saved'}><span className="symbol">♡</span>&nbsp; {count}</Action>}
      </div>
    </header>
  );
}

export function Favorite({ id, title, className = '' }: { id: string; title: string; className?: string }) {
  const { favorites, toggleFavorite } = useUI();
  const liked = favorites.includes(id);

  return (
    <button type="button" title={liked ? 'Remove from favorites' : 'Add to favorites'}
      aria-label={'Favorite ' + title} aria-pressed={liked} className={[styles.favorite, 'symbol', className].join(' ')}
      onClick={() => toggleFavorite(id)}>{liked ? '♥' : '♡'}</button>
  );
}

export function LoadStatus({ failed }: { failed: boolean }) {
  return <p className={styles.loadStatus} role="status">{failed ? 'Unable to load. Please try again.' : 'Loading…'}</p>;
}
