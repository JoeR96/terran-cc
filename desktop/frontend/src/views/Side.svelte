<script>
  import { db } from '../lib/store.svelte.js'
  import { shell, conn } from '../lib/api.js'
  import { dayLabel, mmss } from '../lib/format.js'
  import { REMOTE } from '../lib/strength.js'
  import { loadShut, saveShut, flip } from '../lib/sections.js'
  import Timer from '../components/Timer.svelte'
  import FocusPanel from '../components/FocusPanel.svelte'
  import Today from '../components/Today.svelte'
  import ThemePicker from '../components/ThemePicker.svelte'
  import Habits from '../components/Habits.svelte'
  import TodoTree from '../components/TodoTree.svelte'
  import Goals from '../components/Goals.svelte'
  import ProjectTree from '../components/ProjectTree.svelte'
  import ItemDrawer from '../components/ItemDrawer.svelte'
  import Terminal from '../components/Terminal.svelte'
  import Notes from '../components/Notes.svelte'
  import Vault from '../components/Vault.svelte'
  import OsrsView from '../components/OsrsView.svelte'
  import Split from '../components/Split.svelte'
  import Dock from '../components/Dock.svelte'
  import Training from '../components/Training.svelte'
  import Section from '../components/Section.svelte'
  import { normalize, defaultLayout, closedPanels, reopen, LABELS } from '../lib/dock.js'
  import { route } from '../lib/route.svelte.js'
  import { loadTheme, saveTheme, applyTheme } from '../lib/themes.js'
  import '../fonts.css'

  // Wider than this, the widget is a dock of panels (to-dos first) with the
  // timer and habits below it. Narrower, it is the Console: one page at a
  // time, with Today, Vault and the theme list along the bottom.
  const WIDE = 560
  // Wider still, the timer and habits share one band.
  const WIDER = 1100

  let width = $state(0)
  let menu = $state(false)
  let drawer = $state(null)
  let onTop = $state(route.query.get('top') !== '0')
  const wide = $derived(width >= WIDE)
  const wider = $derived(width >= WIDER)

  // A pomodoro or a lock-in countdown takes over the widget, with segments
  // that go out, until it ends or is hidden. A plain countdown doesn't.
  let dismissed = $state(false)
  const t = $derived(db.timer)
  const locking = $derived(!!t && t.state !== 'idle' && (!!t.label || t.countdown === false))
  const onfull = $derived(locking ? () => (dismissed = false) : null)
  $effect(() => {
    if (!locking) dismissed = false
  })

  function setTop() {
    onTop = !onTop
    shell('top', { on: onTop })
    menu = false
  }
  const openItem = it => (drawer = it.id)
  // Ctrl+T toggles always-on-top while the widget has focus.
  function onKey(e) {
    // Inside a terminal, keys belong to it.
    if (e.target?.closest?.('.xterm')) return
    if (e.ctrlKey && !e.shiftKey && !e.altKey && e.key.toLowerCase() === 't') {
      e.preventDefault()
      setTop()
    }
  }

  // The bottom-right box holds the assistant or the notes scratchpad.
  const read = () => {
    try {
      return localStorage.getItem('tcc.side.tab') || 'chat'
    } catch {
      return 'chat'
    }
  }
  let tab = $state(read())
  // Sections folded to just their header, kept per window.
  const disk = { getItem: k => localStorage.getItem(k), setItem: (k, v) => localStorage.setItem(k, v) }
  let shut = $state(loadShut(disk))
  const isOpen = k => !shut.includes(k)
  const fold = k => () => saveShut(disk, (shut = flip(shut, k)))

  // What a folded section still tells you.
  const timerNote = $derived(t && t.state !== 'idle' ? `${mmss(t.remaining_s)}${t.state === 'paused' ? ' paused' : ''}` : '')
  // 99-Strength's habits show the streak themselves.
  const openHabitsNote = $derived(db.habitSource === REMOTE ? '' : `🔥${db.streak}`)
  const habitsNote = $derived(`${db.habits.filter(h => h.hit).length} / ${db.habits.length} · 🔥${db.streak}`)
  // Wide layouts are a dock: panels in tab groups you drag between, with
  // columns and stacks you resize. Kept per window.
  let layout = $state(normalize((() => { try { return JSON.parse(localStorage.getItem('tcc.dock')) } catch { return null } })()))
  function setLayout(l) {
    layout = l
    try {
      localStorage.setItem('tcc.dock', JSON.stringify(l))
    } catch {}
  }
  function resetLayout() {
    setLayout(defaultLayout())
    menu = false
  }

  // Goals and OSRS can show stacked, with a divider, instead of as tabs;
  // so can Claude and the scratchpad.
  const keep = (k, d) => {
    try {
      return localStorage.getItem(k) ?? d
    } catch {
      return d
    }
  }
  const put = (k, v) => {
    try {
      localStorage.setItem(k, v)
    } catch {}
  }
  let midSplit = $state(keep('tcc.side.midsplit', '0') === '1')
  let boxSplit = $state(keep('tcc.side.boxsplit', '0') === '1')
  const toggleMidSplit = () => put('tcc.side.midsplit', (midSplit = !midSplit) ? '1' : '0')
  const toggleBoxSplit = () => put('tcc.side.boxsplit', (boxSplit = !boxSplit) ? '1' : '0')
  // The middle column swaps between goals + projects and the OSRS view.
  let mid = $state((() => { try { return localStorage.getItem('tcc.side.mid') || 'goals' } catch { return 'goals' } })())
  function setMid(t) {
    mid = t
    try {
      localStorage.setItem('tcc.side.mid', t)
    } catch {}
  }
  function setTab(t) {
    tab = t
    try {
      localStorage.setItem('tcc.side.tab', t)
    } catch {}
  }

  let page = $state((() => { try { return localStorage.getItem('tcc.side.page') || 'hud' } catch { return 'hud' } })())
  function setPage(p) {
    page = p
    try {
      localStorage.setItem('tcc.side.page', p)
    } catch {}
  }

  let theme = $state(loadTheme(disk))
  applyTheme(theme)
  function setTheme(k) {
    theme = k
    saveTheme(disk, k)
    applyTheme(k)
  }
  const PAGES = [['hud', 'Today'], ['notes', 'Vault']]
