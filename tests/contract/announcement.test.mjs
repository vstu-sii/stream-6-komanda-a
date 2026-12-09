import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { crc32, inflateSync } from 'node:zlib';

const fixtureUrl = new URL('../../testdata/et-1/announcements.json', import.meta.url);
const specUrl = new URL('../../docs/use-cases/announcement.md', import.meta.url);
const fixtures = JSON.parse(readFileSync(fixtureUrl, 'utf8'));
const spec = readFileSync(specUrl, 'utf8');

function fixture(id) {
  const found = fixtures.cases.filter((item) => item.id === id);
  assert.equal(found.length, 1, `Ожидался один пример ${id}`);
  return found[0];
}

test('Обычная встреча: однозначные факты и одна цена в копейках', () => {
  const { sourceText, expectedConfirmed: card, needsClarification } = fixture('ordinary');
  assert.deepEqual(needsClarification, []);
  assert.match(sourceText, /14 декабря 2026 года в 18:30 по волгоградскому времени/);
  assert.match(sourceText, /«Ритм недели»/);
  assert.match(sourceText, /зал «Маяк»/);
  assert.match(sourceText, /для всех — 1 200 ₽/);
  assert.deepEqual(card, {
    title: 'Ритм недели',
    date: '2026-12-14',
    time: '18:30',
    timeZone: 'Europe/Volgograd',
    location: 'Учебная студия, зал «Маяк»',
    tariffs: [{ label: 'Общий', amountMinor: 120000, currency: 'RUB', condition: 'Для всех участников' }],
  });
});

test('Два тарифа: каждая исходная цена сохранена со своим условием', () => {
  const { sourceText, expectedConfirmed: card, needsClarification } = fixture('two-prices');
  assert.deepEqual(needsClarification, []);
  assert.match(sourceText, /Для участников без студенческой льготы общий тариф — 2 500 ₽/);
  assert.match(sourceText, /Студенческий тариф — 2 000 ₽ при предъявлении студенческого билета/);
  assert.equal(card.tariffs.length, 2);
  const byLabel = Object.fromEntries(card.tariffs.map((tariff) => [tariff.label, tariff]));
  assert.deepEqual(byLabel['Общий'], {
    label: 'Общий', amountMinor: 250000, currency: 'RUB', condition: 'Для участников без студенческой льготы',
  });
  assert.deepEqual(byLabel['Студенческий'], {
    label: 'Студенческий', amountMinor: 200000, currency: 'RUB', condition: 'При предъявлении студенческого билета',
  });
});

test('Перенос: требуется уточнение даты, остальные поля сохраняются', () => {
  const item = fixture('reschedule');
  assert.match(item.sourceText, /с 12 декабря/);
  assert.match(item.sourceText, /в субботу или воскресенье — день уточним/);
  assert.deepEqual(item.needsClarification, ['date']);
  assert.match(item.clarificationText, /20 декабря 2026 года/);
  assert.equal(item.previousPublished.date, '2026-12-12');
  assert.deepEqual(item.expectedConfirmed, { ...item.previousPublished, date: '2026-12-20' });
  assert.equal(item.publicPath, '/events/vremya-na-otdyh');
});

test('Учебный набор и таблица форматов задают те же пять профилей', () => {
  const ids = ['tg-demo', 'vk-demo', 'mail-demo', 'digest-demo', 'calendar-demo'].sort();
  const rows = [...spec.matchAll(/^\| `([a-z-]+-demo)` \|/gm)];
  assert.equal(fixtures.origin, 'synthetic');
  assert.deepEqual(fixtures.profileIds.toSorted(), ids);
  assert.deepEqual(rows.map((match) => match[1]).sort(), ids);
});

test('Ссылки спецификации ведут на набор и учебную PNG-обложку', () => {
  const links = [...spec.matchAll(/\[[^\]]+\]\(([^)]+)\)/g)];
  const targets = links.map((match) => new URL(match[1], specUrl).href);
  const imageUrl = new URL(fixtures.image, fixtureUrl);
  assert.ok(targets.includes(fixtureUrl.href));
  assert.ok(targets.includes(imageUrl.href));

  const image = readFileSync(imageUrl);
  assert.equal(image.subarray(0, 8).toString('hex'), '89504e470d0a1a0a');
  assert.equal(image.toString('ascii', 12, 16), 'IHDR');
  assert.equal(image.readUInt32BE(8), 13);
  assert.ok(image.readUInt32BE(16) > 0 && image.readUInt32BE(20) > 0);

  const imageData = [];
  let lastType;
  for (let offset = 8; offset < image.length;) {
    const length = image.readUInt32BE(offset);
    const dataStart = offset + 8;
    const dataEnd = dataStart + length;
    assert.ok(dataEnd + 4 <= image.length, 'PNG-блок целиком помещается в файл');
    lastType = image.toString('ascii', offset + 4, dataStart);
    assert.equal(crc32(image.subarray(offset + 4, dataEnd)), image.readUInt32BE(dataEnd), lastType);
    if (lastType === 'IDAT') imageData.push(image.subarray(dataStart, dataEnd));
    offset = dataEnd + 4;
  }
  assert.equal(lastType, 'IEND');
  assert.ok(inflateSync(Buffer.concat(imageData)).length > 0);
});
