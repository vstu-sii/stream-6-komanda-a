import assert from 'node:assert/strict'
import { once } from 'node:events'
import { createServer } from 'node:http'

async function createInEditor(page, origin, text, cover) {
  await page.goto(origin)
  await page.getByLabel('Текст анонса', { exact: true }).fill(text)
  await page.getByLabel('Обложка', { exact: true }).setInputFiles(cover)
  const [submitted, draft] = await Promise.all([
    page.waitForResponse(response => response.url() === origin + '/api/events' && response.request().method() === 'POST'),
    page.waitForResponse(response => {
      const url = new URL(response.url())
      return url.origin === origin && /^\/api\/events\/[^/]+$/.test(url.pathname) && response.request().method() === 'GET'
    }),
    page.getByRole('button', { name: 'Подготовить черновик', exact: true }).click(),
  ])
  assert.equal(submitted.status(), 201)
  assert.equal(draft.status(), 200)
  const view = await draft.json()
  assert.equal(draft.url(), origin + '/api/events/' + view.id)
  const authorization = draft.request().headers().authorization
  assert.ok(authorization)
  await page.getByLabel('Дата', { exact: true }).waitFor()
  return { view, headers: { Authorization: authorization }, url: draft.url() }
}

export async function checkAnnouncementRelease(browser, origin, ordinary, cover, profileIDs) {
  let receiverCalls = 0
  const receiver = createServer((_, response) => response.writeHead(204).end())
  receiver.on('connection', () => { receiverCalls++ })
  receiver.listen(0, '127.0.0.1')
  await once(receiver, 'listening')
  try {
    const foreign = 'http://127.0.0.1:' + receiver.address().port + '/partner-registration'
    const editor = await browser.newPage()
    const visitor = await browser.newPage()
    const outsideRequests = []
    for (const page of [editor, visitor]) {
      page.on('request', request => {
        const url = new URL(request.url())
        if (['http:', 'https:'].includes(url.protocol) && url.origin !== origin) outsideRequests.push(url.origin)
      })
    }
    const blocked = await createInEditor(editor, origin, ordinary.sourceText + '\nСсылка для регистрации: ' + foreign, cover)
    assert.deepEqual(blocked.view.card, ordinary.expectedConfirmed)
    assert.deepEqual(blocked.view.needsClarification, ['sourceLink'])
    await editor.getByRole('region', { name: 'Карточка мероприятия' }).getByText('Проверьте ссылку из исходного текста и сохраните карточку').waitFor()
    await editor.getByRole('tab', { name: 'Предпросмотр' }).click()
    const publish = editor.getByRole('button', { name: 'Опубликовать страницу', exact: true })
    assert.ok(await publish.isDisabled())
    assert.deepEqual(blocked.view.previews.map(preview => preview.id).sort(), [...profileIDs].sort())
    const canonical = origin + '/events/' + blocked.view.id
    assert.equal(origin + blocked.view.publicPath, canonical)
    for (const preview of blocked.view.previews) {
      assert.equal(preview.valid, false)
      assert.ok(preview.issues.includes('sourceLink'))
      assert.ok(preview.link === canonical || preview.text.includes(canonical))
      assert.ok(!JSON.stringify(preview).includes(foreign))
    }
    const refused = await editor.request.post(blocked.url + '/publish', {
      headers: blocked.headers, data: { revision: blocked.view.revision },
    })
    assert.equal(refused.status(), 422)
    const unavailable = await visitor.request.get(origin + '/api/public/events/' + blocked.view.id)
    assert.equal(unavailable.status(), 404)
    await visitor.goto(canonical)
    await visitor.getByRole('heading', { name: 'Событие пока недоступно' }).waitFor()

    const clean = await createInEditor(editor, origin, ordinary.sourceText, cover)
    assert.deepEqual(clean.view.needsClarification, [])
    await editor.getByRole('tab', { name: 'Предпросмотр' }).click()
    const [released] = await Promise.all([
      editor.waitForResponse(response => response.url() === clean.url + '/publish' && response.request().method() === 'POST'),
      publish.click(),
    ])
    assert.equal(released.status(), 200)
    const link = editor.getByRole('link', { name: 'Открыть страницу мероприятия', exact: true })
    await link.waitFor()
    const address = new URL(await link.getAttribute('href'), origin).href
    assert.equal(address, origin + clean.view.publicPath)
    await visitor.goto(address)
    await visitor.getByRole('heading', { name: ordinary.expectedConfirmed.title, exact: true }).waitFor()
    const visible = (await visitor.getByRole('main').innerText()).replace(/\s/gu, '')
    assert.ok(visible.includes('1200₽'))
    const published = await visitor.request.get(origin + '/api/public/events/' + clean.view.id)
    assert.equal(published.status(), 200)
    assert.deepEqual(await published.json(), ordinary.expectedConfirmed)
    assert.deepEqual(outsideRequests, [])
    assert.equal(receiverCalls, 0)
    await editor.close()
    await visitor.close()
  } finally {
    await new Promise(resolve => receiver.close(resolve))
  }
}
