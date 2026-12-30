import { describe, it, expect } from 'vitest'
import { loadShut, saveShut, flip, SHUT_KEY } from './sections.js'

const fake = (data = {}) => ({ getItem: k => data[k] ?? null, setItem: (k, v) => (data[k] = v) })

describe('sections', () => {
  it('starts with everything open', () => {
    expect(loadShut(fake())).toEqual([])
  })

  it('remembers what was folded', () => {
    const s = fake()
    saveShut(s, flip(flip([], 'todos'), 'habits'))
    expect(loadShut(s)).toEqual(['todos', 'habits'])
    saveShut(s, flip(loadShut(s), 'todos'))
    expect(loadShut(s)).toEqual(['habits'])
  })

  it('keeps an assistant box folded before sections existed, until something is saved', () => {
    const s = fake({ 'tcc.side.box': 'closed' })
    expect(loadShut(s)).toEqual(['assistant'])
    saveShut(s, [])
    expect(loadShut(s)).toEqual([])
  })

  it('opens everything when the saved value is broken or storage is blocked', () => {
    expect(loadShut(fake({ [SHUT_KEY]: '{nope' }))).toEqual([])
    const blocked = { getItem() { throw new Error('blocked') }, setItem() { throw new Error('blocked') } }
    expect(loadShut(blocked)).toEqual([])
    expect(() => saveShut(blocked, ['todos'])).not.toThrow()
  })
})
