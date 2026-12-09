import { useEffect, useState } from 'react'
import { previewDraft, type Card, type EditorView, type Preview } from '@/entities/event'
import { HttpError } from '@/shared/api'

interface ResponseForDraft {
  revision: number
  card: Card
  previews: Preview[]
  error: string
}

export type PreviewStatus = 'saved' | 'live' | 'waiting' | 'invalid' | 'failed'
export interface PreviewState { status: PreviewStatus; previews: Preview[]; error?: string }

export function selectPreviews(
  dirty: boolean, revision: number, card: Card | null, saved: Preview[], response?: ResponseForDraft,
): PreviewState {
  if (!dirty) return { status: 'saved', previews: saved }
  if (!card) return { status: 'invalid', previews: [] }
  if (!response || response.card !== card || response.revision !== revision) return { status: 'waiting', previews: [] }
  if (response.error) return { status: 'failed', previews: [], error: response.error }
  return { status: 'live', previews: response.previews }
}

export function useLivePreviews(
  view: EditorView, card: Card | null, dirty: boolean, saving: boolean, onConflict: (conflict: boolean) => void,
) {
  const [response, setResponse] = useState<ResponseForDraft>()
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    if (!dirty || !card || saving) return
    const controller = new AbortController()
    const timer = window.setTimeout(async () => {
      try {
        const previews = await previewDraft(view.id, view.revision, card, controller.signal)
        if (!controller.signal.aborted) setResponse({ revision: view.revision, card, previews, error: '' })
      } catch (reason) {
        if (controller.signal.aborted) return
        if (reason instanceof HttpError && reason.status === 409) onConflict(true)
        const error = reason instanceof Error ? reason.message : 'Не удалось подготовить предпросмотры.'
        setResponse({ revision: view.revision, card, previews: [], error })
      }
    }, 250)
    return () => { window.clearTimeout(timer); controller.abort() }
  }, [dirty, card, view.id, view.revision, attempt, saving, onConflict])

  const state = selectPreviews(dirty, view.revision, card, view.previews, response)
  function retry() { setResponse(undefined); setAttempt(value => value + 1) }
  return { state, retry }
}
