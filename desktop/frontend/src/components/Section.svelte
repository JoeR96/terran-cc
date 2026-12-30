<script>
  // One side-widget section. Click the header to fold it to a single line.
  // aside is a short summary; tools are extra header buttons, only while open.
  // fill gives the body a fixed height for panels that scroll on their own.
  let { title, open, ontoggle, aside = '', tools = null, fill = false, children } = $props()
</script>

<section class="sec" class:fill={fill && open}>
  <div class="top" class:open>
    <button class="ghost fold" aria-expanded={open} title={open ? 'Fold away' : 'Open'} onclick={ontoggle}>
      <span class="caret">{open ? '▾' : '▸'}</span><span class="name">{title}</span>
      {#if aside}<span class="aside">{aside}</span>{/if}
    </button>
    {#if open && tools}{@render tools()}{/if}
  </div>
  {#if open}<div class="in">{@render children()}</div>{/if}
</section>

<style>
  .sec { flex: none; padding: 6px 10px; border-bottom: 1px solid var(--line); }
  .top { display: flex; align-items: center; gap: 2px; }
  .top.open { margin-bottom: 5px; }
  .fold { flex: 1; min-width: 0; display: flex; align-items: center; gap: 4px; padding: 2px 0; text-align: left; font-size: 10px; font-weight: 600; }
  .fold:hover { background: none; }
  .caret { width: 10px; flex: none; }
  .name { letter-spacing: .07em; text-transform: uppercase; white-space: nowrap; }
  .aside { margin-left: auto; font-size: 11px; font-variant-numeric: tabular-nums; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .fill { height: 420px; display: flex; flex-direction: column; }
  .fill .in { flex: 1; min-height: 0; display: flex; flex-direction: column; }
</style>
