export function parseRubles(input: string): number | null {
  const match = /^(\d+|\d{1,3}(?:[ \u00a0\u202f]\d{3})+)(?:[,.](\d{1,2}))?$/.exec(input.trim())
  if (!match) return null
  const rubles = match[1].replace(/[ \u00a0\u202f]/g, '')
  const kopecks = (match[2] ?? '').padEnd(2, '0')
  const amount = Number(rubles + kopecks)
  return Number.isSafeInteger(amount) ? amount : null
}

export function formatRubles(minor: number): string {
  if (!Number.isSafeInteger(minor) || minor < 0) return ''
  const digits = String(minor).padStart(3, '0')
  const kopecks = digits.slice(-2)
  const rubles = digits.slice(0, -2)
  return kopecks === '00' ? rubles : rubles + ',' + kopecks
}

const rubleGroups = new Intl.NumberFormat('ru-RU', { useGrouping: true })

export function displayPrice(minor: number): string {
  const price = formatRubles(minor)
  if (!price) return 'Стоимость требует уточнения'
  const [whole, fraction] = price.split(',')
  const grouped = rubleGroups.format(BigInt(whole))
  return grouped + (fraction ? ',' + fraction : '') + '\u00a0₽'
}
