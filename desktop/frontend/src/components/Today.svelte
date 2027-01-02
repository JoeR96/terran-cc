<script>
  import { db, act } from '../lib/store.svelte.js'
  import { dayLabel, mmss, level, habitValue } from '../lib/format.js'
  import { flatTodos, gauge, drained, todaysTraining } from '../lib/console.js'
  import { shortName, counterValue, describe, step, syncNote, REMOTE } from '../lib/strength.js'
  import { trainingNote } from '../lib/training.js'
  import Segments from './Segments.svelte'
  import Habits from './Habits.svelte'
  import TodoTree from './TodoTree.svelte'
  import Training from './Training.svelte'

  // The side widget's Today page: timer, habit gauges, one box for adding,
  // today's to-dos, then a row for each bigger panel.
  // onfocus shows the full-height timer again; onpage opens another page.
  let { onopen, onpage, onfocus = null } = $props()

  const LENGTHS = [15, 25, 45]
  const MORE = [5, 10, 20, 30, 60, 90]
  let len = $state(25)
  let more = $state(false)
  let task = $state('') // what the focus session is on
  function start() {
    act.timer('start', { minutes: len, label: task.trim() || 'Focus' })
    task = ''
  }
  const t = $derived(db.timer)
  const idle = $derived(!t || t.state === 'idle')
  const lit = $derived(idle ? 25 : drained(level(t), 25))

  let text = $state('')
  let kind = $state('todo')
  let saving = $state(false)
  async function add(e) {
    e.preventDefault()
    const title = text.trim()
    if (!title || saving) return
    saving = true
    const it = await act.addItem({ title, when: 'today', context: 'irl', kind: 'todo' })
    if (it && kind === 'done') await act.done(it.id)
    saving = false
    // A failed save keeps the words in the box.
    if (it) text = ''
  }

  let editing = $state(false) // habits as the detailed list
  let week = $state(false)
  let all = $state(false)
  let plan = $state(false)
  const today = $derived(flatTodos(db.items, 'today'))
  const later = $derived(flatTodos(db.items, 'week'))
  const note = $derived(db.habitSource === REMOTE ? syncNote(db.habitSync, new Date(db.now * 1000)) : null)
  const checkbox = h => h.kind === 'checkbox' || h.type === 'check'
  const name = h => (h.name.startsWith('Creatine') ? 'Supps' : h.name === 'Standing desk' ? 'Standing' : shortName(h.name))
  const count = h => (checkbox(h) ? (h.value >= 1 ? 'Done' : 'To do') : h.kind === 'numeric' ? (h.value > 0 ? `${h.value}${h.unit || ''}` : 'Log it') : h.unit === 'ml' ? habitValue(h) : counterValue(h).replace(' ', ''))
  function tap(h) {
    if (h.kind === 'numeric') editing = true
    else act.logHabit(h, { toggle: true })
  }
  const amount = h => `${step(h)}${h.unit ? ' ' + h.unit : ''}`
  const session = $derived(todaysTraining(db.training))
  const planNote = $derived(trainingNote(db.training?.sync, new Date(db.now * 1000)))
</script>

