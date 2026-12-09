import { useEffect, useRef, useState, type DragEvent, type FormEvent } from 'react'
import { ArrowRight, ArrowUpFromLine, X } from 'lucide-react'
import { createEvent } from '@/entities/event'

function PaperStudy() {
  return (
    <div className="paper-study" aria-hidden="true">
      <div className="study-registration study-registration--tl" />
      <div className="study-registration study-registration--br" />
      <div className="study-sheet study-sheet--back" />
      <div className="study-sheet study-sheet--middle"><i /><i /><i /></div>
      <div className="study-sheet study-sheet--front">
        <div className="study-letter">Т.</div>
        <div className="study-lines"><i /><i /><i /></div>
      </div>
    </div>
  )
}

export function NewAnnouncement() {
  const [text, setText] = useState('')
  const [cover, setCover] = useState<{ file: File; url: string } | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [dragging, setDragging] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    return () => { if (cover) URL.revokeObjectURL(cover.url) }
  }, [cover])

  function clearCover() {
    setCover(null)
    if (inputRef.current) inputRef.current.value = ''
  }

  function chooseFile(next?: File) {
    if (!next) return
    if (!['image/jpeg', 'image/png'].includes(next.type) || next.size > 4 * 1024 * 1024) {
      clearCover()
      setError('Выберите PNG или JPEG размером до 4 МиБ.')
      return
    }
    setError('')
    setCover({ file: next, url: URL.createObjectURL(next) })
  }

  function onDrop(e: DragEvent) {
    e.preventDefault()
    setDragging(false)
    if (!busy) chooseFile(e.dataTransfer.files[0])
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (busy) return
    if (!text.trim() || !cover) {
      setError('Добавьте исходный текст и обложку мероприятия.')
      return
    }
    if (new TextEncoder().encode(text).length > 32 * 1024) {
      setError('Сократите исходный текст до 32 КиБ.')
      return
    }
    setBusy(true)
    setError('')
    try {
      const event = await createEvent(text, cover.file)
      window.location.assign('/editor/' + encodeURIComponent(event.id))
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось подготовить анонс.')
      setBusy(false)
    }
  }

  return (
    <main className="ae-page ae-start">
      <div className="ae-intro">
        <h1>Новый анонс</h1>
        <p>Подготовьте страницу мероприятия и пять версий анонса из одного исходника.</p>
      </div>
      <div className="ae-start-grid">
        <form className="ae-panel ae-composer" onSubmit={submit}>
          <div className="ae-panel-heading"><h2>Исходные материалы</h2></div>
          <div className="ae-field">
            <label htmlFor="announcement-text">Исходный текст</label>
            <textarea id="announcement-text" rows={7} value={text} disabled={busy}
              placeholder="Название, дата и время, место и условия участия…"
              onChange={e => setText(e.target.value)} />
          </div>
          <div className="ae-field">
            <span className="ae-field-label" id="announcement-cover-label">Обложка</span>
            <div className={'ae-upload' + (dragging ? ' ae-upload--drag' : '')}
              onDragOver={e => { e.preventDefault(); setDragging(true) }}
              onDragLeave={() => setDragging(false)} onDrop={onDrop}>
              <input ref={inputRef} id="announcement-cover" className="ae-file-input" type="file"
                accept="image/png,image/jpeg" aria-labelledby="announcement-cover-label" disabled={busy}
                onChange={e => chooseFile(e.target.files?.[0])} />
              <label htmlFor="announcement-cover" className="ae-upload-label">
                {cover
                  ? <img className="ae-upload-thumb" src={cover.url} alt="" />
                  : <span className="ae-upload-icon"><ArrowUpFromLine size={22} aria-hidden="true" /></span>}
                <span><strong>{cover ? cover.file.name : 'Выберите изображение'}</strong>
                  <small>{cover ? 'Нажмите, чтобы заменить' : 'или перетащите сюда · PNG, JPEG до 4 МиБ'}</small></span>
              </label>
              {cover && <button type="button" className="ae-icon-button" aria-label="Удалить обложку" disabled={busy}
                onClick={clearCover}>
                <X size={18} aria-hidden="true" /></button>}
            </div>
          </div>
          {error && <p className="ae-alert" role="alert">{error}</p>}
          <div className="ae-form-actions">
            <button type="submit" className="ae-button ae-primary" disabled={busy}>
              {busy ? 'Готовим анонс…' : 'Подготовить анонс'}<ArrowRight size={17} aria-hidden="true" />
            </button>
          </div>
        </form>
        <aside className="ae-start-aside">
          <PaperStudy />
          <div className="ae-aside-content">
            <h2>Что будет дальше</h2>
            <p>Сверьте извлечённые факты в карточке. Посмотрите, как они выглядят в каждом формате, и выпустите страницу, когда всё готово.</p>
          </div>
        </aside>
      </div>
    </main>
  )
}
