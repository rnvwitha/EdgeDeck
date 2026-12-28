'use strict'
const session = '__STUDIO_SESSION__'
const $ = (id) => document.getElementById(id)
const icon = (i) => '<svg aria-hidden="true" class="icon"><use href="#i-' + i + '"/></svg>'
const profiles = ['Everyday', 'Media', 'Browser', 'Creative']
const profileIcons = ['layers', 'headphones', 'globe', 'pen-tool']
const zones = {
  left: ['Left edge', 'sun', 'lilac'],
  right: ['Right edge', 'volume-2', 'mint'],
  bottom: ['Bottom edge', 'fast-forward', 'amber'],
  top1: ['Top left', 'camera', 'sky'],
  top2: ['Top middle', 'circle-play', 'sky'],
  top3: ['Top right', 'volume-x', 'sky'],
  cw: ['Clockwise', 'rotate-cw', 'lime'],
  ccw: ['Counterclockwise', 'rotate-ccw', 'lime'],
  west: ['Swipe left', 'arrow-left', 'sky'],
  east: ['Swipe right', 'arrow-right', 'sky'],
  north: ['Swipe up', 'arrow-up', 'sky'],
  south: ['Swipe down', 'arrow-down', 'sky'],
}
const icons = {
  brightness: 'sun',
  volume: 'volume-2',
  seek: 'fast-forward',
  tracks: 'skip-forward',
  zoom: 'search',
  tabs: 'panels-top-left',
  history: 'history',
  desktops: 'monitor',
  pages: 'move-vertical',
  edits: 'undo-2',
  off: 'x',
  play: 'circle-play',
  mute: 'volume-x',
  shot: 'camera',
  next: 'skip-forward',
  prev: 'skip-back',
  find: 'search',
  newTab: 'plus',
  reopen: 'history',
  save: 'save',
  undo: 'undo-2',
  redo: 'redo-2',
  view: 'layers',
  desktop: 'monitor',
  copy: 'copy',
  clip: 'clipboard',
  paste: 'clipboard',
  full: 'maximize',
  pinLeft: 'panel-left',
  pinRight: 'panel-right',
}
let model,
  c,
  tab = 0,
  selected,
  resetTimer,
  holding = false,
  strokeId,
  editVersion = 0
const pad = $('pad'),
  canvas = document.querySelector('canvas'),
  ctx = canvas.getContext('2d')
