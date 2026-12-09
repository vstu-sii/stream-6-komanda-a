export interface Tariff {
  label: string
  amountMinor: number
  currency: string
  condition: string
}

export interface Card {
  title: string
  date: string
  time: string
  timeZone: string
  location: string
  tariffs: Tariff[]
}

export interface Preview {
  id: 'tg-demo' | 'vk-demo' | 'mail-demo' | 'digest-demo' | 'calendar-demo'
  label: string
  text: string
  title?: string
  link?: string
  imageMode: 'attachment' | 'before-text' | 'none' | 'thumbnail'
  valid: boolean
  issues: string[]
}

export interface EditorView {
  id: string
  revision: number
  publishedRevision: number
  sourceText: string
  card: Card
  needsClarification: string[]
  previews: Preview[]
  publicPath: string
}
