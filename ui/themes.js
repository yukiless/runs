const themeLabels = {
  runs: 'runs',
  p5: 'Persona 5',
  p4: 'Persona 4',
  p3: 'Persona 3',
  fata: 'The House in Fata Morgana',
}
function artwork(id) {
  return `<span aria-hidden="true" class="motif" data-art="${id}"></span>`
}
function applyTheme(id) {
  const changed = root.dataset.theme !== id
  root.dataset.theme = id
  if (changed || !$('#art').childElementCount) {
    $('#art').innerHTML = artwork(id)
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
  if (!dialog.open) dialog.showModal()
  if (focus) dialog.querySelector(`[data-lang="${focus}"]`)?.focus()
}
