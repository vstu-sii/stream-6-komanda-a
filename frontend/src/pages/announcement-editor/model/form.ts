import { formatRubles, parseRubles, type Card, type Tariff } from '@/entities/event'

export type TariffFields = Omit<Tariff, 'amountMinor'> & { price: string }
export type CardFields = Omit<Card, 'tariffs'> & { tariffs: TariffFields[] }

export function fieldsFromCard(card: Card): CardFields {
  return {
    ...card,
    tariffs: card.tariffs.map(({ amountMinor, ...tariff }) => ({
      ...tariff,
      price: formatRubles(amountMinor),
    })),
  }
}

export function cardFromFields(fields: CardFields): Card | null {
  const tariffs: Tariff[] = []
  for (const { price, ...tariff } of fields.tariffs) {
    const amountMinor = parseRubles(price)
    if (amountMinor === null) return null
    tariffs.push({ ...tariff, amountMinor })
  }
  return { ...fields, tariffs }
}

export function draftChanged(fields: CardFields, card: Card): boolean {
  const keys = ['title', 'date', 'time', 'timeZone', 'location'] as const
  if (keys.some(key => fields[key] !== card[key]) || fields.tariffs.length !== card.tariffs.length) return true
  return fields.tariffs.some((current, position) => {
    const saved = card.tariffs[position]
    return current.label !== saved.label || current.condition !== saved.condition ||
      current.currency !== saved.currency || current.price !== formatRubles(saved.amountMinor)
  })
}

const problems: Record<string, string> = {
  title: 'Название мероприятия',
  date: 'Дата',
  time: 'Время',
  timeZone: 'Часовой пояс',
  location: 'Место',
  tariffs: 'Тарифы',
  length: 'Текст превышает лимит формата',
  sourceLink: 'Проверьте ссылку из исходного текста и сохраните карточку',
  cardLink: 'Уберите постороннюю ссылку из полей карточки',
}

export function problemLabel(issue: string): string {
  return problems[issue] ?? 'Требуется проверка'
}
