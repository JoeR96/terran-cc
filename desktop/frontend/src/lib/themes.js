// The side widget's theme modes. A theme sets CSS variables on its own
// window, so the dashboard and pop-outs keep their colours. The choice is
// kept on this PC.

export const THEME_KEY = 'tcc.side.theme'

const SAIRA = '"Saira Semi Condensed", Bahnschrift, "Segoe UI", sans-serif'
const CHAKRA = '"Chakra Petch", Bahnschrift, "Segoe UI", sans-serif'
const BARLOW = '"Barlow Semi Condensed", Bahnschrift, "Segoe UI", sans-serif'
const JERSEY = '"Jersey 15", "Saira Semi Condensed", "Segoe UI", sans-serif'

// hull: behind the panels. plate: a panel. well: sunken fields and the tab
// bar. act: the main action. sel: the chosen tab. key: an unchosen one.
// seg: a filled gauge segment. big: how much the lettering is scaled.
export const THEMES = [
  {
    key: 'ember', name: 'Ember', note: 'Charcoal and orange', face: SAIRA, r: '2px', rs: '2px',
    hull: '#1a1918', plate: '#2a2826', well: '#0f0e0e', txt: '#f3eee8', dim: '#b5aca2', head: '#ff9440', time: '#ff9440', seg: '#ff7e14', segoff: '#141312',
    act: '#ff7e14', onact: '#1a0d00', sel: '#f3eee8', onsel: '#1a1918', key_: '#1a1918', onkey: '#d5cdc4',
  },
  {
    key: 'terran', name: 'Terran', note: 'Navy steel and ice blue', face: CHAKRA, r: '0px', rs: '0px', big: 0.9,
    edge: 'inset 0 2px 0 #4470ad', clip: 'polygon(12px 0, 100% 0, 100% calc(100% - 12px), calc(100% - 12px) 100%, 0 100%, 0 12px)',
    hull: '#0e1a30', plate: '#1b2f52', well: '#081122', txt: '#eaf3ff', dim: '#a5bbdb', head: '#8ccfff', time: '#8ccfff', seg: '#58d68a', segoff: '#0b1730',
    act: '#8ccfff', onact: '#06172c', sel: '#8ccfff', onsel: '#06172c', key_: '#0e1a30', onkey: '#bcd0ec',
  },
  {
    // The pixel font has one weight and is small for its size. The denser
    // lists under it stay in Saira so they can be read.
    key: 'gielinor', name: 'Gielinor', note: 'Brown stone and pixel lettering', face: JERSEY, text: SAIRA, r: '0px', rs: '0px', big: 1.2, bold: 400,
    edge: 'inset 2px 2px 0 #776750, inset -2px -2px 0 #2f271d',
    hull: '#2b241b', plate: '#4a3f31', well: '#1b1610', txt: '#fff6df', dim: '#d8c7a5', head: '#ffb04a', time: '#ffe43a', seg: '#62c93c', segoff: '#211b13',
    act: '#ffe43a', onact: '#241c08', sel: '#8e2a1c', onsel: '#fff6df', key_: '#2b241b', onkey: '#e6d6b5',
  },
  {
    key: 'ash', name: 'Ash', note: 'Soft greys, no colour at all', face: BARLOW, r: '6px', rs: '4px',
    hull: '#161616', plate: '#222221', well: '#0e0e0e', txt: '#cdcdc9', dim: '#9d9d98', head: '#b9b9b4', time: '#d2d2cd', seg: '#8a8a85', segoff: '#121212',
    act: '#b5b5b0', onact: '#161616', sel: '#41413f', onsel: '#e6e6e2', key_: '#161616', onkey: '#b0b0ab',
  },
]

export const themeOf = key => THEMES.find(t => t.key === key) ?? THEMES[0]

const mix = (a, pct, b) => `color-mix(in srgb, ${a} ${pct}%, ${b})`

// themeVars is every CSS variable a theme sets: the widget's own, then the
// app-wide ones in app.css that the shared panels read.
export function themeVars(t) {
  return {
    '--hull': t.hull, '--plate': t.plate, '--well': t.well, '--txt': t.txt, '--dim': t.dim, '--head': t.head, '--time': t.time,
    '--seg': t.seg, '--segoff': t.segoff, '--act': t.act, '--onact': t.onact, '--sel': t.sel, '--onsel': t.onsel, '--key': t.key_, '--onkey': t.onkey,
    '--r': t.r, '--rs': t.rs, '--edge': t.edge ?? 'none', '--clip': t.clip ?? 'none', '--face': t.face, '--big': String(t.big ?? 1),
    '--w6': String(t.bold ?? 600), '--w7': String(t.bold ?? 700),
    '--font': t.text ?? t.face,
    '--bg': t.well, '--panel': t.hull, '--panel-2': t.plate, '--card': t.plate,
    '--line': mix(t.plate, 82, t.txt), '--line-2': mix(t.plate, 72, t.txt),
    '--text': t.txt, '--strong': t.txt, '--muted': t.dim, '--faint': t.dim,
    '--accent': t.act, '--accent-hi': t.head, '--accent-fill': mix(t.act, 30, 'transparent'),
    '--btn': mix(t.plate, 88, t.txt), '--btn-hover': mix(t.plate, 76, t.txt),
  }
}

export function loadTheme(store) {
  try {
    return themeOf(store.getItem(THEME_KEY)).key
  } catch {
    return THEMES[0].key
  }
}

export function saveTheme(store, key) {
  try {
    store.setItem(THEME_KEY, key)
  } catch {}
}

// applyTheme paints a window and tells parts that cannot read CSS variables
// live, such as Claude's terminal.
export function applyTheme(key, el = document.documentElement) {
  for (const [k, v] of Object.entries(themeVars(themeOf(key)))) el.style.setProperty(k, v)
  el.dispatchEvent(new CustomEvent('tcc:theme'))
}
