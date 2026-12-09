import { execFile, spawn } from 'node:child_process'
import { once } from 'node:events'
import { existsSync } from 'node:fs'
import { mkdtemp, rm } from 'node:fs/promises'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { promisify } from 'node:util'
import { chromium } from 'playwright-core'

const frontend = path.resolve(import.meta.dirname, '..')
const backend = path.resolve(frontend, '../backend')
const run = promisify(execFile)
const host = '127.0.0.1'

function browserExecutable() {
  if (process.env.CHROME_PATH) {
    if (existsSync(process.env.CHROME_PATH)) return process.env.CHROME_PATH
    throw new Error('CHROME_PATH указывает на отсутствующий браузер')
  }
  const windowsFolders = [process.env.ProgramFiles, process.env['ProgramFiles(x86)'], process.env.LOCALAPPDATA]
  const windows = windowsFolders.filter(Boolean).flatMap(folder => [
    path.join(folder, 'Google/Chrome/Application/chrome.exe'),
    path.join(folder, 'Microsoft/Edge/Application/msedge.exe'),
  ])
  const executable = [
    ...windows,
    '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
    '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge',
    '/usr/bin/google-chrome', '/usr/bin/chromium', '/usr/bin/chromium-browser', '/usr/bin/microsoft-edge',
    chromium.executablePath(),
  ].find(existsSync)
  if (!executable) throw new Error('Укажите путь к установленному Chrome, Chromium или Edge через CHROME_PATH')
  return executable
}

async function availablePorts() {
  const sockets = [createServer(), createServer()]
  try {
    for (const socket of sockets) {
      socket.listen(0, host)
      await once(socket, 'listening')
    }
    return sockets.map(socket => socket.address().port)
  } finally {
    await Promise.all(sockets.filter(socket => socket.listening).map(socket =>
      new Promise(resolve => socket.close(resolve))))
  }
}

function launch(command, args, options) {
  const child = spawn(command, args, { ...options, windowsHide: true, stdio: ['ignore', 'pipe', 'pipe'] })
  let log = ''
  let stopped = false
  for (const stream of [child.stdout, child.stderr]) {
    stream.setEncoding('utf8').on('data', chunk => { log = (log + chunk).slice(-3000) })
  }
  child.on('error', error => { log += '\n' + error.message })
  const closed = new Promise(resolve => child.once('close', () => { stopped = true; resolve() }))
  return {
    async ready(url) {
      const deadline = Date.now() + 30000
      while (!stopped && Date.now() < deadline) {
        const response = await fetch(url, { signal: AbortSignal.timeout(1200) }).catch(() => undefined)
        await response?.body?.cancel()
        if (response?.ok) return
        await delay(120)
      }
      throw new Error('Сервис не запустился: ' + url + '\n' + log)
    },
    async stop() {
      if (stopped) return
      child.kill()
      const force = setTimeout(() => child.kill('SIGKILL'), 2500)
      try { await closed } finally { clearTimeout(force) }
    },
  }
}

export async function withStudio(check) {
  const executablePath = browserExecutable()
  const tempRoot = path.resolve(tmpdir())
  const temp = await mkdtemp(path.join(tempRoot, 'sii-browser-'))
  let api, vite, browser
  try {
    const binary = path.join(temp, process.platform === 'win32' ? 'server.exe' : 'server')
    await run('go', ['build', '-o', binary, './cmd/server'], { cwd: backend, windowsHide: true, timeout: 180000 })
    const [apiPort, studioPort] = await availablePorts()
    const apiOrigin = 'http://' + host + ':' + apiPort
    const origin = 'http://' + host + ':' + studioPort
    api = launch(binary, ['-addr', host + ':' + apiPort, '-db', path.join(temp, 'events.sqlite'),
      '-public-base', origin], { cwd: temp })
    await api.ready(apiOrigin + '/api/health')
    vite = launch(process.execPath, [path.join(frontend, 'node_modules/vite/bin/vite.js'),
      '--host', host, '--port', String(studioPort), '--strictPort'], {
      cwd: frontend, env: { ...process.env, SII_API_ORIGIN: apiOrigin },
    })
    await vite.ready(origin)
    browser = await chromium.launch({ executablePath, headless: true })
    await check(browser, origin)
  } finally {
    try {
      await browser?.close()
    } finally {
      try {
        await Promise.all([vite?.stop(), api?.stop()])
      } finally {
        if (path.dirname(temp) !== tempRoot || !path.basename(temp).startsWith('sii-browser-')) {
          throw new Error('Некорректный путь временной папки теста')
        }
        await rm(temp, { recursive: true, force: true, maxRetries: 4, retryDelay: 200 })
      }
    }
  }
}
