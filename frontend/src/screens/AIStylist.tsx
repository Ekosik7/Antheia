import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { useData } from '../app/useData';
import { useUI } from '../app/useUI';
import { Action, LoadStatus, PageHeader } from '../components/UI';
import { getConversation, sendMessage } from '../services/chat';
import type { ChatMessage } from '../types/chat';
import styles from './AIStylist.module.css';

function localStylistUrl() {
  try {
    const url = new URL(import.meta.env.VITE_STYLIST_URL ?? '');
    if (url.protocol === 'http:' && url.hostname === '127.0.0.1' && !url.username && !url.password) return url.origin;
  } catch {
    return undefined;
  }
}

export function AIStylist() {
  const stylistUrl = localStylistUrl();
  const { openAdd, notify } = useUI();
  const { data, failed } = useData(getConversation);
  const [reply, setReply] = useState<ChatMessage[]>();
  const [draft, setDraft] = useState('');
  const [sending, setSending] = useState(false);
  const log = useRef<HTMLDivElement>(null);
  const messages = reply ?? data;

  useEffect(() => {
    if (log.current && messages && messages.length > 2) log.current.scrollTop = log.current.scrollHeight;
  }, [messages]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const text = draft.trim();
    if (!text || sending) return;
    setSending(true);
    try {
      setReply(await sendMessage(text));
      setDraft('');
    } catch {
      notify('Unable to send. Please try again.');
    } finally {
      setSending(false);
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
            <span>Demo chat</span>
            {stylistUrl && <a href={stylistUrl} target="_blank" rel="noreferrer">Open local AI stylist ↗</a>}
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
            {!messages ? <LoadStatus failed={failed} /> : messages.map((message) => (
              <div key={message.id} className={message.author === 'user' ? styles.userMessage : styles.stylistMessage}>
                {message.author === 'stylist' && <strong>ANTHEIA</strong>}
                <p>{message.text}</p>
              </div>
            ))}
          </div>
          <form className={styles.composer} onSubmit={submit}>
            <button className={styles.camera + ' symbol'} data-action type="button" aria-label="Camera"
              onClick={() => notify('Coming soon')}>⌗</button>
            <input value={draft} onChange={(event) => setDraft(event.target.value)} maxLength={1000}
              aria-label="Ask me any style question" placeholder="Ask me any style question…" />
            <button className={styles.send + ' symbol'} data-action type="submit" aria-label="Send message"
              disabled={!draft.trim() || sending}>{draft.trim() && '→'}</button>
          </form>
        </div>
      </section>
    </>
  );
}
