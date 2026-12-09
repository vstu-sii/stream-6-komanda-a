import { readdir, readFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

const layers = ['shared', 'entities', 'features', 'widgets', 'pages', 'app']

function importProblem(source, target) {
  const [fromLayer, fromSlice] = source.split('/')
  const [toLayer, toSlice, ...rest] = target.split('/')
  if (!layers.includes(toLayer)) return 'Путь выходит за пределы слоёв FSD'
  if (fromLayer === toLayer && (fromSlice === toSlice || fromLayer === 'app')) return
  if (layers.indexOf(toLayer) >= layers.indexOf(fromLayer)) return 'Импорт соседнего слайса или верхнего слоя'
  if (!toSlice || (rest.length && !(rest.length === 1 && /^index(?:\.tsx?)?$/.test(rest[0])))) {
    return 'Используйте публичный API слайса'
  }
}

function checkSource(source, code) {
  const errors = []
  const ast = ts.createSourceFile(source, code, ts.ScriptTarget.Latest, true)
  function visit(node) {
    let ref
    if (ts.isImportDeclaration(node) || ts.isExportDeclaration(node)) ref = node.moduleSpecifier
    else if (ts.isCallExpression(node) && (node.expression.kind === ts.SyntaxKind.ImportKeyword ||
        (ts.isIdentifier(node.expression) && node.expression.text === 'require'))) ref = node.arguments[0]
    if (ref && ts.isStringLiteralLike(ref)) {
      const name = ref.text
      let target
      if (name.startsWith('@/')) target = path.posix.normalize(name.slice(2))
      else if (name.startsWith('.')) target = path.posix.join(path.posix.dirname(source), name)
      if (target) {
        const problem = importProblem(source, target)
        const line = ast.getLineAndCharacterOfPosition(ref.getStart(ast)).line + 1
        if (problem) errors.push(`${source}:${line} ${problem} (${name})`)
      }
    }
    ts.forEachChild(node, visit)
  }
  visit(ast)
  return errors
}

export async function checkProject(root) {
  const entries = await readdir(root, { recursive: true, withFileTypes: true })
  const errors = []
  for (const entry of entries) {
    if (!entry.isFile() || !/\.tsx?$/.test(entry.name)) continue
    const file = path.join(entry.parentPath, entry.name)
    const relative = path.relative(root, file).split(path.sep).join('/')
    errors.push(...checkSource(relative, await readFile(file, 'utf8')))
  }
  return errors.sort()
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const errors = await checkProject(fileURLToPath(new URL('../src', import.meta.url)))
  if (errors.length) {
    process.stderr.write(errors.join('\n') + '\n')
    process.exitCode = 1
  }
}
