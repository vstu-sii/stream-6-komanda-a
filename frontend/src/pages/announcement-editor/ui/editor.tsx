import { useEffect, useMemo, useRef, useState } from 'react'
import { ArrowUpRight, ChevronDown, FileText, RefreshCw } from 'lucide-react'
import {
  extractDraft, getEditor, getEditorCover, publishEvent, saveDraft, type EditorView,
} from '@/entities/event'
import { HttpError } from '@/shared/api'
import { cardFromFields, draftChanged, fieldsFromCard, problemLabel } from '../model/form'
import { useLivePreviews } from '../model/live-previews'
import { EventFields } from './card-fields'
import { EditorTabs, type EditorTab } from './editor-tabs'
import { Previews } from './previews'

function message(reason: unknown) {
  if (reason instanceof HttpError) return reason.message
  return 'Не удалось связаться с сервером. Проверьте соединение и попробуйте ещё раз.'
}

export function ExistingAnnouncement({ id }: { id: string }) {
  const [view, setView] = useState<EditorView>()
  const [error, setError] = useState('')
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    let active = true
    getEditor(id).then(next => { if (active) setView(next) })
      .catch(reason => { if (active) setError(message(reason)) })
    return () => { active = false }
  }, [id, attempt])
  if (view) return <Workspace initial={view} />
  return <main className="ae-page ae-blank"><h1>Редактор анонса</h1>
    {error ? <div className="ae-stack"><p className="ae-alert" role="alert">{error}</p>
      <button className="ae-button ae-secondary" onClick={() => { setError(''); setAttempt(n => n + 1) }}>Попробовать снова</button>
      <a className="ae-link-button" href="/">Создать новый анонс</a></div>
      : <p role="status">Загружаем карточку…</p>}
  </main>
}

