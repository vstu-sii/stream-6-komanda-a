import assert from 'node:assert/strict'
import { mkdir, readFile } from 'node:fs/promises'
import path from 'node:path'
import { withStudio } from './e2e-services.mjs'
import { checkAnnouncementRelease } from './announcement-release.mjs'

const fixtures = path.resolve(import.meta.dirname, '../../testdata/et-1')
const examples = JSON.parse(await readFile(path.join(fixtures, 'announcements.json'), 'utf8'))
const original = examples.cases.find(item => item.id === 'two-prices')
const channels = ['Telegram', 'ВКонтакте', 'Письмо', 'Дайджест', 'Календарь']
const desktop = { width: 1366, height: 900 }
const narrow = { width: 375, height: 812 }
const compact = text => text.replace(/\s/gu, '')

async function screenshot(page, name) {
  const directory = process.env.SII_SCREENSHOT_DIR
  if (!directory) return
  await mkdir(directory, { recursive: true })
  await page.evaluate(() => document.fonts.ready)
  await page.screenshot({ path: path.join(directory, name + '.png'), fullPage: true, animations: 'disabled' })
}

async function checkWidth(page) {
  const { width, content } = await page.evaluate(() => ({
    width: document.documentElement.clientWidth, content: document.documentElement.scrollWidth,
  }))
  assert.ok(content <= width + 1, 'Горизонтальное переполнение на ' + page.url() + ': ' + content + ' > ' + width)
}

function watchPage(page, errors) {
  page.setDefaultTimeout(10000)
  page.on('pageerror', error => errors.push(error.message))
  page.on('response', response => {
    if (response.status() >= 500) errors.push(response.status() + ' ' + new URL(response.url()).pathname)
  })
}

async function clickRequest(page, caption, method, pathname, status) {
  const [response] = await Promise.all([
    page.waitForResponse(item =>
      new URL(item.url()).pathname === pathname && item.request().method() === method),
    page.getByRole('button', { name: caption, exact: true }).click(),
  ])
  assert.equal(response.status(), status, method + ' ' + pathname)
}

async function checkPreviews(page, date, rubles) {
  await page.getByRole('tab', { name: 'Предпросмотр' }).click()
  const picker = page.getByRole('combobox', { name: 'Площадка' })
  const mobile = await picker.isVisible()
  if (mobile) assert.equal(await picker.locator('option').count(), channels.length)
  const selectedTexts = new Set()
  for (const channel of channels) {
    if (mobile) {
      await picker.selectOption({ label: channel })
      assert.equal(await picker.locator('option:checked').innerText(), channel)
    } else {
      const button = page.getByRole('button', { name: channel, exact: true })
      await button.focus()
      await button.press('Enter')
      assert.equal(await button.getAttribute('aria-pressed'), 'true', 'Клавиатура не выбрала ' + channel)
    }
    const preview = page.getByRole('article', { name: 'Предпросмотр анонса' })
    const body = preview.locator('.ae-preview-text')
    await body.filter({ hasText: date }).filter({ hasText: rubles + ' ₽' }).waitFor()
    const text = await body.innerText()
    assert.ok(text.includes(date), 'Дата в формате ' + channel)
    assert.ok(compact(text).includes(rubles + '₽'), 'Цена в формате ' + channel)
    assert.ok(compact(text).includes('2000₽'), 'Студенческий тариф в формате ' + channel)
    selectedTexts.add(text)
  }
  assert.equal(selectedTexts.size, channels.length, 'Каждая площадка должна показать собственный вариант')
}

