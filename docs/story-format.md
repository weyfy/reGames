# The story file of the gamebook

A book for the gamebook is two plain text files in `games/gamebook/story/`, one per language:
`<book>.de.story` and `<book>.en.story`. Both files hold the same passages, the same choices, the same
conditions and the same effects; only the words differ. The game lists every book it finds there. A file is
UTF-8 without a byte order mark. A line that starts with `#` is a note for writers and is never shown.

## The head

The file starts with its head, one line per entry:

    book: over-the-pass          the book's id, the same in both files and in the file names
    lang: de                     de or en
    title: Über den Pass         the book's title
    start: 1                     the number of the first passage
    pack: 3                      how many things the pack holds
    name pack: Rucksack          the sheet's word for the pack
    thing rope: Seil             a thing that can be in the pack: its id, then the shown word
    count time 1..12 start 1 shown Zeit: früh | mittags | spät
                                 a number: its id, its range, its start, then "shown" with the sheet's label
                                 and a word for each value, or "hidden"; "clamp" after the start keeps the
                                 number in its range without a word; without it a step out of the range is a
                                 fault of the book
    flag met                     a yes or no fact the reader never sees on the sheet
    chapter 1: Das Tal           a chapter's title; the page shows it over the chapter's first passage

The sheet line on the page shows the pack and each shown number, in the order of the head.

## A passage

A passage starts with its number:

    == 12                        passage 12
    == 27 chapter 2              passage 27, the first of chapter 2
    == 13 end bad: Ins Wasser    passage 13, an ending: good, open, mixed or bad, then its title

Then come its lines, in the order the writer likes, read from top to bottom:

    plain text                   a paragraph; an empty line starts a new one
    ? COND | text                a paragraph shown only when COND holds
    ! EFFECTS                    effects when the reader arrives
    ? COND ! EFFECTS             effects on arrival, only when COND holds
    must: COND                   the writer's claim: it must hold on every way to this passage
    sign: words                  the warning before a bad or mixed ending; the words must stand in this
                                 passage's text, shown on every way that offers the ending
    > 14 | text                  a choice that leads to passage 14
    > 14 ? COND | text           a choice shown only when COND holds
    > 14 ! EFFECTS | text        a choice with effects when it is taken
    > 14 ? COND ! EFFECTS | text both

An ending has no choices. Every other passage shows at least one choice and at most four at once.

The order of a turn: the arrival effects run first, top to bottom. Then the text is shown and the choices are
tested, all on the state after the arrival. A choice's effects run when the reader takes it, before the next
passage.

## Conditions and effects

    COND      has rope, lacks rope, flag met, no met, time <= 3, time >= 2, time == 3
              joined by "and"; there is no "or": write two lines or two choices
    EFFECTS   take rope, drop rope, flag met, unflag met, time +1, time -1, time =3
              joined by ","

Taking a thing the pack already holds, taking one into a full pack, and dropping a thing that is not there are
faults of the book.

## The checks the build runs

`go test ./games/gamebook/` reads every book in `story/` and walks every page a reader can reach: each
passage with each state of the pack, the flags and the numbers that can happen there. The Go test is the gate;
the Python checker is the writer's aid. A book passes ten checks:

1. The file reads: the head, the passages and every line are in the format above. Every thing, flag and number
   a line names is in the head. A flag that is tested is set somewhere. An ending has no choice. A chapter has
   its title. The start passage exists.
2. Every choice leads to a passage.
3. Every passage and every ending is reached on some way.
4. No page is without a choice, but for an ending.
5. No state that cannot happen: a number out of its range, a full pack taking more, a thing taken twice or
   dropped while absent, a "must:" that fails, a loop that changes nothing. No condition is never true.
6. A bad or mixed ending comes only after a passage with its "sign:", and the sign's words stand in that
   passage's text, shown on every page that offers the ending (not only in a paragraph whose condition fails
   on some way).
7. Both languages hold the same passages, choices, conditions and effects.
8. At most four choices on a page. Whether every page fits the screen, upright and on its side, the test only
   estimates and warns; the page test (`tools/qmltest/tst_gamebook.qml`) draws every page, Colour on and off,
   with the longest chooser line, and fails on any overflow.
9. No rude word, no word of the deny list and no word of a screen about machines. A hit names the list and the
   passage, never the word.
10. The ways to the endings can be counted: the walk ends and has no loop.

The test writes a report of the book: its passages, pages and endings of each kind; for each ending how many
ways lead there, the passages read on the way and the minutes of reading; and every fault found. A book with a
fault does not build.

## The reader's save

The game keeps only the way taken: the choices from the start of the book. On loading it walks that way again.
A fix of the words keeps a reader's place, the chapters and the bookmarks. When the way changes (a passage,
a choice, a condition, an effect, the head's ids and numbers), a save of the old book starts the story again
and says so once; an ending found stays while its number is still an ending of the same kind. So a writer may
change a book that is already read.
