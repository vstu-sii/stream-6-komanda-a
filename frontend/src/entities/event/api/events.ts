import { HttpError, request } from '@/shared/api'
import type { Card, EditorView, Preview } from '../model/types'

const editorPath = (id: string) => '/api/events/' + encodeURIComponent(id)
const publicPath = (id: string) => '/api/public/events/' + encodeURIComponent(id)
const tokenKey = (id: string) => 'tirazh:editor:' + id

function editorHeaders(id: string): Headers {
  const headers = new Headers()
  const token = localStorage.getItem(tokenKey(id)) ?? sessionStorage.getItem(tokenKey(id))
  if (token) headers.set('Authorization', 'Bearer ' + token)
  return headers
}

export async function createEvent(text: string, file: File): Promise<EditorView> {
  const form = new FormData()
  form.append('text', text)
  form.append('image', file)
  const response = await request('/api/events', { method: 'POST', body: form })
  const { editToken, ...view }: EditorView & { editToken: string } = await response.json()
  localStorage.setItem(tokenKey(view.id), editToken)
  return view
}

export async function getEditor(id: string): Promise<EditorView> {
  const response = await request(editorPath(id), { headers: editorHeaders(id) })
  return response.json()
}

async function requestEditorAction<T = EditorView>(
  id: string, action: string, method: 'POST' | 'PUT', body: object,
  signal?: AbortSignal,
): Promise<T> {
  const headers = editorHeaders(id)
  headers.set('Content-Type', 'application/json')
  const response = await request(editorPath(id) + '/' + action, {
    method, headers, body: JSON.stringify(body), signal,
  })
  return response.json()
}

export async function saveDraft(id: string, revision: number, card: Card): Promise<EditorView> {
  if (card.tariffs.some(({ amountMinor }) => !Number.isSafeInteger(amountMinor) || amountMinor < 0)) {
    throw new HttpError(422, 'Укажите точную неотрицательную цену для каждого тарифа.')
  }
  return requestEditorAction(id, 'draft', 'PUT', { revision, card })
}

export function previewDraft(id: string, revision: number, card: Card, signal?: AbortSignal): Promise<Preview[]> {
  return requestEditorAction<Preview[]>(id, 'preview', 'POST', { revision, card }, signal)
}

export function extractDraft(id: string, revision: number, text: string): Promise<EditorView> {
  return requestEditorAction(id, 'extract', 'POST', { revision, text })
}

export function publishEvent(id: string, revision: number): Promise<EditorView> {
  return requestEditorAction(id, 'publish', 'POST', { revision })
}

export async function getEditorCover(id: string): Promise<Blob> {
  const response = await request(editorPath(id) + '/image', { headers: editorHeaders(id) })
  return response.blob()
}

export async function getPublicEvent(id: string): Promise<Card> {
  const response = await request(publicPath(id))
  return response.json()
}

export function publicCoverURL(id: string): string {
  return publicPath(id) + '/image'
}
