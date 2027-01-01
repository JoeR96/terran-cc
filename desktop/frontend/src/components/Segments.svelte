<script>
  // A row of timer segments that go out as the time runs down.
  let { lit, total = 25 } = $props()
</script>

<div class="segs" aria-hidden="true">
  {#each { length: total } as _, i (i)}<i class:on={i < lit}></i>{/each}
</div>

<style>
  .segs { display: flex; gap: 4px; height: 100%; }
  i { flex: 1; min-width: 0; border-radius: min(2px, var(--r)); background: var(--segoff); }
  i.on { background: var(--seg); }
</style>
