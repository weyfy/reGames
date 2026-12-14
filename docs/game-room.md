# Two tablets and the game room

## Play together

1. On each tablet: open Games, tap **Together**, then **Connect**. The first time, the tablet asks for its name.
2. Each tablet shows the other's name. Tap a game: its sheet opens on **Two tablets**. Tap **Invite Anna**.
3. Anna's tablet shows the question over any page. **Play** opens the game on both tablets.
4. After a round, **Again** asks once more, and the other person starts.
5. **Leave** ends the connection. Closing the app does the same. Nothing runs in the background after that.

The New sheet of a game starts with **Who plays?**: Against the tablet, Two people, one tablet, or Two tablets.
The list has six tabs: Together, Board, Cards, Dice, Puzzles, Words. The pen test and the colour test are in Settings.

`./install.sh --name Anna` names a tablet; `--room-label "the box"` sets the room's name in texts.
The game room takes `-lobby-allow` (the addresses that may use the lobby) and `-lobby-per-address` (default 2).
One address may hold 4 open tables; an ended table does not count against that.

**Safety.** The room speaks plain HTTP on the home network, so a device on the same Wi-Fi that listens in can
read a tablet's messages, its device key among them, and take its place in the lobby. No setting of the room
closes that. Where not every device on the Wi-Fi is trusted, start the room with `-lobby-allow` and the
tablets' own fixed addresses: other devices then play only with a code.

<p>
  <img src="screenshots/together-who.png" width="32%" alt="The New sheet of Four in a row with its picture: Who plays, Two tablets with Ben, Who starts">
  <img src="screenshots/together-end-b.png" width="32%" alt="The end card: Anna wins, rounds, Again, Another game, Look at the board">
  <img src="screenshots/together-who-mono.png" width="32%" alt="The same sheet with colour off: the check sign marks the choice">
</p>

## Start a game room

Sea battle can be played alone against the tablet, at three levels. For two players, it needs a game room:
a small program on any Linux machine in your home network, for example a home server.

```
./build.sh room                       # dist/room/gamesroom, for amd64 (ROOM_ARCH=arm64 for arm64)
dist/room/gamesroom -listen :8116     # it writes no file and answers only home network addresses
```

In Settings, change **Game room** to that machine's address, for example `192.0.2.10:8116`.
In Sea battle, **New**, **With a code**, **Show a code** shows a code; the other side chooses **Type a code**.
`./install.sh --room 192.0.2.10:8116` sets the address as well.
A browser in the same network opens `http://192.0.2.10:8116/` and types the code.
[docs/link.md](link.md) explains the protocol, its security and its energy use.

<p>
  <img src="screenshots/seabattle-host.png" width="32%" alt="The host's card: a six-digit code and the room address in large type">
  <img src="screenshots/seabattle-play.png" width="32%" alt="A linked game: crosses for hits, dots for misses, framed sunk ships">
  <img src="screenshots/seabattle-end.png" width="32%" alt="The end card: a tick in a green circle and You win">
</p>
<p>
  <img src="screenshots/seabattle-browser.png" width="66%" alt="The browser page: your fleet and their waters side by side">
  <img src="screenshots/seabattle-browser-phone.png" width="22%" alt="The same page on a phone, one grid above the other">
</p>
<p>
  <img src="screenshots/poker-web-play.png" width="66%" alt="Poker in the browser: the seats, the board, the own two cards and the bet buttons">
  <img src="screenshots/poker-web-phone.png" width="22%" alt="The Poker page on a phone, two seats to a row">
</p>
<p>
  <img src="screenshots/letterstwo.png" width="32%" alt="Letters for two, the finder's view: found letters on green lines, missed keys struck through">
  <img src="screenshots/letterstwo-setter.png" width="32%" alt="The setter's view of the same round: the whole word, letters still hidden in red">
  <img src="screenshots/letterstwo-end.png" width="32%" alt="The end card of a linked match: a tick in a green circle and You win">
</p>
<p>
  <img src="screenshots/crosstiles-check.png" width="32%" alt="Crossword tiles: white tiles with their points in a black tab; the tiles put this turn in heavy frames, and the Check line with the words and points before Lay">
  <img src="screenshots/crosstiles-linked-ben.png" width="32%" alt="Crossword tiles on two tablets: Ben's own tiles and his Check line">
</p>
<p>
  <img src="screenshots/codebreaker.png" width="32%" alt="Code breaker against the tablet: rows of four pegs, each with an In place and an Elsewhere count">
  <img src="screenshots/codebreaker-off.png" width="32%" alt="The same game with colour off: each peg shows its sign, In place counts in black">
  <img src="screenshots/codebreaker-linked.png" width="32%" alt="The end card of a linked match: Draw, points 3 to 3">
</p>
<p>
  <img src="screenshots/fourrow-setup.png" width="32%" alt="The New game sheet of Four in a row, Play with another device chosen">
  <img src="screenshots/fourrow-linked.png" width="32%" alt="Four in a row on two tablets: You win, games you 1, they 0">
  <img src="screenshots/fourrow-off.png" width="32%" alt="A linked game of Four in a row with colour off: black and white discs">
</p>
<p>
  <img src="screenshots/reversi-setup.png" width="32%" alt="The New game sheet of Reversi, Play with another device chosen">
  <img src="screenshots/reversi-linked.png" width="32%" alt="Reversi on two tablets: You win, 43 discs to 21">
  <img src="screenshots/reversi-off.png" width="32%" alt="The other tablet of the same game with colour off: They win">
