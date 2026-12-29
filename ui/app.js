const $ = (selector) => document.querySelector(selector)
const esc = (v) =>
  String(v ?? '').replace(
    /[&<>"']/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c],
  )
const bi = (v) => `<bdi dir="auto">${esc(v)}</bdi>`
const icon = (name, size = 18, cls = '') =>
  `<svg class="ico ${cls}" width="${size}" height="${size}" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" fill="none" aria-hidden="true">${paths[name]}</svg>`
const brandColors = {
  discord: '#6572ff',
  roblox: '#f0f2ff',
  steam: '#388edd',
  spotify: '#1ed760',
  telegram: '#38adf7',
  slack: '#f4f2fd',
  zoom: '#438dff',
  battlenet: '#179dff',
  dropbox: '#478bff',
  epicgames: '#f1f3fc',
  riotgames: '#ff4857',
  ubisoft: '#b4b6fa',
  whatsapp: '#32d86d',
  adobecreativecloud: '#fb4460',
  obsstudio: '#eee',
  signal: '#559fee',
  brave: '#ff7542',
  vivaldi: '#f0545a',
  logitechg: '#39bffa',
  razer: '#6df323',
  vlc: '#ffa233',
  googledrive: '#39b974',
  opera: '#ff5056',
  twitch: '#9865ff',
  notion: '#eee',
  ea: '#fb544a',
  nvidia: '#85c91b',
  firefox: '#fe7631',
  googlechrome: '#68a9ff',
  google: '#659bff',
  intel: '#209ef2',
  amd: '#f45555',
  obsidian: '#a280ff',
  figma: '#d199ff',
}
const custom = {
  roblox:
    '<path d="M18.926 23.998 0 18.892 5.075.002 24 5.108ZM15.348 10.09l-5.282-1.453-1.414 5.273 5.282 1.453z"/>',
  onedrive:
    '<path fill="#1754a1" d="M9 12a7 7 0 1 1 13-2l-1 6z"/><circle cx="8" cy="13" r="6.5" fill="#1975d9"/><path d="M8 19.5C1 19.5-.5 12 4 10l12 3 7 5q-1 1.5-4 1.5" fill="#1aabe8"/><path fill="#59cfff" d="M13 14c1-7 13-6 11 2l-1 2z"/>',
  windows: '<path fill="#37a3ff" d="M2 2h9v9H2zm11 0h9v9h-9zM2 13h9v9H2zm11 0h9v9h-9z"/>',
  security:
    '<path fill="#1b76e6" d="M12 1l10 3v7c0 5-5 10-10 12C7 21 2 16 2 11V4z"/><path fill="#56bdff" d="M12 1L2 4v7h10v12c5-2 10-7 10-12H12Z"/>',
  teams:
    '<circle fill="#999afa" cx="18" cy="6" r="3"/><rect x="12" y="10" width="11" height="9" rx="4" fill="#615bce"/><circle cx="12" cy="5" r="4" fill="#a49dfa"/><rect x="6" y="10" width="12" height="12" rx="5" fill="#827ce3"/><rect x="1" y="6" width="12" height="13" rx="2" fill="#504bb4"/><path stroke="white" stroke-width="1.8" d="M4 10h6m-3 0v6"/>',
  chrome:
    '<circle cx="12" cy="12" r="11" fill="#ea4b40"/><path fill="#31ac61" d="M2.5 6.5 8 16h8l-4 7A11 11 0 0 1 2.5 6.5"/><path fill="#ffcd43" d="M12 23 18 12 12 7h10A11 11 0 0 1 12 23"/><circle fill="#458af0" stroke="white" stroke-width="1.4" cx="12" cy="12" r="5"/>',
  steam:
    '<circle cx="12" cy="12" r="11.8" fill="#19679e"/><path fill="#112c52" d="M.5 12a11.5 11.5 0 0 1 23 0Z"/><g fill="none" stroke="white"><circle cx="15.5" cy="8.6" r="4" stroke-width="1.6"/><circle cx="15.5" cy="8.6" r="2"/><circle cx="8.6" cy="15.8" r="3"/><path d="m.5 12 8.5 4m.5-2 3.4-4m-2.1 5.4 4-3" stroke-width="2.5"/></g>',
}

function appIcon(e) {
  const label = (e.app || e.name || '').toLowerCase().replace(/[^a-z0-9]/g, '')
  let mark = Object.keys(brandColors).find((k) => label.startsWith(k))
  if (label.includes('onedrive')) mark = 'onedrive'
  else if (e.reason === 'security' && /securityhealth|defender|windowssecurity|msmpeng/.test(label))
    mark = 'security'
  else if (label.includes('teams')) mark = 'teams'
  else if (label.includes('chrome')) mark = 'chrome'
  else if (label.startsWith('windows')) mark = 'windows'
  const svg = custom[mark] || brands[mark]
  if (svg)
    return `<span class="appicon brand ${mark}" style="--brand:${brandColors[mark] || '#579ef9'}"><svg viewBox="0 0 24 24" width="30" height="30" fill="currentColor">${svg}</svg></span>`
  const glyph =
    {
      security: 'shield-check',
      network: 'wifi',
      driver: 'cpu',
      rpc: 'network',
      events: 'file-text',
      updates: 'refresh-cw',
      devices: 'hard-drive',
      windowsTask: 'calendar-clock',
      core: 'boxes',
      schedule: 'calendar-clock',
    }[e.reason] ||
    {
      running: 'app-window',
      logon: 'app-window',
      services: 'cog',
      tasks: 'calendar-clock',
      drivers: 'cpu',
    }[e.kind] ||
    'app-window'
  return `<span class="appicon generic ${glyph}">${icon(glyph, 21)}</span>`
}

const sources = [
  [
    'Critical system services',
    'https://learn.microsoft.com/en-us/windows/win32/rstmgr/critical-system-services',
  ],
  [
    'Configure startup applications',
    'https://support.microsoft.com/en-us/windows/experience/startup-boot/configure-startup-applications-in-windows',
  ],
  [
    'Run and RunOnce',
    'https://learn.microsoft.com/en-us/windows/win32/setupapi/run-and-runonce-registry-keys',
  ],
  [
    'Microsoft Defender services',
    'https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-service-startup-problems',
  ],
  [
    'Driver load order',
    'https://learn.microsoft.com/en-us/windows-hardware/drivers/install/specifying-driver-load-order',
  ],
  [
    'Windows service dependencies (Windows Server)',
    'https://learn.microsoft.com/en-us/windows-server/security/windows-services/security-guidelines-for-disabling-system-services-in-windows-server',
  ],
]

const sections = {
  logon: 'log-in',
  running: 'activity',
  tasks: 'calendar-clock',
  services: 'settings',
  drivers: 'cpu',
}
const dialog = $('dialog')
const list = $('#list')
const commands = []
let model = { section: 'logon', language: document.documentElement.lang, entries: [], issues: [] }
let active = null,
  loadError = false,
  timeout
const pending = new Map()
const t = (k, language = model.language) => strings[k]?.[language === 'ar' ? 1 : 0] ?? k
const reason = (e) => reasons[e.reason]?.[model.language === 'ar' ? 1 : 0] ?? t('readonly')
const selected = () => (active?.cmd === 'scan' ? active.id : model.section)
const describe = (e) => e.sub || e.path?.split('\\').pop() || e.key || ''
const title = (e) =>
  [e.name, e.key, e.path, e.location]
    .filter(Boolean)
    .filter((v, i, a) => a.indexOf(v) === i)
    .join('\n')

__NAVIGATION__
function header() {
  const ar = model.language === 'ar'
  document.documentElement.lang = model.language
  document.documentElement.dir = ar ? 'rtl' : 'ltr'
  $('header').innerHTML =
    `<button data-do="about" class="brand" dir="ltr" title="${t('about')}">${logomark}runs</button>
 <div class="actions">
 ${build.updates ? `<button class="language update-button" data-do="updateNow"></button>` : ''}
 <button class="tool back-home" data-do="home" title="${t('menuLabel')}" aria-label="${t('menuLabel')}">${icon(ar ? 'chevron-right' : 'chevron-left', 20)}</button>
 <button class="tool" data-do="settings" title="${t('settings')}" aria-label="${t('settings')}">${icon('settings', 18)}</button>
 <button class="tool" data-do="scan" title="${t('refresh')} (F5)" aria-label="${t('refresh')}">${icon('refresh-cw', 18)}</button>
 <button class="tool minimize" data-do="minimize" title="${t('minimize')}" aria-label="${t('minimize')}">${icon('minus', 20)}</button>
 <button class="tool exit" data-do="exit" title="${t('exit')} (Esc)" aria-label="${t('exit')}">${icon('x', 21)}</button>
 </div>`
  paintRelease()
}

function toolbar(value = '') {
  if (!inMenu() && $('#art').dataset.scene) {
    scene(selected())
    if (themed()) cursor = homeKeys.indexOf(selected())
  }
  $('#bar').innerHTML = `${sectionStrip()}<div class="category">
 <button id="choose" data-do="choose" aria-expanded="false" aria-controls="menu">${icon(sections[selected()], 18)}<span>${t(selected())}</span>${icon('chevron-down', 16)}</button>
 <div id="menu" hidden>${Object.entries(sections)
   .map(
     ([k, glyph]) =>
       `<button class="${k === selected() ? 'current' : ''}" data-kind="${k}">${icon(glyph, 17)}${t(k)}${k === selected() ? icon('check', 15) : ''}</button>`,
   )
   .join('')}</div>
 </div>
 <div class="search">${icon('search', 18)}<input aria-label="${t('search')}" dir="auto" placeholder="${t('search')}" value="${esc(value)}" maxlength="160" spellcheck="false" autocomplete="off"><kbd ${value ? 'hidden' : ''}>Ctrl K</kbd><button data-do="clear" aria-label="${t('clear')}" ${value ? '' : 'hidden'}>${icon('x', 16)}</button></div>`
}

function controls(e) {
  if (e.access === 'editable') {
    const saving = pending.has(e.id)
    const state = pending.get(e.id) ?? e.state
    const on = state === 'enabled'
    return `<button type="button" role="switch" class="switch" data-toggle="${esc(e.id)}" aria-label="${esc(e.name)}" aria-checked="${on}" aria-busy="${saving}" aria-disabled="${saving}" title="${t(on ? 'disable' : 'enable')}">
  <span class="status">${saving ? icon('loader-circle', 13, 'spin') : ''}${stateLabel(state)}</span>
  <span class="track" dir="ltr"><span></span></span>
  </button>`
  }
  if (e.access === 'closable') {
    return `<button class="close-window" data-close="${esc(e.id)}" title="${t('closeHint')}" ${pending.has(e.id) ? 'disabled' : ''}>${t('close')}</button>`
  }
  const protectedItem = e.access === 'protected'
  const label = protectedItem ? 'protected' : 'readonly'
  return `<button class="locked ${label}" data-reason="${esc(e.id)}" title="${esc(reason(e))}" aria-label="${t(label)} · ${esc(reason(e))}"><span>${stateLabel(e.state)}</span>${icon(protectedItem ? 'lock-keyhole' : 'eye', 17)}</button>`
}

function stateLabel(value) {
  return esc(t(value === 'running' ? 'runningState' : value))
}

function row(e) {
  const sub = describe(e)
  return `<div class="row ${e.access}" data-row="${esc(e.id)}">
 <div class="identity" title="${esc(title(e))}">${appIcon(e)}
 <div class="name"><strong>${bi(e.name)}</strong>${sub && sub !== e.name ? `<span>${bi(sub)}</span>` : ''}</div>
 </div>
 ${controls(e)}
 </div>`
}

function paint(reset = false) {
  const top = reset ? 0 : list.scrollTop
  const focus = document.activeElement?.dataset?.toggle
  const input = $('input')
  $('.search kbd').hidden = !!input.value
  $('.search button').hidden = !input.value
  const scanning = active?.cmd === 'scan'
  const issue = $('#warning')
  const warning = model.issues.includes('storage')
    ? 'storage'
    : model.issues.length
      ? 'partial'
      : ''
  issue.hidden = scanning || !warning
  issue.textContent = t(warning)
  $('[data-do="scan"] svg').classList.toggle('spin', scanning)
  if (loadError || scanning) {
    list.innerHTML = `<div class="empty">${icon(loadError ? 'circle-alert' : 'loader-circle', 25, loadError ? '' : 'spin')}${t(loadError ? 'offline' : 'scanning')}</div>`
    return
  }
  const q = input.value.trim().toLowerCase()
  const entries = model.entries.filter(
    (e) => !q || [e.name, e.app, e.sub, e.key, e.path].some((x) => x?.toLowerCase().includes(q)),
  )
  list.innerHTML = entries.length
    ? entries.map(row).join('')
    : `<div class="empty">${icon('scan-search', 26)}${t(q ? 'nothing' : 'empty')}</div>`
  list.scrollTop = top
  if (focus)
    list.querySelector(`[data-toggle="${CSS.escape(focus)}"]`)?.focus({ preventScroll: true })
}

function show(text) {
  clearTimeout(timeout)
  const toast = $('#toast')
  toast.textContent = text
  toast.classList.add('show')
  timeout = setTimeout(() => toast.classList.remove('show'), 5200)
}

function send(cmd, id = '', desired = '') {
  if (cmd === 'update') {
    if (pending.has(id) || active?.cmd === 'scan') return
    pending.set(id, desired)
  }
  commands.push({ cmd, id, desired })
  drain()
}

function drain() {
  if (!active && commands.length) {
    active = commands.shift()
    if (active.cmd === 'scan') {
      loadError = false
      toolbar(active.id === model.section ? $('input').value : '')
      list.scrollTop = 0
    }
    const call = active
    const fail = () => {
      if (active !== call) return
      loadError = call.cmd === 'scan'
      pending.clear()
      commands.length = 0
      active = null
      paint()
      show(t('offline'))
    }
    if (typeof window.runsRequest !== 'function') {
      fail()
      return
    }
    window
      .runsRequest(token, call.cmd, call.id, call.desired)
      .then((accepted) => {
        if (!accepted) fail()
      })
      .catch(fail)
  }
  paint()
}

window.receive = (data) => {
  const last = active
  if (last?.cmd === 'update') pending.delete(last.id)
  active = null
  const query = $('input').value
  const changedLanguage = model.language !== data.language
  const issues = data.issues || []
  const rank = (e) =>
    e.access === 'editable' || e.access === 'closable' ? 0 : e.access === 'protected' ? 2 : 1
  const entries = (data.entries || []).map((e) =>
    issues.includes('storage') && e.access === 'editable'
      ? { ...e, access: 'readonly', reason: 'storage' }
      : e,
  )
  entries.sort(
    (a, b) =>
      rank(a) - rank(b) ||
      a.name.localeCompare(b.name, data.language, { numeric: true, sensitivity: 'base' }),
  )
  model = { ...data, entries, issues }
  if (changedLanguage) {
    header()
    toolbar(query)
    if (inMenu()) drawHome()
    if (dialog.open && dialog.classList.contains('preferences')) settings()
  }
  if (last?.cmd === 'theme' && !commands.some((c) => c.cmd === 'theme'))
    applyTheme(data.theme || 'runs')
  if (data.result && data.result !== 'changed') show(t(data.result))
  if (
    data.result === 'changed' &&
    last &&
    !entries.some((e) => e.id === last.id && e.state === last.desired)
  )
    show(t('check'))
  drain()
}

function closeMenu() {
  $('#menu').hidden = true
  $('#choose').setAttribute('aria-expanded', 'false')
}

let releaseStatus = { status: 'checkingRelease', version: '' }

function releaseText() {
  return t(releaseStatus.status).replace('{version}', releaseStatus.version)
}

function paintRelease() {
  const quick = $('[data-do=updateNow]')
  if (quick) {
    const state = releaseStatus.status
    const ready = state === 'installedRelease'
    quick.disabled = ['checkingRelease', 'downloadingRelease'].includes(state)
    const label = ready
      ? 'restartRelease'
      : state === 'checkingRelease'
        ? 'checkingShort'
        : state === 'downloadingRelease'
          ? 'updatingTitle'
          : 'checkRelease'
    quick.title = t(ready ? 'restartRelease' : 'updateHint')
    quick.innerHTML = icon(ready ? 'check' : 'refresh-cw', 15) + '<span>' + t(label) + '</span>'
    quick.querySelector('svg').classList.toggle('spin', quick.disabled)
  }
  const area = $('#release')
  if (!area) return
  area.querySelector('[role=status]').textContent = releaseText()
  const check = area.querySelector('button')
  check.disabled = ['checkingRelease', 'downloadingRelease'].includes(releaseStatus.status)
  check.hidden = releaseStatus.status === 'installedRelease'
  check.querySelector('svg').classList.toggle('spin', check.disabled)
}

let offerPending = false
let manualUpdate = false
let retryTimer
let retryAvailable = true
let lastReleaseCheck = 0
window.resumeUpdates = () => {
  if (!build.updates || offerPending || (dialog.classList.contains('upgrade') && dialog.open))
    return
  if (releaseStatus.status === 'availableRelease') {
    offerPending = true
    promptRelease()
    return
  }
  if (releaseStatus.status === 'checkingRelease' || Date.now() - lastReleaseCheck < 30000) return
  checkRelease()
}
window.addEventListener('online', () => {
  if (releaseStatus.status === 'unavailableRelease' && !dialog.open) checkRelease()
})

function promptRelease() {
  if (dialog.open && !dialog.classList.contains('upgrade') && !dialog.querySelector('#release'))
    return
  offerPending = false
  const { status, version } = releaseStatus
  const available = status === 'availableRelease'
  const ready = status === 'installedRelease'
  const working = status === 'downloadingRelease'
  const action = available ? 'installRelease' : ready ? 'restartRelease' : 'checkRelease'
  const title = available
    ? 'updateTitle'
    : ready
      ? 'updateReady'
      : working
        ? 'updatingTitle'
        : 'updateFailed'
  dialog.className = 'upgrade'
  dialog.lang = model.language
  dialog.dir = root.dir
  dialog.removeAttribute('aria-label')
  dialog.setAttribute('aria-labelledby', 'upgrade-title')
  dialog.setAttribute('aria-describedby', 'upgrade-message')
  dialog.innerHTML = `<div class="upgrade-mark">${icon(ready ? 'check' : 'refresh-cw', 24)}</div>
 <strong id="upgrade-title">${t(title)}</strong>
 ${version ? `<div class="edition" dir="ltr">runs v${esc(build.version)} → <b>v${esc(version)}</b></div>` : ''}
 <p id="upgrade-message" role="status">${esc(releaseText())}</p>
 <div class="upgrade-actions">
 <button data-do="dismiss">${t(working ? 'hideUpdate' : 'laterRelease')}</button>
 ${working ? '' : `<button class="primary" data-do="${action}">${t(action)}</button>`}
 </div>`
  if (!dialog.open) dialog.showModal()
  dialog.querySelector('[data-do=dismiss]').focus()
}

dialog.addEventListener('close', () => {
  if (!dialog.open) dialog.removeAttribute('aria-describedby')
  if (offerPending) promptRelease()
})

async function installRelease() {
  if (releaseStatus.status !== 'availableRelease') return
  const version = releaseStatus.version
  releaseStatus = { status: 'downloadingRelease', version }
  paintRelease()
  promptRelease()
  try {
    if (await window.runsRequest(token, 'installRelease', version, '')) return
  } catch {}
  window.receiveRelease({ status: 'unavailableRelease', version: '' })
}

window.receiveRelease = (result) => {
  const manual = manualUpdate
  manualUpdate = false
  const installing = releaseStatus.status === 'downloadingRelease'
  releaseStatus = result
  paintRelease()
  if (!manual && !installing && result.status === 'unavailableRelease' && retryAvailable) {
    retryAvailable = false
    retryTimer = setTimeout(() => {
      if (releaseStatus.status === 'unavailableRelease') checkRelease()
    }, 60000)
  }
  if (manual && result.status === 'availableRelease') {
    installRelease()
    return
  }
  if (manual && !dialog.open && result.status !== 'installedRelease') show(releaseText())
  if (result.status === 'availableRelease' || installing) {
    offerPending = true
    promptRelease()
  } else if (dialog.open && dialog.classList.contains('upgrade')) {
    if (result.status === 'currentRelease') {
      dialog.close()
      show(releaseText())
    } else promptRelease()
  }
}

async function checkRelease(manual = false) {
  if (!build.updates || ['installedRelease', 'downloadingRelease'].includes(releaseStatus.status))
    return
  if (dialog.open && dialog.classList.contains('upgrade')) {
    dialog.querySelector('p').textContent = t('checkingRelease')
    dialog.querySelector('[data-do=checkRelease]').disabled = true
  }
  clearTimeout(retryTimer)
  lastReleaseCheck = Date.now()
  manualUpdate = manual
  releaseStatus = { status: 'checkingRelease', version: '' }
  paintRelease()
  try {
    if (await window.runsRequest(token, 'checkRelease', '', '')) return
  } catch {}
  window.receiveRelease({ status: 'unavailableRelease', version: '' })
}

function patchNotes(language = model.language, version = build.version) {
  const edition = build.notes.find((n) => n.version === version) || build.notes[0]
  const ar = language === 'ar'
  const label = (k) => t(k, language)
  const previousFocus = dialog.open ? document.activeElement?.dataset.do : null
  dialog.className = 'patch'
  dialog.removeAttribute('aria-label')
  dialog.setAttribute('aria-labelledby', 'patch-title')
  dialog.lang = language
  dialog.dir = ar ? 'rtl' : 'ltr'
  dialog.innerHTML = `<div class="patch-top">
 <div class="patch-art">${patchArt}</div>
 <label class="version-picker" dir="ltr">v${esc(edition.version)} ${icon('chevron-down', 14)}
 <select aria-label="${label('selectVersion')}" data-do="pickVersion">${build.notes.map((n) => `<option value="${esc(n.version)}" ${n === edition ? 'selected' : ''}>v${esc(n.version)}</option>`).join('')}</select></label>
 <h1 id="patch-title">${label('whatsNew')}</h1>
 <button class="tool" data-do="dismiss" aria-label="${label('dismiss')}">${icon('x', 18)}</button>
 </div>
 <ul class="patch-list">${edition.items.map((item) => `<li><span>${icon(item.icon, 19)}</span><div><strong>${esc(item[language].title)}</strong><p>${esc(item[language].body)}</p></div></li>`).join('')}</ul>
 <div class="patch-bottom">
 <button data-do="patchLanguage" lang="${ar ? 'en' : 'ar'}">${icon('languages', 17)}${ar ? 'English' : 'العربية'}</button>
 <button data-do="gotIt" autofocus>${label('gotIt')}</button>
 </div>`
  if (!dialog.open) dialog.showModal()
  const focus = ['pickVersion', 'patchLanguage'].includes(previousFocus) ? previousFocus : 'gotIt'
  dialog.querySelector(`[data-do="${focus}"]`).focus({ preventScroll: true })
  dialog.scrollTop = 0
}

dialog.addEventListener('change', (e) => {
  if (e.target.dataset.do === 'pickVersion') patchNotes(dialog.lang, e.target.value)
})

dialog.addEventListener('close', () => {
  if (dialog.classList.contains('patch') && releaseStatus.status === 'installedRelease')
    show(releaseText())
})

function about() {
  dialog.removeAttribute('aria-describedby')
  dialog.className = ''
  dialog.removeAttribute('aria-labelledby')
  dialog.setAttribute('aria-label', t('about'))
  dialog.lang = model.language
  dialog.dir = document.documentElement.dir
  dialog.innerHTML = `<div class="dialoghead"><strong dir="ltr">runs ${esc(build.version)}</strong><button class="tool" data-do="dismiss" aria-label="${t('dismiss')}">${icon('x')}</button></div>
 ${build.updates ? `<section id="release"><p>${t('autoRelease')}</p><div><span role="status"></span><button data-do="checkRelease" class="language">${icon('refresh-cw', 15)}${t('checkRelease')}</button></div></section>` : ''}
 <button class="patch-open" data-do="patchNotes">${icon('file-text', 17)}${t('whatsNew')}${icon(model.language === 'ar' ? 'chevron-left' : 'chevron-right', 16)}</button>
 <p>${t('explain')}</p>
 <details><summary>${t('reference')}</summary>${sources.map(([label, url]) => `<p dir="ltr">${esc(label)}<br>${esc(url)}</p>`).join('')}</details>
 <details><summary>${t('licenses')}</summary><pre dir="ltr">${esc(notices)}</pre></details>`
  paintRelease()
  dialog.showModal()
}

function setSwitch(button, desired) {
  if (button.getAttribute('aria-disabled') === 'true') return
  const id = button.dataset.toggle
  const e = model.entries.find((x) => x.id === id)
  if (!e || e.access !== 'editable') return
  const next = desired || (e.state === 'enabled' ? 'disabled' : 'enabled')
  if (e.state !== next) send('update', id, next)
}

function windowAction(action) {
  if (typeof window.runsRequest === 'function') window.runsRequest(token, action, '', '')
}

function onHeader(event) {
  return (
    !dialog.open &&
    !event.target.closest('button, input, dialog') &&
    event.clientY >= 0 &&
    event.clientY < $('header').getBoundingClientRect().bottom
  )
}

let headerPress
document.addEventListener('pointerdown', (event) => {
  headerPress = null
  if (event.button !== 0 || !event.isPrimary || !onHeader(event)) return
  closeMenu()
  headerPress = { x: event.clientX, y: event.clientY, id: event.pointerId }
})
document.addEventListener('pointermove', (event) => {
  if (!headerPress || event.pointerId !== headerPress.id || !(event.buttons & 1)) return
  if (Math.hypot(event.clientX - headerPress.x, event.clientY - headerPress.y) < 3) return
  headerPress = null
  windowAction('drag')
})
for (const type of ['pointerup', 'pointercancel', 'blur']) {
  window.addEventListener(type, () => {
    headerPress = null
  })
}
document.addEventListener('dblclick', (event) => {
  if (event.button === 0 && onHeader(event)) windowAction('maximize')
})

document.addEventListener('click', (event) => {
  const b = event.target.closest('button')
  if (!event.target.closest('.category')) closeMenu()
  if (!b || b.disabled) return
  const d = b.dataset
  if (d.route) {
    goTo(d.route)
    return
  }
  if (d.themeChoice) {
    if (d.themeChoice !== document.documentElement.dataset.theme) {
      applyTheme(d.themeChoice)
      send('theme', d.themeChoice)
    }
    return
  }
  if (d.lang) {
    if (
      d.lang !== model.language ||
      active?.cmd === 'language' ||
      commands.some((c) => c.cmd === 'language')
    )
      send('language', d.lang)
    return
  }
  if (d.toggle) {
    if (dragged === b) {
      dragged = null
      return
    }
    setSwitch(b)
    return
  }
  if (d.close) {
    send('update', d.close, 'close')
    return
  }
  if (d.reason) {
    const e = model.entries.find((x) => x.id === d.reason)
    if (e) show(reason(e))
    return
  }
  if (d.kind) {
    closeMenu()
    if (d.kind !== model.section && !active) send('scan', d.kind)
    $(themed() ? '.strip [aria-current=page]' : '#choose').focus()
    return
  }
  switch (d.do) {
    case 'home':
      menuMode(true)
      break
    case 'choose':
      if (active) return
      $('#menu').hidden = !$('#menu').hidden
      b.setAttribute('aria-expanded', String(!$('#menu').hidden))
      break
    case 'scan':
      if (!active) send('scan', model.section)
      break
    case 'exit':
      windowAction('exit')
      break
    case 'installRelease':
      installRelease()
      break
    case 'restartRelease':
      if (releaseStatus.status === 'installedRelease')
        window.runsRequest(token, 'restartRelease', '', '').then((ok) => {
          if (!ok) show(t('restartBusy'))
        })
      break
    case 'updateNow':
      if (releaseStatus.status === 'installedRelease') promptRelease()
      else checkRelease(true)
      break
    case 'checkRelease':
      checkRelease(true)
      break
    case 'about':
      about()
      break
    case 'patchNotes':
      patchNotes()
      break
    case 'patchLanguage':
      patchNotes(dialog.lang === 'ar' ? 'en' : 'ar', dialog.querySelector('select').value)
      break
    case 'gotIt':
    case 'dismiss':
      dialog.close()
      break
    case 'settings':
      settings()
      break
    case 'minimize':
      windowAction('minimize')
      break
    case 'clear':
      $('input').value = ''
      $('input').focus()
      paint(true)
      break
  }
})

let drag, dragged
list.addEventListener('pointerdown', (event) => {
  const button = event.target.closest('.switch')
  if (!button || event.button !== 0 || pending.has(button.dataset.toggle)) return
  dragged = null
  drag = { button, x: event.clientX, pointer: event.pointerId }
  button.setPointerCapture(event.pointerId)
})
list.addEventListener('pointermove', (event) => {
  if (drag?.pointer !== event.pointerId) return
  const delta = event.clientX - drag.x
  const offset = drag.button.getAttribute('aria-checked') === 'true' ? 20 : 0
  drag.button.style.setProperty('--pos', Math.max(0, Math.min(20, offset + delta)) + 'px')
})
list.addEventListener('pointerup', (event) => {
  if (drag?.pointer !== event.pointerId) return
  const { button, x } = drag
  drag = null
  button.style.removeProperty('--pos')
  if (Math.abs(event.clientX - x) < 7) return
  dragged = button
  setSwitch(button, event.clientX > x ? 'enabled' : 'disabled')
  setTimeout(() => {
    if (dragged === button) dragged = null
  }, 300)
})
list.addEventListener('pointercancel', () => {
  drag?.button.style.removeProperty('--pos')
  drag = null
})
document.addEventListener('input', (e) => {
  if (e.target.matches('.search input')) paint(true)
})
document.addEventListener('keydown', (event) => {
  if (dialog.open) return
  if (menuKey(event)) return
  if (event.key === 'F5' || (event.ctrlKey && event.code === 'KeyR')) {
    event.preventDefault()
    if (!active) send('scan', model.section)
  } else if (event.ctrlKey && event.code === 'KeyK') {
    event.preventDefault()
    closeMenu()
    $('input').select()
  } else if (event.key === 'Escape') {
    if (!$('#menu').hidden) {
      closeMenu()
      $(themed() ? '.strip [aria-current=page]' : '#choose').focus()
    } else if ($('input').value) {
      $('input').value = ''
      paint(true)
    } else if (themed() && !inMenu()) {
      menuMode(true)
    } else if (!inMenu()) windowAction('exit')
  }
})
for (const event of ['drop', 'dragover', 'dragstart'])
  document.addEventListener(event, (e) => e.preventDefault())
header()
toolbar()
applyTheme(document.documentElement.dataset.theme)
send('scan', 'logon')
checkRelease()
if (build.showNotes) {
  patchNotes()
  send('notesSeen')
}
