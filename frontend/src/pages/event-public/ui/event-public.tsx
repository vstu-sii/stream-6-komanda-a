import { useEffect, useState } from 'react'
import { ArrowRight, CalendarDays, Clock3, MapPin } from 'lucide-react'
import { displayPrice, getPublicEvent, publicCoverURL, type Card } from '@/entities/event'
import { HttpError } from '@/shared/api'
import './event-public.css'

const dates = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long', timeZone: 'UTC' })

type LoadState = { state: 'loading' | 'missing' | 'failed' } | { state: 'ready'; card: Card }

export function EventPublic({ id }: { id: string }) {
  const [result, setResult] = useState<LoadState>({ state: 'loading' })
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    let active = true
    getPublicEvent(id).then(card => {
      if (active) setResult({ state: 'ready', card })
    }).catch((error: unknown) => {
      if (active) setResult({ state: error instanceof HttpError && error.status === 404 ? 'missing' : 'failed' })
    })
    return () => { active = false }
  }, [id, attempt])
  useEffect(() => {
    if (result.state === 'ready') document.title = result.card.title + ' · Тираж'
  }, [result])

  if (result.state !== 'ready') {
    return <main className="public-page" aria-live="polite">
      <div className="studio-hero public-message">
        {result.state === 'loading' && <p>Загружаем мероприятие…</p>}
        {result.state === 'missing' && <>
          <h1 className="studio-display">Событие пока недоступно</h1>
          <p>Проверьте ссылку или вернитесь после публикации анонса.</p>
        </>}
        {result.state === 'failed' && <>
          <h1 className="studio-display">Не удалось открыть событие</h1>
          <p>Проверьте соединение и попробуйте ещё раз.</p>
          <button type="button" className="public-action" onClick={() => {
            setResult({ state: 'loading' })
            setAttempt(n => n + 1)
          }}>Повторить</button>
        </>}
      </div>
    </main>
  }
  const { card } = result
  const date = dates.format(new Date(card.date + 'T12:00:00Z'))
  return <main className="public-page">
    <article aria-labelledby="event-heading">
      <header className="studio-hero public-hero">
        <div className="public-intro">
          <time className="studio-hero-tag public-date" dateTime={card.date}><CalendarDays size={16} aria-hidden="true" />{date}</time>
          <h1 className="studio-display" id="event-heading">{card.title}</h1>
        </div>
        <PublicCover id={id} title={card.title} />
      </header>
      <section className="public-section" aria-labelledby="event-where">
        <h2 id="event-where">Когда и где</h2>
        <dl className="public-facts">
          <div>
            <dt><Clock3 size={17} aria-hidden="true" />Начало</dt>
            <dd><time dateTime={card.time}>{card.time}</time><small>{card.timeZone}</small></dd>
          </div>
          <div>
            <dt><MapPin size={17} aria-hidden="true" />Место</dt>
            <dd>{card.location}</dd>
          </div>
        </dl>
      </section>
      <section className="public-section" aria-labelledby="event-tariffs">
        <h2 id="event-tariffs">Условия участия</h2>
        <dl className="public-rates">{card.tariffs.map((item, index) => <div key={index}>
          <dt>{item.label}</dt>
          <dd className="public-price">{displayPrice(item.amountMinor)}</dd>
          {item.condition && <dd className="public-condition">{item.condition}</dd>}
        </div>)}</dl>
      </section>
    </article>
    <footer className="public-footer"><a href="/">Подготовить свой анонс <ArrowRight size={16} aria-hidden="true" /></a></footer>
  </main>
}

function PublicCover({ id, title }: { id: string; title: string }) {
  const [failed, setFailed] = useState(false)
  return <div className="public-cover">
    {failed ? <div className="public-cover-retry">
      <p role="status">Обложка не загрузилась.</p>
      <button type="button" className="public-action" onClick={() => setFailed(false)}>Загрузить обложку</button>
    </div> : <img src={publicCoverURL(id)} alt={'Обложка мероприятия «' + title + '»'} onError={() => setFailed(true)} />}
  </div>
}
