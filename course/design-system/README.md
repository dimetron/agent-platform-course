# Course design system

**Ukrainian:** [README.uk.md](README.uk.md). Created 2026-11-15. Applies to everything under `course/`: the four `slides.html` decks and their animated diagrams.

The look follows [kagent.dev](https://kagent.dev/), captured 2026-11-15 from its stylesheet: a near-black page, `#141414` cards with white/8% hairlines, a violet accent with a gradient on the hero word, Geist for text and Geist Mono for labels and code. Using the project's own look means slides, screenshots of the kagent UI and the website read as one product.

| File | What it holds |
|---|---|
| [`../assets/tokens.css`](../assets/tokens.css) | Colour, type, shape and motion tokens. The only place hex values live for slides. |
| [`../assets/deck.css`](../assets/deck.css) | Slide types, components and motion classes, built on the tokens. |
| [`../assets/deck.js`](../assets/deck.js) | Navigation, step reveal, diagram player hand-off, notes, print. |
| [`diagram-theme.json`](diagram-theme.json) | The same palette for animated sketch diagrams. |
| [`../diagrams/`](../diagrams/) | `build.py` / `build.sh` (spec → slide-ready page + lint), `player.js`, `template.html`. |
| [`index.html`](index.html) | Living gallery: every token, component and a playing diagram. |

## 1. Tokens

### Colour

| Token | Hex | Use |
|---|---|---|
| `--page` | `#0a0a0a` | slide background |
| `--card` / `--card-2` | `#141414` / `#1c1c1c` | cards, code blocks, diagram box fill |
| `--line` / `--line-2` | white 8% / 14% | hairline borders, table rules |
| `--fg-0` … `--fg-3` | `#fafafa` `#d4d4d4` `#a3a3a3` `#737373` | headings, body, secondary, footer |
| `--violet` | `#a78bfa` | **the accent**: eyebrow, bullet markers, links, product in diagrams |
| `--violet-strong` / `--violet-soft` | `#7c3aed` / `#c4b5fd` | glow and gradient ends |

Semantic colours have one meaning each. The diagram roles use the same values.

| Token | Hex | Meaning | Diagram role |
|---|---|---|---|
| `--violet` | `#a78bfa` | the product, the hero | `product` |
| `--ingress` | `#7cc4fa` | path in, happy path | `ingress` |
| `--egress` | `#d97757` | path out, conflict, the contrast story | `egress` |
| `--ok` | `#34d399` | Ready, done, pass, the punchline underline | `success` |
| `--warn` | `#fbbf24` | caveat, pending approval | `amber` |
| `--bad` | `#f87171` | error, deny, 401/403 | `danger` |

### Type

Geist 400–700 for text, Geist Mono 400–500 for labels, tags, captions and eyebrows. **Code is JetBrains Mono** (`--code`): every `pre`, `code`, `kbd` and `samp` on a slide, and the code and mono text in diagrams, use this one fixed-width programming font, with ligatures off and a slashed zero, so a snippet shows exactly the characters a learner types. Headings are 600 weight with −0.02em tracking: h1 48px (60px on a lead slide), h2 36px, body 22px, code 17px. The **eyebrow** is a mono, uppercase, 0.22em-tracked violet label above a heading.

### Shape and motion

Radius 12px for cards, 6px small, 3px for tags, pills fully round. Ease `cubic-bezier(.2,.7,.3,1)`; fast 0.2s, medium 0.45s.

## 2. Slide types

| Class | When | Look |
|---|---|---|
| `slide lead` | first slide of a Day | violet glow from the top, 60px title, eyebrow `kicker` |
| `slide divider` | section break | violet glow from the left |
| `slide` | concept | plain page |
| `slide lab` | lab hand-off | emerald top rule and a `LAB` eyebrow |
| `slide caveat` | the one caveat slide per deck | amber top rule |
| `slide diagram` | an animated diagram, full bleed | the iframe fills the 1280×720 canvas; no footer |

## 3. Components

`card` (`card hero` for the highlighted one, as on the kagent.dev "Size your agents" card), `cols` / `cols-3`, `tag` (mono, tinted, 3px radius), `pill` / `pill solid` (white CTA), `flow` with `box` + `arrow` (mono box titles like the kagent.dev overview card), `stack` / `layer`, `pre` with `.hl` highlighted lines and `.c` comments, `.grad` (violet gradient text for the hero word), state colours `.ok .warn .bad .info`.

## 4. Motion

Motion explains order. It never decorates. Three tools, in order of preference:

1. **`step`**: reveal on →. Put `class="step"` on bullets, flow boxes or code lines that you would otherwise talk through in order. → reveals the next step and only then moves to the next slide. ← hides steps, and arriving on a slide with ← shows it fully built. Add `<span class="dots"></span>` in a heading or caption to show progress; deck.js fills it with one dot per step.
2. **`rise`**: a staggered entrance with no key presses, for title and summary slides. Set the delay inline: `<p class="rise" style="--d:.2s">`. Keep it under 0.6 s in total.
3. **Animated diagram** (`slide diagram`): for a mechanism with a before/after or a request path. See §5.

Rules:
- At most one moving idea per slide. No motion on code-only slides except `step` on lines.
- Everything that hides is scoped to `body.js-motion`, which deck.js sets. Without JS, in print (P), and under `prefers-reduced-motion`, every step is shown and every diagram shows its final frame.
- The slide itself fades in over 0.32 s. Nothing else moves on its own.

## 5. Animated diagrams

Diagrams use the `sketch-diagram-animation` skill (`.claude/skills/sketch-diagram-animation/`): a YAML spec rendered by its engine into SVG as a pure function of time. The course reuses the engine unchanged and adds the kagent theme and a slide player.

```
course/DayN/diagrams/<name>.yaml   spec (source; facts + sources in a YAML comment)
course/DayN/diagrams/<name>.html   built page (do not edit; rebuild)
```

Build and lint (needs `uv`, Node ≥ 20, Google Chrome):

```bash
course/diagrams/build.sh                                   # all Days
course/diagrams/build.sh Day1/diagrams/suspend-at-turn-end.yaml
STILLS=3,6,9,15 course/diagrams/build.sh Day1/diagrams/x.yaml   # also PNG stills to read
```

Every diagram must print `lint=[] fonts=[true,true]`. Read the stills too: lint checks only the final frame, so a pill travelling across a label mid-trip is invisible to it. Delete `*-stills/` folders before committing.

In a deck:

```html
<section class="slide diagram">
<iframe src="diagrams/suspend-at-turn-end.html" title="One-sentence description for screen readers"></iframe>
<aside class="notes">…</aside>
</section>
```

When the slide opens, deck.js sends `play`: the diagram runs once (about 12–15 s) and holds its last frame. **R** replays it. When the slide is left, or for print, it is sent `end` and shows the final frame. Open a built page with `?loop` to preview it on its own.

Story rules (from the skill, adapted to slides):
- The diagram's `title` replaces the slide heading; write it as the claim. The `punchline` is the takeaway, with its key phrase underlined in `success`.
- Two halves: the happy path in `ingress`, then the contrast in `egress` or `success`. At most 7 boxes and 3 steps per column, short labels.
- Facts come from `research/notes/GA-STACK-FACTS-2026-11-15.md` or upstream source.
- Layout on the 1600×900 grid: top bar y≈150, main row y≈300, two columns at y≈600 (x=110 and x=860).
- Edge `fromOffset`/`toOffset` are measured from the centre of that side. On a short vertical edge, put the label beside the line with `labelX`/`labelY`/`labelAnchor`, or the travelling pill will cover it.
- A box label cannot change mid-animation. Show a state change with a note (e.g. `✓ suspended · worker freed`).

## 6. Don'ts

- No new hex values in slides: add a token first.
- No cream or light slides (the old FWDays `lab` style); labs are marked by the emerald rule.
- No GIF/MP4 in decks for concept pictures: the live SVG is sharper, smaller and replayable. Render video with the skill's `render.sh` only for social posts. The one exception (2026-12-13): a terminal recording of a demo or lab, made with VHS, on a `slide recording` (see the skill `course-demo-recording`).
- No kagent logo or trademarked marks on slides; this is the course's own deck in the project's colours.

## 7. Depth theme (opt-in, added 2026-11-27)

A second look on the same tokens and markup: a lit neon gradient page with a perspective grid floor, raised glass cards, tables and code blocks, the Layer stack as 3D slabs, diagrams as a floating screen, and entrances that move in depth. Built in the enhancement mode of the `frontend-slides` skill. **On for all four Days** since 2026-11-27; `deck.css` alone is still a complete look for a deck that does not opt in.

To switch a deck on:

```html
<link rel="stylesheet" href="../assets/deck.css">
<link rel="stylesheet" href="../assets/depth.css">
...
<div class="deck depth">
```

- **Colours** live in `tokens.css` under "Depth theme" (`--neon-*`, `--glass`, `--grid-line`). `depth.css` adds no new meaning to a colour.
- **Layer stack:** give each `.layer` its Layer class (`l-observe`, `l-govern`, `l-run`, `l-state`, `l-foundation`); the slab takes that Layer's colour.
- **Diagrams:** link the built page with `?depth` (`diagrams/x.html?depth`). The page then draws on the indigo surface from `diagram-theme.json` → `depth`. The spec and the build do not change; lint runs on the default look.
- **Review:** `slides.html?built#N` opens slide N finished (all steps shown, diagrams on their last frame). `course/design-system/review-shots.sh DayN` shoots every slide that way and tiles them into contact sheets under `$TMPDIR/deck-review/DayN/`; read every sheet after a deck change.
- **Phones and tablets:** on a touch device (or with `?lite` in the address) `deck.js` sets `body.lite`: only the open slide's diagram page is loaded, and `depth.css` leaves out the grid floor and the glass blur. Mobile Safari ends a page that asks for too much memory. A new heavy effect needs a `body.lite` rule that turns it off.
- **Type and room:** the theme sets a larger scale (body 24px, h2 40px, cards with 27px headings and more padding) so a speaker-led slide fills the stage. If a slide overflows, split it; do not shrink the type.
- **Navigation hint:** a small pill in the top edge that fades out when the pointer rests.
- **Off automatically** for print and `prefers-reduced-motion` (no tilt, no blur, no entrance).
- Cards tilt a few degrees towards the pointer (`deck.js`).
- **Diagram icons:** a node with `icon: <name>` gets a generic line icon from `course/diagrams/icons/` (`gateway`, `trace`, `model`, `box`, `db`, `git`, `key`, `kube`, `mcp`, `server`, `shield`, `terminal`, `tools`, `user`, `sleep`, `wake`) at its left edge, in the node's role colour. Generic glyphs only, no product logos (§6). Lint does not see icons: check a still.
- **Ukrainian accent, kept small:** `--ua-blue` and `--ua-yellow` appear only as decoration: a blue-over-yellow hairline on title and divider slides, a warm gold-orange glow in the bottom-right corner, a warm end on the title gradient, the progress bar, list markers, and the top navigation hint (a glass pill with warm text). They never carry meaning: a caveat is still `--warn`, and no body text is set in them.

## 8. The Tron look (2026-11-27)

The depth theme is tuned to one reference: a dark steel-blue space, a cool rim light, hot orange light lines.

- **Page:** dark navy gradient, a cool light in the top-right corner, faint hexagonal panel outlines, and a light-cycle grid floor running to a lit horizon (`--horizon`). The floor moves only on title and divider slides.
- **Light lines:** orange under every slide title, as corner brackets on cards, on highlighted code lines and bullets; cyan as the cool edge of cards, tables and the diagram screen.
- **Riders:** on title and divider slides two small line-drawn riders cross the floor with light trails (`deck.js`). Decoration only, and an original drawing: no film characters or vehicles.
- **Source notes:** a `.caption` (or a small muted line) that closes a slide is pinned to the foot of the slide in small mono text.
- **Diagrams** (`?depth`): transparent over the slide, so the floor and the hexagon show through a glass screen; boxes are glass; every stroke glows softly in its own colour. Standard blocks carry their icon in a hexagon badge. Agent graphs use hexagon and pill blocks (`course-agent-graph-diagrams`).
- **Colour meanings do not change:** the Layer colours, amber for a caveat and red for a deny are the same as before. Orange is both the Tron light line and the warm half of the Ukrainian accent; `--egress` in a diagram still means "leaving the cluster".
- **Lines:** every diagram edge is straight when its boxes face each other, otherwise it runs horizontally and vertically and turns through a rounded corner on the dot grid, like a light cycle. The build does this (`route_edges` in `course/diagrams/build.py`); a spec only places the boxes.
- **Standard blocks:** the build gives a box its icon from its label (`STANDARD_ICONS`), so Harness, a template, MCP, Actor, Session, a gateway, a router and the rest look the same on every Day.
- **Code colours:** `deck.js` colours the code in every `<pre><code>` with a small built-in tokenizer (YAML, Go, shell, JSON; no library). Keys and flags are cyan, strings warm, numbers and versions orange, keywords violet, commands blue, `$VARIABLES` green, comments muted italic (`--syn-*` in `tokens.css`; syntax only, never a course meaning). The language is guessed from the snippet; `<code class="language-go">` (or `yaml`, `shell`, `json`) sets it. Authored `.hl` lines and `.c` comments stay as written.
- **Title and closing slides have one format on every Day.** Title: kicker `FWDays Academy · Day N of 4`, the course name as `h1`, `Day N: <theme>` as `.big`, the mentor, then the pins line. Closing: `slide lead` with the kicker `Day N wrap` and an `h1` that starts `Next:`. The `<title>` is `Day N — <Theme>`; the footer shows it.
- **Line rules:** edges that would share a column or a row get one lane each, a grid step apart, nested so they do not cross; where two edges must cross, the horizontal one hops over the vertical one in a small arc, as on an engineering drawing; a line never runs through a box that is not one of its ends (the build prints a `WARN` when one does).
- **Dictionary words:** in body text, `deck.js` gives a light emphasis to glossary terms (semi-bold, a shade cooler, with the definition as a tooltip) and to component and object names such as PostgreSQL, Harness, AgentTemplate, ArgoCD or Session ID (semi-bold white). The list is `assets/terms.js`, generated by `design-system/build-terms.py` from `GLOSSARY.md` and `design-system/terms-extra.txt`; add a word there, not in a slide. Code, headings, captions, tags and already-bold text are left alone.
- **Energy (added 2026-11-27):** a diagram stays alive while its slide is on screen. Every edge is a clean light line with a notched arrowhead and pulses of light travelling in the arrow's direction (`course/diagrams/energy.js`); each icon badge emits a ring; a node that is a state (`kind: state`) is an energy block whose shape (panel = a state it rests in, hexagon = a state it passes through) and motion (`run`, `charge`, `drain`, `rewind`, `breathe`, `dissolve`, `glitch`) come from the state's name through `states` in `diagram-theme.json`. Speeds are a visual language, not measured durations. The table is in `.claude/skills/course-slide-diagrams/references/live-states.md`. The deck sends `play` / `end` to the slide on screen and `stop` to the rest, so only one diagram runs its clock.
- **Alignment:** boxes side by side share a top and a bottom line, stacked boxes a left and a right line. The build prints `WARN … nearly line up` for a near miss (1 to 24 px) between siblings.
- **Alive surfaces:** on content slides light runs along the title's line, card corner brackets breathe in turn, the Layer slabs pulse from the foundation up and tags glow (`depth.css` §16). All of it stops under `prefers-reduced-motion` and in print.
- **The compass (added 2026-11-27):** every diagram is read like a network drawing with a DMZ. North is outside (people, Client apps, model providers, MCP servers); each band south is more internal (`4 · govern`, `3 · run`, `2 · state`, `1 · foundation`); the main path runs west to east; a request comes in on the west side and a call out of the cluster leaves north on the east side through `4 · govern`; `5 · observe` is the plane on the east side, beside the bands it watches. The build warns when a Layer map breaks the order. Rules and geometry: `.claude/skills/course-slide-diagrams/SKILL.md`.