</script>

{#snippet dockPanel(key)}
  {#if key === 'todos'}
    <div class="col"><TodoTree onopen={openItem} /></div>
  {:else if key === 'projects'}
    <div class="col"><Goals onopen={openItem} /><ProjectTree onopen={openItem} /></div>
  {:else if key === 'osrs'}
    <div class="col"><OsrsView onopen={openItem} /></div>
  {:else if key === 'claude'}
    {@render claudePane()}
  {:else if key === 'scratch'}
    <div class="col"><Notes /></div>
  {:else if key === 'training'}
    <div class="col"><Training /></div>
  {/if}
{/snippet}

{#snippet goalsPane()}
  <div class="col">
    <Goals onopen={openItem} />
    <ProjectTree onopen={openItem} />
  </div>
{/snippet}
{#snippet osrsPane()}<div class="col"><OsrsView onopen={openItem} /></div>{/snippet}
{#snippet claudeTerm()}<div class="col term"><Terminal /></div>{/snippet}
{#snippet shellTerm()}<div class="col term" role="region" aria-label="Terminal"><Terminal kind="shell" /></div>{/snippet}
{#snippet claudePane()}<Split key="claude" dir="col" defaults={[70, 30]} panes={[claudeTerm, shellTerm]} />{/snippet}
{#snippet scratchPane()}<div class="col"><Notes /></div>{/snippet}

{#snippet projectTools()}
  <span class="tabs">
    {#if !midSplit}
      <button class="ghost" class:on={mid === 'goals'} onclick={() => setMid('goals')}>Goals</button>
      <button class="ghost" class:on={mid === 'osrs'} onclick={() => setMid('osrs')}>OSRS</button>
    {/if}
    <button class="ghost" class:on={midSplit} title={midSplit ? 'Show as tabs' : 'Show both, stacked'} onclick={toggleMidSplit}>⇅</button>
  </span>
{/snippet}

{#snippet assistantTools()}
  <span class="tabs">
    {#if !boxSplit}
      <button class="ghost" class:on={tab === 'chat'} onclick={() => setTab('chat')}>Claude</button>
      <button class="ghost" class:on={tab === 'notes'} onclick={() => setTab('notes')}>Scratch</button>
    {/if}
    <button class="ghost" class:on={boxSplit} title={boxSplit ? 'Show as tabs' : 'Show both, stacked'} onclick={toggleBoxSplit}>⇅</button>
  </span>
{/snippet}

{#snippet timerSection()}
  <Section title="Timer" open={isOpen('timer')} ontoggle={fold('timer')} aside={isOpen('timer') ? '' : timerNote}>
    <Timer {onfull} />
  </Section>
{/snippet}

{#snippet habitsSection(cards = false)}
  <Section title="Habits" open={isOpen('habits')} ontoggle={fold('habits')} aside={isOpen('habits') ? openHabitsNote : habitsNote}>
    <Habits wide={cards} title={false} />
  </Section>
{/snippet}

<svelte:window onkeydown={onKey} />

<div class="sw" bind:clientWidth={width}>
  <div class="hd drag">
    <span class="hdl">
      {dayLabel(new Date((db.date || new Date().toISOString().slice(0, 10)) + 'T12:00'))}{#if wider} · 🔥 {db.streak}-day streak{/if}
      {#if conn().shell}
        <button class="ghost nodrag pin" class:on={onTop} title={onTop ? 'Always on top (Ctrl+T to turn off)' : 'Not on top (Ctrl+T to pin)'} onclick={setTop}>📌</button>
      {/if}
      {#if wide}
        <span class="pagetabs nodrag">
          <button class="ghost" class:on={page !== 'notes' && page !== 'themes'} onclick={() => setPage('hud')}>HUD</button>
          <button class="ghost" class:on={page === 'notes'} title="Your Obsidian vault" onclick={() => setPage('notes')}>Vault</button>
        </span>
      {/if}
    </span>
    <span class="nodrag btns">
      <button class="ghost" title="Menu" onclick={() => (menu = !menu)}>⋯</button>
      {#if conn().shell}
        <button class="ghost" title="Minimise" onclick={() => shell('minimise')}>–</button>
        <button class="ghost" title="Close" onclick={() => shell('close')}>✕</button>
      {/if}
    </span>
  </div>
  {#if menu}
    <div class="menu">
      <button class="ghost" onclick={() => { shell('open', { kind: 'dashboard' }); menu = false }}>Open dashboard</button>
      {#if conn().shell}
        <button class="ghost" onclick={setTop}>{onTop ? '✓ ' : ''}Always on top <span class="faint">Ctrl+T</span></button>
      {/if}
      <button class="ghost" onclick={() => { setPage('themes'); menu = false }}>Change theme</button>
      {#each closedPanels(layout) as p}
        <button class="ghost" onclick={() => { setLayout(reopen(layout, p)); menu = false }}>Show the {LABELS[p]} panel</button>
      {/each}
      <button class="ghost" onclick={resetLayout}>Reset the panel layout</button>
    </div>
  {/if}

  {#if page === 'themes'}
    <ThemePicker value={theme} onpick={setTheme} />
  {:else if page === 'notes'}
    <div class="vaultpage"><Vault /></div>
  {:else if locking && !dismissed && (wide || page === 'hud')}
    <FocusPanel {t} onhide={() => (dismissed = true)} />
  {:else if wider}
    <div class="body wide">
      <Dock {layout} panel={dockPanel} onchange={setLayout} />
      <div class="band">
        <div class="bandtimer">{@render timerSection()}</div>
        <div class="bandhabits">{@render habitsSection(true)}</div>
      </div>
    </div>
  {:else if wide}
    <div class="body wide">
      <Dock {layout} panel={dockPanel} onchange={setLayout} />
      {@render timerSection()}
      {@render habitsSection(true)}
    </div>
  {:else if page === 'projects'}
    <div class="panelpage">
      <div class="panelhead"><h1>Projects and OSRS</h1>{@render projectTools()}</div>
      {#if midSplit}
        <Split key="mid" dir="col" defaults={[45, 55]} panes={[goalsPane, osrsPane]} />
      {:else if mid === 'osrs'}
        {@render osrsPane()}
      {:else}
        {@render goalsPane()}
      {/if}
    </div>
  {:else if page === 'claude'}
    <div class="panelpage">
      <div class="panelhead"><h1>Assistant</h1>{@render assistantTools()}</div>
      {#if boxSplit}
        <Split key="box" dir="col" defaults={[70, 30]} panes={[claudePane, scratchPane]} />
      {:else if tab === 'notes'}
        {@render scratchPane()}
      {:else}
        {@render claudePane()}
      {/if}
    </div>
  {:else}
    <Today onopen={openItem} onpage={setPage} onfocus={onfull} />
  {/if}

  {#if !wide}
    <nav aria-label="Pages">
      {#each PAGES as [k, name] (k)}
        <button class="key" class:on={page === k} aria-current={page === k ? 'page' : undefined} onclick={() => setPage(k)}>{name}</button>
      {/each}
      <button class="key theme" class:on={page === 'themes'} aria-label="Change theme" title="Change theme" onclick={() => setPage('themes')}>
        <svg width="24" height="24" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9" fill="none" stroke="currentColor" stroke-width="2" /><path d="M12 3a9 9 0 0 1 0 18z" fill="currentColor" /></svg>
      </button>
    </nav>
  {/if}
</div>

{#if drawer}<ItemDrawer id={drawer} onclose={() => (drawer = null)} />{/if}

<style>
  .sw { height: 100vh; display: flex; flex-direction: column; background: var(--panel); border: 1px solid var(--line-2); }
  .hd { display: flex; justify-content: space-between; align-items: center; padding: 3px 4px 3px 10px; background: var(--panel-2); border-bottom: 1px solid var(--line); color: var(--muted); font-size: 11px; flex: none; }
  .btns button { padding: 0 6px; }
  .hdl { display: flex; align-items: center; gap: 6px; }
  .pin { padding: 0 4px; font-size: 11px; filter: grayscale(1); opacity: .35; }
  .pin.on { filter: none; opacity: 1; }
  .menu { display: flex; flex-direction: column; background: var(--panel-2); border-bottom: 1px solid var(--line); padding: 4px; }
  .menu button { text-align: left; color: var(--text); }
  .body.wide { flex: 1; min-height: 0; display: flex; flex-direction: column; overflow: hidden; }
  .col { flex: 1; min-height: 0; overflow-y: auto; background: var(--bg); border-radius: 7px; padding: 8px 10px; }
  .col.term { padding: 4px; overflow: hidden; display: flex; }
  .band { display: flex; flex: none; align-items: flex-start; border-top: 1px solid var(--line); }
  .bandhabits { flex: 1; min-width: 0; }
  .bandtimer { flex: none; width: 250px; }
  .pagetabs { display: flex; gap: 2px; margin-left: 10px; }
  .pagetabs button { font-size: 10px; letter-spacing: .07em; text-transform: uppercase; font-weight: 600; padding: 0 8px; }
  .pagetabs button.on { color: var(--text); background: var(--btn); }
  .vaultpage { flex: 1; min-height: 0; }
  .panelpage { flex: 1; min-height: 0; display: flex; flex-direction: column; gap: 8px; padding: 12px 14px 14px; }
  .panelhead { display: flex; justify-content: space-between; align-items: center; gap: 10px; }
  .panelhead h1 { margin: 0; font: var(--w6) calc(18px * var(--big)) / 1.3 var(--face); color: var(--head); }
  nav { flex: none; display: flex; gap: 6px; padding: 8px 14px 12px; background: var(--well); }
  nav button { flex: 1; height: 56px; font: var(--w6) calc(18px * var(--big)) / 1 var(--face); }
  nav .theme { flex: none; width: 56px; display: grid; place-items: center; padding: 0; }
  .sw :global(.plate) { background: var(--plate); color: var(--txt); border-radius: var(--r); box-shadow: var(--edge); clip-path: var(--clip); }
  .sw :global(.key) { background: var(--key); color: var(--onkey); border-radius: var(--rs); }
  .sw :global(.key:hover) { background: var(--btn-hover); color: var(--txt); }
  .sw :global(.key.on) { background: var(--sel); color: var(--onsel); }
  .sw :global(.act) { background: var(--act); color: var(--onact); border-radius: var(--rs); font-weight: var(--w7); }
  .sw :global(.act:hover) { background: var(--act); filter: brightness(1.08); }
  .sw :global(button:focus-visible) { outline: 2px solid var(--txt); outline-offset: -2px; }
  .tabs { display: flex; gap: 2px; flex: none; }
  .tabs button { font-size: 10px; letter-spacing: .07em; text-transform: uppercase; font-weight: 600; padding: 1px 6px; }
  .tabs button.on { color: var(--text); background: var(--btn); }
</style>
