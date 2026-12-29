const themeLabels = {
  runs: 'runs',
  p5: 'Persona 5',
  p4: 'Persona 4',
  p3: 'Persona 3',
  fata: 'The House in Fata Morgana',
}
const motifs = {
  runs: '<path fill="#733ae6" d="M0 61Q42 10 116 42T240 7V80H0"/><path fill="#ac74ff" d="M0 76Q57 29 122 56T240 12V80H0"/>',
  p5: '<path fill="#f52241" d="M0 0H240L0 72M67 80L240 14V80Z"/><path fill="#fff" d="M0 74L128 20 63 56 112 42 0 80M199 72L240 29V43Z"/><path fill="#0a090e" stroke="white" stroke-width="3" d="M149 7L164 28 193 18 173 41 190 60 160 54 140 76 143 49 116 42 146 32Z"/><path fill="#ff2847" d="M154 24L162 37 177 29 166 42 174 50 158 46 149 58 152 43 138 41 154 38Z"/>',
  p4: '<path fill="#ffb400" d="M0 0H135L0 80Z"/><g fill="none" stroke-width="8"><path d="M-5 63H138L207 -6" stroke="#202239"/><path d="M-5 54H134L198 -10" stroke="#24c6bc"/><path d="M-5 45H130L192 -17" stroke="#fc466b"/><path d="M-5 36H126L182 -20" stroke="#fff9d7"/></g><g transform="rotate(-8 156 40)"><rect x="125" y="15" width="66" height="51" rx="13" fill="#222133" stroke="#fff8c0" stroke-width="3"/><rect x="132" y="22" width="52" height="37" rx="10" fill="#ffbe09"/><circle cx="158" cy="40" r="13" fill="#fff8cc"/><circle cx="158" cy="40" r="8" fill="#282338"/></g>',
  p3: '<circle cx="157" cy="35" r="32" fill="#baf9ff"/><circle cx="144" cy="27" r="28" fill="#125acf"/><path fill="#008afa" d="M0 14L126 80H0M240 26L105 80H240Z"/><path fill="#08d6ff" d="M0 41Q56 79 120 58T240 57V80H0Z"/><path fill="#032c97" d="M0 58Q57 40 110 67T240 44V80H0Z"/><path d="M0 57Q60 85 128 56T240 47" stroke="white" fill="none"/><g fill="#fff"><circle cx="71" cy="17" r="2"/><circle cx="211" cy="23" r="1.5"/><path d="M111 23l2 7 7 2-7 2-2 7-2-7-7-2 7-2z"/></g>',
  fata:
    '<g stroke="#b89165" fill="none"><path d="M0 7H240M0 73H240M18 80V46Q18 23 44 9Q70 23 70 46V80M170 80V46Q170 23 196 9Q222 23 222 46V80"/><circle cx="120" cy="40" r="37" fill="#271322"/><circle cx="120" cy="40" r="32"/>' +
    Array.from(
      { length: 10 },
      (_, i) =>
        `<ellipse cx="120" cy="22" rx="6.7" ry="14" transform="rotate(${i * 36} 120 40)" fill="#6c2038"/>`,
    ).join('') +
    '<path d="M85 40H0M155 40H240M44 22L55 40 44 58 33 40ZM196 22L207 40 196 58 185 40Z"/><circle cx="120" cy="40" r="13" fill="#ad2848"/><path d="M120 28L128 39 120 51 112 39Z" fill="#efc589"/></g>',
}
function artwork(id) {
  return `<svg class="motif" aria-hidden="true" viewBox="0 0 240 80" preserveAspectRatio="xMidYMid slice" data-art="${id}">${motifs[id]}</svg>`
}
function applyTheme(id) {
  document.documentElement.dataset.theme = id
  $('#art').innerHTML = id === 'runs' ? '' : artwork(id)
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
