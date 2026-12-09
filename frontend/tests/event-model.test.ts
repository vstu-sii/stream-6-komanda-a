import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  createEvent, displayPrice, extractDraft, formatRubles, getEditor, getEditorCover,
  getPublicEvent, parseRubles, previewDraft, publicCoverURL, publishEvent, saveDraft,
  type EditorView,
} from '../src/entities/event'
import { HttpError } from '../src/shared/api'

describe('цены в форме', () => {
  it.each([
    ['0', 0], ['0,01', 1], ['0.29', 29], ['15,5', 1550],
    [' 1 200,50 ', 120050], ['90071992547409,91', Number.MAX_SAFE_INTEGER],
  ])('переводит %s в %i копеек', (input, expected) => {
    expect(parseRubles(String(input))).toBe(expected)
  })

  it.each(['',' ', '-1', '+1', '1e3', '1,234', '1..0', '1,', '1 2', '90071992547409,92'])(
    'не подменяет некорректную цену %j нулём или округлённым числом',
    input => expect(parseRubles(input)).toBeNull(),
  )

  it.each([
    [0, '0'], [7, '0,07'], [5050, '50,50'], [120000, '1200'],
    [Number.MAX_SAFE_INTEGER, '90071992547409,91'],
  ] as const)('возвращает точную цену для %i копеек', (minor, expected) => {
    expect(formatRubles(minor)).toBe(expected)
    expect(parseRubles(formatRubles(minor))).toBe(minor)
  })

  it('показывает рубли с группировкой, сохраняет последние копейки и помечает неподдерживаемые суммы', () => {
    const normalizeSpaces = (value: string) => value.replace(/[\u00a0\u202f]/g, ' ')
    expect(normalizeSpaces(displayPrice(250050))).toBe('2 500,50 ₽')
    expect(normalizeSpaces(displayPrice(Number.MAX_SAFE_INTEGER))).toBe('90 071 992 547 409,91 ₽')
    expect(displayPrice(Number.MAX_SAFE_INTEGER + 1)).toBe('Стоимость требует уточнения')
    expect(displayPrice(-1)).toBe('Стоимость требует уточнения')
  })
})

const view: EditorView = {
  id: 'one', revision: 1, publishedRevision: 0, sourceText: 'Анонс встречи',
  card: { title: 'Встреча', date: '', time: '', timeZone: '', location: '', tariffs: [] },
  needsClarification: ['date'], previews: [], publicPath: '/events/one',
}
const file = new File(['cover'], 'cover.png', { type: 'image/png' })
const fetchMock = vi.fn<typeof fetch>()

function headers(callIndex: number) {
  return new Headers(fetchMock.mock.calls[callIndex][1]?.headers)
}

function respond(data: unknown, status = 200) {
  fetchMock.mockResolvedValueOnce(Response.json(data, { status }))
}

async function create(id = 'one', token = 'secret-one') {
  respond({ ...view, id, editToken: token }, 201)
  return createEvent(view.sourceText, file)
}

beforeEach(() => {
  const saved = new Map<string, string>()
  vi.stubGlobal('localStorage', {
    getItem: (key: string) => saved.get(key) ?? null,
    setItem: (key: string, value: string) => saved.set(key, value),
  })
  const session = new Map<string, string>()
  vi.stubGlobal('sessionStorage', {
    getItem: (key: string) => session.get(key) ?? null,
    setItem: (key: string, value: string) => session.set(key, value),
  })
  vi.stubGlobal('fetch', fetchMock.mockReset())
})
afterEach(() => { vi.unstubAllGlobals() })

