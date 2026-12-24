import { NavLink } from 'react-router-dom';
import { useData } from '../app/useData';
import { useUI } from '../app/useUI';
import { getProfile } from '../services/style';
import styles from './Sidebar.module.css';

const nav = [
  { label: 'Style DNA', icon: '⌂', path: '/' },
  { label: 'My Shop', icon: '⌕', path: '/shop' },
  { label: 'Add Item', icon: '＋' },
  { label: 'AI Stylist', icon: '✦', path: '/stylist' },
  { label: 'My Closet', icon: '♧', path: '/closet' },
];

export function Sidebar() {
  const { data: profile } = useData(getProfile);
  const { openAdd, addOpen } = useUI();

  return (
    <aside className={styles.sidebar}>
      <div className={styles.brand}>ANTHEIA <span className="symbol" aria-hidden="true">✦</span></div>
      <nav className={styles.nav} aria-label="Main navigation">
        {nav.map(({ label, icon, path }) => {
          const content = <><span className={styles.icon + ' symbol'} aria-hidden="true">{icon}</span><span>{label}</span></>;
          return path ? (
            <NavLink key={label} data-action end to={path} className={({ isActive }) =>
              styles.navItem + (isActive && !addOpen ? ' ' + styles.active : '')}>{content}</NavLink>
          ) : (
            <button key={label} data-action type="button" aria-haspopup="dialog" aria-expanded={addOpen}
              className={styles.navItem + (addOpen ? ' ' + styles.active : '')} onClick={openAdd}>{content}</button>
          );
        })}
      </nav>
      {profile && <div className={styles.profile}>
        <span className={styles.avatar} aria-hidden="true">{profile.initials}</span>
        <div><p className={styles.name}>{profile.name}</p><p className={styles.plan}>{profile.plan}</p></div>
      </div>}
    </aside>
  );
}
