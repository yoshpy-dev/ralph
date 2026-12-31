# Styles for draw.io figures

The style strings that give a draw.io figure the look of the inline SVG in
[visual-template.html](../plan/visual-template.html). What each role means, how
many boxes a figure may have, the text sizes, the box widths, and the gaps are
in [diagrams.md](../plan/diagrams.md); this file does not repeat them.

## Frame

Every figure has one invisible cell that fixes its width:

```xml
<mxCell id="frame" style="rounded=0;fillColor=none;strokeColor=none;" vertex="1" parent="1">
  <mxGeometry width="1080" height="330" as="geometry"/>
</mxCell>
```

- The width is always 1080. The page stretches each figure to its column, so
  figures of one width show the same text size.
- Set the height to fit: the bottom of the lowest cell plus 20 to 35.
- Keep every cell and every bend of a line inside the frame. A cell outside
  makes the exported figure larger and its text smaller.

## Colors

The values of `:root` in the page template. Use no other color.

| Name | Value | Used for |
|------|-------|----------|
| ink | `#1d2433` | text, lines, the person icon |
| muted | `#6b7280` | sub lines, row label of today, failure, removed, copy |
| line | `#c9c4b8` | borders of what stays, rules, lifelines |
| card | `#ffffff` | fill of what stays, background of a label on a line |
| group | `#efece5` | panels, background of a label on a line over a panel |
| blue | `#1f5fbf` on `#e6eefb` | added |
| orange | `#c2630f` on `#fbeee0` | changed |

## Easy figures

The role names are the class names of diagrams.md.

| Role | Style |
|------|-------|
| `n-new` | `rounded=1;absoluteArcSize=1;arcSize=24;whiteSpace=wrap;html=1;fillColor=#e6eefb;strokeColor=#1f5fbf;strokeWidth=2;fontColor=#1d2433;fontSize=18;align=left;spacingLeft=20;spacingRight=12;` |
| `n-old` | `rounded=1;absoluteArcSize=1;arcSize=24;whiteSpace=wrap;html=1;fillColor=#ffffff;strokeColor=#c9c4b8;strokeWidth=1.5;fontColor=#1d2433;fontSize=18;align=left;spacingLeft=20;spacingRight=12;` |
| `n-fail` | `rounded=1;absoluteArcSize=1;arcSize=24;whiteSpace=wrap;html=1;fillColor=#ffffff;strokeColor=#6b7280;strokeWidth=1.5;dashed=1;dashPattern=6 5;fontColor=#1d2433;fontSize=18;align=left;spacingLeft=20;spacingRight=12;` |
| `area` | `rounded=1;absoluteArcSize=1;arcSize=24;whiteSpace=wrap;html=1;fillColor=#efece5;strokeColor=none;fontColor=#1d2433;fontSize=18;align=left;verticalAlign=top;spacingLeft=20;spacingTop=8;` |
| Row label, today | `text;html=1;align=left;verticalAlign=middle;fontSize=17;fontStyle=1;fontColor=#6b7280;` |
| Row label, after this plan | `text;html=1;align=left;verticalAlign=middle;fontSize=17;fontStyle=1;fontColor=#1f5fbf;` |
| `line` | `endArrow=block;endFill=1;html=1;edgeStyle=orthogonalEdgeStyle;rounded=0;strokeColor=#1d2433;strokeWidth=2;fontSize=14;fontColor=#1d2433;labelBackgroundColor=#ffffff;` |
| `line` with a ✓ label | `endArrow=block;endFill=1;html=1;edgeStyle=orthogonalEdgeStyle;rounded=0;strokeColor=#1d2433;strokeWidth=2;fontSize=17;fontStyle=1;fontColor=#1f5fbf;labelBackgroundColor=#ffffff;` |
| `line off` with a ✕ label | `endArrow=block;endFill=1;html=1;edgeStyle=orthogonalEdgeStyle;rounded=0;strokeColor=#c9c4b8;strokeWidth=2;fontSize=17;fontStyle=1;fontColor=#6b7280;labelBackgroundColor=#ffffff;` |
| `rule` (a vertex, height 10) | `line;html=1;strokeColor=#c9c4b8;strokeWidth=1;fillColor=none;` |
| `person` (34 × 44) | `shape=actor;html=1;fillColor=#1d2433;strokeColor=none;` |

The sub line is part of the box's label:
`Label<br><font style='font-size: 14px' color='#6b7280'>sub line</font>`, with
`<` and `>` escaped in `value` (see "Writing the XML" in
[SKILL.md](SKILL.md)).

## Detail figures