async function editWithDelayedPreview(page, api, price) {
  const firstPrice = 2650
  const release = Promise.withResolvers()
  const delivered = Promise.withResolvers()
  const isFirst = request => request.postDataJSON()?.card?.tariffs?.[0]?.amountMinor === firstPrice * 100
  const intercept = async route => {
    if (!isFirst(route.request())) return route.continue()
    try {
      const response = await route.fetch()
      await release.promise
      await route.fulfill({ response })
    } finally { delivered.resolve() }
  }
  await page.route(api, intercept)
  try {
    await Promise.all([
      page.waitForRequest(request => request.url() === api && isFirst(request)),
      price.fill(String(firstPrice)),
    ])
    await price.fill('2750')
    await checkPreviews(page, '20.12.2026', '2750')
    release.resolve()
    await delivered.promise
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))))
    await checkPreviews(page, '20.12.2026', '2750')
  } finally {
    release.resolve()
    await page.unroute(api, intercept)
  }
}

async function eventHeadingStyle(page) {
  return page.getByRole('heading', { level: 1 }).evaluate(heading => {
    const type = getComputedStyle(heading)
    return {
      family: type.fontFamily, weight: type.fontWeight, casing: type.textTransform,
      background: getComputedStyle(heading.closest('header')).backgroundColor,
    }
  })
}

async function checkPublic(page, href, date, price) {
  await page.goto(href)
  await page.getByRole('heading', { name: original.expectedConfirmed.title, exact: true }).waitFor()
  const publishedDate = page.locator('time[datetime="' + date + '"]')
  await publishedDate.waitFor()
  assert.ok((await publishedDate.innerText()).includes('декабря'))
  const where = page.getByRole('region', { name: 'Когда и где' })
  for (const field of ['time', 'timeZone', 'location']) {
    await where.getByText(original.expectedConfirmed[field], { exact: true }).waitFor()
  }
  const content = compact(await page.getByRole('region', { name: 'Условия участия' }).innerText())
  for (const detail of [price + '₽', '2000₽', 'Студенческий', 'студенческогобилета']) {
    assert.ok(content.toLowerCase().includes(detail.toLowerCase()), 'Публичная карточка: ' + detail)
  }
  await page.waitForFunction(() => Array.from(document.images)
    .some(img => img.src.includes('/api/public/events/') && img.complete && img.naturalWidth > 0))
  const cover = page.getByRole('img', { name: /Обложка мероприятия/ })
  assert.equal(await cover.evaluate(img => getComputedStyle(img).objectFit), 'contain')
  assert.equal(page.url(), href)
  await checkWidth(page)
}

