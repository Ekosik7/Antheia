import { useState } from 'react';
import { useData } from '../app/useData';
import { useUI } from '../app/useUI';
import { Action, LoadStatus, PageHeader, Pill } from '../components/UI';
import { ClosetCategoryDialog } from '../components/ClosetCategoryDialog';
import { getClosetItems, getClosetLayout } from '../services/closet';
import type { ClosetCategory, ClosetTab } from '../types/closet';
import styles from './MyCloset.module.css';

export function MyCloset() {
  const { data: layout } = useData(getClosetLayout);
  const { openAdd, notify, closetVersion } = useUI();
  const { data: items, failed, reload } = useData(getClosetItems, closetVersion);
  const [tab, setTab] = useState<ClosetTab>('Everyday');
  const [category, setCategory] = useState<{ title: string; category: ClosetCategory }>();
  const outfits = layout?.outfits.filter((outfit) => outfit.tab === tab);
  const counts: Record<ClosetCategory, number> = { top: 0, bottom: 0, dress: 0, shoes: 0 };
  for (const item of items ?? []) counts[item.category] += 1;
  const remaining = layout && items ? Math.max(layout.goal - items.length, 0) : 0;

  return (
    <>
      <PageHeader title="My Closet" subtitle="Build your digital wardrobe and let AI combine it into outfits" />
      {layout && <>
        <section className={styles.progress} aria-label="Wardrobe progress">
          {items ? <>
            <p className={styles.count}>{items.length} / {layout.goal} ITEMS UPLOADED</p>
            <h2>{items.length === 0
              ? 'Your wardrobe is empty. Add an item to get started.'
              : remaining > 0
                ? 'Add at least ' + remaining + ' more items and your AI stylist will create stronger outfits.'
                : 'You reached your wardrobe goal.'}</h2>
            <div className={styles.progressGroup}>
              {layout.progress.map(({ label, category, goal }) => (
                <label key={category}>
                  <span>{label}&nbsp; {counts[category]} / {goal}</span>
                  <progress value={counts[category]} max={goal}>{counts[category]} / {goal}</progress>
                </label>
              ))}
            </div>
          </> : <>
            <LoadStatus failed={failed} />
            {failed && <Action className={styles.retry} tone="secondary" onClick={reload}>Retry</Action>}
          </>}
          <Action className={styles.add} tone="dark" width={230} arrow onClick={openAdd}>ADD ITEM</Action>
        </section>
        <section className={styles.outfits} aria-labelledby="closet-outfits">
          <h2 id="closet-outfits">My Closet Outfits</h2>
          <div className={styles.tabs} role="group" aria-label="Outfit categories">
            {layout.tabs.map(({ name, count }) => (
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
          {layout.categories.map((card) => {
            const count = 'demoCount' in card ? card.demoCount : items ? counts[card.category] + (card.category === 'top' ? counts.dress : 0) : null;
            return (
              <button key={card.label} data-action className={styles.category} type="button"
                aria-haspopup={'category' in card ? 'dialog' : undefined}
                onClick={() => {
                  if ('category' in card) setCategory({ title: card.label, category: card.category });
                  else notify('Accessories are unavailable in the current wardrobe.');
                }}>
                <span className={styles.categoryIcon + ' symbol'} aria-hidden="true">＋</span>
                <span className={styles.categoryText}><strong>{card.label}</strong><small>{card.description}</small></span>
                <Pill width={92}>{count === null ? '—' : count + (count === 1 ? ' item' : ' items')}</Pill>
              </button>
            );
          })}
        </div>
      </>}
      {category && <ClosetCategoryDialog title={category.title} failed={failed} onReload={reload}
        items={items?.filter((item) => item.category === category.category ||
          (category.category === 'top' && item.category === 'dress')) ?? null}
        onClose={() => setCategory(undefined)}
        onChanged={(message) => { reload(); notify(message); }} />}
    </>
  );
}