describe('клиент HTTP API', () => {
  it('держит доступ к редактору в браузере после закрытия исходной вкладки', async () => {
    await create()
    vi.stubGlobal('sessionStorage', { getItem: () => null })
    respond(view)
    await getEditor('one')
    expect(headers(1).get('authorization')).toBe('Bearer secret-one')
  })

  it('получает предпросмотры по ключу и ревизии без сохранения', async () => {
    await create()
    respond([])
    const abort = new AbortController()
    await expect(previewDraft('one', 5, view.card, abort.signal)).resolves.toEqual([])
    const [url, options] = fetchMock.mock.calls[1]
    expect(url).toBe('/api/events/one/preview')
    expect(options?.method).toBe('POST')
    expect(options?.signal).toBe(abort.signal)
    expect(headers(1).get('authorization')).toBe('Bearer secret-one')
    expect(JSON.parse(String(options?.body))).toEqual({ revision: 5, card: view.card })
  })
  it('передаёт multipart с обложкой и запоминает выданный ключ отдельно для каждого id', async () => {
    expect(await create()).toEqual(view)
    const [url, options] = fetchMock.mock.calls[0]
    expect(url).toBe('/api/events')
    expect(options?.method).toBe('POST')
    const body = options?.body as FormData
    expect(body.get('text')).toBe(view.sourceText)
    expect(body.get('image')).toBe(file)
    expect(headers(0).has('content-type')).toBe(false)

    await create('two', 'secret-two')
    for (const id of ['one', 'two', 'other']) {
      respond({ ...view, id })
      await getEditor(id)
    }
    expect(headers(2).get('authorization')).toBe('Bearer secret-one')
    expect(headers(3).get('authorization')).toBe('Bearer secret-two')
    expect(headers(4).has('authorization')).toBe(false)
  })

  it('отправляет ревизию и содержимое на соответствующие закрытые маршруты', async () => {
    await create()
    for (let i = 0; i < 3; i++) respond(view)
    expect(await saveDraft('one', 3, view.card)).toEqual(view)
    expect(await extractDraft('one', 4, 'Перенос встречи')).toEqual(view)
    expect(await publishEvent('one', 5)).toEqual(view)
    const calls = fetchMock.mock.calls.slice(1).map(([url, opts], i) => {
      expect(headers(i + 1).get('authorization')).toBe('Bearer secret-one')
      expect(headers(i + 1).get('content-type')).toBe('application/json')
      return [url, opts?.method, JSON.parse(String(opts?.body))]
    })
    expect(calls).toEqual([
      ['/api/events/one/draft', 'PUT', { revision: 3, card: view.card }],
      ['/api/events/one/extract', 'POST', { revision: 4, text: 'Перенос встречи' }],
      ['/api/events/one/publish', 'POST', { revision: 5 }],
    ])
  })

  it('показывает закрытую обложку по ключу, обращается к публичной карточке без ключа', async () => {
    await create()
    fetchMock.mockResolvedValueOnce(new Response(file, { headers: { 'Content-Type': file.type } }))
    const image = await getEditorCover('one')
    expect(image.type).toBe(file.type)
    expect(await image.text()).toBe('cover')
    expect(fetchMock.mock.calls[1][0]).toBe('/api/events/one/image')
    expect(headers(1).get('authorization')).toBe('Bearer secret-one')
    respond(view.card)
    expect(await getPublicEvent('one')).toEqual(view.card)
    expect(fetchMock.mock.calls[2][0]).toBe('/api/public/events/one')
    expect(headers(2).has('authorization')).toBe(false)
    expect(publicCoverURL('one')).toBe('/api/public/events/one/image')
  })

  it('сохраняет статус и текст ошибки сервера для восстановления редактора', async () => {
    respond({ error: 'Версия изменилась' }, 409)
    const result = saveDraft('one', 2, view.card)
    await expect(result).rejects.toBeInstanceOf(HttpError)
    await expect(result).rejects.toMatchObject({ status: 409, message: 'Версия изменилась' })
    fetchMock.mockResolvedValueOnce(new Response('<html>proxy</html>', { status: 502 }))
    await expect(getPublicEvent('one')).rejects.toMatchObject({ status: 502 })
  })

  it('сохраняет неоднозначную цену для исправления, исключая её из запросов изменения', async () => {
    const amountMinor = Number.MAX_SAFE_INTEGER + 1
    expect(formatRubles(amountMinor)).toBe('')
    const tariff = { label: 'Участие', amountMinor, currency: 'RUB', condition: '' }
    await expect(saveDraft('one', 1, { ...view.card, tariffs: [tariff] })).rejects.toMatchObject({ status: 422 })
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
