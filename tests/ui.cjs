const fs = require('node:fs')
const assert = require('node:assert/strict')
const { chromium } = require('playwright')
const html = fs.readFileSync(process.env.RUNS_UI_PATH, 'utf8')
function mock(language = 'en') {
  const entries = []
  function add(
    name,
    file,
    state = 'enabled',
    access = 'editable',
    reason = 'startup',
    kind = 'logon',
  ) {
    const id = String(entries.length + 1)
    const e = {
      name,
      app: access === 'editable' ? name : '',
      sub: file,
      key: file,
      kind,
      access,
      state,
      id,
      scope: 'user',
      reason,
      path: 'C:\\Program Files\\' + name + '\\' + file,
      location: 'HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run',
    }
    entries.push(e)
  }
  add('Discord', 'Update.exe')
  add('Microsoft OneDrive', 'OneDrive.exe')
  add('NVIDIA Settings', 'NvBackend.exe', 'enabled', 'readonly', 'machine')
  add('Spotify', 'Spotify.exe', 'disabled')
  add('Steam', 'steam.exe')
  add('Windows Security', 'SecurityHealthSystray.exe', 'enabled', 'protected', 'security')
  add('Roblox', 'RobloxPlayerBeta.exe')
  add('Roblox', 'RobloxPlayerBeta.exe', 'running', 'closable', 'close', 'running')
  add('GoogleUpdateTaskMachineCore', 'GoogleUpdate.exe', 'enabled', 'readonly', 'tasks', 'tasks')
  add(
    'Realtek Audio Universal Service',
    'RtkAudUService64.exe',
    'enabled',
    'readonly',
    'services',
    'services',
  )
  add('Windows Defender Firewall', 'MpsSvc', 'enabled', 'protected', 'security', 'services')
  add('Remote Procedure Call (RPC)', 'RpcSs', 'enabled', 'protected', 'rpc', 'services')
  add('Discord', 'Discord.exe', 'running', 'closable', 'close', 'running')
  add('Winlogon', 'winlogon.exe', 'running', 'protected', 'core', 'running')
  add(
    'Very long <script> name & text entry " onclick=abc',
    'abc.exe',
    'unknown',
    'readonly',
    'unknown',
    'tasks',
  )
  for (let i = 0; i < 118; i++)
    add(
      'System Driver ' + (i + 1),
      'driver' + i + '.sys',
      i % 5 === 0 ? 'manual' : i % 7 === 0 ? 'disabled' : 'system',
      'protected',
      'driver',
      'drivers',
    )
  const model = { section: 'logon', language, issues: [] }
  window.calls = []
  window.nextError = ''
  window.delay = 14
  window.runsRequest = async (key, cmd, id, desired) => {
    if (cmd === 'motion') {
      if (window.localScene) window.localScene(id).then((src) => window.receiveMotion(id, src))
      else window.receiveMotion(id, '')
      return true
    }
    if (cmd === 'saveMotion') return true
    if (cmd === 'art') {
      if (window.fixture) window.fixture(id).then((src) => window.receiveArt(id, src))
      else window.receiveArt(id, '')
      return true
    }
    calls.push({ key, cmd, id, desired })
    if (['exit', 'minimize', 'drag', 'maximize'].includes(cmd)) return true
    if (cmd === 'restartRelease') return true
    if (cmd === 'installRelease') {
      setTimeout(
        () =>
          window.receiveRelease({
            status: window.installResult || 'installedRelease',
            version: id,
          }),
        80,
      )
      return true
    }
    if (cmd === 'checkRelease') {
      setTimeout(
        () =>
          window.receiveRelease({
            status: window.resultStatus || 'currentRelease',
            version: window.testVersion || '1.2.11',
          }),
        window.delay,
      )
      return true
    }
    model.result = ''
    if (cmd === 'scan') model.section = id
    if (cmd === 'theme') model.theme = id
    if (cmd === 'language') model.language = id
    if (cmd === 'update') {
      const e = entries.find((item) => item.id === id)
      if (!e) throw Error('missing entry')
      if (window.nextError) {
        model.result = window.nextError
        window.nextError = ''
      } else if (e.access === 'closable' && desired === 'close') model.result = 'requested'
      else if (e.access === 'editable') {
        if (e.state === desired) throw Error('duplicate toggle')
        e.state = desired
        model.result = 'changed'
      } else throw Error('unexpected update')
    }
    model.entries = entries.filter((e) => e.kind === model.section)
    setTimeout(() => window.receive(structuredClone(model)), window.delay)
    return true
  }
}
async function main() {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM || undefined,
    headless: true,
    args: ['--no-sandbox'],
  })
  try {
    const p = await browser.newPage({ viewport: { width: 890, height: 710 } })
    const errors = []
    p.on('pageerror', (e) => errors.push(e.message))
    p.on('console', (e) => {
      if (e.type() === 'error') errors.push(e.text())
    })
    p.setDefaultTimeout(3500)
    if (process.env.RUNS_ART_TEST) {
      await p.exposeFunction('localScene', (id) => {
        if (!id.startsWith('p4-')) return ''
        const file = __dirname + '/../ui/motion/' + id + '.webp'
        return fs.existsSync(file)
          ? 'data:image/webp;base64,' + fs.readFileSync(file).toString('base64')
          : ''
      })
      const gallery = require('../ui/gallery.json')
      await p.exposeFunction('fixture', (id) => {
        if (/^p[35]-/.test(id))
          return (
            'data:image/webp;base64,' +
            fs.readFileSync(__dirname + '/../ui/motion/' + id + '.webp').toString('base64')
          )
        const pic = gallery[id]
        const image = fs.readFileSync(process.env.RUNS_ART_TEST + '/' + pic.Digest)
        return 'data:' + pic.MIME + ';base64,' + image.toString('base64')
      })
    }
    await p.evaluate(mock)
    await p.setContent(html)
    await p.waitForSelector('.row')
    await p.evaluate(() => document.fonts.ready)
    const capture = async (name) => {
      if (process.env.CAPTURE)
        await p.screenshot({ path: process.env.CAPTURE + '/runs-' + name + '.png' })
    }
    const click = (sel) => p.locator(sel).first().click()
    const done = () => p.waitForFunction(() => !active && !commands.length)
    const switchLanguage = async () => {
      await click('[data-do=settings]')
      const target = (await p.getAttribute('html', 'lang')) === 'en' ? 'ar' : 'en'
      await click('[data-lang=' + target + ']')
      await done()
      assert.equal(await p.getAttribute('dialog', 'lang'), target)
      await click('[data-do=dismiss]')
    }
    const section = async (name) => {
      await click('#choose')
      await click('[data-kind="' + name + '"]')
      await done()
    }
    const roblox = p.getByRole('switch', { name: 'Roblox' })
    const checked = () => roblox.getAttribute('aria-checked')
    const updates = () => p.evaluate(() => window.calls.filter((c) => c.cmd === 'update').length)
    const search = p.locator('input')
    await done()
    const seen = () => p.evaluate(() => window.calls.filter((c) => c.cmd === 'notesSeen').length)
    const editions = await p.evaluate(() => build.notes)
    const picker = p.locator('select[data-do=pickVersion]')
    assert.equal(await seen(), 1)
    assert.equal(await p.locator('dialog.patch[open]').count(), 1)
    assert.equal(await p.textContent('#patch-title'), 'What’s new')
    assert.equal(await picker.inputValue(), editions[0].version)
    assert.equal(await p.locator('.patch-list li').count(), editions[0].items.length)
    await capture('Patch-English')
    await click('[data-do=patchLanguage]')
    assert.equal(await p.getAttribute('dialog', 'dir'), 'rtl')
    assert.equal(await p.getAttribute('html', 'dir'), 'ltr')
    assert.equal(await p.textContent('#patch-title'), 'وش الجديد؟')
    await capture('Patch-Arabic')
    await picker.selectOption(editions[1].version)
    assert.equal(
      await p.locator('.patch-list strong').first().textContent(),
      editions[1].items[0].ar.title,
    )
    await click('[data-do=patchLanguage]')
    assert.equal(await picker.inputValue(), editions[1].version)
    assert.equal(
      await p.locator('.patch-list strong').first().textContent(),
      editions[1].items[0].en.title,
    )
    await click('[data-do=gotIt]')
    await click('[data-do=about]')
    await click('[data-do=patchNotes]')
    assert.equal(await picker.inputValue(), editions[0].version)
    await p.keyboard.press('Escape')
    await p.waitForSelector('dialog', { state: 'hidden' })
    assert.equal(await seen(), 1)
    assert.equal(await updates(), 0)
    assert.equal(await p.title(), 'runs')
    assert.equal(await p.textContent('#choose span'), 'Logon')
    assert.equal(await p.locator('dialog[open],#metrics,#sidebar').count(), 0)
    assert.equal(await checked(), 'true')
    assert.equal(await p.locator('.row.protected .switch').count(), 0)
    const checkFrame = async () => {
      const actions = () =>
        p.evaluate(() =>
          window.calls.filter((c) => c.cmd === 'drag' || c.cmd === 'maximize').map((c) => c.cmd),
        )
      const before = await actions()
      const header = await p.locator('header').boundingBox()
      const x = header.x + header.width / 2
      const y = header.y + header.height / 2
      await p.mouse.click(x, y)
      await p.mouse.dblclick(x, y)
      await p.mouse.dblclick(x, 8)
      await p.mouse.move(x, y)
      await p.mouse.down()
      await p.mouse.move(x + 50, y + 20, { steps: 10 })
      await p.mouse.up()
      await p.mouse.move(x, y)
      await p.mouse.down({ button: 'right' })
      await p.mouse.move(x + 50, y + 20, { steps: 5 })
      await p.mouse.up({ button: 'right' })
      for (const button of ['about', 'exit', 'scan', 'settings', 'minimize']) {
        const r = await p.locator('[data-do="' + button + '"]').boundingBox()
        await p.mouse.move(r.x + r.width / 2, r.y + r.height / 2)
        await p.mouse.down()
        await p.mouse.move(x, y, { steps: 5 })
        await p.mouse.up()
      }
      assert.deepEqual(await actions(), [...before, 'maximize', 'maximize', 'drag'])
    }
    await checkFrame()
    await capture('English')
    await click('[data-do=minimize]')
    assert.equal(await p.evaluate(() => window.calls.at(-1).cmd), 'minimize')
    await click('[data-do=settings]')
    await capture('Settings')
    for (const theme of ['p5', 'p4', 'p3', 'fata', 'runs']) {
      await click('[data-theme-choice=' + theme + ']')
      assert.equal(await p.getAttribute('html', 'data-theme'), theme)
      await done()
      await click('[data-do=dismiss]')
      if (theme !== 'runs') {
        await p.waitForSelector('#home nav')
        await p.waitForTimeout(710)
        await capture('theme-' + theme)
        const before = await p.evaluate(() => window.calls.filter((c) => c.cmd === 'scan').length)
        for (const key of [
          'running',
          'tasks',
          'services',
          'drivers',
          'settings',
          'exit',
          'logon',
        ]) {
          await p.hover('[data-route=' + key + ']')
          assert.equal(await p.getAttribute('#art', 'data-scene'), theme + '-' + key)
        }
        assert.equal(
          await p.evaluate(() => window.calls.filter((c) => c.cmd === 'scan').length),
          before,
        )
        await p.keyboard.press('ArrowDown')
        assert.equal(await p.getAttribute('#home .picked', 'data-route'), 'running')
        await p.keyboard.press('Enter')
        await done()
        assert.equal(await p.textContent('#choose span'), 'Running apps')
        await p.keyboard.press('Escape')
        await click('[data-route=logon]')
        await done()
        await p.waitForTimeout(350)
        await capture('list-' + theme)
        for (const key of ['running', 'tasks', 'services', 'drivers', 'logon']) {
          await click('.strip [data-kind=' + key + ']')
          await done()
          assert.equal(await p.getAttribute('#art', 'data-scene'), theme + '-' + key)
          if (process.env.RUNS_ART_TEST) {
            await p.waitForSelector('#art .current-scene[data-route-art="' + key + '"] img.visible')
            if (['p3', 'p5'].includes(theme)) {
              const image = p.locator('#art .current-scene img')
              assert.equal(await image.getAttribute('data-picture'), theme + '-' + key)
              assert.equal(await image.evaluate((el) => el.naturalWidth), 1920)
            }
          }
        }
        await p.keyboard.press('Escape')
      }
      await click('[data-do=settings]')
      assert.equal(
        await p.getAttribute('[data-theme-choice=' + theme + ']', 'aria-pressed'),
        'true',
      )
    }
    await click('[data-do=dismiss]')
    await search.fill('rob')
    assert.equal(await p.locator('.row').count(), 1)
    await roblox.click()
    await done()
    assert.equal(await checked(), 'false')
    assert.equal(await p.textContent('.status'), 'Disabled')
    assert.equal(await search.inputValue(), 'rob')
    assert.equal(await updates(), 1)
    assert.equal(await p.locator('dialog[open]').count(), 0)
    await capture('Roblox')
    await click('[data-do=scan]')
    await done()
    assert.equal(await checked(), 'false')
    async function dragSwitch(right) {
      const box = await roblox.locator('.track').boundingBox()
      const x = box.x + (right ? 11 : 34),
        y = box.y + 12
      await p.mouse.move(x, y)
      await p.mouse.down()
      await p.mouse.move(x + (right ? 22 : -22), y, { steps: 6 })
      await p.mouse.up()
      await done()
    }
    await dragSwitch(true)
    assert.equal(await checked(), 'true')
    await dragSwitch(false)
    assert.equal(await checked(), 'false')
    assert.equal(await updates(), 3)
    await roblox.press('Space')
    await done()
    assert.equal(await checked(), 'true')
    await p.evaluate(() => (window.nextError = 'blocked'))
    await roblox.click()
    await done()
    assert.equal(await checked(), 'true')
    assert.ok((await p.textContent('#toast')).includes('Windows'))
    await p.evaluate(() => document.querySelector('#toast').classList.remove('show'))
    await switchLanguage()
    await done()
    assert.equal(await p.getAttribute('html', 'dir'), 'rtl')
    assert.equal(await search.inputValue(), 'rob')
    await roblox.click()
    await done()
    assert.equal(await checked(), 'false')
    assert.equal(await p.textContent('.status'), 'معطّل')
    await click('[data-do=clear]')
    await checkFrame()
    await capture('Arabic')
    await click('[data-do=settings]')
    await capture('Settings-Arabic')
    await click('[data-do=dismiss]')
    await switchLanguage()
    await done()
    const before = await updates()
    await click('.protected .locked')
    await click('.readonly .locked')
    assert.equal(await updates(), before)
    await p.evaluate(() => (window.delay = 200))
    await p.getByRole('switch', { name: 'Spotify' }).click()
    await p.getByRole('switch', { name: 'Steam' }).click()
    await done()
    assert.equal(await updates(), before + 2)
    assert.equal(
      await p.getByRole('switch', { name: 'Spotify' }).getAttribute('aria-checked'),
      'true',
    )
    assert.equal(
      await p.getByRole('switch', { name: 'Steam' }).getAttribute('aria-checked'),
      'false',
    )
    await p.evaluate(() => (window.delay = 15))
    await section('running')
    await search.fill('rob')
    await click('.close-window')
    await done()
    assert.equal(await p.evaluate(() => window.calls.at(-1).desired), 'close')
    await section('drivers')
    assert.equal(await p.locator('.row').count(), 118)
    assert.equal(await p.locator('.switch').count(), 0)
    await section('tasks')
    assert.equal(await p.locator('#list script').count(), 0)
    assert.ok((await p.textContent('#list')).includes('<script>'))
    await section('services')
    assert.equal(await p.locator('.switch').count(), 0)
    await section('logon')
    const issues = []
    for (const [width, height] of [
      [1680, 900],
      [890, 710],
      [524, 410],
      [400, 590],
    ]) {
      await p.setViewportSize({ width, height })
      for (let i = 0; i < 2; i++) {
        await switchLanguage()
        await done()
        const overflow = await p.evaluate(() =>
          [...document.querySelectorAll('header,#bar,.row,.identity,.switch,.status,main,body')]
            .filter((n) => n.scrollWidth > n.clientWidth + 2 || n.scrollHeight > n.clientHeight + 2)
            .map((n) => [
              n.className,
              n.clientWidth,
              n.scrollWidth,
              n.clientHeight,
              n.scrollHeight,
            ]),
        )
        if (overflow.length) issues.push([width, height, i, overflow])
      }
    }
    await click('[data-do=about]')
    assert.equal(await p.locator('#release').count(), 0)
    await click('[data-do=dismiss]')
    await p.goto('about:blank')
    await p.evaluate(mock)
    await p.setContent(
      html
        .replace('"updates":false', '"updates":true')
        .replace('"showNotes":true', '"showNotes":false'),
    )
    await p.waitForSelector('.row')
    await done()
    assert.equal(await seen(), 0)
    assert.equal(await p.locator('dialog[open]').count(), 0)
    const checks = () =>
      p.evaluate(() => window.calls.filter((c) => c.cmd === 'checkRelease').length)
    assert.equal(await checks(), 1)
    await click('[data-do=about]')
    await p.waitForFunction(() =>
      document.querySelector('#release [role=status]').textContent.includes('up to date'),
    )
    await p.evaluate(() => {
      window.resultStatus = 'invalidRelease'
    })
    await click('[data-do=checkRelease]')
    await p.waitForFunction(() =>
      document.querySelector('#release [role=status]').textContent.includes('verification failed'),
    )
    await click('[data-do=dismiss]')
    await switchLanguage()
    await done()
    assert.equal(await checks(), 2)
    await click('[data-do=about]')
    assert.ok((await p.textContent('#release')).includes('تعذّر التحقق'))
    assert.ok(
      await p.evaluate(
        () =>
          document.querySelector('dialog').scrollWidth <=
          document.querySelector('dialog').clientWidth + 1,
      ),
    )
    await p.evaluate(() => {
      window.resultStatus = 'installedRelease'
    })
    await click('[data-do=checkRelease]')
    await p.waitForFunction(() =>
      document.querySelector('#release [role=status]').textContent.includes('1.2.11'),
    )
    assert.equal(await p.locator('[data-do=checkRelease]').isVisible(), false)
    assert.equal(await checks(), 3)
    await click('[data-do=dismiss]')
    await click('[data-do=about]')
    await click('[data-do=patchNotes]')
    assert.equal(await p.getAttribute('dialog', 'lang'), 'ar')
    for (const [width, height] of [
      [524, 410],
      [400, 590],
      [890, 710],
    ]) {
      await p.setViewportSize({ width, height })
      for (let i = 0; i < 2; i++) {
        await click('[data-do=patchLanguage]')
        assert.ok(await p.evaluate(() => dialog.scrollWidth <= dialog.clientWidth + 1))
      }
    }
    await click('[data-do=dismiss]')
    assert.equal(await seen(), 0)
    assert.deepEqual(errors, [])
    assert.deepEqual(issues, [])
    await click('[data-do=exit]')
    assert.equal(await p.evaluate(() => window.calls.at(-1).cmd), 'exit')
    await p.goto('about:blank')
    await p.evaluate(mock)
    await p.evaluate(() => {
      window.resultStatus = 'unavailableRelease'
    })
    await p.setContent(
      html
        .replace('"updates":false', '"updates":true')
        .replace('"showNotes":true', '"showNotes":false'),
    )
    await p.waitForFunction(() => releaseStatus.status === 'unavailableRelease')
    await p.evaluate(() => {
      window.resultStatus = 'availableRelease'
      window.dispatchEvent(new Event('online'))
    })
    await p.waitForSelector('dialog.upgrade[open]')
    assert.equal(await checks(), 2)
    assert.equal(
      await p.evaluate(() => window.calls.filter((c) => c.cmd === 'installRelease').length),
      0,
    )
    const downloads = () =>
      p.evaluate(() => window.calls.filter((c) => c.cmd === 'installRelease').length)
    for (const lang of ['en', 'ar']) {
      await p.goto('about:blank')
      await p.evaluate(mock, lang)
      await p.evaluate(() => {
        window.resultStatus = 'availableRelease'
        window.testVersion = '1.5.2'
      })
      let doc = html
        .replace('"updates":false', '"updates":true')
        .replace('<html lang="en"', '<html lang="' + lang + '"')
      if (lang === 'en') doc = doc.replace('"showNotes":true', '"showNotes":false')
      await p.setContent(doc)
      if (lang === 'ar') {
        await p.waitForSelector('dialog.patch[open]')
        await p.waitForFunction(() => releaseStatus.status === 'availableRelease')
        await click('[data-do=gotIt]')
      }
      await p.waitForSelector('dialog.upgrade[open]')
      assert.equal(await downloads(), 0)
      assert.equal(await p.getAttribute('dialog', 'lang'), lang)
      await capture('Update-' + lang)
      if (lang === 'en') {
        await click('[data-do=installRelease]')
        await p.waitForSelector('[data-do=restartRelease]')
        assert.equal(await downloads(), 1)
        await click('[data-do=restartRelease]')
        continue
      }
      await click('dialog [data-do=dismiss]')
      assert.equal(await downloads(), 0)
      await p.evaluate(() => window.resumeUpdates())
      await p.waitForSelector('dialog.upgrade[open]')
      assert.equal(await downloads(), 0)
      await click('dialog [data-do=dismiss]')
      await capture('UpdateButton-' + lang)
      await p.evaluate(() => {
        window.installResult = 'invalidRelease'
      })
      await click('header [data-do=updateNow]')
      await p.waitForSelector('dialog.upgrade [data-do=checkRelease]')
      assert.equal(await downloads(), 1)
      await p.evaluate(() => {
        window.installResult = 'installedRelease'
      })
      await click('dialog.upgrade [data-do=checkRelease]')
      await p.waitForSelector('[data-do=restartRelease]')
      assert.equal(await downloads(), 2)
      assert.equal(
        await p.evaluate(() => window.calls.filter((c) => c.cmd === 'installRelease').at(-1).id),
        '1.5.2',
      )
      await click('[data-do=restartRelease]')
      assert.equal(await p.evaluate(() => window.calls.at(-1).cmd), 'restartRelease')
    }
    assert.deepEqual(errors, [])
    console.log(
      'Header drag, double-click, control isolation, switches, keyboard, search, rescan, failed write, fast toggles, close, language, safety, patch notes, version history, language isolation and sizing checks passed',
    )
  } finally {
    await browser.close()
  }
}
main().catch((err) => {
  console.error(err)
  process.exitCode = 1
})