{#snippet todo(r)}
  <div class="todo" style="padding-left: {r.depth * 20}px">
    <button class="tick" aria-label="Finish {r.item.title}" title="Done" onclick={() => act.done(r.item.id)}><i></i></button>
    <button class="what" title="Open #{r.item.id}" onclick={() => onopen(r.item)}>{r.item.title}</button>
    <span class="dim">{r.group}</span>
  </div>
{/snippet}

{#snippet meter(h)}
  {@const [on, total] = gauge(h)}
  <span class="cells" aria-hidden="true">{#each { length: total } as _, i (i)}<i class:on={i < on}></i>{/each}</span>
  <b>{count(h)}</b><span class="name">{name(h)}{h.pending ? ' ⟳' : ''}</span>
{/snippet}

<div class="page">
  <section class="plate timer">
    <div class="line">
      <strong class:paused={t?.state === 'paused'} role="timer">{idle ? mmss(len * 60) : mmss(t.remaining_s)}</strong>
      {#if idle}
        {#each LENGTHS as m (m)}
          <button class="key sq" class:on={len === m} aria-pressed={len === m} aria-label="{m} minutes" onclick={() => (len = m)}>{m}</button>
        {/each}
        <button class="key sq" class:on={more} aria-expanded={more} aria-label="More lengths" title="More lengths" onclick={() => (more = !more)}>⋯</button>
        <button class="act" onclick={start}>Focus</button>
      {:else}
        {#if onfocus}<button class="key wide" onclick={onfocus}>Full</button>{/if}
        <button class="act" onclick={() => act.timer('toggle')}>{t.state === 'paused' ? 'Resume' : 'Pause'}</button>
        <button class="key wide" onclick={() => act.timer('stop')}>Stop</button>
      {/if}
    </div>
    {#if idle && more}
      <div class="lens">
        {#each MORE as m (m)}
          <button class="key sq" class:on={len === m} aria-pressed={len === m} aria-label="{m} minutes" onclick={() => (len = m)}>{m}</button>
        {/each}
        <input class="task" aria-label="What to focus on" placeholder="Focus on (optional)" bind:value={task} onkeydown={e => e.key === 'Enter' && start()} />
      </div>
    {/if}
    <div class="bars"><Segments {lit} /></div>
  </section>

  {#if editing}
    <section class="plate pad">
      <div class="split"><h2>Habits</h2><button class="key slim" onclick={() => (editing = false)}>Close</button></div>
      <div class="native"><Habits title={false} /></div>
    </section>
  {:else}
    <section class="gauges" aria-label="Habits">
      {#each db.habits as h (h.id)}
        {#if h.kind === 'numeric' || checkbox(h)}
          <button class="plate gauge" title={h.kind ? describe(h) : h.name} aria-label="{checkbox(h) ? (h.value >= 1 ? 'Undo' : 'Log') : 'Type'} {name(h)}, {count(h)}" onclick={() => tap(h)}>{@render meter(h)}</button>
        {:else}
          <div class="plate gauge" title={h.kind ? describe(h) : h.name}>
            {@render meter(h)}
            <span class="pm">
              <button class="key" aria-label="Take {amount(h)} off {name(h)}" title="Take off {amount(h)}" disabled={!(h.value > 0)} onclick={() => act.logHabit(h, { delta: -step(h) })}>−</button>
              <button class="key" aria-label="Add {amount(h)} to {name(h)}" title="Add {amount(h)}" onclick={() => act.logHabit(h, { delta: step(h) })}>+</button>
            </span>
          </div>
        {/if}
      {/each}
    </section>
    <div class="split under">
      <span class="dim">{db.streak}-day streak</span>
      {#if note}<button class="key slim warn" title={note.title} onclick={() => act.syncStrength()}>{note.text}</button>{/if}
      <button class="key slim" onclick={() => (editing = true)}>Edit amounts</button>
    </div>
  {/if}

  <form onsubmit={add}>
    <input aria-label="Add a to-do or log something" placeholder={kind === 'todo' ? 'Add a to-do' : 'What did you just do?'} bind:value={text} />
    <button type="button" class="key" class:on={kind === 'todo'} aria-pressed={kind === 'todo'} onclick={() => (kind = 'todo')}>To-do</button>
    <button type="button" class="key" class:on={kind === 'done'} aria-pressed={kind === 'done'} onclick={() => (kind = 'done')}>Done it</button>
  </form>

  <section class="plate pad">
    <div class="split"><h2>{dayLabel(new Date((db.date || new Date().toISOString().slice(0, 10)) + 'T12:00'))}</h2><span class="dim">{today.length} left</span></div>
    {#each today as r (r.item.id)}{@render todo(r)}{:else}<p>Nothing left for today.</p>{/each}
    <button class="fold" aria-expanded={week} onclick={() => (week = !week)}><span>This week</span><span>{later.length}</span></button>
    {#if week}{#each later as r (r.item.id)}{@render todo(r)}{/each}{/if}
    <button class="fold" aria-expanded={all} onclick={() => (all = !all)}><span>All lists</span><span>{all ? 'Close' : 'Open'}</span></button>
    {#if all}<div class="native"><TodoTree {onopen} /></div>{/if}
  </section>

  {#if db.training}
    <button class="plate link" aria-expanded={plan} onclick={() => (plan = !plan)}><span>{session}</span><span class="dim">{planNote ? 'Training, offline' : 'Training today'}</span></button>
    {#if plan}<div class="plate pad native"><Training /></div>{/if}
  {/if}
  <button class="plate link" onclick={() => onpage('projects')}><span>Projects and OSRS</span><span class="dim">Open</span></button>
  <button class="plate link" onclick={() => onpage('claude')}><span>Claude and terminal</span><span class="dim">Open</span></button>
</div>

<style>
  .page { flex: 1; min-height: 0; overflow-y: auto; display: flex; flex-direction: column; gap: 10px; padding: 14px; font: calc(17px * var(--big)) / 1.35 var(--face); }
  .page > * { flex: none; }
  .timer { padding: 14px; container-type: inline-size; }
  .line { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
  .line strong { margin-right: auto; font-size: calc(clamp(38px, 13cqw, 60px) * min(var(--big), 1.1)); line-height: 1; font-weight: var(--w7); color: var(--time); font-variant-numeric: tabular-nums; }
  .line strong.paused { color: var(--dim); }
  .sq { width: 42px; height: 42px; padding: 0; }
  .act { height: 42px; padding: 0 16px; }
  .wide { height: 42px; padding: 0 14px; }
  .lens { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 10px; }
  .bars { height: 12px; margin-top: 12px; }
  .gauges { display: grid; grid-template-columns: repeat(auto-fit, minmax(84px, 1fr)); gap: 10px; }
  .gauge { display: flex; flex-direction: column; align-items: center; gap: 5px; min-width: 0; padding: 10px 10px 8px; color: var(--txt); }
  button.gauge:hover { background: var(--btn); }
  .pm { align-self: stretch; display: flex; gap: 6px; margin-top: auto; }
  .pm button { flex: 1; height: 34px; padding: 0; font-size: 20px; line-height: 1; font-family: var(--font); }
  .pm button:disabled { opacity: .4; }
  .cells { align-self: stretch; display: flex; flex-direction: column-reverse; gap: 3px; flex: 1 1 64px; min-height: 64px; }
  .cells i { flex: 1; border-radius: min(2px, var(--r)); background: var(--segoff); }
  .cells i.on { background: var(--seg); }
  .gauge b { max-width: 100%; font-size: calc(18px * var(--big)); line-height: 1.05; font-weight: var(--w7); white-space: nowrap; }
  .name { max-width: 100%; font-size: calc(15px * var(--big)); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .split { display: flex; justify-content: space-between; align-items: center; gap: 10px; }
  .under { margin: -2px 0; }
  .slim { min-height: 30px; padding: 2px 10px; font-size: calc(14px * var(--big)); }
  .warn { color: var(--yellow); min-width: 0; text-align: left; }
  form { display: flex; align-items: center; gap: 6px; padding: 2px 6px 2px 14px; background: var(--well); border-radius: var(--r); }
  form:focus-within { outline: 2px solid var(--act); }
  input { flex: 1; min-width: 0; height: 44px; padding: 0; border: 0; background: none; font-size: calc(18px * var(--big)); color: var(--txt); }
  input::placeholder { color: var(--dim); opacity: 1; }
  .task { flex: 1 1 160px; height: 42px; padding: 0 12px; background: var(--well); border-radius: var(--rs); }
  form .key { height: 36px; padding: 0 10px; font-size: calc(15px * var(--big)); white-space: nowrap; }
  .pad { padding: 12px 14px; }
  h2 { margin: 0; font-size: calc(18px * var(--big)); font-weight: var(--w6); color: var(--head); }
  p { margin: 10px 0; }
  .todo { display: flex; align-items: center; gap: 4px; min-height: 44px; }
  .tick { flex: none; display: grid; place-items: center; width: 32px; height: 44px; margin-left: -6px; padding: 0; background: none; }
  .tick i { width: 20px; height: 20px; border: 2px solid var(--head); border-radius: var(--rs); }
  .tick:hover i { background: var(--head); }
  .what { flex: 1; min-width: 0; padding: 6px 0; background: none; color: var(--txt); text-align: left; overflow-wrap: anywhere; }
  .what:hover { background: none; color: var(--head); }
  .dim { flex: none; font-size: calc(15px * var(--big)); color: var(--dim); }
  .fold { display: flex; justify-content: space-between; width: 100%; min-height: 40px; align-items: center; padding: 0; background: none; color: var(--dim); }
  .fold:hover { background: none; color: var(--txt); }
  .link { display: flex; justify-content: space-between; align-items: center; gap: 12px; min-height: 46px; padding: 6px 14px; color: var(--txt); text-align: left; }
  .link:hover { background: var(--btn); }
  /* Panels shared with the dashboard keep their own, denser lettering. */
  .native { font: 13px/1.45 var(--font); }
</style>
