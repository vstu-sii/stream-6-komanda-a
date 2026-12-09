import { useEffect, useRef, useState, type DragEvent, type FormEvent } from 'react'
import { ChevronRight, Plus, X } from 'lucide-react'
import { createEvent } from '@/entities/event'
import './new-announcement.css'

type Phase = 'ready' | 'checking' | 'creating'

function textProblem(text: string) {
  if (!text.trim()) return 'Вставьте текст анонса.'
  if (new TextEncoder().encode(text).length > 32 * 1024) return 'Сократите текст до 32 КиБ.'
  return ''
}

async function coverProblem(file: File) {
  if (!['image/png', 'image/jpeg'].includes(file.type)) return 'Выберите обложку в формате PNG или JPEG.'
  if (file.size > 4 * 1024 * 1024) return 'Файл больше 4 МиБ. Выберите изображение поменьше.'
  let url: string | undefined
  try {
    url = URL.createObjectURL(file)
    const image = new Image()
    image.src = url
    await image.decode()
    return image.naturalWidth * image.naturalHeight > 8_000_000
      ? 'Разрешение больше 8 Мп. Уменьшите изображение.' : ''
  } catch {
    return 'Изображение не открылось. Выберите другой файл.'
  } finally {
    if (url) URL.revokeObjectURL(url)
  }
}

export function NewAnnouncement() {
  const [text, setText] = useState('')
  const [cover, setCover] = useState<File | null>(null)
  const [textError, setTextError] = useState('')
  const [coverError, setCoverError] = useState('')
  const [requestError, setRequestError] = useState('')
  const [phase, setPhase] = useState<Phase>('ready')
  const [dragging, setDragging] = useState(false)
  const locked = useRef(false)
  const openingEditor = useRef(false)
  const source = useRef<HTMLTextAreaElement>(null)
  const picker = useRef<HTMLInputElement>(null)
  const thumb = useRef<HTMLImageElement>(null)
  const busy = phase !== 'ready'

  useEffect(() => {
    function restore(event: PageTransitionEvent) {
      if (event.persisted && openingEditor.current) {
        openingEditor.current = false
        locked.current = false
        setPhase('ready')
      }
    }
    window.addEventListener('pageshow', restore)
    return () => window.removeEventListener('pageshow', restore)
  }, [])

  useEffect(() => {
    if (!cover || !thumb.current) return
    const url = URL.createObjectURL(cover)
    thumb.current.src = url
    return () => URL.revokeObjectURL(url)
  }, [cover])

  function changePhase(next: Phase) {
    locked.current = next !== 'ready'
    setPhase(next)
  }

  async function choose(files: FileList | null) {
    if (!files?.length || locked.current) return
    const file = files[0]
    const count = files.length
    if (picker.current) picker.current.value = ''
    changePhase('checking')
    setRequestError('')
    try {
      const problem = count === 1 ? await coverProblem(file) : 'Выберите одно изображение.'
      if (problem) {
        setCoverError(problem + (cover ? ' Выбрана прежняя обложка «' + cover.name + '».' : ''))
      } else {
        setCover(file)
        setCoverError('')
      }
    } finally {
      changePhase('ready')
    }
  }

  function drop(event: DragEvent) {
    event.preventDefault()
    setDragging(false)
    void choose(event.dataTransfer.files)
  }

  async function submit(event: FormEvent) {
    event.preventDefault()
    if (locked.current) return
    const problem = textProblem(text)
    setTextError(problem)
    setRequestError('')
    if (!cover && !coverError) setCoverError('Добавьте обложку мероприятия.')
    if (problem) return source.current?.focus()
    if (!cover) return picker.current?.focus()

    setCoverError('')
    changePhase('creating')
    try {
      const draft = await createEvent(text, cover)
      openingEditor.current = true
      window.location.assign('/editor/' + encodeURIComponent(draft.id))
    } catch (reason) {
      openingEditor.current = false
      setRequestError(reason instanceof Error ? reason.message : 'Не удалось создать черновик. Попробуйте ещё раз.')
      changePhase('ready')
    }
  }

  return <main className="draft-create">
    <h1>Новый анонс</h1>
    <form noValidate onSubmit={submit} aria-busy={busy}>
      <div className="draft-field">
        <label className="draft-label" htmlFor="announcement-text">Текст анонса</label>
        <textarea id="announcement-text" ref={source} rows={5} value={text} required disabled={phase === 'creating'}
          aria-invalid={Boolean(textError)} aria-describedby={textError ? 'draft-text-error' : undefined}
          placeholder="Например, 14 декабря в 18:30 в зале «Маяк» пройдёт мастерская «Ритм недели». Билет стоит 1 200 ₽."
          onChange={event => {
            const next = event.target.value
            setText(next)
            if (textError) setTextError(textProblem(next))
            setRequestError('')
          }} />
        {textError && <p className="draft-error" id="draft-text-error" role="alert">{textError}</p>}
      </div>
      <div className="draft-field">
        <span className="draft-label" id="draft-cover-label">Обложка</span>
        <div className={'draft-upload' + (dragging ? ' draft-upload--drag' : '')}
          onDragOver={event => { event.preventDefault(); if (!busy) setDragging(true) }}
          onDragLeave={() => setDragging(false)} onDrop={drop}>
          <input type="file" id="announcement-cover" ref={picker} className="draft-file" accept="image/png,image/jpeg"
            disabled={busy} aria-required="true" aria-labelledby="draft-cover-label" aria-invalid={Boolean(coverError)}
            aria-describedby={[cover ? 'draft-file-name' : 'draft-limits', coverError && 'draft-cover-error'].filter(Boolean).join(' ')}
            onChange={event => void choose(event.target.files)} />
          <label htmlFor="announcement-cover" className="draft-pick">
            {cover ? <img className="draft-thumb" ref={thumb} alt="" /> : <span className="draft-plus"><Plus size={21} aria-hidden="true" /></span>}
            <span className="draft-file-copy">
              <strong id="draft-file-name">{cover ? cover.name : 'Выбрать изображение'}</strong>
              {cover ? <span className="draft-replace">Заменить</span>
                : <small id="draft-limits">PNG или JPEG · до 4 МиБ · до 8 Мп</small>}
            </span>
            {!cover && <small className="draft-drop-note">или перетащить сюда</small>}
          </label>
          {cover && <button className="draft-remove" type="button" aria-label="Удалить обложку" disabled={busy}
            onClick={() => { setCover(null); setCoverError(''); setRequestError(''); picker.current?.focus() }}>
            <X size={20} aria-hidden="true" />
          </button>}
        </div>
        {coverError && <p className="draft-error" id="draft-cover-error" role="alert">{coverError}</p>}
      </div>
      {requestError && <p className="draft-error draft-request-error" role="alert">{requestError}</p>}
      <div className="draft-actions">
        <button type="submit" className="draft-submit" disabled={busy}>
          {phase === 'creating' ? 'Создаём черновик…' : phase === 'checking' ? 'Проверяем обложку…' : 'Подготовить черновик'}
          <ChevronRight size={19} aria-hidden="true" />
        </button>
        <p>В редакторе вы проверите данные для пяти площадок и страницы мероприятия.</p>
      </div>
    </form>
  </main>
}
