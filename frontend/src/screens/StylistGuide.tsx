import type { Guide } from '../types/chat';
import styles from './AIStylist.module.css';

function shop(query: string) {
  return <a href={'https://kaspi.kz/shop/search/?text=' + encodeURIComponent(query)}
    target="_blank" rel="noreferrer">Kaspi · {query} ↗</a>;
}

export function StylistGuide({ guide }: { guide: Guide }) {
  return <div className={styles.guide}>
    {guide.palettes?.map(([label, colors]) => <div key={label}>
      <b>{label}</b>
      <div className={styles.colors}>{colors.map(([name, color]) =>
        <span key={name}><i style={{ backgroundColor: color }} />{name}</span>)}</div>
    </div>)}
    {guide.steps?.map(([title, info]) => <p key={title}><b>{title}</b> {info}</p>)}
    {guide.items && <div className={styles.items}>{guide.items.map(item =>
      <div key={item.url}>
        {item.url.startsWith('https://shop.mango.com/') && <a href={item.url} target="_blank" rel="noreferrer">
          {item.image.startsWith('https://media.mango.com/') && <img src={item.image} referrerPolicy="no-referrer"
            alt={item.name} onError={event => { event.currentTarget.hidden = true; }} />}
          Mango · {item.name} ↗
        </a>}
        {shop(item.query)}
      </div>)}</div>}
    {guide.cosmetics?.map(query => <div key={query}>{shop(query)}</div>)}
    {guide.pin?.startsWith('https://www.pinterest.com/search/') &&
      <a href={guide.pin} target="_blank" rel="noreferrer">Ещё примеры на Pinterest ↗</a>}
  </div>;
}
