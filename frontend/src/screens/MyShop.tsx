import { useCallback, useState } from 'react';
import { useData } from '../app/useData';
import { useUI } from '../app/useUI';
import { Action, Favorite, LoadStatus, PageHeader, Pill } from '../components/UI';
import { getProducts, getStores } from '../services/shop';
import type { Category, Product, StoreName } from '../types/shop';
import styles from './MyShop.module.css';

const categories: Category[] = ['Clothing', 'Shoes', 'Accessories', 'Bags'];

function formatPrice(amount: number) {
  return amount.toLocaleString('en-US').replaceAll(',', ' ') + ' ₸';
}

function ProductCard({ item }: { item: Product }) {
  const { notify } = useUI();
  return (
    <article className={styles.product}>
      <button className={styles.productOpen} data-action type="button" onClick={() => notify('Coming soon')}>
        <img src={item.image} alt="" width={200} height={176} />
        <span className={styles.productInfo}>
          <strong>{item.name}</strong>
          <small>{item.brand}</small>
        </span>
      </button>
      <Favorite className={styles.favorite} id={item.id} title={item.name} />
      <div className={styles.productBottom}>
        <strong>{formatPrice(item.price)}</strong>
        <Pill width={60} tone="green">{item.match}%</Pill>
      </div>
    </article>
  );
}

export function MyShop() {
  const { notify, openAdd } = useUI();
  const [category, setCategory] = useState<Category>();
  const [store, setStore] = useState<StoreName>();
  const [underBudget, setUnderBudget] = useState(false);
  const loadProducts = useCallback(() => getProducts({ category, store, underBudget }), [category, store, underBudget]);
  const { data: products, failed } = useData(loadProducts);
  const { data: stores } = useData(getStores);

  return (
    <>
      <PageHeader title="My Shop" subtitle="Shop your Style Formula across multiple online stores" />
      <section className={styles.check}>
        <h2>Check if an item is a match, how to style it, or find a similar</h2>
        <p>Upload a photo or paste a product link. ANTHEIA checks color, fit, style and price.</p>
        <Action className={styles.checkButton} width={238} tone="dark" arrow onClick={openAdd}>CHECK ITEM</Action>
        <span aria-hidden="true" className={styles.preview} />
      </section>
      <section className={styles.stores} aria-labelledby="store-title">
        <div className={styles.storeHeader}>
          <h2 id="store-title">Browse Matches Online</h2>
          <button type="button" data-action onClick={() => notify('Coming soon')}>View all →</button>
        </div>
        <div className={styles.storeList}>
          {stores?.map((name) => (
            <button key={name} type="button" data-action data-store={name} aria-pressed={store === name}
              onClick={() => setStore(store === name ? undefined : name)}>{name}</button>
          ))}
        </div>
      </section>
      <section className={styles.catalog} aria-labelledby="catalog-title">
        <h2 id="catalog-title">Shop My Style Formula</h2>
        <div className={styles.filters} role="group" aria-label="Product filters">
          {categories.map((name) => (
            <Action key={name} pill width={128} pressed={category === name}
              tone={(category ?? 'Clothing') === name ? 'dark' : 'paper'}
              onClick={() => setCategory(category === name ? undefined : name)}>{name}</Action>
          ))}
          <Action pill width={170} pressed={underBudget} tone={underBudget ? 'dark' : 'paper'}
            onClick={() => setUnderBudget(!underBudget)}>Under 50 000 ₸</Action>
        </div>
        {failed || !products ? <LoadStatus failed={failed} />
          : products.length === 0 ? <p className={styles.empty} role="status">No matching items.</p>
          : <div className={styles.products}>{products.map((item) => <ProductCard key={item.id} item={item} />)}</div>}
      </section>
    </>
  );
}
