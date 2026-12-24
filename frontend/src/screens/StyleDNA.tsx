import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useData } from '../app/useData';
import { useUI } from '../app/useUI';
import { Action, Favorite, LoadStatus, PageHeader, Pill } from '../components/UI';
import { StylePreferencesDialog } from '../components/StylePreferencesDialog';
import { getPreferences } from '../services/preferences';
import type { StylePreferences } from '../types/style';
import { getStyleFeed } from '../services/style';
import styles from './StyleDNA.module.css';

export function StyleDNA() {
  const { data, failed } = useData(getStyleFeed);
  const { notify } = useUI();
  const { data: loadedPreferences, failed: preferencesFailed, reload: reloadPreferences } = useData(getPreferences);
  const [savedPreferences, setSavedPreferences] = useState<StylePreferences>();
  const [editing, setEditing] = useState(false);
  const preferences = savedPreferences ?? loadedPreferences;
  const preferenceLabel = preferences
    ? preferences.styles.join(' · ') || 'No preferences yet'
    : preferencesFailed ? 'Unable to load. Try again.' : 'Loading…';

  return (
    <>
      <PageHeader title="My Style Formula" subtitle="Personal colors, preferences and outfits curated for today" />
      {!data ? <LoadStatus failed={failed} /> : <>
        <section className={styles.formula} aria-labelledby="formula-title">
          <h2 id="formula-title">MY STYLE FORMULA</h2>
          <Action className={styles.colorLink} pill tone="dark" width={166} to="/color-style">COLOR &amp; STYLE →</Action>
          <div className={styles.formulaGrid}>
            {data.formula.map(({ label, value, icon, tone }) => {
              const content = <>
                <span className={styles.formulaIcon + ' symbol'} aria-hidden="true">{icon}</span>
                <span className={tone === 'pink' ? styles.preferenceText : undefined}>
                  <strong>{label}</strong>
                  <small title={tone === 'pink' ? preferenceLabel : undefined}>{tone === 'pink' ? preferenceLabel : value}</small>
                </span>
              </>;
              const className = styles.formulaTile + ' ' + styles[tone];
              if (tone === 'pink') {
                return <button key={label} data-action type="button" className={className} aria-haspopup="dialog"
                  disabled={!preferences && !preferencesFailed}
                  onClick={() => { if (preferences) setEditing(true); else reloadPreferences(); }}>{content}</button>;
              }
              return tone === 'peach'
                ? <Link key={label} data-action to="/color-style" className={className}>{content}</Link>
                : <button key={label} data-action type="button" onClick={() => notify('Coming soon')} className={className}>{content}</button>;
            })}
          </div>
        </section>
        <section className={styles.feed} aria-labelledby="today-title">
          <h2 id="today-title">{data.date}</h2>
          <div className={styles.feedBar}>
            <h3>YOUR PERSONAL OUTFITS</h3>
            <Pill width={190}>{data.weather}</Pill>
          </div>
          <div className={styles.outfits}>
            {data.outfits.map(({ id, title, image, items, match }) => (
              <article key={id} className={styles.card}>
                <div className={styles.cardHeader}><h3>{title}</h3><Favorite id={id} title={title} /></div>
                <img src={image} alt="" width={318} height={224} />
                <div className={styles.cardFooter}>
                  <Pill tone="pink" width={112}>{items} items · {match}%</Pill>
                  <Action width={126} arrow>View items</Action>
                </div>
              </article>
            ))}
          </div>
        </section>
        <section className={styles.banner}>
          <div>
            <h2>Want a new look for tonight?</h2>
            <p>Tell ANTHEIA your occasion and budget — we’ll compare matches across stores.</p>
          </div>
          <Action width={208} tone="coral" arrow to="/stylist">Ask AI Stylist</Action>
        </section>
      </>}
      {editing && preferences && <StylePreferencesDialog preferences={preferences}
        onClose={() => setEditing(false)} onSaved={(profile) => {
          setSavedPreferences(profile);
          setEditing(false);
          notify('Style preferences saved.');
        }} />}
    </>
  );
}
