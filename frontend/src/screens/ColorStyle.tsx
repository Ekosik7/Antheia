import { useState } from 'react';
import type { ReactNode } from 'react';
import { useData } from '../app/useData';
import { PhotoLibraryDialog } from '../components/PhotoLibraryDialog';
import { Action, LoadStatus } from '../components/UI';
import { getBoldGuidance, getCalmGuidance, getDeepWinterPalette, getJourneySteps } from '../services/colorStyle';
import type { GuidanceCard, ImageGuidance } from '../types/colorStyle';
import styles from './ColorStyle.module.css';

function JourneyLayout({ step, children }: { step: string; children: ReactNode }) {
  return (
    <main className={styles.layout}>
      <header className={styles.heading}><strong>ANTHEIA  /  STYLE DNA</strong><span>{step}</span></header>
      {children}
    </main>
  );
}

function Hero({ eyebrow, title, description, children }: { eyebrow: string; title: string; description: string; children?: ReactNode }) {
  return (
    <section className={styles.hero}>
      <p className={styles.eyebrow}>{eyebrow}</p>
      <h1>{title}</h1>
      <p className={styles.heroDescription}>{description}</p>
      {children && <div className={styles.actions}>{children}</div>}
    </section>
  );
}

function GuidanceCards({ cards }: { cards: GuidanceCard[] }) {
  return (
    <div className={styles.cards}>
      {cards.map(({ title, description }) => (
        <article key={title} className={styles.card}>
          <h2>{title}</h2>
          <p>{description}</p>
        </article>
      ))}
    </div>
  );
}

export function ColorStart() {
  const { data: cards, failed } = useData(getJourneySteps);
  const [photosOpen, setPhotosOpen] = useState(false);

  return (
    <JourneyLayout step="01 / COLOR & IMAGE">
      <Hero eyebrow="PERSONAL AI STYLIST" title="Find your color type. Shape your image."
        description="Explore a suggested palette and see how the same colors can support different ways of presenting yourself.">
        <Action width={192} tone="primary" to="/color-style/palette">Use example profile</Action>
        <Action width={180} tone="secondary" to="/">Back to Style DNA</Action>
      </Hero>
      {cards ? <GuidanceCards cards={cards} /> : <LoadStatus failed={failed} />}
      <p className={styles.note}>This walkthrough uses an example palette. You can manage uploaded photos separately.</p>
      <Action className={styles.managePhotos} tone="secondary" onClick={() => setPhotosOpen(true)}>Manage photos</Action>
      {photosOpen && <PhotoLibraryDialog onClose={() => setPhotosOpen(false)} />}
    </JourneyLayout>
  );
}

export function ColorPalette() {
  const { data: palette, failed } = useData(getDeepWinterPalette);

  return (
    <JourneyLayout step="02 / YOUR STYLE GOAL">
      <section className={styles.result}>
        <p className={styles.resultLabel}>EXAMPLE COLOR-TYPE RESULT</p>
        <h1>Deep Winter</h1>
        <p className={styles.paletteDescription}>Cool, deep colors with strong contrast. These are suggested colors for the example profile.</p>
        {palette ? (
          <div className={styles.swatches}>
            {palette.map(({ label, color }) => (
              <figure key={label}>
                <div style={{ backgroundColor: color }} />
                <figcaption>{label}</figcaption>
              </figure>
            ))}
          </div>
        ) : <LoadStatus failed={failed} />}
      </section>
      <section className={styles.goal}>
        <h2>How would you like to come across?</h2>
        <p>Choose the description that feels most like you today.</p>
        <div className={styles.actions}>
          <Action width={165} tone="primary" to="/color-style/calm">Calm &amp; polished</Action>
          <Action width={177} tone="primary" to="/color-style/bold">Bold &amp; expressive</Action>
          <Action width={84} tone="secondary" to="/color-style">Back</Action>
        </div>
      </section>
    </JourneyLayout>
  );
}

function GuidanceResult({ load }: { load: () => Promise<ImageGuidance> }) {
  const { data: guidance, failed } = useData(load);
  return (
    <JourneyLayout step="03 / IMAGE RECOMMENDATIONS">
      {guidance ? <>
        <Hero eyebrow="DEEP WINTER  /  EXAMPLE PROFILE" title={guidance.title} description={guidance.description} />
        <GuidanceCards cards={guidance.cards} />
        <div className={styles.resultActions + ' ' + styles.actions}>
          <Action width={188} tone="primary" to="/color-style/palette">Change image goal</Action>
          <Action width={189} tone="secondary" to="/">Explore outfit ideas</Action>
        </div>
        <p className={styles.note}>Example styling advice for an illustrative profile.</p>
      </> : <LoadStatus failed={failed} />}
    </JourneyLayout>
  );
}

export function ColorCalm() {
  return <GuidanceResult load={getCalmGuidance} />;
}

export function ColorBold() {
  return <GuidanceResult load={getBoldGuidance} />;
}
