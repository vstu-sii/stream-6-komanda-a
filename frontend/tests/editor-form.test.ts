import { describe, expect, it } from 'vitest'
import type { Card } from '@/entities/event'
import { cardFromFields, draftChanged, fieldsFromCard } from '../src/pages/announcement-editor/model/form'
import { selectPreviews } from '../src/pages/announcement-editor/model/live-previews'

const card: Card = {
  title: 'Встреча редакторов',
  date: '2027-01-16',
  time: '18:30',
  timeZone: 'Europe/Volgograd',
  location: 'Зал 2',
  tariffs: [
    { label: 'Обычный', amountMinor: 125050, currency: 'RUB', condition: '' },
    { label: 'Льготный', amountMinor: 0, currency: 'RUB', condition: 'По приглашению' },
  ],
}

describe('редактирование карточки', () => {
  it('сохраняет копейки, явный ноль и условия каждого тарифа', () => {
    expect(cardFromFields(fieldsFromCard(card))).toEqual(card)
  })

  it('не превращает пустую или неверную цену в бесплатное участие', () => {
    for (const price of ['', '—', '-1', '1,234']) {
      const fields = fieldsFromCard(card)
      fields.tariffs[1].price = price
      expect(cardFromFields(fields)).toBeNull()
    }
    expect(card.tariffs[1].amountMinor).toBe(0)
  })

  it('различает сохранённые значения, локальные изменения и их отмену', () => {
    const fields = fieldsFromCard(card)
    expect(draftChanged(fields, card)).toBe(false)
    fields.tariffs[0].condition = 'В день мероприятия'
    expect(draftChanged(fields, card)).toBe(true)
    fields.tariffs[0].condition = ''
    expect(draftChanged(fields, card)).toBe(false)
  })

  it('сохраняет черновик с неизвестной датой и отсутствующими тарифами', () => {
    const incomplete = { ...card, date: '', tariffs: [] }
    expect(cardFromFields(fieldsFromCard(incomplete))).toEqual(incomplete)
  })

  it('считает восстановленный тариф неизменённым независимо от порядка ключей объекта', () => {
    const fields = fieldsFromCard(card)
    const { label, price, currency, condition } = fields.tariffs[0]
    fields.tariffs[0] = { label, price, currency, condition }
    expect(draftChanged(fields, card)).toBe(false)
  })
})

describe('живые предпросмотры', () => {
  const cached = { revision: 3, card, previews: [], error: '' }
  it('показывает ответ только для текущих полей и ревизии', () => {
    expect(selectPreviews(true, 3, card, [], cached).status).toBe('live')
    expect(selectPreviews(true, 3, { ...card, date: '' }, [], cached).status).toBe('waiting')
    expect(selectPreviews(true, 4, card, [], cached).status).toBe('waiting')
  })

  it('при неизвестной цене скрывает старый результат, а после сохранения берёт серверный снимок', () => {
    expect(selectPreviews(true, 3, null, [], cached).status).toBe('invalid')
    expect(selectPreviews(false, 4, card, [], cached).status).toBe('saved')
    expect(selectPreviews(true, 3, card, [], { ...cached, error: 'Ошибка сервера' }).status).toBe('failed')
  })
})
