import assert from 'node:assert/strict'
import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { checkProject } from '../scripts/check-fsd.mjs'

test('FSD blocks sibling pages and deep imports through aliases, relative paths and exports', async t => {
  const root = await mkdtemp(path.join(tmpdir(), 'sii-fsd-'))
  t.after(() => rm(root, { recursive: true, force: true }))
  const file = path.join(root, 'pages/editor/ui/editor.tsx')
  await mkdir(path.dirname(file), { recursive: true })
  await writeFile(file, [
    "import { Other } from '@/pages/public'",
    "export { load } from '../../../entities/event/api/load'",
    "const internal = import('@/entities/event/model/card')",
    "import type { Card } from '@/entities/event'",
    "import { local } from '../model/fields'"
  ].join('\n'))
  const errors = await checkProject(root)
  assert.equal(errors.length, 3)
  assert.match(errors[0], /:1 .+pages\/public/)
  assert.match(errors[1], /:2 .+entities\/event\/api\/load/)
  assert.match(errors[2], /:3 .+entities\/event\/model\/card/)
})
