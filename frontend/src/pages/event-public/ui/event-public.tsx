import { useEffect, useState } from 'react'
import { ArrowUpRight, CalendarDays, Clock3, MapPin } from 'lucide-react'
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
    return <main className="notice-page" aria-live="polite">
      {result.state === 'loading' && <p>Загружаем мероприятие…</p>}
      {result.state === 'missing' && <><h1>Событие пока недоступно</h1><p>Проверьте ссылку или вернитесь после публикации анонса.</p></>}
      {result.state === 'failed' && <><h1>Не удалось открыть событие</h1><p>Проверьте соединение и попробуйте ещё раз.</p><button className="public-action" onClick={() => {
        setResult({ state: 'loading' })
        setAttempt(n => n + 1)
      }}>Повторить</button></>}
    </main>
  }
  const { card } = result
  const date = dates.format(new Date(card.date + 'T12:00:00Z'))
  return <main className="public-page">
    <article aria-labelledby="event-heading">
      <header className="event-hero">
        <div className="event-intro">
          <div className="event-kicker"><CalendarDays size={17} aria-hidden="true" /> Мероприятие</div>
          <h1 id="event-heading">{card.title}</h1>
          <time dateTime={card.date}>{date}</time>
        </div>
        <div className="event-cover"><img src={publicCoverURL(id)} alt={'Обложка мероприятия «' + card.title + '»'} /></div>
      </header>
      <div className="event-details">
        <section aria-labelledby="event-where">
          <h2 id="event-where">Когда и где</h2>
          <dl className="public-facts">
            <div><dt><Clock3 size={18} aria-hidden="true" />Начало</dt><dd>{card.time} <small>{card.timeZone}</small></dd></div>
            <div><dt><MapPin size={18} aria-hidden="true" />Место</dt><dd>{card.location}</dd></div>
          </dl>
        </section>
        <section aria-labelledby="event-tariffs">
          <h2 id="event-tariffs">Условия участия</h2>
          <dl className="public-rates">{card.tariffs.map((item, index) => <div key={index}>
            <dt>{item.label}{item.condition && <small>{item.condition}</small>}</dt>
            <dd>{displayPrice(item.amountMinor)}</dd>
          </div>)}</dl>
        </section>
      </div>
    </article>
    <footer className="public-footer"><a href="/">Подготовить свой анонс <ArrowUpRight size={15} aria-hidden="true" /></a></footer>
  </main>
}