</p>
<p>
  <img src="screenshots/mill-setup.png" width="32%" alt="The New game sheet of Mill: who plays, side, level and jumping">
  <img src="screenshots/mill-linked.png" width="32%" alt="Mill on two tablets: Draw, games you 0, they 0, draws 1">
  <img src="screenshots/mill-off.png" width="32%" alt="The other tablet of the same game with colour off: Draw">
</p>
<p>
  <img src="screenshots/draughts-setup.png" width="32%" alt="The New game sheet of Draughts: the four ways to play, rules, side and level">
  <img src="screenshots/draughts-linked.png" width="32%" alt="Draughts on two tablets: They win, games you 0, they 1">
  <img src="screenshots/draughts-off.png" width="32%" alt="Draughts against the tablet with colour off: You lose">
</p>
<p>
  <img src="screenshots/fiverow-setup.png" width="32%" alt="The New game sheet of Five in a row: the four ways to play, board, side and level">
  <img src="screenshots/fiverow-linked.png" width="32%" alt="Three in a row on two tablets: They win, games you 0, they 1">
  <img src="screenshots/fiverow-off.png" width="32%" alt="Three in a row against the tablet with colour off: You win">
</p>
<p>
  <img src="screenshots/mancala-setup.png" width="32%" alt="The New game sheet of Mancala: the four ways to play, side and level">
  <img src="screenshots/mancala-linked.png" width="32%" alt="Mancala on two tablets: They win, games you 0, they 1">
  <img src="screenshots/mancala-off.png" width="32%" alt="Mancala against the tablet with colour off: You lose, 39 to 9">
</p>
<p>
  <img src="screenshots/dots-setup.png" width="32%" alt="The New game sheet of Dots and boxes: the four ways to play, boxes, side and level">
  <img src="screenshots/dots-linked.png" width="32%" alt="Dots and boxes on two tablets: You win, games you 1, they 0">
  <img src="screenshots/dots-off.png" width="32%" alt="Dots and boxes against the tablet with colour off: You lose, 5 boxes to 11">
</p>
<p>
  <img src="screenshots/goban-setup.png" width="32%" alt="The New game sheet of Go, Play with another device chosen">
  <img src="screenshots/goban-linked.png" width="32%" alt="Go on two tablets: You win, games you 1, they 0">
  <img src="screenshots/goban-off.png" width="32%" alt="Go for two on one tablet with colour off: White wins by 6.5">
</p>
<p>
  <img src="screenshots/chess-setup.png" width="32%" alt="The New game sheet of Chess, Play with another device chosen">
  <img src="screenshots/chess-linked.png" width="32%" alt="Chess on two tablets, black side: You win, games you 1, they 0">
  <img src="screenshots/chess-off.png" width="32%" alt="Chess against the tablet with colour off: You lose">
</p>

Dominoes plays through the same room: the room deals, and each tablet shows only its own tiles.

<p>
  <img src="screenshots/dominoes-setup.png" width="32%" alt="The New sheet of Dominoes: opponent, level and points for the match">
  <img src="screenshots/dominoes-play.png" width="32%" alt="Dominoes: the line bends at the edge, the newest tile yellow, fitting tiles framed in blue">
  <img src="screenshots/dominoes-end.png" width="32%" alt="The end of a linked match of Dominoes: both hands open, the line behind the card">
</p>
<p>
  <img src="screenshots/dominoes-host.png" width="32%" alt="The host's card in Dominoes: a six-digit code, the own tiles below">
  <img src="screenshots/dominoes-off.png" width="32%" alt="Dominoes with colour off: heavy frames and a grey fill carry the marks">
</p>

Liar's dice plays through the same room: the room rolls, and each tablet shows only its own dice until a call lifts both cups.

<p>
  <img src="screenshots/liarsdice-setup.png" width="32%" alt="The New sheet of Liar's dice: opponent and level">
  <img src="screenshots/liarsdice-play.png" width="32%" alt="Liar's dice: the other cup closed, the bid on the table, a raise chosen below">
  <img src="screenshots/liarsdice-end.png" width="32%" alt="The end of a match of Liar's dice: the tablet's cup lifted, the end card">
</p>
<p>
  <img src="screenshots/liarsdice-host.png" width="32%" alt="The host's card in Liar's dice: a six-digit code, the own dice below">
  <img src="screenshots/liarsdice-off.png" width="32%" alt="Liar's dice with colour off: a heavy frame and a grey fill mark the dice of the bid face">
</p>

Sudoku race plays through the same room: the room makes the puzzle, and each tablet shows only its own grid and the other's count.

<p>
  <img src="screenshots/sudokurace-setup.png" width="32%" alt="The New sheet of Sudoku race: opponent, tablet speed and puzzle level">
  <img src="screenshots/sudokurace-play.png" width="32%" alt="Sudoku race: two count bars above the grid, a repeated number marked in its corner">
  <img src="screenshots/sudokurace-end.png" width="32%" alt="The end of a race against the tablet: the end card, a wrong number crossed out">
</p>
<p>
  <img src="screenshots/sudokurace-host.png" width="32%" alt="The host's card in Sudoku race: a six-digit code, the grid below">
  <img src="screenshots/sudokurace-off.png" width="32%" alt="Sudoku race with colour off: black corners mark repeats, notes small in an empty cell">
</p>
