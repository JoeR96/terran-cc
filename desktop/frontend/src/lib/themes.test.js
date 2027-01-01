import { describe, it, expect } from 'vitest'
import { THEMES, THEME_KEY, themeOf, themeVars, loadTheme, saveTheme, applyTheme } from './themes.js'

const memory = (o = {}) => ({ getItem: k => o[k] ?? null, setItem: (k, v) => (o[k] = v) })
const lum = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16) / 255).map(v => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)).reduce((n, v, i) => n + v * [0.2126, 0.7152, 0.0722][i], 0)
const contrast = (a, b) => { const [x, y] = [lum(a), lum(b)].sort((m, n) => n - m); return (x + 0.05) / (y + 0.05) }

describe('themes', () => {
  it('offers Ember first, then Terran, Gielinor and Ash', () => expect(THEMES.map(t => t.name)).toEqual(['Ember', 'Terran', 'Gielinor', 'Ash']))
  it.each(THEMES.map(t => [t.name, t]))('%s can be read', (_, t) => {
    for (const [a, b] of [['txt', 'hull'], ['txt', 'plate'], ['txt', 'well'], ['dim', 'hull'], ['dim', 'plate'], ['dim', 'well'], ['head', 'hull'], ['head', 'plate'], ['onact', 'act'], ['onsel', 'sel'], ['onkey', 'key_']])
      expect(contrast(t[a], t[b]), `${a} on ${b}`).toBeGreaterThanOrEqual(4.5)
    expect(contrast(t.seg, t.segoff)).toBeGreaterThanOrEqual(3)
  })
  it('sets the same variables in every theme, so none leaks into the next', () => {
    const keys = THEMES.map(t => Object.keys(themeVars(t)).join())
    expect(new Set(keys).size).toBe(1)
    for (const t of THEMES) expect(Object.values(themeVars(t)).every(v => typeof v === 'string' && v && !v.includes('undefined'))).toBe(true)
  })
  it('remembers the choice and falls back to Ember', () => {
    const s = memory()
    expect(loadTheme(s)).toBe('ember')
    saveTheme(s, 'ash')
    expect(loadTheme(s)).toBe('ash')
    expect(loadTheme(memory({ [THEME_KEY]: 'gone' }))).toBe('ember')
    expect(loadTheme({ getItem() { throw new Error('blocked') } })).toBe('ember')
    expect(themeOf(undefined).key).toBe('ember')
  })
  it('paints the window and announces it', () => {
    const set = {}, heard = []
    applyTheme('terran', { style: { setProperty: (k, v) => (set[k] = v) }, dispatchEvent: e => heard.push(e.type) })
    expect(set['--hull']).toBe('#0e1a30')
    expect(heard).toEqual(['tcc:theme'])
  })
})
