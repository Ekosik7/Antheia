import { useState } from 'react';
import { useData } from '../app/useData';
import { useUI } from '../app/useUI';
import { Action, LoadStatus, PageHeader, Pill } from '../components/UI';
import { getCloset } from '../services/closet';
import type { ClosetTab } from '../types/closet';
import styles from './MyCloset.module.css';

export function MyCloset() {
  const { data, failed } = useData(getCloset);
  const { openAdd, notify } = useUI();
  const [tab, setTab] = useState<ClosetTab>('Everyday');
  const outfits = data?.outfits.filter((outfit) => outfit.tab === tab);

  return (
    <>
      <PageHeader title="My Closet" subtitle="Build your digital wardrobe and let AI combine it into outfits" />
      {!data ? <LoadStatus failed={failed} /> : <>
        <section className={styles.progress} aria-label="Wardrobe progress">
          <p className={styles.count}>{data.uploaded} / {data.goal} ITEMS UPLOADED</p>
          <h2>Add at least {data.goal - data.uploaded} more items and your AI stylist will create stronger outfits.</h2>
          <Action className={styles.add} tone="dark" width={230} arrow onClick={openAdd}>ADD ITEM</Action>
          <div className={styles.progressGroup}>
            {data.progress.map(({ label, amount, goal }) => (
              <label key={label}>
                <span>{label}&nbsp; {amount} / {goal}</span>
                <progress value={amount} max={goal}>{amount} / {goal}</progress>
              </label>
            ))}
          </div>
        </section>
        <section className={styles.outfits} aria-labelledby="closet-outfits">
          <h2 id="closet-outfits">My Closet Outfits</h2>
          <div className={styles.tabs} role="group" aria-label="Outfit categories">
            {data.tabs.map(({ name, count }) => (
              <Action key={name} pill width={name === 'Work' ? 120 : 146} pressed={tab === name}
                className={name === 'Weekend' ? styles.weekend : ''} tone={name === 'Weekend' ? 'pink' : name === 'Everyday' ? 'green' : 'paper'}
                onClick={() => setTab(name)}>{name} · {count}</Action>
            ))}
          </div>
          <div className={styles.outfitList}>
            {outfits?.length ? outfits.map((outfit) => (
              <article className={styles.outfit} key={outfit.id}>
                <div className={styles.outfitImage} aria-hidden="true" />
                <div className={styles.outfitText}>
                  <h3>{outfit.name}</h3>
                  <p>{outfit.pieces}</p>
                  <Pill width={92} tone="pink">{outfit.itemCount} items</Pill>
                  <Action width={166} arrow>Open outfit</Action>
                </div>
              </article>
            )) : <p className={styles.empty} role="status">No outfits to show.</p>}
          </div>
        </section>
        <div className={styles.categories} role="group" aria-label="Wardrobe categories">
          {data.categories.map(({ label, description, count }) => (
            <button key={label} data-action className={styles.category} type="button" onClick={() => notify('Coming soon')}>
              <span className={styles.categoryIcon + ' symbol'} aria-hidden="true">＋</span>
              <span className={styles.categoryText}><strong>{label}</strong><small>{description}</small></span>
              <Pill width={92}>{count} items</Pill>
            </button>
          ))}
        </div>
      </>}
    </>
  );
}
