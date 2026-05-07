# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Purpose

Practice repository for AI-assisted software development (vibecoding). Projects here are experiments to explore what can be built with AI pair programming.

## Projects

### `pomodoro/` — 番茄钟 (Pomodoro Timer)

A single-file HTML application (`pomodoro/index.html`) containing all CSS, HTML, and JavaScript. No build tools or dependencies.

**Architecture highlights:**
- **Vanilla JS state machine**: `STATE` object tracks `mode` (pomodoro/shortBreak/longBreak) and `status` (idle/running/paused)
- **SVG ring progress**: CSS-driven circular progress using `stroke-dasharray`/`stroke-dashoffset` (radius=125, circumference=2*PI*125)
- **Dual theming**: CSS custom properties with `.dark` class toggle, persisted via `localStorage`
- **Sound**: Web Audio API (`OscillatorNode` + `GainNode`) with a cached `AudioContext` singleton
- **Notifications**: Browser Notification API, auto-requests permission
- **Persistence**: `localStorage` for daily counts, total counts, streak, settings, and theme
- **Keyboard shortcuts**: Space (toggle timer), R (reset); disabled when settings modal is open or input is focused

**Data flow**: Timer ticks via `setInterval` (1000ms). State changes go through `switchMode()`, `toggleTimer()`, `resetTimer()`, or `skipPhase()`. Timer completion auto-transitions to the next mode (pomodoro -> short/long break -> pomodoro).

**No tests, no build step** — just open the HTML file in a browser.

## Claude Code Configuration

- **~/.claude/settings.json**: API endpoint configured for DeepSeek (base URL + auth token + model overrides)
- **~/.claude/statusline.sh**: Custom status line script (bash + node) showing current directory, model name, and context usage percentage

## Common Tasks

- **Serve locally**: `npx serve pomodoro/` or open `pomodoro/index.html` directly in a browser
- **Add a new project**: Create a new directory under the repo root with its own self-contained structure
