const root = document.documentElement
const home = $('#home')
const homeKeys = [...Object.keys(sections), 'settings', 'exit']
let cursor = 0
const inMenu = () => root.classList.contains('at-home')
const themed = () => root.dataset.theme !== 'runs'
function chooseMenu(index, focus = false) {
  cursor = (index + homeKeys.length) % homeKeys.length
  home.querySelectorAll('[data-route]').forEach((b, i) => {
    b.classList.toggle('picked', cursor === i)
    b.tabIndex = cursor === i ? 0 : -1
    if (cursor === i && focus) b.focus({ preventScroll: true })
  })
  if (inMenu()) scene(homeKeys[cursor])
  $('#caption').textContent = t(homeKeys[cursor])
}
function shortLabels() {
  return model.language === 'ar'
    ? ['الدخول', 'التطبيقات', 'المهام', 'الخدمات', 'التعريفات', 'الإعدادات', 'خروج']
    : ['Logon', 'Apps', 'Tasks', 'Services', 'Drivers', 'Settings', 'Exit']
}
function sectionStrip() {
  if (!themed()) return ''
  return `<nav class="strip" aria-label="${t('menuLabel')}">${Object.keys(sections)
    .map(
      (key, i) =>
        `<button data-kind="${key}" aria-label="${t(key)}" aria-current="${key === selected() ? 'page' : 'false'}"><span>${shortLabels()[i]}</span></button>`,
    )
    .join('')}</nav>`
}
function drawHome() {
  const labels = shortLabels()
  const paper = root.dataset.theme === 'p5' && model.language === 'en'
  home.innerHTML = `<nav aria-label="${t('menuLabel')}">${homeKeys
    .map((key, i) => {
      const label = labels[i]
      const letters = paper
        ? Array.from(label)
            .map((s, j) => `<b style="--turn:${[4, -7, 2, -3, 6, -4][(j + i) % 6]}deg">${s}</b>`)
            .join('')
        : label
      return `<button aria-label="${t(key)}" data-route="${key}" style="--i:${i}"><span>${letters}</span></button>`
    })
    .join('')}</nav>
 <div class="controls"><strong id="caption"></strong><div><kbd>↑ ↓</kbd>${t('browse')} <kbd>Enter</kbd>${t('confirm')}</div></div>
 <div class="sparkles" aria-hidden="true">${Array.from({ length: 17 }, (_, i) => `<i style="left:${(i * 37) % 99}%;animation-delay:-${i * 0.83}s;animation-duration:${7 + (i % 5)}s"></i>`).join('')}</div>`
  chooseMenu(cursor)
}
function menuMode(value) {
  const on = value && themed()
  root.classList.toggle('at-home', on)
  home.hidden = !on
  if (!on) scene(selected())
  if (on) {
    drawHome()
    if (!dialog.open) chooseMenu(cursor, true)
  }
}
function goTo(key) {
  if (key === 'exit') {
    windowAction('exit')
    return
  }
  if (key === 'settings') {
    settings()
    return
  }
  if (!Object.hasOwn(sections, key)) return
  cursor = homeKeys.indexOf(key)
  menuMode(false)
  send('scan', key)
  $('.strip [aria-current=page]')?.focus({ preventScroll: true })
}
home.addEventListener('pointerover', (e) => {
  const b = e.target.closest('[data-route]')
  if (b) chooseMenu(homeKeys.indexOf(b.dataset.route))
})
home.addEventListener('focusin', (e) => {
  if (e.target.dataset.route) chooseMenu(homeKeys.indexOf(e.target.dataset.route))
})
function menuKey(e) {
  if (!inMenu()) return false
  const delta = { ArrowUp: -1, ArrowDown: 1, ArrowLeft: -1, ArrowRight: 1 }
  if (Object.hasOwn(delta, e.key)) chooseMenu(cursor + delta[e.key], true)
  else if (e.key === 'Enter' || e.key === ' ') {
    if (e.target.closest('header')) return false
    if (!e.repeat) goTo(homeKeys[cursor])
  } else if (e.ctrlKey && e.code === 'KeyK') {
    goTo(model.section)
    $('input').focus()
  } else return false
  e.preventDefault()
  return true
}

dialog.addEventListener('close', () => {
  if (inMenu() && dialog.classList.contains('preferences')) drawHome()
})
