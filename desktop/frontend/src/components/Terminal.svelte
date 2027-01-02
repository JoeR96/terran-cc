<script>
  import { onMount, onDestroy } from 'svelte'
  import { Terminal } from '@xterm/xterm'
  import { FitAddon } from '@xterm/addon-fit'
  import '@xterm/xterm/css/xterm.css'
  import { termURL } from '../lib/api.js'

  // A live terminal: Claude Code, or a shell for commands. tccd runs one of
  // each and keeps it going; this only shows it, so closing the widget or the
  // app never ends it.
  let { kind = 'claude' } = $props()
  let host
  let term, fit, ws, retry, observer
  let dead = false
  let status = $state('connecting…')

  // Windows Terminal "Campbell" colours on the window's own background: the
  // terminal draws on a canvas, so it is told when the theme changes.
  const css = n => getComputedStyle(document.documentElement).getPropertyValue(n).trim()
  const colours = () => ({
    background: css('--bg'), foreground: css('--text'), cursor: css('--accent'), cursorAccent: css('--bg'),
    selectionBackground: '#585858',
    black: '#0c0c0c', red: '#c50f1f', green: '#13a10e', yellow: '#c19c00', blue: '#0037da', magenta: '#881798', cyan: '#3a96dd', white: '#cccccc',
    brightBlack: '#767676', brightRed: '#e74856', brightGreen: '#16c60c', brightYellow: '#f9f1a5', brightBlue: '#3b78ff', brightMagenta: '#b4009e', brightCyan: '#61d6d6', brightWhite: '#f2f2f2',
  })
  const recolour = () => term && (term.options.theme = colours())

  const send = m => ws?.readyState === WebSocket.OPEN && ws.send(JSON.stringify(m))
  const sendSize = () => term && send({ t: 'r', c: term.cols, r: term.rows })

  function connect() {
    ws = new WebSocket(termURL(kind))
    ws.binaryType = 'arraybuffer'
    ws.onopen = () => {
      status = ''
      term.reset() // the server replays the scrollback on every connect
      sendSize()
    }
    ws.onmessage = e => term.write(typeof e.data === 'string' ? e.data : new Uint8Array(e.data))
    ws.onclose = () => {
      if (dead) return
      status = 'reconnecting…'
      clearTimeout(retry)
      retry = setTimeout(connect, 2000)
    }
  }

  onMount(() => {
    term = new Terminal({
      theme: colours(),
      fontFamily: '"CaskaydiaCove NF", "CaskaydiaCove Nerd Font", "Cascadia Code", Consolas, monospace',
      fontSize: kind === 'shell' ? 11 : 12,
      cursorBlink: true,
      scrollback: 5000,
      allowProposedApi: true,
    })
    fit = new FitAddon()
    term.loadAddon(fit)
    term.open(host)
    // With text selected, Ctrl+C copies it instead of stopping the command.
    if (kind === 'shell')
      term.attachCustomKeyEventHandler(e => {
        if (e.type !== 'keydown' || !e.ctrlKey || e.shiftKey || e.altKey || e.key.toLowerCase() !== 'c' || !term.hasSelection()) return true
        e.preventDefault()
        navigator.clipboard.writeText(term.getSelection()).catch(() => {})
        term.clearSelection()
        return false
      })
    term.onData(d => send({ t: 'i', d }))
    observer = new ResizeObserver(() => {
      try {
        fit.fit()
        sendSize()
      } catch {}
    })
    observer.observe(host)
    document.documentElement.addEventListener('tcc:theme', recolour)
    connect()
  })

  onDestroy(() => {
    dead = true
    document.documentElement.removeEventListener('tcc:theme', recolour)
    clearTimeout(retry)
    observer?.disconnect()
    ws?.close()
    term?.dispose()
  })
</script>

<div class="wrap">
  <div class="term" bind:this={host}></div>
  {#if status}<div class="st faint">{status}</div>{/if}
</div>

<style>
  .wrap { position: relative; flex: 1; width: 100%; min-width: 0; height: 100%; min-height: 0; display: flex; }
  .term { flex: 1; min-width: 0; min-height: 0; background: var(--bg); border-radius: 4px; padding: 4px; }
  .term :global(.xterm) { height: 100%; }
  .st { position: absolute; right: 8px; bottom: 6px; font-size: 10px; }
</style>
