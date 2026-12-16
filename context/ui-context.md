# UI Context

This file is the design direction (antislop R-37).

Design Read: One-screen monitor for developers who host their own services.

## Theme

The look follows sentry.io, because the owner asked for it. The values
come from the Sentry style sheets, fetched on 2026-12-11. Do not copy
Sentry logos, mascots, or the Sentry display font.

- Light mode: pale green paper with dark product frames.
- Dark mode: the product palette on the whole page.
- Frames: 2px border, 12px radius, solid offset shadow.
- Buttons: solid lower edge. The button moves down when pressed.

The toggle saves the choice in `localStorage`. The first load follows
the system setting.

Screen job: "see what is down".

Signature: every latency bar uses one shared axis from 0 to 2 s, like a trace
waterfall.

## Colors

All colors are tokens in `tokens.css`. The `.frame` class applies the
dark palette in both modes.

| Role                 | Token             |
| -------------------- | ----------------- |
| Primary action       | `--color-accent`  |
| Healthy, citation    | `--color-lime`    |
| Failed, down         | `--color-pink`    |
| Simulator notice     | `--color-yellow`  |
| Frame shadow         | `--color-edge`    |

## Typography

| Role               | Font          | Variable         |
| ------------------ | ------------- | ---------------- |
| Headings and text  | Rubik         | `--font-body`    |
| Machine data       | IBM Plex Mono | `--font-mono`    |

The weights are 400, 600, and 800. The fonts load from `@fontsource`
packages.

## Files

- `tokens.css`: colors, fonts, spacing, radius.
- `base.css`: base rules, frames, buttons, inputs, tags.
- `styles.css`: rules for this screen only.

Ask My Docs, URL Shortener, and Uptime Pinger share `base.css` and
`tokens.css`. Change all three together. Only `--hue` in `tokens.css`
is different. It sets the surface colour of each app:

| App           | `--hue` | Surface |
| ------------- | ------- | ------- |
| Ask My Docs   | 296     | violet  |
| Uptime Pinger | 160     | green   |
| URL Shortener | 250     | navy    |

## Layout

- Dark top bar with the name, connection state, and theme toggle.
- A headline gives the number of URLs that are down.
- One column, 1040px maximum. Add form, then table.
- Down rows sort first and have a pink ground.
- Below 40rem: each row is a labelled block.

## States

- Empty: "Nothing is down, because nothing is watched yet. Add a URL
  above."
- Loading: "Connecting to the server…"
- Lost connection: the browser reconnects by itself.

## Icons

None. Text labels and status shapes only.

## Motion

A new result fades in. It stops under `prefers-reduced-motion`.
