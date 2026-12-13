# Play diary

The play diary keeps, on the tablet, when each game was played, for how long and how it ended, with a few counts
of taps that show where a game is hard to use. It is for making the games better: the desk reads it over USB with
the owner's leave and makes a plain report from it.

## Five promises

1. **It stays on the tablet.** One file in the app's data folder, beside the saves:
   `/home/root/.local/share/gamespaper/_diary.jsonl`. The app has no way to send it anywhere, and never does.
2. **No names, no text.** The diary keeps no name of a person, no typed text, no word laid, no card, no board or
   position, no code, no address and no name of another tablet. A seat is a number and either "person" or
   "tablet". Every value is a number, a yes or no, a word from a fixed list in the helper, or a short
   lower-case word from a game's own New sheet buttons (`opts`, below).
3. **The released build keeps no diary.** The diary's code is in the app only in a build made with
   `DIARY=1 ./build.sh`. The released build is made without it; `./build.sh` checks that its helper holds no
   diary file name.
4. **Off until switched on.** In a diary build the diary is off until someone switches it on in Settings. Off
   stops it at once: what waits in memory is dropped and nothing more is written, also nothing about the time
   it was off (the game room's seconds count from the moment it is switched on). A button deletes it.
5. **The desk reads it only on the owner's word**, over USB, with `tools/diary-read.sh`.

## What the lines tell about a person

The diary holds no name, but a tablet has one user, so its lines are about that person. Whoever reads the file
learns: on which days and at what time of day the tablet's user played, which games and for how long; how well
(wins and losses against the tablet, the level chosen, taps a game refused, Undo taps); and when the tablet was
in the game room with the other tablet, so when two people of the house played together (`seats` then reads
`person`, `person`). The person who switches the diary on should know this; the sentence in Settings says it
in short. Nobody but the tablet's user switches it on, and the file is read only with that person's leave.

## Switch it on, off, delete it

Settings → **Play diary** → Change. The diary's own small sheet shows Off or On, one sentence on what it keeps,
how much it holds, and **Delete diary**. Delete asks once ("Delete the diary?" Delete / Keep) and removes the
diary, the older file and any file put aside. Choose On or Off and tap Done; Close leaves it as it was.

The line shows only in a diary build. The switch is the file `_diary.on` in the same folder: there, the diary is
on; gone, it is off. The helper reads it at its start and again before each write, so a file taken away while
the app runs ends the diary there. Settings show what is true: if the file can not be removed, the switch stays
On; if it can not be made, it stays Off.

## What a line holds

One event per line, as JSON. Every line has `v` (the diary's version, 1), `t` (the tablet's local time to the
second) and `k` (the kind). A tablet without a set clock writes its own wrong time.

| Kind | When | Fields |
|---|---|---|
| `open` | the app opened with the diary on, or the diary was switched on | `app` version, `diary` (true: a diary build), `side` (the tablet on its side) |
| `close` | the app closed | `app`, `side`, `secs` since `open`, `fails` (writes that failed this run), `dropped` (events that could not wait) |
| `start` | a game began: a new one (New, the first open, a table from the lobby) or a saved one going on | `game`, `opts` (the New sheet's choices, see below), `seats`, `levels`, `link`, `resumed` |
| `end` | an end card showed | `game`, `secs` since the start, `result`, `winner`, `draw`, `seats`, `link`, `resumed`, the counts |
| `left` | a game was left before its end | `game`, `secs`, `saved` (its save stays), `by`, `link`, `resumed`, the counts |
| `error` | the screen showed an error | `what`, `game` (the game on the page, if any) |
| `setting` | a setting changed | `key`, `value` |
| `room` | the game room for two tablets | `what` (joined, lost, back, left), `secs` in the state before |

The fields:

- `game`: a game id of this build (`chess`, `sudoku`); nothing else is taken.
- `seats`: one word per seat, `person` or `tablet`. Two people at one tablet are two `person` seats. A view
  that says no more is one `person`.
- `levels`: the levels of the tablet's seats (1 to 9).
- `link`: `one` (one tablet) or `room` (two tablets through the game room).
- `result`: `win`, `loss`, `draw` for the person at this tablet against the tablet or another tablet; `none`
  when two or more people play at this tablet or the game names no result.
- `winner`: the number of the seat that won (0 is the first seat), when the game's view says it.
- `by`: how a game was left: `back` (to the list), `new` (New over a game in play), `away` (another game opened
  over it), `close` (the app closed).
- The counts, on `end` and `left`, since the start (or since the last end):
  `acts` (taps the game took), `replies` (moves of the tablet seat or of the other tablet), `redraws` (Redraw
  taps in the game's bar and the Rules), `rules` (Rules opened), `undos` (Undo taps), `refused` (taps the game
  said no to), `turns` (rotations), `waitMs` and `waitMaxMs` (milliseconds the page waited for the tablet's
  seat: the sum and the longest; not counted at two tablets).
- `what` of an error: `message`, `nogame`, `loadsave`, `readsave`, `save`, `new` (a New sheet the game refused),
  `link`, `fault`, `lobbyfault`, `records`, `clock`, `solo`, `other`. The error's text is never kept: a game's
  answer may hold a word or a name.
- `key` and `value` of a setting: `colour`, `smooth`, `markWrong`, `faceToFace` (on, off); `cardBack` (lattice,
  stripes, checks); `boardStyle` (hatch, grey, green); `refreshEvery` (0, 4, 8, 16); `dungeonLook` (dark, light);
  `diary` (on).

The New sheet's choices (`opts`) go through an allow list of keys: `level`, `size`, `mode`, `lang`, `side`,
`human`, `rounds`, `deals`, `goal`, `draw`, `clock`, `pace`, `dice`, `first`, `set`, `len`, `target`, `places`,
`bots`, `begins`, `diff`, `length`, `role`, `kind`, `rules`, `finish`, `board`, `track`, `hero` and the yes/no
house rules (`today`, `short`, `sure`, `bonus`, `fill`, `flying`, `capture`, `noJump`, `noNines`, `own`,
`poverty`, `ramsch`, `rise`, `second`, `tour`, `duty`, `kontra`, `bock`). A value is kept only as a whole number
from 0 to 1,000,000, a yes or no, or a short word of lower-case letters and digits (at most 12, starting with a
letter), and only after the game took the sheet. A key that is on the sheet twice in other capitals (`side` and
`Side`) is left out: the game reads the last of them, and the diary can not tell which that was. Every other key goes: names, seen words, seeds, codes, the
players list (it becomes `seats`), the wrapping of a game on two tablets (its inner choices are read).

Examples, one per kind:

```
{"v":1,"t":"2026-12-04T20:15:00","k":"open","app":"0.7.9","diary":true,"side":true}
{"v":1,"t":"2026-12-04T20:15:20","k":"start","game":"words","opts":{"level":3,"mode":"tablet","lang":"en","short":true},"seats":["person","tablet"],"levels":[3],"link":"one","resumed":false}
{"v":1,"t":"2026-12-04T20:15:20","k":"setting","key":"cardBack","value":"stripes"}
{"v":1,"t":"2026-12-04T20:15:20","k":"error","what":"new","game":"words"}
{"v":1,"t":"2026-12-04T20:18:20","k":"end","game":"words","secs":200,"result":"win","seats":["person","tablet"],"link":"one","resumed":false,"acts":1,"replies":0,"redraws":2,"rules":1,"undos":1,"refused":1,"turns":1,"waitMs":0,"waitMaxMs":0}
{"v":1,"t":"2026-12-04T20:18:50","k":"left","game":"fourrow","secs":30,"saved":true,"by":"back","link":"one","resumed":false,"acts":1,"replies":0,"redraws":0,"rules":0,"undos":0,"refused":0,"turns":0,"waitMs":0,"waitMaxMs":0}
{"v":1,"t":"2026-12-04T20:19:50","k":"room","what":"lost","secs":60}
{"v":1,"t":"2026-12-04T20:20:50","k":"close","app":"0.7.9","side":false,"secs":350,"fails":0,"dropped":0}
```

## How it is written

- Events wait in memory and are written at a game's end, on leaving a game, when the app closes, and otherwise
  at most once a minute. A start line waits for the game's first tap, end or leave, so the defaults game of an
  open that the New sheet replaces at once leaves no line.
- Each write appends to `_diary.jsonl` (a plain file, never through a link) and syncs it.
- At 1 MB the file moves to `_diary.1.jsonl` and a new one starts; the older `_diary.1.jsonl` goes. There are
  never more than two.
- A failed write never stops a game: it is counted (`fails` in `close`) and the events wait for the next write;
  when more than 400 wait, the oldest go (`dropped`).
- Before its first write of a run the helper reads the file. A file that is not a diary of this version (another
  file, a broken line, an unknown key or kind) is put aside as `_diary.jsonl.bad` (a second one `.bad.2`) and a
  new diary starts. If it can not be moved, the diary writes nothing until the app starts again.
- Cost, measured by `TestDiaryCostOfAnHour`: an hour of ten games of six minutes, a tap every ten seconds, writes
  about 3.9 kB in 10 writes (one per game). A long game writes less; the hour's writes are about one per game
  plus one a minute at most while events wait.

## In the code

- `helper/diary.go` (build tag `diary`): the diary. `helper/diary_off.go` (without the tag): every function does
  nothing and `diaryAdd` says "no diary in this build". `helper/diary_types.go`: the message numbers and the
  field types both forms share.
- The one way in is `diaryAdd(kind, fields...)`. A field is built with `dNum`, `dFlag`, `dPick`, `dNums`,
  `dPicks` (or `dOptsOf` for the sheet's choices); each is checked against its key's type and fixed list, and an
  event with one wrong field is dropped whole. A free string can not get in.
- Messages: the screen sends 9 (`{do: on | off | delete | hello | redraw | turn | setting, side, key, value}`);
  only a diary build answers with 107 (`{built, on, bytes}`). The screen (`shell/Diary.qml`, used by
  `shell/main.qml` and by the page tests' stand-in) tells the helper what only it knows: Redraw taps (`shell/Bar.qml`, `shell/RulesPage.qml`), rotations and changed settings (from
  `Prefs`). It sends nothing while the diary is off, and nothing at all in a build without one.
- Tests: `go test -tags diary ./helper/` (the diary) and `go test ./helper/` (the build without it), both in
  `./build.sh test`; `tools/qml-test.sh tools/qmltest/tst_diary.qml` (the pages); `go test ./tools/diaryreport/`
  (the report and `tools/diary-read.sh`).

## How the desk reads it

Only on the owner's word. With the tablet on USB (or in the home network) and its ssh alias:

```
tools/diary-read.sh <ssh-alias> <folder>     # copies _diary.jsonl and _diary.1.jsonl, nothing else
tools/diary-report <folder>                  # the plain text report
```

`diary-read.sh` writes nothing on the tablet and says so when there is no diary. The report does not trust the
file: a line counts only when it reads like one the helper writes (a time, a kind of the list, numbers from 0 to
2^40, short words of letters and digits; at most 2048 bytes), every other line is counted as "did not read",
and no text of such a line is printed. The report gives, per game:
how often it was begun, the share finished, the median time to the end, the share left in its first minute,
refused taps and Redraw taps per hour of play, Undo and Rules, the levels chosen, the results and the errors;
then the ten games with the most signs of trouble. A sign counts 1 for a leave in the first minute and for an
error, 1/2 for a later leave, 1/5 for a Redraw tap, 1/10 for a refused tap and 1/20 for an Undo.

## Not counted

- Chess has its own Redraw button and redraws by itself after some moves (`games/chess/Page.qml`); those taps
  are not counted. The bar's and the Rules' Redraw are.
- Redraw on the list is not counted: no game is open.
- Undo is counted from the act `{"undo": true}`, which every game's Undo button sends (0.7.9); a later game whose
  Undo is another act would not be counted.