| Role | Style |
|------|-------|
| `add` | `rounded=1;absoluteArcSize=1;arcSize=16;whiteSpace=wrap;html=1;fillColor=#e6eefb;strokeColor=#1f5fbf;strokeWidth=2;fontColor=#1d2433;fontSize=13;align=left;spacingLeft=12;spacingRight=8;` |
| `mod` | `rounded=1;absoluteArcSize=1;arcSize=16;whiteSpace=wrap;html=1;fillColor=#fbeee0;strokeColor=#c2630f;strokeWidth=2;fontColor=#1d2433;fontSize=13;align=left;spacingLeft=12;spacingRight=8;` |
| `keep` | `rounded=1;absoluteArcSize=1;arcSize=16;whiteSpace=wrap;html=1;fillColor=#ffffff;strokeColor=#c9c4b8;strokeWidth=1.5;fontColor=#1d2433;fontSize=13;align=left;spacingLeft=12;spacingRight=8;` |
| `del` (label in `<s>`) | `rounded=1;absoluteArcSize=1;arcSize=16;whiteSpace=wrap;html=1;fillColor=#ffffff;strokeColor=#6b7280;strokeWidth=1.5;dashed=1;dashPattern=5 4;fontColor=#1d2433;fontSize=13;align=left;spacingLeft=12;spacingRight=8;` |
| `edge` | `endArrow=block;endFill=1;html=1;edgeStyle=orthogonalEdgeStyle;rounded=0;strokeColor=#1d2433;strokeWidth=1.5;fontSize=12;fontColor=#1d2433;labelBackgroundColor=#ffffff;` |
| `edge copy` | `endArrow=block;endFill=1;html=1;edgeStyle=orthogonalEdgeStyle;rounded=0;dashed=1;dashPattern=4 4;strokeColor=#6b7280;strokeWidth=1.5;fontSize=12;fontColor=#1d2433;labelBackgroundColor=#ffffff;` |
| `edge uses` | `endArrow=block;endFill=1;html=1;edgeStyle=orthogonalEdgeStyle;rounded=0;dashed=1;dashPattern=4 4;strokeColor=#1f5fbf;strokeWidth=1.5;fontSize=12;fontColor=#1d2433;labelBackgroundColor=#ffffff;` |
| `edge add` (an added line) | `endArrow=block;endFill=1;html=1;edgeStyle=orthogonalEdgeStyle;rounded=0;strokeColor=#1f5fbf;strokeWidth=2;fontSize=12;fontColor=#1d2433;labelBackgroundColor=#ffffff;` |
| `edge del` (a removed line; label starts with ✕) | `endArrow=block;endFill=1;html=1;edgeStyle=orthogonalEdgeStyle;rounded=0;dashed=1;dashPattern=5 4;strokeColor=#6b7280;strokeWidth=1.5;fontSize=12;fontColor=#6b7280;labelBackgroundColor=#ffffff;` |
| `group` | `rounded=1;absoluteArcSize=1;arcSize=28;whiteSpace=wrap;html=1;fillColor=#efece5;strokeColor=none;fontColor=#1d2433;fontSize=14;fontStyle=1;align=left;verticalAlign=top;spacingLeft=16;spacingTop=8;` |
| `badge` (34 × 18) | `rounded=1;arcSize=50;html=1;fillColor=#1f5fbf;strokeColor=none;fontColor=#ffffff;fontSize=11;fontStyle=1;` |

- The sub line is
  `Label<br><font style='font-size: 12px' color='#6b7280'>sub line</font>`.
- To center a label, write `align=center;` in place of
  `align=left;spacingLeft=12;spacingRight=8;`.
- The added and the removed line take the colors of `add` and `del`. Use them
  where the line itself is what changes: a new state transition, a dependency
  that goes away. Everywhere else use `edge`, also between added boxes.

## Boxes

- `whiteSpace=wrap` breaks a label at the edge of its box. A label that is too
  long makes one more line and grows out of the top and bottom of the box, so
  shorten it or widen the box.
- `spacingLeft` and `spacingRight` take room from the label. Add them to the
  text width when you work out the box width.
- `absoluteArcSize=1` keeps the corners equal on boxes of any size. A badge
  leaves it out, so its ends are half circles.
- Put a badge on the top right corner of its box: `x` = right edge of the box
  − 40, `y` = top edge − 9. Then an arrow to the middle of a side misses it.

## Lines

- `orthogonalEdgeStyle` finds its own bends. To choose the side and the place
  where a line leaves or arrives, add
  `exitX=0.25;exitY=1;entryX=0.825;entryY=0;`: fractions of the width and the
  height of the box, from its top left corner. `exitY=1` is the bottom side,
  `entryY=0` the top side.
