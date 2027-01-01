import { describe, it, expect } from 'vitest'
import { flatTodos, doneLog, gauge, drained, todaysTraining } from './console.js'

const at = (d, h) => new Date(`${d}T${h}:00`).toISOString()
const it_ = (id, o = {}) => ({ id, title: 't' + id, status: 'backlog', when: 'today', context: 'irl', position: 0, parent_id: null, project_id: null, ...o })

describe('flatTodos', () => {
  it('lists open to-dos by group with sub to-dos under their parent', () => {
    const rows = flatTodos([it_(1, { context: 'work' }), it_(2), it_(3, { parent_id: 2 }), it_(4, { when: 'week' }), it_(5, { project_id: 1 })], 'today', '2027-01-01')
    expect(rows.map(r => [r.item.id, r.depth, r.group])).toEqual([[2, 0, 'Me'], [3, 1, 'Me'], [1, 0, 'Work']])
  })
  it('leaves out finished ones but keeps an open step under one', () => {
    const rows = flatTodos([it_(1, { status: 'done', done_at: at('2027-01-01', '09:00') }), it_(2, { parent_id: 1 })], 'today', '2027-01-01')
    expect(rows.map(r => [r.item.id, r.depth])).toEqual([[2, 0]])
  })
})

describe('doneLog', () => {
  const items = [
    it_(1, { status: 'done', done_at: at('2026-12-31', '21:30') }),
    it_(2, { status: 'done', done_at: at('2027-01-01', '08:40') }),
    it_(3, { status: 'done', done_at: at('2027-01-01', '10:15') }),
    it_(4), it_(5, { status: 'done', done_at: null }),
  ]
  it('groups by day, newest first', () => {
    expect(doneLog(items, { today: '2027-01-01' }).map(d => [d.label, d.items.map(i => i.id)])).toEqual([['Today', [3, 2]], ['Thu 31 Dec', [1]]])
  })
  it('stops after the days asked for', () => expect(doneLog(items, { today: '2027-01-01', days: 1 })).toHaveLength(1))
})

describe('gauge', () => {
  it('has a segment for each tap', () => {
    expect(gauge({ value: 2, target: 6, step: 1 })).toEqual([2, 6])
    expect(gauge({ value: 90, target: 180, step: 30 })).toEqual([3, 6])
    expect(gauge({ value: 1000, target: 3000, step: 500 })).toEqual([2, 6])
  })
  it('stays within 1 to 12 segments and never overfills', () => {
    expect(gauge({ value: 50, target: 100, step: 1 })).toEqual([6, 12])
    expect(gauge({ value: 9, target: 6, step: 1 })).toEqual([6, 6])
    expect(gauge({ value: 1, target: 0 })).toEqual([1, 1])
    expect(gauge({ value: 0, target: 1 })).toEqual([0, 1])
  })
})

describe('todaysTraining', () => {
  const plan = sessions => ({ today: '2027-01-01', days: [{ date: '2027-01-01', sessions }] })
  it('names the sessions', () => expect(todaysTraining(plan([{ kind: 'lift', label: 'Lower B' }, { kind: 'cardio', label: 'Easy run' }]))).toBe('Lower B, Easy run'))
  it('says when it is a rest day or there is no plan', () => {
    expect(todaysTraining(plan([{ kind: 'rest', label: 'Rest' }]))).toBe('Rest day')
    expect(todaysTraining({ today: '2027-01-01', days: [] })).toBe('Rest day')
    expect(todaysTraining({ no_plan: true })).toBe('No plan yet')
    expect(todaysTraining(null)).toBe('')
  })
})

describe('drained', () => {
  it('goes from full to empty', () => expect([1, 0.5, 0.001, 0].map(l => drained(l, 25))).toEqual([25, 13, 1, 0]))
})
