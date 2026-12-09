export class HttpError extends Error {
  constructor(readonly status: number, message: string) {
    super(message)
    this.name = 'HttpError'
  }
}

export async function request(url: string, options?: RequestInit): Promise<Response> {
  let response: Response
  try {
    response = await fetch(url, options)
  } catch (cause) {
    throw new Error('Не удалось связаться с сервером. Проверьте соединение и повторите попытку.', { cause })
  }
  if (response.ok) return response
  const body: unknown = await response.json().catch(() => null)
  const message = body && typeof body === 'object' && 'error' in body && typeof body.error === 'string'
    ? body.error
    : `Сервер вернул ошибку ${response.status}. Попробуйте ещё раз.`
  throw new HttpError(response.status, message)
}