await withStudio(async (browser, origin) => {
  const editorContext = await browser.newContext({ viewport: desktop, locale: 'ru-RU' })
  const visitorContext = await browser.newContext({ viewport: narrow, locale: 'ru-RU' })
  const editor = await editorContext.newPage()
  const visitor = await visitorContext.newPage()
  const errors = []
  const visitorPrivateRequests = []
  let draftSaves = 0
  watchPage(editor, errors)
  watchPage(visitor, errors)
  editor.on('request', request => {
    if (request.method() === 'PUT' && new URL(request.url()).pathname.endsWith('/draft')) draftSaves++
  })
  visitor.on('request', request => {
    const { pathname } = new URL(request.url())
    if (request.headers().authorization || pathname.startsWith('/api/events/')) visitorPrivateRequests.push(pathname)
  })
  const field = name => editor.getByLabel(name, { exact: true })
  const dataTab = editor.getByRole('tab', { name: 'Данные' })
  const previewTab = editor.getByRole('tab', { name: 'Предпросмотр' })
  const publish = editor.getByRole('button', { name: 'Опубликовать страницу', exact: true })

  await editor.goto(origin)
  const heading = editor.getByRole('heading', { name: 'Новый анонс', exact: true })
  await heading.waitFor()
  assert.equal(await heading.evaluate(element => getComputedStyle(element).textAlign), 'center')
  assert.equal(await editor.getByText('Для черновика нужны текст и обложка.', { exact: true }).count(), 0)
  await editor.keyboard.press('Tab')
  assert.ok(await editor.evaluate(() => document.activeElement?.matches(':focus-visible') === true),
    'На стартовой странице клавиатура должна переводить фокус на элемент управления')
  await checkWidth(editor)
  await screenshot(editor, 'create-desktop')
  await editor.setViewportSize(narrow)
  await checkWidth(editor)
  await screenshot(editor, 'create-mobile')
  await editor.setViewportSize(desktop)
  const create = editor.getByRole('button', { name: 'Подготовить черновик', exact: true })
  await create.click()
  await editor.getByRole('alert').filter({ hasText: 'Вставьте текст анонса.' }).waitFor()
  assert.ok(await field('Текст анонса').evaluate(element => element === document.activeElement))
  await field('Текст анонса').fill(original.sourceText)
  await create.click()
  await editor.getByRole('alert').filter({ hasText: 'Добавьте обложку мероприятия.' }).waitFor()
  await field('Обложка').setInputFiles(path.join(fixtures, examples.image))
  const errorsBeforeRetry = errors.length
  await editor.route('**/api/events', route => route.fulfill({
    status: 503, json: { error: 'Сервис временно недоступен.' },
  }), { times: 1 })
  await create.click()
  await editor.getByRole('alert').filter({ hasText: 'Сервис временно недоступен.' }).waitFor()
  assert.deepEqual(errors.splice(errorsBeforeRetry), ['503 /api/events'])
  assert.equal(await field('Текст анонса').inputValue(), original.sourceText)
  await clickRequest(editor, 'Подготовить черновик', 'POST', '/api/events', 201)
  await editor.waitForURL(/\/editor\/[a-zA-Z0-9_-]+$/)
  const editorURL = new URL(editor.url())
  const id = editorURL.pathname.split('/').pop()
  const api = '/api/events/' + id
  const publicURL = origin + '/events/' + id
  await field('Название мероприятия').waitFor()
  await editor.reload()
  await field('Название мероприятия').waitFor()
  assert.equal(await editor.getByRole('tab', { name: 'Данные', selected: true }).count(), 1,
    'Созданный черновик должен открывать обновлённый редактор на вкладке «Данные»')
  await editor.getByRole('heading', { name: original.expectedConfirmed.title, level: 1, exact: true }).waitFor()
  await editor.getByRole('img', { name: 'Обложка мероприятия' }).waitFor()
  await editor.getByText('Черновик', { exact: true }).waitFor()
  const sourceInput = field('Исходный текст')
  assert.ok(await sourceInput.isHidden())
  await checkWidth(editor)
  await screenshot(editor, 'editor-desktop')
  await editor.setViewportSize(narrow)
  await checkWidth(editor)
  await screenshot(editor, 'editor-mobile')
  await editor.setViewportSize(desktop)
  await dataTab.focus()
  await dataTab.press('ArrowRight')
  assert.ok(await previewTab.evaluate(el => el === document.activeElement))
  assert.ok(await field('Название мероприятия').isHidden())
  await previewTab.press('Home')
  assert.ok(await dataTab.evaluate(el => el === document.activeElement))
  assert.equal(await field('Название мероприятия').inputValue(), original.expectedConfirmed.title)
  assert.equal(await field('Дата').inputValue(), '2026-12-18')
  for (const [index, tariff] of original.expectedConfirmed.tariffs.entries()) {
    const number = index + 1
    const row = editor.getByRole('button', { name: new RegExp('^' + tariff.label) })
    assert.equal(await row.getAttribute('aria-expanded'), 'false')
    await row.click()
    assert.equal(await field('Название тарифа ' + number).inputValue(), tariff.label)
    assert.equal(Number(compact(await field('Стоимость тарифа ' + number + ', ₽').inputValue())), tariff.amountMinor / 100)
    assert.equal(await field('Условие тарифа ' + number).inputValue(), tariff.condition)
  }
  await editor.getByRole('button', { name: 'Добавить тариф' }).click()
  assert.ok(await field('Название тарифа 3').evaluate(el => el === document.activeElement))
  await field('Стоимость тарифа 3, ₽').fill('12,345')
  await previewTab.click()
  await editor.getByText('Уточните цену каждого тарифа, чтобы увидеть новые варианты.').waitFor()
  assert.ok(await publish.isDisabled())
  await editor.getByRole('button', { name: 'К данным' }).click()
  assert.equal(await field('Стоимость тарифа 3, ₽').inputValue(), '12,345')
  await editor.getByRole('button', { name: 'Удалить тариф 3' }).click()
  await checkPreviews(editor, '18.12.2026', '2500')
  await editor.getByRole('button', { name: 'Telegram', exact: true }).click()
  await checkWidth(editor)
  await screenshot(editor, 'preview-desktop')
  await editor.setViewportSize(narrow)
  const channelPicker = editor.getByRole('combobox', { name: 'Площадка' })
  assert.equal(await channelPicker.locator('option:checked').innerText(), 'Telegram')
  await checkWidth(editor)
  await screenshot(editor, 'preview-mobile')
  await channelPicker.selectOption({ label: 'Письмо' })
  await editor.setViewportSize(desktop)
  assert.equal(await editor.getByRole('button', { name: 'Письмо', exact: true }).getAttribute('aria-pressed'), 'true')
  await visitor.goto(publicURL)
  await visitor.getByRole('heading', { name: 'Событие пока недоступно' }).waitFor()
  assert.ok(!(await visitor.getByRole('main').innerText()).includes(original.expectedConfirmed.title))
  await clickRequest(editor, 'Опубликовать страницу', 'POST', api + '/publish', 200)
  const link = editor.getByRole('link', { name: 'Открыть страницу мероприятия' })
  await link.waitFor()
  assert.equal(new URL(await link.getAttribute('href'), origin).href, publicURL)
  await checkPublic(visitor, publicURL, '2026-12-18', '2500')
  assert.deepEqual(await eventHeadingStyle(visitor), await eventHeadingStyle(editor),
    'Заголовок и фон публичной карточки должны совпадать с темой редактора')

  await editor.reload()
  await field('Дата').waitFor()
  assert.equal(editor.url(), editorURL.href)
  assert.equal(await field('Дата').inputValue(), '2026-12-18')
  await editor.locator('summary').filter({ hasText: 'Исходный текст' }).click()
  const reschedule = 'Переносим встречу «Просить о поддержке» на следующие выходные: ' +
    'суббота или воскресенье — день уточним. Время, место и оба тарифа прежние.'
  await sourceInput.fill(reschedule)
  await previewTab.click()
  assert.ok(await publish.isDisabled())
  await dataTab.click()
  assert.equal(await sourceInput.inputValue(), reschedule)
  await clickRequest(editor, 'Разобрать текст заново', 'POST', api + '/extract', 200)
  await editor.waitForFunction(() => document.querySelector('input[type=date]')?.value === '')
  const issues = editor.getByRole('region', { name: 'Карточка мероприятия' }).getByRole('listitem')
  await issues.filter({ hasText: /^Дата$/ }).waitFor()
  await previewTab.click()
  assert.ok(await publish.isDisabled(), 'Без точной даты выпуск должен быть заблокирован')
  await dataTab.click()
  await checkPublic(visitor, publicURL, '2026-12-18', '2500')
  await editor.setViewportSize(narrow)
  await checkWidth(editor)
  await field('Дата').fill('2026-12-20')
  await editor.getByRole('button', { name: /^Общий/ }).click()
  await editWithDelayedPreview(editor, origin + api + '/preview', field('Стоимость тарифа 1, ₽'))
  await checkPublic(visitor, publicURL, '2026-12-18', '2500')
  assert.equal(draftSaves, 0, 'Изменение предпросмотров само сохранило черновик')
  await dataTab.click()
  assert.equal(await field('Стоимость тарифа 1, ₽').inputValue(), '2750')
  await clickRequest(editor, 'Сохранить изменения', 'PUT', api + '/draft', 200)
  assert.equal(draftSaves, 1)
  await checkPreviews(editor, '20.12.2026', '2750')
  await checkWidth(editor)
  await checkPublic(visitor, publicURL, '2026-12-18', '2500')
  await clickRequest(editor, 'Опубликовать страницу', 'POST', api + '/publish', 200)
  assert.equal(new URL(await link.getAttribute('href'), origin).href, publicURL)
  await checkPublic(visitor, publicURL, '2026-12-20', '2750')
  assert.ok(!compact(await visitor.getByRole('main').innerText()).includes('2500₽'), 'На странице осталась старая цена')
  await screenshot(visitor, 'public-mobile')
  await visitor.setViewportSize(desktop)
  await checkWidth(visitor)
  await screenshot(visitor, 'public-desktop')
  const publicAPI = origin + '/api/public/events/' + id
  const answer = Promise.withResolvers()
  await visitor.route(publicAPI, async route => { await answer.promise; await route.abort('failed') }, { times: 1 })
  try {
    await visitor.reload({ waitUntil: 'domcontentloaded' })
    await visitor.getByText('Загружаем мероприятие…', { exact: true }).waitFor()
  } finally { answer.resolve() }
  await visitor.getByRole('heading', { name: 'Не удалось открыть событие' }).waitFor()
  await visitor.getByRole('button', { name: 'Повторить' }).click()
  await visitor.getByRole('heading', { name: original.expectedConfirmed.title, exact: true }).waitFor()
  await visitor.route(publicAPI + '/image', route => route.abort('failed'), { times: 1 })
  await visitor.reload()
  await visitor.getByText('Обложка не загрузилась.', { exact: true }).waitFor()
  await visitor.getByRole('region', { name: 'Условия участия' }).waitFor()
  await visitor.getByRole('button', { name: 'Загрузить обложку' }).press('Enter')
  await visitor.waitForFunction(() => document.querySelector('.public-cover img')?.naturalWidth > 0)
  assert.equal(await visitor.getByRole('link', { name: 'Подготовить свой анонс' }).getAttribute('href'), '/')
  await editor.close()
  const reopened = await editorContext.newPage()
  watchPage(reopened, errors)
  await reopened.goto(editorURL.href)
  const reopenedDate = reopened.getByLabel('Дата', { exact: true })
  await reopenedDate.waitFor()
  assert.equal(await reopenedDate.inputValue(), '2026-12-20')
  await reopened.getByRole('button', { name: /^Общий/ }).click()
  assert.equal(await reopened.getByLabel('Стоимость тарифа 1, ₽', { exact: true }).inputValue(), '2750')
  const other = await editorContext.newPage()
  await other.goto(editorURL.href)
  await other.getByLabel('Место', { exact: true }).fill('Учебный зал «Волга»')
  await clickRequest(other, 'Сохранить изменения', 'PUT', api + '/draft', 200)
  await reopened.getByLabel('Место', { exact: true }).fill('Моя правка')
  await reopened.getByRole('tab', { name: 'Предпросмотр' }).click()
  const conflict = reopened.getByRole('region', { name: 'Конфликт версий' })
  await conflict.getByRole('button', { name: 'Загрузить новый снимок' }).click()
  await conflict.getByText(/Учебный зал «Волга»/).waitFor()
  await reopened.getByRole('tab', { name: 'Данные' }).click()
  assert.equal(await reopened.getByLabel('Место', { exact: true }).inputValue(), 'Моя правка')
  await conflict.getByRole('button', { name: 'Заменить мои правки этой версией' }).click()
  assert.equal(await reopened.getByLabel('Место', { exact: true }).inputValue(), 'Учебный зал «Волга»')
  await other.close()
  assert.deepEqual(visitorPrivateRequests, [], 'Посетитель обращался к интерфейсу редактора или посылал ключ')
  assert.deepEqual(errors, [], 'Ошибки JavaScript или HTTP 5xx')
  await checkAnnouncementRelease(browser, origin, examples.cases.find(item => item.id === 'ordinary'),
    path.join(fixtures, examples.image), examples.profileIds)
  console.log('Пройдены обычный выпуск, пять форматов, перенос и блокировка посторонней ссылки.')
})
