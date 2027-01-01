<script>
  import { act } from '../lib/store.svelte.js'
  import { mmss, level } from '../lib/format.js'
  import { drained } from '../lib/console.js'
  import Segments from './Segments.svelte'

  // A running focus session or lock-in, filling the side widget.
  let { t, onhide } = $props()

  const PHASES = { focus: 'Focus', short_break: 'Short break', long_break: 'Long break' }
  const paused = $derived(t.state === 'paused')
</script>

<section class="plate">
  <div class="top">
    <h1>{t.label || PHASES[t.phase] || 'Focus'}</h1>
    <button class="key small" title="Show the whole widget; the timer keeps going" onclick={onhide}>Hide</button>
  </div>
  <div class="time" class:paused role="timer">{mmss(t.remaining_s)}</div>
  <div class="bars" class:paused><Segments lit={drained(level(t), 25)} /></div>
  <div class="ctl">
    <button class="act" onclick={() => act.timer('toggle')}>{paused ? 'Resume' : 'Pause'}</button>
    <button class="key" onclick={() => act.timer('stop')}>Stop</button>
  </div>
</section>

<style>
  section { flex: 1; min-height: 0; margin: 14px; padding: 22px; display: flex; flex-direction: column; container-type: inline-size; font-family: var(--face); }
  .top { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
  h1 { margin: 0; min-width: 0; font-size: calc(22px * var(--big)); line-height: 1.2; font-weight: var(--w6); overflow-wrap: anywhere; }
  .time { margin: 32px 0; text-align: center; font-size: calc(36cqw * min(var(--big), 1.15)); line-height: 1; font-weight: var(--w7); color: var(--time); font-variant-numeric: tabular-nums; }
  .time.paused { color: var(--dim); }
  .bars { flex: 1; min-height: 40px; max-height: 420px; margin-bottom: 28px; }
  .bars.paused { opacity: .5; }
  .ctl { display: flex; gap: 10px; margin-top: auto; }
  .ctl button { height: 60px; font-size: calc(20px * var(--big)); }
  .act { flex: 2; }
  .key { flex: 1; }
  .small { flex: none; height: 36px; padding: 0 14px; font-size: calc(15px * var(--big)); }
</style>
