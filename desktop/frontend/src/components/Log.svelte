<script>
  import { db, projectOf } from '../lib/store.svelte.js'
  import { doneLog, GROUP } from '../lib/console.js'
  import { timeOf } from '../lib/format.js'

  // What got finished, day by day.
  let { onopen } = $props()

  const days = $derived(doneLog(db.items))
</script>

<div class="page">
  {#each days as d (d.day)}
    <h2>{d.label}</h2>
    <div class="plate">
      {#each d.items as it (it.id)}
        <button class="row" title="Open #{it.id}" onclick={() => onopen(it)}>
          <span class="dim">{timeOf(it.done_at)}</span><span class="name">{it.title}</span>
          <span class="dim">{it.project_id ? projectOf(it.project_id)?.name || 'Project' : GROUP[it.context || 'irl']}</span>
        </button>
      {/each}
    </div>
  {:else}
    <p>Nothing finished yet. Tick a to-do, or choose Done it on Today to log something.</p>
  {/each}
</div>

<style>
  .page { flex: 1; min-height: 0; overflow-y: auto; padding: 0 14px 14px; font: calc(17px * var(--big)) / 1.35 var(--face); }
  h2 { margin: 0; padding: 16px 0 8px; font-size: calc(18px * var(--big)); font-weight: var(--w6); color: var(--head); }
  .plate { padding: 4px 14px; }
  .row { display: flex; align-items: center; gap: 12px; width: 100%; min-height: 48px; padding: 6px 0; background: none; color: var(--txt); text-align: left; }
  .row:hover { background: none; color: var(--head); }
  .name { flex: 1; min-width: 0; overflow-wrap: anywhere; }
  .dim { flex: none; font-size: calc(14px * var(--big)); color: var(--dim); font-variant-numeric: tabular-nums; }
  p { color: var(--dim); padding-top: 12px; }
</style>
