# Terran CC

Terran CC is Joe's command centre. It keeps project tickets, personal to-dos, daily habits and a Pomodoro timer in one place. You drive it from the terminal, from Claude Code and from the Stream Deck.

This repo holds the `tccd` service, the `tcc` command and the desktop app. The Stream Deck plugin comes next. The design is in `docs/superpowers/specs/2026-10-17-terran-cc-design.md`.

## Install

You need Go 1.25 or later and Node 24.

```powershell
pwsh -File scripts/install.ps1
```

This builds `tcc`, `tccw`, `tccd` and `tcc-desktop` into your Go bin folder, adds Terran CC and Terran CC Widget to the Start Menu, starts the widget when you sign in, and installs the `terran-cc` Claude skill. Add `-DispatchTasks` to also replace your `dispatch-tasks` skill with the version that reads tickets from Terran CC. The script backs up the old one first.

You never start `tccd` yourself. The first `tcc` command starts it in the background. If you install a newer version, `tcc` replaces the old service by itself. `tcc service status`, `tcc service stop` and `tcc service restart` are there if you need them.

Your data lives in `%APPDATA%\terran-cc`: the database (`tcc.db`), the service log (`tccd.log`) and attachments. Set `TCC_HOME` to use a different folder.

## Desktop app

Open **Terran CC** from the Start Menu (or run `tcc-desktop`). It starts the service if needed and puts an icon in the tray. Closing every window keeps it running in the tray; use the tray menu to bring windows back or to quit.

Open **Terran CC Widget** (or run `tcc-desktop --widget`) for just the side widget. This is what starts when you sign in. Opening Terran CC or clicking the tray icon later brings back your dashboard and pop-outs where you left them.

- **Dashboard**: a snap grid of widgets. Click **Edit layout** to drag widgets by their header, resize them from the corner, add or remove them. Use the board menu (top left) to make one board per monitor. Each dashboard window remembers its board, monitor and size.
- **Side widget**: a strip down the side. It sits behind other windows like any app until you pin it (📌 or Ctrl+T). Keys along the bottom switch between its pages:
  - **Today**: the focus timer (pick a length, or ⋯ for more lengths and to name the task), a gauge for each habit (**−** and **+** take one off or add one; **Edit amounts** to type an amount or weigh in), one box that adds a to-do or logs something you just did, today's to-dos, and rows for training, projects, OSRS, and Claude with a PowerShell terminal under it (drag the line between them to resize). **All lists** opens the full tree of Me, Work, Tech and OSRS, where you drag to reorder.
  - **Vault**: your Obsidian notes.
  - **Theme** (the half circle): Ember, Terran, Gielinor or Ash. It is kept on this PC and only changes the side widget.

  A pomodoro (`tcc timer toggle`) or a focus session fills the widget with segments that go out as the time runs down. **Hide** brings the rest back while it runs, and **Full** shows it again.

  Made wider than 560 px, the panels sit in columns, to-dos first, with the timer and habits below them.
- **Assistant**: a chat box with a model in the loop, using OpenCode Go. Tell it things like "idea for bonanza: exploding barrels" or "osrs short term: prep for raids s4". It changes to-dos, tickets, habits and the timer through the same API as the app, and lists what it did.
  - The key is read from opencode's `auth.json`, so connect OpenCode Go in opencode first. You can also set `TCC_OPENCODE_KEY`.
  - The model is `glm-5.3-flash`. Change it with `TCC_ASSIST_MODEL`.
- **Pop-outs**: the ⤢ on any widget opens it in its own small always-on-top window. 📌 toggles always-on-top.
- **Project pages**: click a project in the top bar. Drag cards between lanes; drop a card on another in Up next to reorder. Click a card to edit it, paste a screenshot to attach it, and sign off Review items.
- **Ctrl + mouse wheel** zooms a window, handy on 4K screens.

Windows reopen where you left them. A window whose monitor is gone opens on the primary.

The frontend can also run in a browser for development: `cd desktop/frontend; npm run dev`, then open `http://localhost:5173/?token=<token from daemon.json>`.

## Everyday commands

```text
tcc status                          today: habits, timer, to-dos, work in progress
tcc todo "Book barber"              personal to-do for today
tcc todo "Renew insurance" --when month
tcc add "Fix bot melee" --project bdtv-bonanza --kind bug
tcc add "Stairs look odd" --project bdtv-bonanza --inbox
tcc ls --project bdtv-bonanza       open tickets (add --all for done ones)
tcc next --project bdtv-bonanza     Up next, in order
tcc show 12                         everything about #12
tcc edit 12 --status up_next --position 1 --why-first "biggest change"
tcc done 12

tcc habit                           today's habits and the streak
tcc habit log water                 add one step (250 ml)
tcc habit log protein +40
tcc habit log walks
tcc habit log creatine toggle

tcc timer start --item 12           focus on #12
tcc timer toggle                    start, pause or resume
tcc timer config --focus 50
```

Add `--json` to any command for machine-readable output.

## Projects

```text
tcc project add "BDTV Bonanza" --repo C:\Users\Administrator\TheExecutioner-Remake-Unity
tcc project ls
tcc project show bdtv-bonanza
```

A ticket moves through `inbox → backlog → up_next → in_progress → review → done`. `someday` holds parked work. Claude moves its finished tickets to Review. You check the evidence and mark them Done.

## Habits from 99-Strength

99-Strength, the training app, can own the habits. Terran CC then shows and logs 99-Strength's habits instead of its own. The habit widget, `tcc habit`, `tcc status` and the Stream Deck buttons all follow. Until you connect, nothing changes.

### Connect

