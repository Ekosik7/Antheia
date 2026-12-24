import { useEffect, useRef, useState } from 'react';
import { Navigate, Outlet, Route, Routes, useLocation } from 'react-router-dom';
import { AddItem } from '../components/AddItem';
import { PageHeader } from '../components/UI';
import { Sidebar } from '../components/Sidebar';
import { ColorBold, ColorCalm, ColorPalette, ColorStart } from '../screens/ColorStyle';
import { AIStylist } from '../screens/AIStylist';
import { MyCloset } from '../screens/MyCloset';
import { MyShop } from '../screens/MyShop';
import { StyleDNA } from '../screens/StyleDNA';
import { getFavorites, saveFavorites } from '../services/favorites';
import { UIContext, useUI } from './useUI';
import styles from './App.module.css';

function Shell() {
  const { addOpen } = useUI();
  return (
    <div className={styles.shell}>
      <Sidebar />
      <main className={styles.main}>
        <div hidden={addOpen}><Outlet /></div>
        {addOpen && <PageHeader title='My Shop' subtitle='Add a new item in the way that suits you best' />}
      </main>
    </div>
  );
}

export function App() {
  const { pathname } = useLocation();
  const [toast, setToast] = useState('');
  const [addOpen, setAddOpen] = useState(false);
  const [closetVersion, setClosetVersion] = useState(0);
  const addTrigger = useRef<HTMLElement | null>(null);
  const toastTimer = useRef(0);
  const [favorites, setFavorites] = useState<string[]>([]);
  const currentFavorites = useRef<string[]>([]);

  useEffect(() => {
    let active = true;
    void getFavorites().then((ids) => {
      if (!active) return;
      currentFavorites.current = ids;
      setFavorites(ids);
    });
    return () => { active = false; };
  }, []);

  useEffect(() => {
    window.scrollTo(0, 0);
  }, [pathname]);

  useEffect(() => () => window.clearTimeout(toastTimer.current), []);

  function notify(message: string) {
    window.clearTimeout(toastTimer.current);
    setToast(message);
    toastTimer.current = window.setTimeout(() => setToast(''), 3000);
  }

  function openAdd() {
    addTrigger.current = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    setAddOpen(true);
  }

  function closeAdd() {
    setAddOpen(false);
    window.requestAnimationFrame(() => addTrigger.current?.focus({ preventScroll: true }));
  }

  function toggleFavorite(id: string) {
    const ids = currentFavorites.current;
    const next = ids.includes(id) ? ids.filter((item) => item !== id) : [...ids, id];
    currentFavorites.current = next;
    setFavorites(next);
    void saveFavorites(next);
  }

  return (
    <UIContext.Provider value={{ notify, favorites, toggleFavorite, openAdd, addOpen, closetVersion }}>
      <Routes>
        <Route element={<Shell />}>
          <Route index element={<StyleDNA />} />
          <Route path='shop' element={<MyShop />} />
          <Route path='stylist' element={<AIStylist />} />
          <Route path='closet' element={<MyCloset />} />
        </Route>
        <Route path='color-style' element={<ColorStart />} />
        <Route path='color-style/palette' element={<ColorPalette />} />
        <Route path='color-style/calm' element={<ColorCalm />} />
        <Route path='color-style/bold' element={<ColorBold />} />
        <Route path='*' element={<Navigate to='/' replace />} />
      </Routes>
      {addOpen && <AddItem onClose={closeAdd} onSaved={() => {
        setClosetVersion((version) => version + 1);
        closeAdd();
        notify('Item saved.');
      }} />}
      <div className={styles.toastSlot} role="status">
        {toast && <div className={styles.toast}>{toast}</div>}
      </div>
    </UIContext.Provider>
  );
}
