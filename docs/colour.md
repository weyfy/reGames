# Colour on the Paper Pro

Why Games 0.2.0 uses the colours it does, and what is still unknown. The colours live in one file,
[`shell/Theme.qml`](../shell/Theme.qml). The **Colour test** page in the app shows every colour of it.

## The screen

- The Paper Pro has an E Ink **Gallery 3** panel: colour without a colour filter, 229 ppi
  ([reMarkable](https://remarkable.com/products/remarkable-paper/pro/details/features),
  [My eReader](https://myereader.substack.com/p/remarkable-paper-pro-and-gallery)).
  One pixel is about 0.11 mm.
- E Ink gives these update times for Gallery 3 ([E Ink](https://www.eink.com/brand/detail/Gallery_3)):

  | Mode | Time |
  |---|---|
  | Black and white | 350 ms |
  | Fast colour | 500 ms |
  | Standard colour | 750–1000 ms |
  | Best colour | 1500 ms |

- Reviews describe the colours as muted, not bright
  ([Engadget](https://www.engadget.com/mobile/tablets/remarkable-paper-pro-review-writing-in-color-is-nice-but-itll-cost-you-173024590.html)).
  A coloured pen stroke first shows black, then turns colour after one or two seconds
  ([3dtotal](https://store.3dtotal.com/blogs/news/remarkable-paper-pro-review)).
  A full-screen refresh takes about a second and flashes
  ([Liliputing](https://liliputing.com/remarkable-paper-pro-review-a-purpose-built-writing-tablet-with-a-better-display/)).

## Refresh modes and colour

An app asks for a refresh mode per screen area with AppLoad's `DisplayMethodArea`
([rm-appload](https://github.com/asivery/rm-appload)). On the tablet, AppLoad passes it to the system's own modes:

| AppLoad | System mode | Colour |
|---|---|---|
| UFast | Pen | no, black and white |
| Fast | Mono | no, grey |
| Animate | Animation | yes |
| Content | Content | yes |
| UI | UI | yes |

The colour column comes from a device test of another Paper Pro project on OS 3.27.3: modes 3, 4 and 5 show colour,
mode 1 shows grey, and small colour areas update on their own
([quill device test](https://github.com/MaximeRivest/quill/blob/39262ee0bef69915e3ead3ac218d5973916f422a/docs/device-test-2026-07-12.md)).

What Games does with this:

- While a finger is on the screen, the area uses **Fast**: the touch answer shows in black at once.
- 80 ms after the finger lifts, the marks turn into their colour, and the screen's normal mode draws them in colour.
- Only the changed items are drawn again. Games never asks for a full-screen colour refresh for one move.
  **Redraw** in the bar is the only full refresh, and the user asks for it.
- A card, a die or a tile that shows a new picture in the same place draws from black once, so no ghost
  stays (docs/refresh.md).
- The colour test page and the colour setting do not change the refresh mode.

## The palette

The strong colours are the reMarkable pen colours, which the panel is made to show. The pen colours come from the
file format readers [rmscene](https://github.com/ricklupton/rmscene/blob/main/src/rmscene/scene_items.py) and
[rmc](https://github.com/ricklupton/rmc/blob/main/src/rmc/exporters/writing_tools.py).
The pen's green (`#00ff00`) and yellow (`#fbf719`) are too light for lines on white (1.37 and 1.14 to 1).
Games uses a darker green, and the highlighter yellow for areas only.

Contrast is the WCAG ratio ([W3C](https://www.w3.org/TR/WCAG21/#dfn-contrast-ratio)), computed from the values in
`Theme.qml`. The screen's real contrast is lower: e-ink white is grey, and the colours are muted.

| Colour | Value | Source | On white | On black | On grey 1 | Use |
|---|---|---|---|---|---|---|
| Ink | `#000000` | | 21.00 | 1.00 | 14.73 | text, lines, pieces |
| Grey 3 | `#606060` | | 6.29 | 3.34 | 4.41 | small help text |
| Grey 2 | `#a0a0a0` | | 2.61 | 8.03 | 1.83 | dots, used keys |
| Grey 1 | `#d8d8d8` | | 1.43 | 14.73 | 1.00 | areas |
| Red | `#b33e39` | pen red | 5.73 | 3.66 | 4.02 | player 1, wrong, red suits |
| Blue | `#4e69c9` | pen blue | 5.01 | 4.19 | 3.52 | choice, targets, own digits, player 2 |
| Green | `#278034` | darker than pen green | 4.97 | 4.22 | 3.49 | right, finished |
| Yellow | `#f7e851` | pen yellow 2 | 1.26 | 16.62 | 1.13 | area: last move, wrong place |
| Mint | `#a1d87d` | pen green 2 | 1.66 | 12.63 | 1.17 | area: right, finished |
| Sky | `#8bd0e5` | pen cyan | 1.71 | 12.25 | 1.20 | area: choice, player 2, two-player games in the list |
| Rose | `#ffc0cb` | pen pink | 1.54 | 13.65 | 1.08 | area: wrong, player 1 |
| Lilac | `#b782cd` | pen magenta | 2.96 | 7.09 | 2.08 | area: tools in the list |
| Wood | `#e9c98b` | | 1.59 | 13.19 | 1.12 | area: go board, four in a row, table boards, table games in the list |
| Chess dark | `#7d945d` | | 3.35 | 6.27 | 2.35 | chess board, style "Green" |
| Chess light | `#e8ecd0` | | 1.21 | 17.34 | 1.18 | chess board, style "Green" |
| Chess grey | `#a8a8a8` | | 2.38 | 8.83 | 1.67 | chess board, style "Grey" |

## Rules in the app

- Black text on white or on a light colour area for everything that must be read.
- The strong colours (red, blue, green) are for lines, rings, frames and large bold type: 4.5 to 1 or more on white.
- The light colours are for areas only, with black text on top. Never a line or text in a light colour.
- Colour never stands alone. Each coloured mark has a second sign: a shape, a frame, a weight, a dot or a word.
- The smallest sizes Games uses:
  - a coloured line: 4 px (0.44 mm)
  - a coloured ring or frame: 7 px
  - a coloured area: 40 px across (4.4 mm)
  - coloured text: 36 px, bold
  - The pen test's strokes follow the pen's pressure. A light stroke is 2 px wide, in any colour.
- **Colour: off** in Settings gives the black, white and grey of version 0.1.0. Every game stays playable then.

These sizes are a choice, not a measured limit. Below 4 px, a colour line on Gallery 3 may show as grey or black.

## The dungeon look

Deep halls and Torch and deck have a second look, **Dungeon look: Dark / Light** (Settings and both New sheets,
kept like Colour, Dark when nothing is kept). Light is the look of 0.7.9, pixel for pixel. Dark uses only the clean
greys (ink, grey 3, grey 2, grey 1, paper), each through a role in `shell/Theme.qml`; nothing in it moves, fades or
waits on a timer. The light is still: a square is drawn again only when its code, its neighbours' grounds or its
light step change.

Deep halls, the map. The light step of a square seen now comes from the helper (the view's `lit`): with sight r
(soldier and healer 4, scout 6) and distance d to the hero, step 1 when 8 d² ≤ r² + r, step 2 when 5 d² ≤ 2 (r² + r),
else step 3. A square not seen now has no step and no light tone. Colour on and off give the same greys; Colour on
adds only the colours the drawings already had (water sky, doors wood, the mark of a foe's last place yellow).

| State | Dark | Light (0.7.9) |
|---|---|---|
| unknown | ink (`dungeonUnknown`) | paper |
| floor seen now, step 1 (next to the hero) | paper (`dungeonFloorNear`) | paper |
| floor seen now, step 2 | grey 1 (`dungeonFloorMid`) | paper |
| floor seen now, step 3 (edge of the sight) | grey 2 (`dungeonFloorFar`) | paper |
| floor remembered | grey 3 with an ink frame (`dungeonFloorKept`) | grey 1 |
| wall seen now | top grey 2 with ink joints (`dungeonWallTop`), face grey 3 (`dungeonWallFace`), ink outline | grey 3 |
| wall remembered | ink with grey 3 joints (`dungeonWallKept`, `dungeonJoint`) | grey 2 |
| strip on the floor below a wall | two greys darker than the floor (`dungeonShade`) | none |
| ground shadow under hero, foe, thing | two greys darker than the floor (`dungeonShade`) | none |
| line or ring on black ground | paper (`dungeonOnDark`) | ink |

The light scroll shows the whole level as remembered: grey 3 floor and black walls, between the black of the
unknown and the light tones, so that no square out of sight carries a light tone.

Torch and deck, the table. The cards, their badges and their words stay as in Light. The table under the hand and
the room is ink (`dungeonTable`); the hand's three words are white on a black plate. The torch's pool of light lies
round its drawing in three bands, grey 1, grey 2, grey 3 (`dungeonPoolNear`, `dungeonPoolMid`, `dungeonPoolFar`),
then the black table. Its radius has four sizes by the torch's marks: 20 to 16 reach past the room's farthest card,
15 to 11 three quarters of that, 10 to 6 half, 5 to 1 a quarter; at 0 there is no pool. A card whose middle lies in
the pool casts an ink shadow (`dungeonCardShadow`) 7 % of its width away from the torch. The torch's flame
(`dungeonFlame`, paper with an ink outline) has the same four sizes; a picked card has a white ring and a black line
outside it.

The screen's cost, measured over a walk of 200 steps with one step down a stair (`screencost_test.go`): squares
drawn again per step, Light 13.8 on average (largest step 243, the stair), Dark without distance tones 18.7 (300),
Dark with 3 tones 29.2 (300), with 2 tones 24.1 (300). Dark with 3 tones is 2.1 times Light, under the limit of 3,
so the map keeps 3 tones. Share of the page that turns between black and light (`tst_page.qml`, test_screenCost):
an ordinary step 2.5 % upright and 1.6 % on the side in Dark (Light 0.7 % and 0.5 %), the step down a stair 12.4 %
and 9.2 % (Light 7.5 % and 6.0 %).

## Not proven

- Nobody has seen this version on a Paper Pro. Every picture comes from the PC emulator, which shows exact colours.
- Whether the colours of the palette look distinct on the real panel, and how muted they are.
- Whether AppLoad's areas in the normal mode draw colour, as the quill test suggests for the system's modes.
- How long the step from the black touch answer to the colour mark takes, and whether it flashes.
- Whether a 4 px coloured line shows its colour, or only grey.
- Whether the dungeon look's Dark leaves grey traces where many squares turn from light to black at once (a new
  level, the light scroll), and whether its three floor greys read apart on the panel.
- The contrast numbers are for a screen. On e-ink they are lower; the order between colours should stay.
- Whether the pen works like a finger. Qt turns unhandled pen events into mouse events
  ([Qt](https://doc.qt.io/qt-6/qt.html#ApplicationAttribute-enum), `AA_SynthesizeMouseForUnhandledTabletEvents`).
  The pen test page names the input device it sees.

Open the **Colour test** page on the tablet to check the first, second and fifth point.