function Workspace({ initial }: { initial: EditorView }) {
  const [view, setView] = useState(initial)
  const [tab, setTab] = useState<EditorTab>('data')
  const [fields, setFields] = useState(() => fieldsFromCard(initial.card))
  const [source, setSource] = useState(initial.sourceText)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [conflict, setConflict] = useState(false)
  const [latest, setLatest] = useState<EditorView>()
  const [cover, setCover] = useState('')
  const [coverError, setCoverError] = useState(false)
  const [coverAttempt, setCoverAttempt] = useState(0)
  const inFlight = useRef(false)
  const fieldsDirty = draftChanged(fields, view.card)
  const sourceDirty = source !== view.sourceText
  const dirty = fieldsDirty || sourceDirty
  const card = useMemo(() => cardFromFields(fields), [fields])
  const { state: previews, retry: retryPreviews } = useLivePreviews(view, card, fieldsDirty, busy, setConflict)
  const sourceProblem = view.needsClarification.includes('sourceLink')
  const hasPublic = view.publishedRevision > 0

  useEffect(() => {
    let active = true
    let objectURL = ''
    getEditorCover(view.id).then(image => {
      if (!active) return
      objectURL = URL.createObjectURL(image)
      setCover(objectURL)
    }).catch(() => { if (active) setCoverError(true) })
    return () => { active = false; if (objectURL) URL.revokeObjectURL(objectURL) }
  }, [view.id, coverAttempt])

  useEffect(() => {
    if (!dirty) return
    function warn(e: BeforeUnloadEvent) { e.preventDefault(); e.returnValue = '' }
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [dirty])

  function applySnapshot(next: EditorView, replaceSource: boolean) {
    setView(next)
    setFields(fieldsFromCard(next.card))
    if (replaceSource) setSource(next.sourceText)
  }

  async function run(work: () => Promise<void>) {
    if (inFlight.current) return
    inFlight.current = true
    setBusy(true)
    setError('')
    setNotice('')
    try { await work() }
    catch (reason) {
      if (reason instanceof HttpError && reason.status === 409) {
        setConflict(true)
        setLatest(undefined)
      } else {
        setError(message(reason))
      }
    } finally {
      setBusy(false)
      inFlight.current = false
    }
  }

  const canSave = !busy && !conflict && !!card && (fieldsDirty || sourceProblem)
  const canPublish = !dirty && !busy && !conflict && !view.needsClarification.length && view.revision !== view.publishedRevision
  const status = !hasPublic ? 'Черновик' : dirty || view.publishedRevision !== view.revision ? 'Есть изменения' : 'Опубликовано'
  const publishHint = fieldsDirty ? 'Перед выпуском сохраните изменения карточки.'
    : sourceDirty ? 'Перед выпуском разберите изменённый исходный текст.'
    : view.needsClarification.length ? 'Для публикации уточните данные.' : ''

  return (
    <main className="ae-page">
      <header className="studio-hero ae-hero">
        <div className="ae-identity">
          <div className="ae-meta"><span className="studio-hero-tag">{status}</span><span>Версия {view.revision}</span></div>
          <h1 className="studio-display">{view.card.title.trim() || 'Анонс без названия'}</h1>
        </div>
        {cover && <img className="ae-hero-cover" src={cover} alt="Обложка мероприятия" />}
      </header>
      {coverError && <p className="ae-alert" role="alert">Не удалось загрузить обложку.{' '}
        <button type="button" className="ae-link-button" onClick={() => { setCoverError(false); setCoverAttempt(n => n + 1) }}>Повторить загрузку</button></p>}
      {conflict && <section className="ae-conflict" aria-label="Конфликт версий">
        <h2>Карточку изменили в другом окне</h2>
        <p>Ваш ввод сохранён в этой форме. Загрузите свежую версию для сравнения.</p>
        <button type="button" className="ae-button ae-secondary" disabled={busy}
          onClick={() => run(async () => { setLatest(await getEditor(view.id)) })}>Загрузить новый снимок</button>
        {latest && <div className="ae-snapshot"><h3>Версия {latest.revision} на сервере</h3>
          <dl><dt>Название</dt><dd>{latest.card.title || 'Требует уточнения'}</dd>
            <dt>Когда и где</dt><dd>{[latest.card.date, latest.card.time, latest.card.timeZone, latest.card.location].filter(Boolean).join(' · ') || 'Требует уточнения'}</dd>
            <dt>Тарифы</dt><dd>{fieldsFromCard(latest.card).tariffs.map(tariff => [tariff.label, tariff.price + ' ₽', tariff.condition].filter(Boolean).join(' · ')).join('; ') || 'Требуют уточнения'}</dd>
            <dt>Исходный текст</dt><dd className="ae-source-copy">{latest.sourceText}</dd></dl>
          <button type="button" className="ae-button ae-secondary" disabled={busy} onClick={() => {
            applySnapshot(latest, true); setConflict(false); setLatest(undefined); setNotice('Загружена актуальная версия.')
          }}>Заменить мои правки этой версией</button>
        </div>}
      </section>}
      {error && <p className="ae-alert" role="alert">{error}</p>}
      <div role="status" className={notice ? 'ae-notice' : ''}>{notice}</div>
      <EditorTabs active={tab} onSelect={setTab} />
      <div role="tabpanel" id="panel-data" aria-labelledby="tab-data" hidden={tab !== 'data'}>
        <section aria-label="Карточка мероприятия">
          {view.needsClarification.length > 0 && <div className="ae-clarify">
            <strong>Требует уточнения</strong><ul>{view.needsClarification.map(issue =>
              <li key={issue}>{problemLabel(issue)}</li>)}</ul></div>}
          <EventFields key={view.revision} fields={fields} disabled={busy} onChange={next => { setFields(next); setNotice('') }} />
          {!card && <p className="ae-alert">Укажите стоимость каждого тарифа в рублях. Допустимо до двух цифр после запятой.</p>}
          <div className="ae-save">
            <button type="button" className="ae-button ae-primary" disabled={!canSave} onClick={() => run(async () => {
              if (!card) return
              applySnapshot(await saveDraft(view.id, view.revision, card), false)
              setNotice('Изменения карточки сохранены.')
            })}>Сохранить изменения</button>
            {fieldsDirty && <span className="ae-note">Есть несохранённые изменения</span>}
          </div>
        </section>
        <details className="ae-source" open={sourceProblem || undefined}>
          <summary><FileText size={18} aria-hidden="true" /><span id="source-heading">Исходный текст</span>
            {sourceDirty && <small>Изменён</small>}<ChevronDown size={18} aria-hidden="true" /></summary>
          <div className="ae-inputs">
            <div className="ae-field">
              <textarea aria-labelledby="source-heading" rows={5} value={source} disabled={busy} onChange={e => { setSource(e.target.value); setNotice('') }} />
            </div>
            <div className="ae-actions">
              <button type="button" className="ae-button ae-secondary" disabled={busy || conflict || fieldsDirty || !sourceDirty || !source.trim()}
                onClick={() => run(async () => {
                  applySnapshot(await extractDraft(view.id, view.revision, source), true)
                  setNotice('Текст разобран. Проверьте обновлённую карточку.')
                })}><RefreshCw size={16} aria-hidden="true" />Разобрать текст заново</button>
            </div>
            {sourceDirty && fieldsDirty && <p className="ae-note">Сначала сохраните изменения в карточке.</p>}
          </div>
        </details>
      </div>
      <div role="tabpanel" id="panel-preview" aria-labelledby="tab-preview" hidden={tab !== 'preview'}>
        <section className="ae-release" aria-labelledby="publish-title">
          <div className="ae-release-info">
            <h2 id="publish-title">Публичная страница</h2>
            <p className="ae-note">{hasPublic ? 'Опубликована версия ' + view.publishedRevision : 'Страница ещё не опубликована'}</p>
            {hasPublic && <a className="ae-public-link" href={view.publicPath} target="_blank" rel="noreferrer">
              Открыть страницу мероприятия<ArrowUpRight size={16} aria-hidden="true" /></a>}
            {hasPublic && view.publishedRevision !== view.revision && <p className="ae-note">Посетители видят прежнюю версию до следующего выпуска.</p>}
            {publishHint && <p className="ae-note">{publishHint}{' '}
              <button className="ae-link-button" type="button" onClick={() => {
                setTab('data'); document.getElementById('tab-data')?.focus()
              }}>К данным</button></p>}
          </div>
          <button type="button" className="ae-button ae-primary" disabled={!canPublish}
            onClick={() => run(async () => {
              applySnapshot(await publishEvent(view.id, view.revision), true); setNotice('Страница мероприятия опубликована.')
            })}>Опубликовать страницу<ArrowUpRight size={17} aria-hidden="true" /></button>
        </section>
        <Previews formats={view.previews} state={previews} cover={cover} onRetry={retryPreviews} />
      </div>
    </main>
  )
}
