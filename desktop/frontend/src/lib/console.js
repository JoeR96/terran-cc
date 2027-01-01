// Logic behind the side widget's Console pages.
import { dayLabel, isoDate } from './format.js'
import { todoTree } from './lists.js'
import { work, dayView } from './training.js'

const CONTEXTS = ['irl', 'work', 'tech', 'osrs']
export const GROUP = { irl: 'Me', work: 'Work', tech: 'Tech', osrs: 'OSRS' }

// flatTodos lists every open to-do for one "when", each followed by its open
// sub to-dos: [{item, depth, group}].
export function flatTodos(items, when, today = isoDate(new Date())) {
  const out = []
  const walk = (nodes, depth, group) => {
    for (const n of nodes) {
      const open = n.item.status !== 'done'
      if (open) out.push({ item: n.item, depth, group })
      // An open step under a finished to-do still needs doing.
      walk(n.children, open ? depth + 1 : depth, group)
    }
  }
  for (const c of CONTEXTS) walk(todoTree(items, when, c, today), 0, GROUP[c])
  return out
}

// doneLog groups what got finished by day, newest first:
// [{day, label, items}]. It covers the last `days` days that have anything.
export function doneLog(items, { today = isoDate(new Date()), days = 14 } = {}) {
  const by = new Map()
  for (const it of items.filter(i => i.status === 'done' && i.done_at).sort((a, b) => new Date(b.done_at) - new Date(a.done_at))) {
    const day = isoDate(new Date(it.done_at))
    if (!by.has(day)) by.set(day, [])
    by.get(day).push(it)
  }
  return [...by].slice(0, days).map(([day, list]) => ({ day, label: day === today ? 'Today' : dayLabel(new Date(day + 'T12:00')), items: list }))
}

const MOST = 12

// gauge is a habit as [filled, total] segments: one for each tap, up to 12.
export function gauge(h) {
  const target = h.target > 0 ? h.target : 1
  const total = Math.max(1, Math.min(MOST, Math.round(target / (h.step > 0 ? h.step : 1))))
  return [Math.max(0, Math.min(total, Math.floor((h.value / target) * total + 1e-9))), total]
}

// todaysTraining names today's sessions for the one-line training row.
export function todaysTraining(training) {
  if (!training) return ''
  if (training.no_plan) return 'No plan yet'
  return work(dayView(training, training.today).day).map(s => s.label).join(', ') || 'Rest day'
}

// drained is how many of n timer segments are still lit. The last one goes
// out only when the time is up.
export const drained = (level, n) => Math.max(0, Math.min(n, Math.ceil(level * n - 1e-9)))
