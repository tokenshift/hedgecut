# 0009. Animated progress indicators

- **Status:** Ready
- **Created:** 2026-12-04

## Problem

Hedgecut does its slow work in the background (Principle I), and marks it on screen: folders being listed show a `Loading…` row ([spec 0006](../0006-expand-and-collapse-folders/spec.md)), details not yet read show `…` ([spec 0004](../0004-show-file-details-in-columns/spec.md)), sizes being counted show `…` or a running total like `340 MiB…`, and the footer shows `counting: 12,345 items` ([spec 0008](../0008-folder-sizes/spec.md)). All of these are static text. When work is slow, for example a network share, a folder with a huge number of entries, or a size whose running total hasn't changed for a while, nothing on screen moves, so users can't tell whether Hedgecut is still working or has stalled, and may quit or wait on a program that's doing nothing. A `…` that stays put also looks the same as a cut-off name.

## Principles

- **I (never block the user):** the constitution requires visible progress for all slow work; motion makes it unmistakable that work is under way. Animating MUST NOT make the UI any less responsive, and stopping or finishing work MUST stop its animation.
- **II (cheapest work first):** animation adds no filesystem work and doesn't change when or what Hedgecut reads.
- **III (standalone and portable):** the animation looks right in the default terminals of Windows, macOS, and Linux, with no extra fonts to install.
- **IV (explicit, previewed changes):** unaffected; display only.
- **Terminal UI rules (constitution):** the animation is visible without color and with `NO_COLOR` set, works at every terminal size the UI supports, and doesn't disturb the cursor, the view, or the screen around it.

## User stories

1. As a user, I want something on screen to keep moving while Hedgecut is working, so I can tell at a glance that it hasn't stalled.
2. As a user, I want the motion to stop as soon as the work finishes or I stop it, so a still screen reliably means nothing is running.
3. As a user, I want the animation not to slow the UI down or flicker, so browsing a large tree while it's counted stays comfortable.

## Acceptance criteria

Where it animates:

- [x] Given sizes are being counted, then the footer's counting progress (spec 0008) shows an animated indicator next to its text, which keeps moving even when the item count doesn't change.
- [x] Given sizes are being counted, then the root's total on the first line shows the same animated indicator while it's unfinished.
- [x] Given a folder is being listed, then its `Loading…` row shows the animated indicator in place of the static `…`.
- [x] Given a folder whose size is being counted, then its Size cell shows the animated indicator in place of the static `…`, after the running total once there is one (e.g. `340 MiB` followed by the indicator), or alone before anything has been counted.
- [x] Given an entry whose details haven't arrived yet, then each of its detail cells shows the animated indicator in place of the static `…`.
- [x] Given several things are in progress at once, then every indicator on screen shows the same frame at the same time, so they read as one indicator rather than many competing ones.

When it stops:

- [x] Given counting finishes, or is stopped (Esc or click, spec 0008), then the indicators for it, in the footer, the root total, and every Size cell, disappear at once, and the footer's stopped text (e.g. `counting stopped`) and `≥` markings show no animation.
- [x] Given a folder's listing arrives or fails, then its `Loading…` row is replaced as before, and no animation remains for it; likewise an entry's detail cells once its details arrive or fail.
- [x] Given nothing is in progress, then nothing on screen animates and the UI does no periodic redrawing, so an idle Hedgecut uses no CPU.
- [x] Given work starts again (counting resumed, or a folder expanded), then the indicator reappears.

How it looks and behaves:

- [x] Given the animation, then it advances several times a second, fast enough to read as motion and slow enough not to distract (around 10 frames a second).
- [x] Given `NO_COLOR` is set, or the terminal has no color, then the animation is still visible, using characters, not color, to show motion.
- [x] Given each frame, then the indicator is one column wide, like the `…` it replaces, so text beside it, column alignment, and the cursor and view don't shift as it animates.
- [ ] Given the default terminal on Windows, macOS, or Linux with its default font, then every frame's characters display correctly, with no missing-glyph boxes.
- [x] Given the animation is running, then the cursor, scrolling, expanding and collapsing, both hidden-entry toggles, stopping counting, resizing, and quit keep working with no noticeable delay, as in spec 0008.
- [x] Given a narrow terminal where the footer or first line is cut off, then the indicator is cut off with it like any other text, and never wraps or corrupts the layout.

General:

- [x] Given specs 0002 to 0008, then their criteria still hold, except that the animated indicator replaces the static `…` where this spec says so.
- [x] Given this feature, then the README's Usage section mentions that the moving indicator shows work in progress and stops when it's done.

## Out of scope

- Progress for comparisons: they don't exist yet; the roadmap's "Progress indicators" item will reuse this indicator for them.
- Percentages, progress bars, or time estimates: the total number of items isn't known until counting finishes.
- A setting to turn the animation off.

## Open questions

*None.*
