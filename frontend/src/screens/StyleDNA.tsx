import { Link } from 'react-router-dom';
import { useData } from '../app/useData';
import { useUI } from '../app/useUI';
import { Action, Favorite, LoadStatus, PageHeader, Pill } from '../components/UI';
import { getStyleFeed } from '../services/style';
import styles from './StyleDNA.module.css';

export function StyleDNA() {
  const { data, failed } = useData(getStyleFeed);
  const { notify } = useUI();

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
                <span><strong>{label}</strong><small>{value}</small></span>
              </>;
              const className = styles.formulaTile + ' ' + styles[tone];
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
    </>
  );
}
