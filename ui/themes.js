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
  const key = id + '-' + (id.startsWith('p') && section === 'home' ? 'logon' : section)
  return `<span aria-hidden="true" class="motif" data-art="${id}">${id === 'runs' ? '' : `<img alt="" data-picture="${key}">`}</span>`
}
const clips = new Map()
const requestedClips = new Set()
const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)')
function sceneSource(theme, section) {
  if (theme === 'p3' || theme === 'p5')
    return { settings: 'logon', exit: 'running' }[section] || section
  if (theme === 'p4')
    return (
      {
        running: 'logon',
        tasks: 'services',
        services: 'logon',
        settings: 'drivers',
        exit: 'services',
      }[section] || section
    )
  if (section === 'settings') return 'logon'
  if (section === 'exit') return 'home'
  if (inMenu() && section === 'logon') return 'home'
  return section
}
function rememberClip(key, src) {
  clips.delete(key)
  clips.set(key, src)
  if (clips.size > 7) clips.delete(clips.keys().next().value)
}
window.receiveMotion = (key, src) => {
  if (!requestedClips.delete(key)) return
  rememberClip(key, src)
  if ($('#art').dataset.scene === key && (src || key.startsWith('p4-')))
    scene(key.split('-')[1], true)
}
function scene(section, force = false) {
  const theme = root.dataset.theme
  const art = $('#art')
  const key = theme + '-' + section
  const mode = inMenu() ? 'menu' : 'list'
  if (!force && art.dataset.scene === key && art.dataset.mode === mode) return
  art.dataset.scene = key
  art.dataset.mode = mode
  if (!themed()) {
    art.innerHTML = artwork('runs')
    return
  }
  const media = clips.get(key)
  const clip =
    media && (!reduceMotion.matches || /^data:image\/(jpeg|png);/.test(media)) ? media : ''
  const bundled = clip.startsWith('data:image/webp;')
  const source = sceneSource(theme, section)
  const layer = document.createElement('span')
  layer.className = 'motif'
  layer.dataset.art = theme
  layer.dataset.routeArt = section
  const img = new Image()
  img.alt = ''
  layer.append(img)
  if (!bundled) layer.insertAdjacentHTML('beforeend', '<i class="edge-light"></i>')
  if (clip) layer.classList.add(bundled ? 'golden-clip' : 'custom-motion')
  else img.dataset.picture = theme + '-' + source
  const previous = art.querySelector('.current-scene')
  for (const old of [...art.children]) if (old !== previous) old.remove()
  art.append(layer)
  const reveal = () => {
    if (layer !== art.lastElementChild || !layer.isConnected) return
    previous?.classList.remove('current-scene')
    layer.classList.add('current-scene')
    img.classList.add('visible')
    if (previous) setTimeout(() => previous.remove(), 480)
  }
  img.onload = reveal
  img.onerror = () => {
    if (clip && layer === art.lastElementChild) {
      rememberClip(key, '')
      scene(section, true)
    }
  }
  if (clip) img.src = clip + (bundled ? '#' + performance.now() : '')
  else {
    if (
      theme !== 'p4' ||
      reduceMotion.matches ||
      !Object.hasOwn(sections, section) ||
      clips.has(key)
    )
      loadArt(img.dataset.picture)
    if (!clips.has(key) && !requestedClips.has(key)) {
      requestedClips.add(key)
      window.runsRequest(token, 'motion', key, '').catch(() => requestedClips.delete(key))
    }
  }
  if (inMenu())
    for (const name of homeKeys) {
      if (theme === 'p4' && !reduceMotion.matches && Object.hasOwn(sections, name)) {
        const other = theme + '-' + name
        if (!clips.has(other) && !requestedClips.has(other)) {
          requestedClips.add(other)
          window.runsRequest(token, 'motion', other, '').catch(() => requestedClips.delete(other))
        }
      } else loadArt(theme + '-' + sceneSource(theme, name))
    }
}
reduceMotion.addEventListener('change', () => {
  if (themed()) scene(inMenu() ? homeKeys[cursor] : selected(), true)
})
function motionSettings() {
  const area = $('#motion-settings')
  if (!area) return
  area.hidden = !themed()
  if (!themed()) return
  area.innerHTML = `<summary>${t('motionLabel')} · ${themeLabels[root.dataset.theme]}</summary>
 <div class="motion-fields"><select aria-label="${t('menuLabel')}">${homeKeys.map((key, i) => `<option value="${key}" ${i === cursor ? 'selected' : ''}>${shortLabels()[i]}</option>`).join('')}</select>
 <button type="button" id="choose-gif">${t('pickGIF')}</button>
 <input type="file" hidden accept="image/gif,image/jpeg,image/png" multiple>
 <button type="button" id="reset-gif">${t('resetGIF')}</button></div><small role="status">${t('gifHint')}</small>`
  const input = area.querySelector('input')
  const select = area.querySelector('select')
  const status = area.querySelector('small')
  const scaledStill = async (image, src) => {
    const ratio = Math.min(3, 1920 / image.naturalWidth, 1200 / image.naturalHeight)
    if (ratio <= 1) return src
    const surface = document.createElement('canvas')
    surface.width = Math.round(image.naturalWidth * ratio)
    surface.height = Math.round(image.naturalHeight * ratio)
    const ctx = surface.getContext('2d')
    ctx.imageSmoothingEnabled = true
    ctx.imageSmoothingQuality = 'high'
    ctx.drawImage(image, 0, 0, surface.width, surface.height)
    const result = surface.toDataURL('image/png')
    return result.length <= 16 * 1024 * 1024 ? result : src
  }
  const save = async (files) => {
    const theme = root.dataset.theme
    const batch = files.length > 1
    const current = select.value
    const controls = area.querySelectorAll('button,select')
    controls.forEach((b) => (b.disabled = true))
    try {
      if (batch && files.length !== 5) throw Error()
      for (const [index, file] of files.entries()) {
        const section = batch ? homeKeys[index] : current
        const key = theme + '-' + section
        let src = ''
        if (file) {
          if (
            file.size > 12 * 1024 * 1024 ||
            !['image/gif', 'image/png', 'image/jpeg'].includes(file.type)
          )
            throw Error()
          src = await new Promise((resolve, reject) => {
            const r = new FileReader()
            r.onload = () => resolve(r.result)
            r.onerror = reject
            r.readAsDataURL(file)
          })
          const probe = new Image()
          probe.src = src
          await probe.decode()
          if (probe.naturalWidth > 4096 || probe.naturalHeight > 4096) throw Error()
          if (file.type !== 'image/gif') src = await scaledStill(probe, src)
        }
        if (!(await window.runsRequest(token, 'saveMotion', key, src))) throw Error()
        requestedClips.delete(key)
        if (src) rememberClip(key, src)
        else clips.delete(key)
        if ($('#art').dataset.scene === key) scene(section, true)
      }
      status.textContent = t(files[0] ? 'gifSaved' : 'gifReset')
    } catch {
      status.textContent = t('gifError')
    } finally {
      input.value = ''
      controls.forEach((b) => (b.disabled = false))
    }
  }
  select.onchange = () => {
    status.textContent = t('gifHint')
    if (inMenu()) chooseMenu(homeKeys.indexOf(select.value))
  }
  area.querySelector('#choose-gif').onclick = () => input.click()
  area.querySelector('#reset-gif').onclick = () => save([null])
  input.onchange = () => {
    if (input.files.length) save([...input.files])
  }
}
function applyTheme(id) {
  const changed = root.dataset.theme !== id
  root.dataset.theme = id
  if (changed || !$('#art').childElementCount) {
    toolbar($('input').value)
    cursor = 0
    menuMode(id !== 'runs')
    motionSettings()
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
 <details id="motion-settings"></details>
 <div class="tray-tip">${icon('minus', 17)}<span>${t('trayHint')}</span></div>`
  motionSettings()
  dialog.querySelectorAll('[data-picture]').forEach((img) => loadArt(img.dataset.picture))
  if (!dialog.open) dialog.showModal()
  if (focus) dialog.querySelector(`[data-lang="${focus}"]`)?.focus()
}
