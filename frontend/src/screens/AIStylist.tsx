import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { useUI } from '../app/useUI';
import { Action, PageHeader } from '../components/UI';
import { prepareStylistPhoto, streamStylistReply } from '../services/chat';
import type { ChatMessage } from '../types/chat';
import styles from './AIStylist.module.css';

export function AIStylist() {
  const { openAdd, notify } = useUI();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const request = useRef<AbortController | null>(null);
  const [draft, setDraft] = useState('');
  const [sending, setSending] = useState(false);
  const [photo, setPhoto] = useState<File>();
  const picker = useRef<HTMLInputElement>(null);
  const log = useRef<HTMLDivElement>(null);
  useEffect(() => () => request.current?.abort(), []);

  useEffect(() => {
    if (log.current) log.current.scrollTop = log.current.scrollHeight;
  }, [messages]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const text = draft.trim() || (photo ? 'Describe the outfit or item in this photo and suggest one way to style it.' : '');
    if (!text || request.current) return;
    const controller = new AbortController();
    request.current = controller;
    const id = crypto.randomUUID();
    const replyId = id + '-reply';
    setMessages((previous) => [...previous, { id, author: 'user', text }, { id: replyId, author: 'stylist', text: '' }]);
    setDraft('');
    setSending(true);
    try {
      const image = photo ? await prepareStylistPhoto(photo) : undefined;
      if (controller.signal.aborted) return;
      await streamStylistReply(text, (chunk) => {
        setMessages((previous) => previous.map((entry) => entry.id === replyId ? { ...entry, text: entry.text + chunk } : entry));
      }, controller.signal, image);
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
          <p>I know your Style Formula and Preferences. Tell me what you need — an outfit, advice on an item, or shopping options within your budget.</p>
        </div>
        <div className={styles.chat}>
          <div className={styles.stylistStatus}>
            <span>Local AI stylist</span>
          </div>
          <div className={styles.quickActions}>
            <button data-action type="button" onClick={openAdd}>
              <strong>ADVICE ON ITEM</strong>
              <small>Upload or paste a product link</small>
              <span className="symbol" aria-hidden="true">↗</span>
            </button>
            <Link data-action to="/">
              <strong>GENERATE OUTFITS</strong>
              <small>From my closet and online stores</small>
              <span className="symbol" aria-hidden="true">✦</span>
            </Link>
          </div>
          <div className={styles.messages} role="log" aria-label="Chat messages" ref={log}>
            {messages.length === 0 && <p>Ask a style question to start.</p>}
            {messages.map((message) => (
              <div key={message.id} className={message.author === 'user' ? styles.userMessage : styles.stylistMessage}>
                {message.author === 'stylist' && <strong>ANTHEIA</strong>}
                <p>{message.text || 'Preparing an answer…'}</p>
              </div>
            ))}
          </div>
          {photo && <div className={styles.photoAttachment}>
            <span>{photo.name} · Sent for analysis only, without saving.</span>
            <button type="button" disabled={sending} onClick={() => setPhoto(undefined)}>Remove photo</button>
          </div>}
          <form className={styles.composer} onSubmit={submit}>
            <button className={styles.camera + ' symbol'} data-action type="button" aria-label="Camera"
              disabled={sending} onClick={() => picker.current?.click()}>⌗</button>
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
