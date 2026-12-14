# reGames: games for the reMarkable Paper Pro

105 small games for the reMarkable Paper Pro: chess, sudoku, go, backgammon, card games, patience, dice games,
puzzles, word games, a quiz, a gamebook, table games for up to six players, and 60 games that two people play on
two tablets. The tabs of the list hold 25 board games, 25 card games, 14 dice games, 28 puzzles and 13 word games.
One app, one list, made for the colour e-ink screen. It works offline, except a game on two tablets through a game
room or with a browser, and saves each game after every move.

<p>
  <img src="docs/screenshots/list.png" width="49%" alt="The list, tab Board, page 1 of 3: ten board games, each card with its picture, nine with the two-tablets sign; Draughts reads 8 by 8, 10 by 10 or Turkish">
  <img src="docs/screenshots/chess.png" width="49%" alt="Chess against the tablet, level 3">
</p>

reGames is an app for [AppLoad](https://github.com/asivery/rm-appload); on the tablet its tile is called
"Games". It is free software (GPL-2.0-or-later). It is not made by or affiliated with reMarkable.

**Made by AI.** Claude, the AI model of Anthropic, wrote this app as a coding agent in
[Claude Code](https://claude.com/claude-code): the code, the drawings, the rules pages, the tests and this page.
The parts by other people are named in [THIRD-PARTY.md](THIRD-PARTY.md). A person set the goals, chose what to
build and tried the games on their own tablets.

Version: 0.8.1 (the file `VERSION`).

## The games

**Board (25):** Chess, Four in a row, Dots and boxes, Go, Mill, Draughts, Reversi, Mancala, Five in a row,
Backgammon, Sea battle, Code breaker, Racetrack, Sprouts, Fox and geese, Konane, Tafl, Xiangqi, Losing chess,
Plakoto, Star jumps, Honeycomb, Isles, River delta, Night raid.

**Cards (25):** Solitaire, Crazy eights, Sixty-six, Rummy, Go fish, War, Seventeen and four, Old maid, Cribbage,
Spite and malice, Hearts, Skat, Doppelkopf, Canasta, Durak, Gin, Mystery cards, Torch and deck, Poker, Spider, Free
cells, Golf, Pyramid, Yukon, Clock patience.

**Dice (14):** Ludo, Yacht, Snakes and ladders, Goose race, Dominoes, Liar's dice, Dice sheets, Harbour market, Ten
thousand, Pig, Hundred, Ship, captain and crew, Shut the box, Dice cup.

**Puzzles (28):** Sudoku, Nonogram, Bridges, Fifteen, Pairs, Sudoku race, Deep halls, Deep halls together, Mines,
Peg solitaire, Knight's tour, Eight queens, Pipes, Maze, Galaxies, Dominosa, Tents, Lanterns, Plus and minus,
Neighbours, Cages, Skyline, Greater than, Shade, Hedge, Beads, Railway, Logic grid.

**Words (13):** Hidden word, Letters, Letters for two, Crossword tiles, Draw and guess, Folded drawing, Categories,
Word steps, Word chain, Ghost, Word search, Quiz, Gamebook.

[docs/games.md](docs/games.md) says what you do in each game.

## New in 0.8.1

- **Gamebook.** A story where you choose the way, in German or English, alone or with two to four readers taking turns. Three chapters and 12 endings.
- **Star jumps.** Race your pegs across a star of 121 holes, or a 16 by 16 square, into the camp opposite. Against the tablet, friends or a second tablet.
- **Goose race.** The race of 63 fields on a spiral, with two dice, for 2 to 6 players, each a person or the tablet. On one tablet or two.
- **Durak.** Attack and defence with 36 cards: do not be the last with cards. Two to four places, against the tablet or on two tablets.
- **Gin.** Rummy for two with a knock: make melds, then knock at a rest of ten or less. Against the tablet or on two tablets.

Update: saved games and records of the other games stay. For Star jumps, Goose race, Durak or Gin on two tablets, update the game room to 0.8.1.

[CHANGELOG.md](CHANGELOG.md) lists what each older version brought.

## What you need

- A **reMarkable Paper Pro** with [developer mode](https://developer.remarkable.com/documentation/developer-mode)
  and SSH. Turning developer mode on erases the tablet (factory reset), so sync your notebooks first.
- **xovi with AppLoad** on the tablet: [xovi](https://github.com/asivery/xovi), its extension
  qt-resource-rebuilder from [rm-xovi-extensions](https://github.com/asivery/rm-xovi-extensions), and
  [AppLoad](https://github.com/asivery/rm-appload). Each project's page says how to install it.
  The package manager [Vellum](https://github.com/vellum-dev/vellum) can install them as well.

Tested on one tablet only: a reMarkable Paper Pro with OS 3.27.3, installed with Vellum (`appload` 0.5.3,
`xovi` 0.3.3, `xovi-extensions` 19.0.0). Other tablets and other OS versions are not tested. The app is built for the Paper Pro's processor (arm64) and screen; it is not made for the
reMarkable 1 or 2.

## Install

1. Download `regames-<version>-arm64.zip` from the
   [releases page](https://github.com/weyfy/reGames/releases) and unpack it. It holds the folder `gamespaper`
   (the app's name inside the tablet; a release before 0.7.7 has a zip called `gamespaper-...`).
2. Connect the tablet with its USB cable. The root password is on the tablet: Settings, Help, About, Copyrights
   and licenses. Copy the folder:

   ```
   scp -r gamespaper root@10.11.99.1:/home/root/xovi/exthome/appload/
   ```

3. Run the self-check. It starts, saves and loads every game once; it writes no file:

   ```
   ssh root@10.11.99.1 /home/root/xovi/exthome/appload/gamespaper/backend/entry --check
   ```

   The last line says `all 106 games ok` (105 games and the pen test).
4. On the tablet open AppLoad, tap its reload button once, then tap **Games**.

To install from a clone of this repository, build the app first (Docker only), then run the install script:

```
./build.sh
./install.sh                    # the tablet on its USB cable (root@10.11.99.1)
./install.sh mytablet           # or an SSH alias or user@address of your tablet
```

The script copies the folder and runs the self-check. An older install is not deleted: it moves to
`/home/root/appload-retired/`. The two newest old installs stay there; the script deletes older ones.

## Update and remove

Update: install the new version the same way, then tap AppLoad's reload button.

Remove: `./install.sh --remove` (or `./install.sh mytablet --remove`) moves the app folder to
`/home/root/appload-retired/`. Without the script, on the tablet:

```
rm -rf /home/root/xovi/exthome/appload/gamespaper
```

Saved games stay in `/home/root/.local/share/gamespaper/` and the screen settings in
`/home/root/.config/gamespaper/`. To delete them too:

```
rm -rf /home/root/.local/share/gamespaper /home/root/.config/gamespaper
```

## Two tablets together

Two people, each with a tablet, find each other once in the game room and then play game after game.
Nobody types a code. The 60 games whose card shows the two-tablets sign play this way.

The game room is a small program on any Linux machine in your home network. With no game room and no network,
**Play nearby** on the Together tab joins two tablets that lie near each other: one taps **Show a code**, the
other **Type a code** and types the six digits ([docs/nearby.md](docs/nearby.md)).

[docs/game-room.md](docs/game-room.md) says how to start a game room, play and keep it safe.
[docs/play-together.md](docs/play-together.md) has the design.

<p>
  <img src="docs/screenshots/together-lobby.png" width="32%" alt="The Together tab: Together as Ben, Anna's chip, and Sea battle">
  <img src="docs/screenshots/together-invite.png" width="32%" alt="The question over the list: Anna invites you, Four in a row with its picture, Not now and Play">
  <img src="docs/screenshots/together-turn-a.png" width="32%" alt="Sea battle on two tablets: the band names Anna and Ben and whose turn it is">
</p>

## Add or remove a game

Each game is one folder under `games/` and one line in `games.list`.

- **Remove a game:** delete its line in `games.list` and its folder `games/<id>/`, then run `./build.sh`.
  The folder `games/wordlists/` serves Hidden word, Letters, Letters for two, Word steps, Crossword tiles, Word chain, Ghost and Word search; remove it only after all eight.
- **Add a game:** write a folder `games/<id>/` with `<id>.go` (the logic), `Page.qml` (the screen),
  `rules.md` (the rules for the player) and `<id>_test.go`, then add `<id>` as a line in `games.list`. [docs/development.md](docs/development.md#add-a-game)
  says what each file holds.

`./build.sh` makes the game list of the helper and of the screen from `games.list`. Three places are written by
hand: the tab of a game ([docs/development.md](docs/development.md#add-a-game)), its row in
[docs/games.md](docs/games.md) and its name in "The games" on this page.

## Try it without a tablet

You need only Docker. AppLoad's PC emulator runs inside a container:

```
./build.sh pc                        # the PC build: dist/pc/gamespaper
tools/emulate.sh start               # upright; "tools/emulate.sh start landscape" for the side
tools/emulate.sh shot list           # a picture of the screen: dist/shots/list.png
tools/emulate.sh click 385 290       # a tap at that pixel: opens Chess
tools/emulate.sh stop
```

The emulator's screen is 1620 × 2160, as the tablet's. The first run builds the image `gamespaper-tools`
(Qt 6.8 and AppLoad); that takes several minutes.

## Build it yourself

```
./build.sh          # dist/gamespaper, for the tablet (arm64, static); Docker only
./build.sh test     # gofmt, go vet and every test
```

How the app is made, its files, the emulator and the tests: [docs/development.md](docs/development.md).

## If it does not work

- **Games is not in AppLoad's list.** Tap AppLoad's reload button. Check that the folder is
  `/home/root/xovi/exthome/appload/gamespaper` and holds `manifest.json`.
- **The app opens, but shows no games or an error.** Run the self-check (install step 3). It names the game that
  fails and the error.
- **A game starts new and its old game is gone.** A save file that does not load is kept as
  `/home/root/.local/share/gamespaper/<game>.json.bad`; the game starts new.

To report a fault, open an [issue](https://github.com/weyfy/reGames/issues/new/choose).
[CONTRIBUTING.md](CONTRIBUTING.md) says what a report needs.

## Licences

Games as a whole is GPL-2.0-or-later ([LICENSE](LICENSE)), because the chess pieces are GPL-2.0-or-later.
The other parts keep their own licences; each licence text is beside its part.
[THIRD-PARTY.md](THIRD-PARTY.md) lists every part with its source.
The release zip carries all licence texts in `gamespaper/licenses/`.

- Chess engine: [Blunder](https://github.com/algerbrex/blunder) by Christian Dean, MIT.
- Chess pieces: "cburnett" by Colin M.L. Burnett, GPL-2.0-or-later, as kept by
  [lichess](https://github.com/lichess-org/lila).
- Word lists: [Scribble.rs](https://github.com/scribble-rs/scribble.rs), BSD-3-Clause;
  [german-wordlist](https://github.com/enz/german-wordlist), CC0 1.0; SCOWL (via Debian `wamerican-large` and
  `wamerican`), SCOWL licence. `games/wordlists/README.md` says what each list holds.
- Fonts: [Inter](https://github.com/rsms/inter) and [Source Serif 4](https://github.com/adobe-fonts/source-serif),
  SIL Open Font License 1.1.
- AppLoad (GPL-3.0) is built only inside the test image for the emulator. It is never shipped.

"reMarkable" is a name of its owner and is used here only to say what the app works with.