const rail = (z) => ['left', 'right', 'bottom'].includes(z)
const bindName = (z, id) => (rail(z) ? model.pairs[id].Name : model.names[id] || id)
function glyph(z, id) {
  return z.startsWith('top') || rail(z) ? icons[id] || 'keyboard' : zones[z][1]
}
function warning(s) {
  $('warning').hidden = !s
  $('warning').textContent = s || ''
}
function paintPad(profile) {
  const m = c.Profiles[profile]
  pad.style.setProperty('--edge', c.Width + '%')
  for (const z of Object.keys(zones).slice(0, 6)) {
    const b = icon(glyph(z, m[z])),
      t = '<span class="ticks"></span>'
    $(z).innerHTML = rail(z) ? t + b + t : b
    $(z).title = zones[z][0] + ' · ' + bindName(z, m[z])
  }
}
function activationLabel() {
  return c.Key === 0 ? 'Left Alt' : 'F' + c.Key
}
function render() {
  $('power').innerHTML =
    '<span class="dot"></span>' +
    (c.Paused ? 'Paused' : c.TestOnly ? 'Test only' : 'Active') +
    icon(c.Paused ? 'play' : 'pause')
  $('power').classList.toggle('paused', c.Paused)
  $('power').title = c.Paused ? 'Resume gestures' : 'Pause gestures and free the key'
  $('profiles').innerHTML = profiles
    .map(
      (name, i) =>
        '<button data-profile="' +
        i +
        '" aria-pressed="' +
        (i === c.Active) +
        '" class="' +
        (i === c.Active ? 'on' : '') +
        '">' +
        icon(profileIcons[i]) +
        name +
        '</button>',
    )
    .join('')
  paintPad(c.Active)
  drawRows()
  $('summary').innerHTML = [
    [
      c.Screen ? 'mouse-pointer-2' : 'touchpad',
      'Input',
      c.Screen ? 'Screen edges' : 'Precision touchpad',
    ],
    ['keyboard', 'Activation', 'Hold <kbd>' + activationLabel() + '</kbd>'],
    ['layers', 'Profile switching', c.Auto ? 'Automatic' : 'Manual'],
  ]
    .map(
      ([i, l, s]) =>
        '<button>' +
        icon(i) +
        l +
        ' <strong>' +
        s +
        '</strong>' +
        icon('chevron-right') +
        '</button>',
    )
    .join('')
  document.querySelectorAll('.key').forEach((k) => (k.textContent = activationLabel()))
  for (const el of document.querySelectorAll('#tuning input,#tuning select')) {
    if (el.type === 'checkbox') el.checked = c[el.id]
    else el.value = c[el.id]
  }
  $('sourceText').textContent = c.Screen
    ? 'Position the pointer first. Hold the key and move your mouse or slide on the pad.'
    : 'Uses one finger on a compatible Windows Precision Touchpad.'
  $('storage').textContent = 'Changes are saved on this PC.'
  $('foot').textContent = c.Paused
    ? 'Paused. Resume from here or the tray icon.'
    : c.TestOnly
      ? 'Test only · Turn off Test only in Settings for live actions.'
      : 'Hold ' +
        activationLabel() +
        ' to activate gestures. Close to the tray to keep them running.'
  values()
  idle()
}
function drawRows() {
  document.querySelectorAll('[data-tab]').forEach((b, i) => b.classList.toggle('on', tab === i))
  $('bindings').innerHTML = Object.keys(zones)
    .slice(tab * 6, tab * 6 + 6)
    .map((z) => {
      const id = c.Profiles[c.Active][z]
      return (
        '<button class="row" data-zone="' +
        z +
        '"><span class="tile ' +
        zones[z][2] +
        '">' +
        icon(glyph(z, id)) +
        '</span><span>' +
        zones[z][0] +
        '</span><span class="choice">' +
        bindName(z, id) +
        icon('chevron-down') +
        '</span></button>'
      )
    })
    .join('')
}
function values() {
  $('widthValue').textContent = $('Width').value + '%'
  $('stepValue').textContent = $('Step').value + '%'
}
async function save() {
  const version = ++editVersion
  render()
  try {
    const msg = await deckSave(session, c)
    if (version === editVersion) warning(msg)
  } catch (err) {
    if (version === editVersion) {
      c = (await deckRead(session)).config
      render()
      warning(String(err))
    }
  }
}
function dialog(title, body) {
  $('choices').innerHTML =
    '<div class="dialoghead"><h2 id="dialogTitle">' +
    title +
    '</h2><button aria-label="Close" id="close">' +
    icon('x') +
    '</button></div>' +
    body
  $('close').onclick = () => $('picker').close()
  $('picker').setAttribute('aria-labelledby', 'dialogTitle')
  $('picker').showModal()
}
function pick(z) {
  selected = z
  const id = c.Profiles[c.Active][z]
  const all = Object.keys(rail(z) ? model.pairs : model.names).sort((a, b) =>
    bindName(z, a).localeCompare(bindName(z, b)),
  )
  const custom =
    '<p style="margin-top:18px">Custom shortcut</p><div class="custom"><select id="mod" aria-label="Modifiers"><option>Ctrl</option><option>Ctrl Shift</option><option>Alt</option><option>Alt Shift</option></select> + <input id="keybind" aria-label="Letter or number" placeholder="A–Z" maxlength="1"><button class="primary" id="apply">Assign</button></div>'
  dialog(
    zones[z][0],
    '<div class="options">' +
      all
        .map(
          (a) =>
            '<button data-action="' +
            a +
            '" class="' +
            (a === id ? 'on' : '') +
            '">' +
            bindName(z, a) +
            (a === id ? icon('check') : '') +
            '</button>',
        )
        .join('') +
      '</div>' +
      (rail(z) ? '' : custom),
  )
  $('choices').querySelector('.on')?.scrollIntoView({ block: 'nearest' })
  if (!rail(z)) {
    if (id.includes('+')) [$('mod').value, $('keybind').value] = id.split('+')
    $('apply').onclick = () => {
      const k = $('keybind').value.toUpperCase()
      if (!/^[A-Z0-9]$/.test(k)) {
        $('keybind').value = ''
        $('keybind').focus()
        return
      }
      assign($('mod').value + '+' + k)
    }
  }
}
function assign(action) {
  c.Profiles[c.Active][selected] = action
  $('picker').close()
  save()
}
function navigate(name) {
  for (const s of document.querySelectorAll('section')) s.hidden = s.id !== name
  for (const b of document.querySelectorAll('[data-page]'))
    b.classList.toggle('on', b.dataset.page === name)
  window.scrollTo(0, 0)
}
function idle() {
  clearTimeout(resetTimer)
  $('mode').innerHTML = icon('activity') + (c.Paused ? 'Paused' : c.TestOnly ? 'Test only' : 'Live')
  $('symbol').innerHTML = icon('mouse-pointer-click')
  $('action').textContent = c.Paused
    ? 'Gestures paused'
    : c.TestOnly
      ? 'Test a gesture'
      : 'Ready to control Windows'
  $('hint').textContent = c.Paused
    ? 'Click Paused to resume.'
    : c.TestOnly
      ? 'No commands will be sent.'
      : 'Tap or drag here for live actions. Hold ' + activationLabel() + ' in other apps.'
  clearPad()
}
function clearPad() {
  ctx.clearRect(0, 0, canvas.width, canvas.height)
  pad.classList.remove('drawing')
  pad.querySelectorAll('.lit').forEach((el) => el.classList.remove('lit'))
}
let prev = null
function feedback(r) {
  clearTimeout(resetTimer)
  if ('Paused' in r) {
    c.Paused = r.Paused
    warning(r.Warning)
    render()
    return
  }
  if ('Held' in r) {
    holding = r.Held
    if (holding) {
      prev = null
      clearPad()
      paintPad(r.Profile)
      $('mode').innerHTML =
        icon('activity') + (c.TestOnly ? 'Test · ' : 'Live · ') + profiles[r.Profile]
      $('action').textContent = 'Listening for a gesture'
      $('hint').textContent = c.Screen
        ? 'Move your mouse, then release the key.'
        : 'Use one finger on the touchpad.'
    } else {
      if (r.Cancelled) {
        idle()
        return
      }
      if (!r.Seen) {
        $('action').textContent = 'No contact detected'
        $('hint').textContent = 'Try Screen edges in Settings.'
      }
      paintPad(c.Active)
      resetTimer = setTimeout(idle, 2600)
    }
    return
  }
  if (!prev && !r.Done) {
    clearPad()
    canvas.width = pad.clientWidth * 2
    canvas.height = pad.clientHeight * 2
    pad.classList.add('drawing')
    $(r.Zone)?.classList.add('lit')
    $('action').textContent = zones[r.Zone]?.[0] || 'Center gesture'
    $('hint').textContent = rail(r.Zone) ? 'Slide along the edge.' : 'Release to finish.'
    $('symbol').innerHTML = icon('activity')
  }
  const x = r.X * canvas.width,
    y = r.Y * canvas.height
  if (!r.Done) {
    ctx.lineCap = 'round'
    ctx.strokeStyle = '#d3ff94'
    ctx.fillStyle = '#d3ff94'
    ctx.lineWidth = 7
    if (prev) {
      ctx.beginPath()
      ctx.moveTo(...prev)
      ctx.lineTo(x, y)
      ctx.stroke()
    } else {
      ctx.beginPath()
      ctx.arc(x, y, 12, 0, Math.PI * 2)
      ctx.fill()
    }
    prev = [x, y]
  }
  if (r.Action) {
    $('symbol').innerHTML = icon(glyph(r.Zone, r.Action))
    $('action').textContent = r.Label
    $('hint').textContent =
      zones[r.Zone][0] + ' · ' + profiles[r.Profile] + (c.TestOnly ? ' · Test only' : ' · Live')
  } else if (r.Done && !rail(r.Zone)) {
    $('action').textContent = 'No gesture matched'
    $('hint').textContent = 'Try a wider circle or a straight swipe.'
  }
  if (r.Done) {
    prev = null
    if (!holding) resetTimer = setTimeout(idle, 2500)
  }
}
window.feedback = feedback
async function control(e, kind) {
  const box = pad.getBoundingClientRect()
  const r = await deckPad(
    session,
    kind,
    (e.clientX - box.left) / box.width,
    (e.clientY - box.top) / box.height,
  )
  if (!holding) feedback(r)
}
async function launch() {
  model = await deckRead(session)
  c = model.config
  document.querySelectorAll('[data-i]').forEach((el) => (el.outerHTML = icon(el.dataset.i)))
  warning(model.warning)
  render()
  document.addEventListener('click', (e) => {
    const b = e.target.closest('button')
    if (!b) return
    const d = b.dataset
    if (d.page) navigate(d.page)
    if (b.closest('#summary')) navigate('tuning')
    if (d.profile !== undefined) {
      c.Active = Number(d.profile)
      save()
    }
    if (d.tab !== undefined) {
      tab = Number(d.tab)
      drawRows()
    }
    if (d.zone) pick(d.zone)
    if (d.action) assign(d.action)
  })
  $('power').onclick = () => {
    c.Paused = !c.Paused
    save()
  }
  $('reset').onclick = () => {
    dialog(
      'Reset ' + profiles[c.Active] + '?',
      '<p>Restore all 12 bindings for this profile. Your other profiles and settings stay as they are.</p><br><button class="primary" id="yes">Restore defaults</button>',
    )
    $('yes').onclick = () => {
      c.Profiles[c.Active] = { ...model.defaults.Profiles[c.Active] }
      $('picker').close()
      save()
    }
  }
  $('tuning').oninput = values
  $('tuning').onchange = (e) => {
    const el = e.target
    c[el.id] =
      el.type === 'checkbox'
        ? el.checked
        : el.id === 'Screen'
          ? el.value === 'true'
          : Number(el.value)
    save()
  }
  pad.onpointerdown = (e) => {
    if (c.Paused || holding || strokeId != null || e.button !== 0) return
    strokeId = e.pointerId
    pad.setPointerCapture(strokeId)
    control(e, 'down')
  }
  pad.onpointermove = (e) => {
    if (e.pointerId === strokeId) control(e, 'move')
  }
  pad.onpointerup = (e) => {
    if (e.pointerId !== strokeId) return
    strokeId = null
    control(e, 'move')
    control(e, 'up')
  }
  pad.onlostpointercapture = (e) => {
    if (e.pointerId === strokeId) {
      strokeId = null
      control(e, 'cancel')
    }
  }
  for (const name of ['dragover', 'drop']) window.addEventListener(name, (e) => e.preventDefault())
}
/*BOOT*/
launch()
