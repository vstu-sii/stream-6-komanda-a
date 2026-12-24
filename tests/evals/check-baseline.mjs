import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'

const output = execFileSync('go', ['-C', 'backend', 'run', './cmd/evaluate'], {
  encoding: 'utf8',
  windowsHide: true,
})
const report = JSON.parse(output)
const groups = [
  { name: 'control', folder: 'et-1', size: 3, minFields: 18, minClarifications: 3 },
  { name: 'additional', folder: 'et-4', size: 7, minFields: 23, minClarifications: 1 },
]
for (const group of groups) {
  const fixtures = JSON.parse(readFileSync('testdata/' + group.folder + '/announcements.json', 'utf8'))
  const expected = fixtures.cases.map(item => item.id).sort()
  const actual = report.rows.filter(row => row.group === group.name).map(row => row.id).sort()
  assert.equal(new Set(expected).size, group.size)
  assert.deepEqual(actual, expected)
  const rules = report.totals[group.name].rules
  assert.equal(rules.cases, group.size)
  assert.equal(rules.invalidOutputs, 0)
  assert.ok(rules.matchedFields >= group.minFields, group.name + ' field regression')
  assert.ok(rules.exactClarifications >= group.minClarifications, group.name + ' clarification regression')
  assert.equal(rules.exactAmounts, group.size)
  assert.equal(rules.fields.date, group.size)
}
const moved = report.rows.find(row => row.group === 'control' && row.id === 'reschedule')
assert.deepEqual(moved.methods.rules.needsClarification, ['date'])
assert.equal(moved.afterClarification.rules.card.date, '2026-12-20')
process.stdout.write(JSON.stringify(report.totals, null, 2) + '\n')
