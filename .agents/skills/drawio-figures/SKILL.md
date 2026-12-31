---
name: drawio-figures
description: How a ralph flow draws a figure with draw.io. Read it only when a step of /plan (step 10, the visual review page), /spec (the spec figure, drawn in step 4, shown in step 5, and put in the docs/spec PR of step 8), or /pr (step 5.a, fixing any figure of the plan's page that no longer matches the diff) draws or redraws a figure, or when a feature org's leader or /director draws a page by diagrams.md of /plan (the per-plan page, the split plan's page). Do not use it for any other request for a diagram, such as "draw this" or "turn it into a figure".
---
Draw a figure as draw.io XML, check it, and put it in a page or an image.

You write the `.drawio` file by hand, as plain XML. `./scripts/drawio-figures.sh`
checks it and runs the draw.io desktop CLI. Do not start draw.io yourself: not
the app, and not the `drawio` command.

## Who uses it

| Caller | Figure | Command |
|--------|--------|---------|
| `/plan` step 10 | every figure of the visual review page | `embed` |
| `/pr` step 5.a | any figure of that page that no longer matches the diff: an easy figure (the overview included), `detail-overview`, or the file map | `embed` |
| `/spec` step 4 ("The spec figure") | the one figure of the spec, shown in step 5 and put in the docs/spec PR of step 8 | `png` |
| a feature org's leader (the per-plan page), `/director` (the split plan's page) | every figure of that visual review page, drawn by `diagrams.md` | `embed` |

`/spec` shows its PNG with `./scripts/plan-visual.sh open`, which opens any
file, not only an HTML page.

What to draw is in [diagrams.md](../plan/diagrams.md): the rules of the easy
figures, the number of figures, the meaning of each color and line, the sizes,
and the grounding. Read it first. This skill says how to draw it in draw.io,
and [style.md](style.md) holds the style strings.

## Steps

1. Write down the one question the figure answers, and pick the sample in the
   table below that answers that kind of question.
2. Copy the sample to its place ("Where the .drawio files go") and edit it: the
   labels, the boxes, then the lines. Take styles from [style.md](style.md)
   only, and follow "Writing the XML".
3. Check it, and fix the figure until the command prints nothing and exits 0:
   ```sh
   ./scripts/drawio-figures.sh check <fig.drawio>
   ```
4. Export it.
   - For a page, into the `<figure>` with that id. The figure must already hold
     an `<svg>`, such as the example of the page template; `embed` replaces it.
     `--label` is the figure in one plain sentence, for a screen reader. Without
     it, the label of the replaced `<svg>` stays.
     ```sh
     ./scripts/drawio-figures.sh embed <page.html> <figure-id> <fig.drawio> --label '<text>'
     ```
     Run the `embed` commands of one page one at a time, not in parallel.
   - For an image:
     ```sh
     ./scripts/drawio-figures.sh png <fig.drawio> <out.drawio.png>
     ```
5. Look at the result. Shoot a page figure with
   `./scripts/plan-visual.sh shot <page.html> <out.png> --fragment <figure-id>`
   and the sizes in diagrams.md ("Self-check before showing"); an exported PNG
   is the result itself. Read the PNG and look for:
   - text that runs out of its box, or wraps into a line you did not plan
   - boxes, labels, or badges that overlap
   - a line that crosses a box or a label, or an arrow that ends short of its box
   - an arrow that lands on a badge

   Fix the `.drawio` and go back to step 3 until nothing is left. `check` reads
   the XML only, so it sees none of these.

## Samples

All six draw one small notes app.

| What the figure shows | Sample |
|-----------------------|--------|
| What the reader does today, and after the change (an easy figure) | [easy-before-after.drawio](samples/easy-before-after.drawio) |
| Who calls whom, and in what order | [sequence.drawio](samples/sequence.drawio) |
| States and what moves between them | [state.drawio](samples/state.drawio) |
| Records, their fields, and the keys between them | [data-structure.drawio](samples/data-structure.drawio) |
| Which part depends on which, before and after | [module-boundary.drawio](samples/module-boundary.drawio) |
| Many files, by area and by slice | [file-map.drawio](samples/file-map.drawio) |

For the other forms of an easy figure (one flow with a failure branch, or an
action that reaches one target and not the other), start from
`easy-before-after.drawio` and take `n-fail`, the ✓ label, and `line off` from
style.md.

## Where the .drawio files go

| Caller | Place |
|--------|-------|
| `/plan`, `/pr`, a leader, `/director` | `.harness/state/plan-visual/<slug>/<figure-id>.drawio`, next to the page `.harness/state/plan-visual/<slug>.html` (gitignored) |
| `/spec` | a work directory outside the repository: the agent's scratch directory, else `$(mktemp -d)` |

Never commit a `.drawio` file, a page, or a PNG.

## When draw.io does not work

Read the exit code and stderr of `embed` or `png`.

| Exit | What stderr says | What to do |
|------|------------------|------------|
| 2 | no draw.io on this machine | go on without draw.io |
| 1 | findings of `check` (`<cell id>: D<n>: ...`) | the figure is wrong, not draw.io: fix the figure |
| 1 | a wrong argument: no such figure id, no label, a path that cannot be written | fix the command |
| 1 | the page changed while `embed` ran | run the same command again |
| 1 | the exported SVG has no `data-cell-id` (an old draw.io) | go on without draw.io; another run ends the same way |
| 1 | anything else: draw.io failed or did not finish within 60 seconds, it left out cells, the cells cannot be compared, the output is no PNG | run the same command one more time at most, then go on without draw.io |

In the Codex sandbox, draw.io aborts right after it starts, so expect the last
row there.

To go on without draw.io:

- `/plan`, `/pr`, a leader, and `/director`: draw **every** figure of that page
  as inline SVG, as diagrams.md and the page template show. Do not mix the two
  kinds on one page.
  Delete `.harness/state/plan-visual/<slug>/`, so that a later step does not
  take an old `.drawio` for the source of a figure.
- `/spec`: leave the figure out and say why.

## Writing the XML

- Keep the skeleton of the samples: the cells `0` and `1`, then `frame` (1080
  wide, invisible), then the figure. Every other cell has `parent="1"`, except
  a cell inside another one.
- One figure per file, one page per file. Write no XML comments.
- Ids: `n-new-<name>`, `n-old-<name>`, and `n-fail-<name>` for the boxes of an
  easy figure, and for nothing else; `plan-visual.sh lint` counts the boxes by
  this prefix. Every other cell gets a short name that says what it is
  (`server-sync`, `call-save`).
- A cell that comes later is drawn on top: panels first, then boxes, lines, and
  badges.
- A box needs `vertex="1"` and a `width` and a `height` in its geometry; a line
  needs `edge="1"`. draw.io leaves out a cell that has neither, and for a box
  with no size it draws no frame (its label can stay); it still exits 0.
- A line names its boxes in `source` and `target`, so it follows them when they
  move. Only the arrows of a sequence figure use points instead. Every line
  needs `<mxGeometry relative="1" as="geometry"/>`; without it draw.io draws
  nothing and still exits 0.
- A label (`html=1`) is HTML inside an XML attribute. Escape it once for XML,
  and escape a `<` that must show as text twice:

  | To show | Write in `value` |
  |---------|------------------|
  | a line break | `&lt;br&gt;` |
  | `R & D` | `R &amp; D` |
  | `<slug>` | `&amp;lt;slug&amp;gt;` |
  | a gray sub line | `&lt;font style='font-size: 14px' color='#6b7280'&gt;sub line&lt;/font&gt;` |

  Use single quotes inside a label: a double quote ends the attribute.
- Write the labels in the user's language.

## Credit

Choosing the type of a figure from what it must show, and marking what changes
by color, are ideas from
[nntto/skills — explanatory-diagrams](https://github.com/nntto/skills/tree/main/skills/explanatory-diagrams).
No text, table, or sample is copied from it (it has no license file); the text,
the styles, and the samples here were written for ralph.

## CLI execution modes

This skill runs under both Claude Code and Codex. The execution mode follows
the conventions in AGENTS.md and `.codex/AGENTS.override.md`.

| Aspect | Claude Code | Codex |
|--------|-------------|-------|
| Skill invocation | the calling steps read it; `/skill-name` slash command | the calling steps read it; `$skill-name` mention or the `/skills` menu (avoid the `/skill-name` form — it collides with built-ins) |
| Skill body path | `.claude/skills/<name>/SKILL.md` | `.agents/skills/<name>/SKILL.md` |
| draw.io | runs from the script | aborts inside the sandbox; follow "When draw.io does not work" |

The drift check (`./scripts/check-skill-sync.sh`) cross-checks both bodies and
invocation metadata — editing only one side will fail CI.
