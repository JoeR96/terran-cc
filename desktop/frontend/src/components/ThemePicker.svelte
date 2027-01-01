<script>
  import { THEMES } from '../lib/themes.js'

  let { value, onpick } = $props()
</script>

<div class="page">
  <h1>Theme</h1>
  {#each THEMES as t (t.key)}
    <button class="plate" class:on={t.key === value} aria-pressed={t.key === value} onclick={() => onpick(t.key)}>
      <span class="sw" aria-hidden="true" style="background: {t.hull}; border-color: {t.plate}">
        <i style="height: 100%; background: {t.plate}"></i><i style="height: 70%; background: {t.seg}"></i><i style="height: 45%; background: {t.time}"></i>
      </span>
      <span class="words"><b>{t.name}</b><span>{t.note}</span></span>
      {#if t.key === value}<span>On</span>{/if}
    </button>
  {/each}
</div>

<style>
  .page { flex: 1; min-height: 0; overflow-y: auto; padding: 0 14px 14px; display: flex; flex-direction: column; gap: 10px; font: calc(15px * var(--big)) / 1.35 var(--face); }
  h1 { margin: 18px 0 2px; font-size: calc(22px * var(--big)); font-weight: var(--w6); color: var(--head); }
  button { flex: none; display: flex; align-items: center; gap: 14px; min-height: 84px; padding: 10px 14px; text-align: left; }
  button.on { background: var(--sel); color: var(--onsel); }
  .sw { display: flex; flex: none; align-items: flex-end; gap: 5px; width: 92px; height: 56px; padding: 7px; border: 1px solid; border-radius: 4px; }
  .sw i { flex: 1; border-radius: 2px; }
  .words { flex: 1; min-width: 0; }
  .words b { display: block; font-size: calc(20px * var(--big)); font-weight: var(--w6); }
</style>
