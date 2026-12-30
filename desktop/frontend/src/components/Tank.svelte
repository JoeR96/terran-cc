<script>
  import { mmss, level } from '../lib/format.js'

  // The running timer as a tall tank of liquid that drains to empty. The time
  // is drawn twice, light on the empty part and dark on the liquid, so it
  // stays readable as the surface passes it.
  let { t, onclick } = $props()

  const PHASES = { focus: 'Focus', short_break: 'Short break', long_break: 'Long break' }
  const full = $derived(100 * level(t))
  const name = $derived(t.label || PHASES[t.phase] || 'Focus')
  // Two wavelengths wide, sliding one: the loop has no seam.
  const WAVE = 'M0 10 C 25 0 25 0 50 10 S 75 20 100 10 S 125 0 150 10 S 175 20 200 10 V 21 H 0 Z'
</script>

{#snippet face()}
  <span class="time">{mmss(t.remaining_s)}</span>
  <span class="name">{t.state === 'paused' ? 'Paused' : name}</span>
{/snippet}

<button class="tank" class:break={t.phase !== 'focus'} class:paused={t.state === 'paused'}
  style="--full: {full}%" title="Click to show the whole widget" {onclick}>
  <span class="face">{@render face()}</span>
  <span class="surface" aria-hidden="true">
    <svg class="back" viewBox="0 0 200 20" preserveAspectRatio="none"><path d={WAVE} /></svg>
    <svg viewBox="0 0 200 20" preserveAspectRatio="none"><path d={WAVE} /></svg>
  </span>
  <span class="liquid" aria-hidden="true">
    {#each [12, 31, 48, 67, 85] as x, i (x)}
      <i style="left: {x}%; animation-delay: {-i * 2.3}s; animation-duration: {8 + (i % 3) * 3}s"></i>
    {/each}
    <span class="face dark">{@render face()}</span>
  </span>
</button>

<style>
  .tank { --liquid: var(--accent); --deep: #a84a05; position: relative; flex: 1; min-height: 0; padding: 0; border-radius: 0; overflow: hidden; background: var(--bg); }
  .tank:hover { background: var(--bg); }
  .tank.break { --liquid: var(--cyan); --deep: #1d6f78; }
  .tank.paused { --liquid: #8a8a8a; --deep: #4a4a4a; }
  .face { position: absolute; inset: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; color: var(--liquid); }
  .face.dark { color: var(--bg); }
  .time { font-size: clamp(40px, 24vw, 160px); font-weight: 700; line-height: 1; font-variant-numeric: tabular-nums; }
  .name { font-size: clamp(14px, 4vw, 28px); max-width: 90%; text-align: center; overflow-wrap: anywhere; }
  .liquid { position: absolute; inset: 0; background: linear-gradient(var(--liquid) calc(100% - var(--full)), var(--deep)); clip-path: inset(calc(100% - var(--full)) 0 0 0); transition: clip-path 1s linear; }
  .surface { position: absolute; left: 0; right: 0; height: 18px; bottom: calc(var(--full) - 1px); transition: bottom 1s linear; }
  .surface svg { position: absolute; left: 0; bottom: 0; width: 200%; height: 100%; fill: var(--liquid); animation: slide 5s linear infinite; }
  .surface svg.back { opacity: .4; bottom: 5px; animation-duration: 8s; animation-direction: reverse; }
  .liquid i { position: absolute; bottom: -12px; width: 8px; height: 8px; border-radius: 50%; background: rgba(255, 255, 255, .28); animation: rise 9s linear infinite; }
  .paused .surface svg, .paused .liquid i { animation-play-state: paused; }
  @keyframes slide { to { transform: translateX(-50%); } }
  @keyframes rise { to { bottom: 100%; opacity: 0; } }
  @media (prefers-reduced-motion: reduce) {
    .surface svg, .liquid i { animation: none; }
  }
</style>