- Make a line straight before you label it: give both ends the same absolute
  `x` (or `y`). `module-boundary.drawio` gets there with `exitX=0.25` on a
  220-wide box and `entryX=0.825` on a 200-wide one.
- To send a line around other boxes, name its bends inside its geometry:

  ```xml
  <mxGeometry relative="1" as="geometry">
    <Array as="points">
      <mxPoint x="945" y="30"/>
      <mxPoint x="195" y="30"/>
    </Array>
  </mxGeometry>
  ```

### Labels on lines

- **Horizontal line**: write `verticalAlign=bottom;labelBackgroundColor=none;`
  in place of `labelBackgroundColor=#ffffff;`. The label then stands above the
  line.
- **Vertical line**: leave the background on. The label interrupts the line.
  Over a panel, set `labelBackgroundColor=#efece5;`.
- **Line with a bend**: the label sits in the middle of the whole path, often
  on a corner. The `x` of the geometry moves it along the path, from `-1` (the
  start) through `0` (the middle) to `1` (the arrowhead).
- **Lines that branch from one box**: put each label on the last stretch, where
  the branches are apart. With downward branches that stretch is vertical, and
  its middle is at `x` = 1 − (length of the last stretch ÷ length of the whole
  path). For stretches of 65, 160, and 65 that is
  `<mxGeometry x="0.78" relative="1" as="geometry"/>`.

## Notes by figure type

### Sequence

- Lifeline: a vertex of width 10 under the middle of its head, with
  `line;direction=south;html=1;strokeColor=#c9c4b8;strokeWidth=1.5;dashed=1;`.
  Write the lifelines before the heads.
- An arrow ends on a lifeline, not on a box, so it has no `source` and no
  `target`. Give it two points with the same `y`:

  ```xml
  <mxCell id="call-save" value="1. Save the note" style="..." edge="1" parent="1">
    <mxGeometry relative="1" as="geometry">
      <mxPoint x="120" y="115" as="sourcePoint"/>
      <mxPoint x="400" y="115" as="targetPoint"/>
    </mxGeometry>
  </mxCell>
  ```

- Call:
  `endArrow=block;endFill=1;html=1;strokeColor=#1d2433;strokeWidth=1.5;fontSize=12;fontColor=#1d2433;verticalAlign=bottom;`.
  Reply:
  `endArrow=open;html=1;dashed=1;dashPattern=4 4;strokeColor=#1d2433;strokeWidth=1.5;fontSize=12;fontColor=#1d2433;verticalAlign=bottom;`.
- Work inside one participant is a centered box on its lifeline, 12px text,
  written after the lifeline. Number the calls and the boxes in one sequence.
- Leave at least 40 between two arrows, and 25 between an arrow and a box.

### State

- Start (20 × 20): `ellipse;html=1;fillColor=#1d2433;strokeColor=none;`.
  End (24 × 24):
  `shape=endState;html=1;fillColor=#1d2433;strokeColor=#1d2433;`.
- Label a transition `event [condition]`. Leave the condition out when there is
  none.
- Two transitions between the same two states need their own exits, for example
  at 0.25 and 0.75 of the width.

### Data structure

- A record is a box with its name at the top. Take `add`, `mod`, or `keep`, and
  in place of `fontSize=13;align=left;spacingLeft=12;spacingRight=8;` write
  `fontSize=14;fontStyle=1;align=left;verticalAlign=top;spacingLeft=12;spacingTop=6;`.
- A field is a cell of its own with `parent="<record id>"`, so its `x` and `y`
  count from the corner of the record, and a line can point at that field:
  `text;html=1;whiteSpace=wrap;align=left;verticalAlign=middle;spacingLeft=12;fontSize=13;fontColor=#1d2433;`,
  28 high, one every 30.
- An added field in a changed record is a blue row, 8 in from each side:
  `rounded=0;whiteSpace=wrap;html=1;fillColor=#e6eefb;strokeColor=#1f5fbf;strokeWidth=2;align=left;spacingLeft=4;fontSize=13;fontColor=#1d2433;`.
- Line up the two fields that a key connects, and the line stays straight.

### Before and after, side by side

- Two panels of the same size, and the same box at the same height in both, so
  that only the change moves.
- Draw what goes away in the after panel, as a removed line or a `del` box.

### File map

- One panel per area. Put the panel with the most lines to the others in the
  middle.
- The cell order is: panels, boxes, lines, badges.
