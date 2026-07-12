# pomodoro-charm

A pomodoro timer TUI built with Go and [Charm](https://charm.land/)
(Bubble Tea, Bubbles, Lip Gloss).

<p align="center">
  <img src="assets/screenshot.png" alt="pomodoro-charm TUI showing a short break timer, cycle progress dots, and keybindings" width="470">
</p>

## Run

```sh
go run .
```

Or build a binary:

```sh
go build -o pomodoro .
./pomodoro
```

## Options

| Flag        | Default | Description                        |
|-------------|---------|------------------------------------|
| `-focus`    | `25m`   | Focus session length               |
| `-short`    | `5m`    | Short break length                 |
| `-long`     | `15m`   | Long break length                  |
| `-sessions` | `4`     | Focus sessions before a long break |

Example: `./pomodoro -focus 50m -short 10m`

## Keys

| Key         | Action        |
|-------------|---------------|
| `space` / `enter` | Start / pause |
| `s`         | Skip to next phase |
| `r`         | Reset current phase |
| `q`         | Quit          |

The cycle is focus → short break, repeating, with a long break after
every fourth focus session.

## Notifications

When a phase ends, a desktop notification is sent via `notify-send`,
showing your cycle progress (🍅🍅⚪⚪) and what comes next, and a sound
is played via `paplay` from the freedesktop sound theme
(`alarm-clock-elapsed` when focus ends, `complete` when a break ends).
Both are optional — if the tools aren't installed the timer works
silently.
