// Which side-widget sections are folded away. Kept per window, so they stay
// folded through a restart.

export const SHUT_KEY = 'tcc.side.shut'
const OLD_BOX_KEY = 'tcc.side.box' // before every section could fold, only the assistant did

export function loadShut(store) {
  try {
    const saved = JSON.parse(store.getItem(SHUT_KEY))
    if (Array.isArray(saved)) return saved.filter(k => typeof k === 'string')
  } catch {}
  try {
    return store.getItem(OLD_BOX_KEY) === 'closed' ? ['assistant'] : []
  } catch {
    return []
  }
}

export function saveShut(store, shut) {
  try {
    store.setItem(SHUT_KEY, JSON.stringify(shut))
  } catch {}
}

export const flip = (shut, key) => (shut.includes(key) ? shut.filter(k => k !== key) : [...shut, key])
