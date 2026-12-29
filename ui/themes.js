const themeLabels = {
  runs: 'runs',
  p5: 'Persona 5',
  p4: 'Persona 4 Golden',
  p3: 'Persona 3 Reload',
  fata: 'The House in Fata Morgana',
}
const pictures = new Map()
const loadingArt = new Set()
function loadArt(id) {
  const src = pictures.get(id)
  if (src) {
    document.querySelectorAll(`[data-picture="${id}"]`).forEach((el) => {
      if (!el.hasAttribute('src')) el.src = src
    })
    return
  }
  if (loadingArt.has(id)) return
  loadingArt.add(id)
  window
    .runsRequest(token, 'art', id, '')
    .then((ok) => {
      if (!ok) loadingArt.delete(id)
    })
    .catch(() => loadingArt.delete(id))
}
window.receiveArt = (id, src) => {
  if (!loadingArt.delete(id) || !src) return
  pictures.set(id, src)
  loadArt(id)
}
function artwork(id, section = 'home') {
  const key = id + '-' + section
  return `<span aria-hidden="true" class="motif" data-art="${id}">${id === 'runs' ? '' : `<img alt="" data-picture="${key}">`}</span>`
}
function scene(section) {
  const id = root.dataset.theme
  const el = $('#art')
  const key = id + '-' + section
  if (el.dataset.scene === key) return
  el.dataset.scene = key
  el.innerHTML = artwork(id, section)
  if (!themed()) return
  const img = el.querySelector('img')
  img.onload = () => img.classList.add('visible')
  loadArt(key)
  if (section === 'home') {
    for (const name of Object.keys(sections)) loadArt(id + '-' + name)
  }
}
function applyTheme(id) {
  const changed = root.dataset.theme !== id
  root.dataset.theme = id
  if (changed || !$('#art').childElementCount) {
    toolbar($('input').value)
    cursor = 0
    menuMode(id !== 'runs')
  }
  for (const btn of document.querySelectorAll('[data-theme-choice]')) {
    btn.setAttribute('aria-pressed', btn.dataset.themeChoice === id)
  }
}
function settings() {
  const current = document.documentElement.dataset.theme
  const focus = dialog.open ? document.activeElement?.dataset.lang : null
  dialog.className = 'preferences'
  dialog.lang = model.language
  dialog.dir = document.documentElement.dir
  dialog.removeAttribute('aria-label')
  dialog.setAttribute('aria-labelledby', 'settings-title')
  dialog.innerHTML = `<div class="dialoghead"><strong id="settings-title">${t('settings')}</strong><button class="tool" data-do="dismiss" aria-label="${t('dismiss')}">${icon('x')}</button></div>
 <div class="locale"><strong>${icon('languages')} ${t('language')}</strong><div class="choice">${['en', 'ar'].map((code) => `<button lang="${code}" data-lang="${code}" aria-pressed="${code === model.language}">${code === 'ar' ? 'العربية' : 'English'}</button>`).join('')}</div></div>
 <strong class="themes-label">${t('themes')}</strong>
 <div class="themes">${Object.entries(themeLabels)
   .map(
     ([id, name]) =>
       `<button data-theme-choice="${id}" aria-pressed="${current === id}">${artwork(id)}<span dir="ltr">${name}</span><i>${icon('check', 13)}</i></button>`,
   )
   .join('')}</div>
 <div class="tray-tip">${icon('minus', 17)}<span>${t('trayHint')}</span></div>`
  dialog.querySelectorAll('[data-picture]').forEach((img) => loadArt(img.dataset.picture))
  if (!dialog.open) dialog.showModal()
  if (focus) dialog.querySelector(`[data-lang="${focus}"]`)?.focus()
}
