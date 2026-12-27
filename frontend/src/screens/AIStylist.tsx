import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { useUI } from '../app/useUI';
import { Action, PageHeader } from '../components/UI';
import { prepareStylistPhoto, streamStylistReply } from '../services/chat';
import type { ChatMessage } from '../types/chat';
import { analysePortrait, fields, type Profile } from '../services/portrait';
import { StylistGuide } from './StylistGuide';
import styles from './AIStylist.module.css';

export function AIStylist() {
  const { openAdd, notify } = useUI();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const request = useRef<AbortController | null>(null);
  const [draft, setDraft] = useState('');
  const [sending, setSending] = useState(false);
  const [photo, setPhoto] = useState<File>();
  const [kind, setKind] = useState('outfit');
  const [profile, setProfile] = useState<Profile>({});
  const [expanded, setExpanded] = useState(false);
  const picker = useRef<HTMLInputElement>(null);
  const log = useRef<HTMLDivElement>(null);
  useEffect(() => () => request.current?.abort(), []);

  useEffect(() => {
    const list = log.current;
    if (list) list.scrollTop = list.scrollHeight - Math.max(list.clientHeight, list.lastElementChild?.clientHeight ?? 0);
  }, [messages]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const text = draft.trim() || (photo ? kind === 'portrait' ? 'Какой у меня типаж и какой макияж мне подойдёт?' : 'Describe the outfit or item in this photo and suggest one way to style it.' : '');
    if (!text || request.current) return;
    const controller = new AbortController();
    request.current = controller;
    const id = crypto.randomUUID();
    const replyId = id + '-reply';
    setMessages((previous) => [...previous, { id, author: 'user', text }, { id: replyId, author: 'stylist', text: '' }]);
    setDraft('');
    setSending(true);
    setExpanded(false);
    picker.current?.form?.scrollIntoView({ block: 'nearest' });
    try {
      let current = profile;
      const image = photo ? await prepareStylistPhoto(photo, kind === 'portrait' ? async canvas => {
        current = { ...profile, ...await analysePortrait(canvas) };
      } : undefined) : undefined;
      const notes = Object.entries(current).filter(([, value]) => value).map(([k, v]) => k + ' — ' + v).join(', ');
      if (controller.signal.aborted) return;
      await streamStylistReply(text, (chunk, guide) => {
        setMessages((previous) => previous.map((entry) => entry.id === replyId ? { ...entry, text: entry.text + chunk, guide: guide ?? entry.guide } : entry));
      }, controller.signal, image, kind, messages, notes);
      if (current !== profile) {
        setProfile(current);
        setExpanded(false);
      }
      setPhoto(undefined);
    } catch (error) {
      if (!controller.signal.aborted) {
        setMessages((previous) => previous.filter((entry) => entry.id !== id && entry.id !== replyId));
        setDraft((current) => current || text);
        notify(error instanceof Error ? error.message : 'Unable to send. Please try again.');
      }
    } finally {
      request.current = null;
      if (!controller.signal.aborted) setSending(false);
    }
  }

  return (
    <>
      <PageHeader title="AI Stylist" subtitle="Explore your palette and find practical ways to shape your personal style.">
        <Action tone="primary" width={205} to="/color-style">Explore color &amp; image</Action>
      </PageHeader>
      <section className={styles.workspace} aria-labelledby="stylist-intro">
        <div className={styles.intro}>
          <span className={styles.introIcon + ' symbol'} aria-hidden="true">⌁</span>
          <h2 id="stylist-intro">Hi, I’m your personal AI Stylist!</h2>
          <p>Ask in English or Russian. Add a portrait for a first palette and makeup suggestions, or share an item for styling advice.</p>
        </div>
        <div className={styles.chat}>
          <div className={styles.stylistStatus}>
            <span>Local AI stylist</span>
            <button type="button" disabled={sending} onClick={() => {
              setMessages([]); setProfile({}); setDraft(''); setPhoto(undefined); setExpanded(false); setKind('outfit');
            }}>New chat</button>
          </div>
          <div className={styles.quickActions}>
            <button data-action type="button" onClick={openAdd}>
              <strong>ADVICE ON ITEM</strong>
              <small>Upload or paste a product link</small>
              <span className="symbol" aria-hidden="true">↗</span>
            </button>
            <button data-action type="button" onClick={() => setDraft('Подбери образ для офиса с фото и ссылками')}>
              <strong>GENERATE OUTFITS</strong>
              <small>See photos and shop the look</small>
              <span className="symbol" aria-hidden="true">✦</span>
            </button>
          </div>
          <div className={styles.tools}>
            <button disabled={sending} onClick={() => { setKind('portrait'); picker.current?.click(); }}>+ Портрет</button>
            <button disabled={sending} aria-expanded={expanded} onClick={() => setExpanded(!expanded)}>Мой профиль {expanded ? '−' : '+'}</button>
            {['Образ для офиса', 'Макияж на каждый день', 'С чем сочетать бордовый цвет?'].map(prompt =>
              <button key={prompt} disabled={sending} onClick={() => setDraft(prompt)}>{prompt}</button>)}
          </div>
          {!expanded && profile.Цветотип && <p className={styles.summary}>
            Предварительно · {[profile.Цветотип, profile.Контрастность && profile.Контрастность + ' контрастность',
              profile['Форма лица'] && profile['Форма лица'] + ' форма лица', profile.Линии && profile.Линии + ' линии'].filter(Boolean).join(' · ')}
          </p>}
          {expanded && <fieldset className={styles.profile} disabled={sending}>
            <legend>Предварительная оценка · можно уточнить до конца чата</legend>
            {(Object.keys(fields) as (keyof Profile)[]).map(label =>
              <label key={label}>{label}
                <select value={profile[label] ?? ''} onChange={event => setProfile({ ...profile, [label]: event.target.value })}>
                  <option value="">Не указано</option>
                  {fields[label].map(value => <option key={value}>{value}</option>)}
                </select>
              </label>)}
          </fieldset>}
          <div className={styles.messages} role="log" aria-label="Chat messages" ref={log}>
            {messages.length === 0 && <p>Ask a style question to start.</p>}
            {messages.map((message) => (
              <div key={message.id} className={message.author === 'user' ? styles.userMessage : styles.stylistMessage}>
                {message.author === 'stylist' && <strong>ANTHEIA</strong>}
                <p>{message.text || 'Preparing an answer…'}</p>
                {message.guide && <StylistGuide guide={message.guide} />}
              </div>
            ))}
          </div>
          {photo && <div className={styles.photoAttachment}>
            <select aria-label="Photo type" value={kind} disabled={sending} onChange={event => setKind(event.target.value)}>
              <option value="outfit">Вещь / образ</option><option value="portrait">Портрет</option>
            </select>
            <span>{photo.name} · Sent for analysis only, without saving.</span>
            <button type="button" disabled={sending} onClick={() => setPhoto(undefined)}>Remove photo</button>
          </div>}
          <form className={styles.composer} onSubmit={submit}>
            <button className={styles.camera + ' symbol'} data-action type="button" aria-label="Camera"
              disabled={sending} onClick={() => { setKind('outfit'); picker.current?.click(); }}>⌗</button>
            <input ref={picker} type="file" accept="image/jpeg,image/png,image/webp" hidden disabled={sending}
              onChange={(event) => {
                const file = event.currentTarget.files?.[0];
                event.currentTarget.value = '';
                if (file) setPhoto(file);
              }} />
            <input value={draft} onChange={(event) => setDraft(event.target.value)} maxLength={2000}
              aria-label="Ask me any style question" placeholder="Ask me any style question…" />
            <button className={styles.send + ' symbol'} data-action type="submit" aria-label="Send message"
              disabled={(!draft.trim() && !photo) || sending}>{(draft.trim() || photo) && '→'}</button>
          </form>
        </div>
      </section>
    </>
  );
}
