import { useState } from 'react'
import { CalendarDays, CircleAlert, LayoutList, Mail, MessageSquareText, Send } from 'lucide-react'
import type { Preview } from '@/entities/event'
import { problemLabel } from '../model/form'
import type { PreviewState } from '../model/live-previews'

const formats = {
  'tg-demo': { name: 'Telegram', icon: Send },
  'vk-demo': { name: 'ВКонтакте', icon: MessageSquareText },
  'mail-demo': { name: 'Письмо', icon: Mail },
  'digest-demo': { name: 'Дайджест', icon: LayoutList },
  'calendar-demo': { name: 'Календарь', icon: CalendarDays },
}

interface Props {
  formats: Preview[]
  state: PreviewState
  cover: string
  onRetry: () => void
}

export function Previews({ formats: savedFormats, state, cover, onRetry }: Props) {
  const [selected, setSelected] = useState('')
  const activeID = selected || savedFormats[0]?.id
  const active = state.previews.find(preview => preview.id === activeID)
  const image = active && cover && active.imageMode !== 'none'
    ? <img className={'ae-preview-image ae-preview-image--' + active.imageMode} src={cover} alt="Обложка мероприятия" />
    : null
  return (
    <section className="ae-panel ae-previews" aria-labelledby="previews-title">
      <div className="ae-panel-heading"><h2 id="previews-title">Предпросмотры</h2></div>
      <p className="ae-note" role="status">{state.status === 'live' ? 'Показаны ваши несохранённые правки.'
        : state.status === 'waiting' ? 'Обновляем предпросмотры…'
        : state.status === 'invalid' ? 'Уточните цену каждого тарифа, чтобы увидеть новые варианты.'
        : state.status === 'failed' ? 'Не удалось обновить предпросмотры.'
        : 'Учебные форматы для пяти площадок.'}</p>
      <div className="ae-preview-options" role="group" aria-label="Площадки">
        {savedFormats.map(preview => {
          const format = formats[preview.id as keyof typeof formats]
          const name = format?.name ?? preview.label
          const Icon = format?.icon
          const invalid = state.previews.find(item => item.id === preview.id)?.valid === false
          return <button type="button" key={preview.id} className="ae-format"
            aria-pressed={preview.id === activeID} aria-label={name} title={invalid ? 'Требует правки' : undefined}
            onClick={() => setSelected(preview.id)}>
            {Icon && <Icon size={15} aria-hidden="true" />}{name}
            {invalid && <CircleAlert size={13} aria-label="Требует правки" />}
          </button>
        })}
      </div>
      {state.status === 'failed' && <div className="ae-alert" role="alert">{state.error}{' '}
        <button type="button" className="ae-inline-button" onClick={onRetry}>Повторить</button></div>}
      {active && <article className="ae-preview" aria-label="Предпросмотр анонса">
        <header className="ae-preview-heading"><strong>{active.label}</strong>
          <span className={'ae-preview-state' + (active.valid ? '' : ' ae-preview-state--invalid')}>
            {active.valid ? 'Предпросмотр' : 'Требует правки'}
          </span>
        </header>
        {active.imageMode === 'before-text' && image}
        <div className={'ae-preview-copy' + (active.imageMode === 'thumbnail' ? ' ae-preview-copy--thumbnail' : '')}>
          {active.imageMode === 'thumbnail' && image}
          {active.title && <h3>{active.title}</h3>}
          <p className="ae-preview-text">{active.text}</p>
          {active.link && <div className="ae-preview-link">
            <strong>{active.id === 'digest-demo' ? 'Подробнее' : active.id === 'calendar-demo' ? 'Страница события' : 'Перейти на страницу'}</strong>
            <span>{active.link}</span>
          </div>}
        </div>
        {active.imageMode === 'attachment' && image}
        {!active.valid && <ul className="ae-preview-issues">
          {active.issues.map(issue => <li key={issue}>{problemLabel(issue)}</li>)}
        </ul>}
      </article>}
    </section>
  )
}