1. In 99-Strength, make a personal API token. It starts with `nns_pat_`.
2. Run `tcc strength connect --api https://api-99strength.enjoeneer.dev/api/v1`.
3. Paste the token when asked. Nothing shows as you type.

You can also pipe the token in: `Get-Clipboard | tcc strength connect --api <address>`. `--token` works too, but it leaves the token in your shell history.

Terran CC checks the token with 99-Strength first. It only saves a token that works. The token lives in Windows Credential Manager, under `terran-cc:99-strength:<data folder>`. It is never written to `tcc.db`, the log or any output.

```text
tcc strength status                 the connection, last sync, changes waiting
tcc strength sync                   send waiting changes and read today again, now
tcc strength connect                renew the token (the address is remembered)
tcc strength disconnect             forget the token, go back to local habits
```

### What changes

- Counters go up in ones. Water is bottles, not millilitres: `tcc habit log water` adds one bottle. `+250` is refused.
- Each counter has a minimum as well as a target. Reaching the minimum keeps the streak. The widget marks it on the bar; `tcc habit` shows `(min 4)`.
- The weigh-in takes a number: `tcc habit log weigh-in 94.6`. It is saved as your body weight too.
- Names are matched as before, and by any word in the name: `water`, `walks`, `creatine`, `weigh-in`.
- The streak is 99-Strength's. One missed day is forgiven; two in a row end it.
- A habit named **Focus sessions** goes up by one when a pomodoro focus session runs to its end. Skipping, stopping and one-off countdowns do not count. This works with local habits too.
- `tcc habit add` adds the habit in 99-Strength (`--min` sets the minimum). One you archived there under the same name comes back with its history. You edit habits in 99-Strength; `tcc habit edit` says so.
- `--json` output has `"source": "99-strength"` (or `"local"`), plus `minimum`, `min_hit`, `kind`, `pending` and a `sync` block.

### When 99-Strength is offline

The widget keeps showing the last values it read, marked "Offline" with the time. You can keep logging. Each change is saved on this PC and marked ⟳. Terran CC sends the changes in order when 99-Strength is back. It tries again by itself, at most a minute apart.

Taps on a counter are sent late as taps, so they add to anything you logged on your phone in the meantime. Each one carries its own key, so sending it twice cannot count twice. For a tick, a weigh-in or an exact value (`=5`), the later change wins.

If 99-Strength stops accepting the token, the widget and `tcc status` say "token needs renewing". The values and waiting changes stay. Run `tcc strength connect` and paste a new token.

### Go back to local habits

Run `tcc strength disconnect`. It deletes the token and the saved 99-Strength values. Your local habits and their history were never touched, so they show again as you left them. If changes are still waiting, it stops and tells you. Run `tcc strength sync` first, or add `--force` to drop them.

## Training from 99-Strength

Once 99-Strength is connected, Terran CC also shows your training plan. Nothing to set up.

- `tcc status` has a line for it: `🏋 Today: Upper A (planned) · finisher: Stair 10 min`. Done sessions get a ✓. On a rest day, or once today is done, it adds the next planned day: `Up next: Tue 24 Nov Upper B — Bench Press 5×5+ @ 75 kg`.
- `tcc workout` prints today's sessions, and for a lift every set: `75 kg × 5`. The last set of a main lift is AMRAP and shows the reps to beat: `75 kg × 10+ (AMRAP)`. On a rest day it shows the next planned day and says so.
- `tcc workout tomorrow`, `tcc workout next` and `tcc workout 2026-11-24` show other days. Weights for later days can still change if you finish sessions before then.
- The desktop widget shows a Training card under the habits: today, and up next. Hover a lift to see every set.

If 99-Strength is offline you see the last plan read, with the time it was read. Without an active plan in 99-Strength it says so. `--json` works on both commands.

## Stream Deck buttons

Use the Stream Deck's built-in "Open" (System) action and point it at `tccw.exe` in your Go bin folder, with these arguments. `tccw` is the same as `tcc` but runs without a console window, so nothing flashes on screen when you press a button.

| Button | Arguments |
|--------|-----------|
| Start / pause the timer | `timer toggle` |
| Skip to the next phase | `timer skip` |
| Water +250 ml | `habit log water` |
| Walk done | `habit log walks` |
| Supplements taken | `habit log creatine toggle` |

With habits from 99-Strength the same buttons work. The water button then adds one bottle, and the supplements button ticks Creatine.

A plugin with a live countdown key is planned.

## Repo layout

```text
cmd/tccd          the service
cmd/tcc           the command line
desktop/          the desktop app (Wails shell + Svelte frontend in desktop/frontend)
internal/core     the rules (every client goes through these)
internal/store    storage interface; sqlite/ implements it
internal/api      HTTP JSON API and the live event stream
internal/timer    Pomodoro state machine
internal/strength habits from 99-Strength: API client, saved values, queue of changes
internal/client   Go client used by tcc
internal/cli      tcc commands
skills/           Claude Code skills
scripts/          install script
```

## Development

```powershell
go test ./...
go -C desktop test ./...
cd desktop/frontend; npm test
```

To try habits from 99-Strength without the real thing, run the stand-in server. It prints a token to connect with. Use a spare data folder so your own install is left alone:

```powershell
go run ./internal/strength/strengthtest/fakeserver -state fake.json
$env:TCC_HOME = "$env:TEMP\tcc-try"; $env:TCC_ADDR = "127.0.0.1:47931"
tcc strength connect --api http://127.0.0.1:5099/api/v1
```

Stop the stand-in to see the offline state. Start it again to see the waiting changes go through. Screenshots of each state are in `docs/screens/strength-habits/`.
