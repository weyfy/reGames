import QtQuick

// The page of a number square (games/numsquare: Cages, Skyline, Greater than): an n by n board where each row and
// each column holds 1 to n once, and the clues of the game around or between the cells. Tap a cell, then a
// number; "Notes" makes the numbers small notes. Given numbers are bold serif, your numbers plain (blue with
// colour); a black corner (red with colour) marks a number that repeats or breaks its clue; a wrong number is
// crossed out (red with colour): at once with "Show wrong entries" on, else after Check. Hint fills the cell a
// person would find next, frames it and says why; Undo takes it back.
// The game's page puts its clues as children: they lie over the cells, in the board's frame, and place
// themselves with cellX(), cellY() and `cell`. `edge` keeps that much of a cell free round the square (Skyline:
// the edge numbers), `gap` that much between the cells (Greater than: the signs).
// Each cell reads its own entry of the view; a cell whose number or notes change is cleaned in place (Clean):
// only what changed draws again (docs/refresh.md). No scroll, no animation, no timer while nothing changes.
Item {
    id: page
    property var app
    property string title: ""
    property var sizes: [4, 5, 6]
    property real edge: 0
    property real gap: 0
    property bool walls: false          // the game draws thick lines of its own between cells (Cages)
    property string endText: ""         // the first words of the end card
    default property alias clues: deco.data

    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : sizes[0]
    property int sel: -1
    property bool notes: false
    readonly property bool done: !!v && v.solved
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })

    // The board, in cells: n cells, n - 1 gaps, an edge on both sides.
    readonly property real span: n + (n - 1) * gap + 2 * edge
    readonly property int toolsW: land ? Math.round(560 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(150 * u) + Math.round(Theme.touch * u) + Math.round(130 * u)
    readonly property int cell: Math.floor(Math.min((width - toolsW - 60 * u) / span,
        (height - bar.height - toolsH - 50 * u) / span))
    readonly property int gapPx: Math.round(gap * cell)
    readonly property int edgePx: Math.round(edge * cell)
    readonly property int line: Math.max(2, Math.round(cell * 0.012))      // a cell line: thin, grey
    readonly property int heavy: Math.max(7, Math.round(cell * 0.045))     // a cage line and the frame: thick, black
    function cellX(i) { return edgePx + (i % n) * (cell + gapPx) }
    function cellY(i) { return edgePx + Math.floor(i / n) * (cell + gapPx) }

    // Wrong numbers that show: all mistakes with Prefs.markWrong, else only after Check.
    readonly property var wrongs: !v ? [] : (Prefs.markWrong ? v.off : v.wrong)
    onVChanged: if (v && v.hint >= 0) sel = v.hint
    function val(i) { return !v ? 0 : (v.givens[i] || v.cells[i]) }
    function press(k) {
        if (!v || sel < 0 || sel >= n * n || v.givens[sel] !== 0 || done) return
        if (notes && k > 0 && v.cells[sel] === 0) app.act({ note: { I: sel, N: k } })
        else if (k !== 0 || v.cells[sel] !== 0 || v.notes[sel] !== 0) app.act({ set: { I: sel, N: v.cells[sel] === k ? 0 : k } })
    }

    Bar {
        id: bar
        app: page.app; title: page.title; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Item {
        id: board
        width: Math.round(page.span * page.cell); height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        // Without gaps the cells share one frame; with gaps each cell has its own.
        Rectangle {
            visible: page.gap === 0
            x: page.edgePx - page.heavy; y: x
            width: page.n * page.cell + 2 * page.heavy; height: width
            color: Theme.ink
        }
        Repeater {
            model: page.n * page.n
            Item {
                id: c
                readonly property int at: index // the cell, for the notes inside (their own index is the note)
                readonly property int k: page.val(index)
                readonly property int marks: page.v && k === 0 ? page.v.notes[index] : 0
                readonly property bool given: !!page.v && page.v.givens[index] !== 0
                readonly property bool wrong: page.wrongs.indexOf(index) >= 0
                readonly property bool clash: !!page.v && page.v.clash.indexOf(index) >= 0
                x: page.cellX(index); y: page.cellY(index)
                width: page.cell; height: page.cell
                Rectangle {
                    anchors.fill: parent
                    anchors.margins: page.gap > 0 ? 0 : -Math.floor(page.line / 2)
                    color: page.sel === index ? Theme.selectFill : Theme.paper
                    border.width: page.gap > 0 ? Math.max(4, Math.round(page.cell * 0.025)) : page.line
                    border.color: page.gap > 0 ? Theme.ink : Theme.grey2
                }
                Label {
                    anchors.centerIn: parent
                    anchors.verticalCenterOffset: page.walls ? Math.round(page.cell * 0.06) : 0
                    visible: c.k !== 0
                    font.family: c.given ? Theme.serif : Theme.sans
                    font.bold: c.given
                    font.pixelSize: Math.round(page.cell * 0.56)
                    color: c.given ? Theme.ink : c.wrong ? Theme.bad : Theme.own
                    text: c.k
                }
                // Notes: small numbers in the lower part of the cell, below a Cages label: 2 by 2 up to 4, 3 by 2 up
                // to 6, 3 by 3 for 7, so a note is as large as sudoku's.
                Grid {
                    id: noteGrid
                    visible: c.marks !== 0
                    columns: Math.ceil(Math.sqrt(page.n))
                    readonly property int rows: Math.ceil(page.n / columns)
                    readonly property int w: Math.floor(page.cell * 0.84 / columns)
                    readonly property int h: Math.floor(Math.min(page.cell * 0.32, page.cell * 0.84 / rows))
                    anchors.horizontalCenter: parent.horizontalCenter
                    anchors.bottom: parent.bottom; anchors.bottomMargin: Math.round(page.cell * 0.06)
                    Repeater {
                        model: page.n
                        Label {
                            width: noteGrid.w; height: noteGrid.h
                            horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                            font.pixelSize: Math.round(Math.min(noteGrid.h, noteGrid.w) * 0.85)
                            color: Theme.ink
                            text: c.marks & (1 << (index + 1)) ? index + 1 : ""
                        }
                    }
                }
                // A number that repeats or breaks its clue: a black corner (red with colour).
                Canvas {
                    visible: c.clash
                    width: Math.round(page.cell * 0.26); height: width
                    anchors.right: parent.right; anchors.top: parent.top
                    anchors.margins: page.gap > 0 ? Math.max(4, Math.round(page.cell * 0.025)) : 0
                    property color fill: Theme.bad
                    readonly property string look: fill + " " + width + "x" + height
                    onLookChanged: requestPaint()
                    onPaint: { const g = getContext("2d"); g.reset(); g.fillStyle = fill; g.beginPath(); g.moveTo(0, 0); g.lineTo(width, 0); g.lineTo(width, height); g.closePath(); g.fill() }
                }
                // A wrong number: a heavy diagonal line.
                Rectangle {
                    visible: c.wrong
                    anchors.centerIn: parent; width: page.cell * 1.1; height: Math.max(6, Math.round(page.cell * 0.04))
                    rotation: -45; color: Theme.bad
                }
                // The chosen cell: a heavy frame (blue with colour, black while the finger is down).
                Rectangle {
                    visible: page.sel === index
                    anchors.fill: parent; color: "transparent"; border.width: Math.max(8, Math.round(page.cell * 0.05))
                    border.color: page.app.calm ? Theme.select : Theme.pressed
                }
                Clean { look: c.k + " " + c.marks + " " + c.wrong }
            }
        }
        // The game's clues over the cells.
        Item { id: deco; anchors.fill: parent }
        MouseArea {
            anchors.fill: parent
            onPressed: (m) => {
                // Each cell owns half the gap on each side, so a tap between two cells selects the nearer one.
                const p = page.cell + page.gapPx
                const cx = Math.floor((m.x - page.edgePx + page.gapPx / 2) / p), cy = Math.floor((m.y - page.edgePx + page.gapPx / 2) / p)
                if (cx >= 0 && cx < page.n && cy >= 0 && cy < page.n)
                    page.sel = cy * page.n + cx
            }
        }
    }

    // The number keys, the tools and the line of the hint.
    Column {
        id: pad
        x: page.land ? page.width - page.toolsW : Math.round(30 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(30 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(22 * page.u)
        Grid {
            id: numKeys
            columns: page.land ? 4 : page.n
            spacing: Math.round(14 * page.u)
            readonly property int kw: Math.floor((pad.width - (columns - 1) * spacing) / columns)
            Repeater {
                model: page.n
                Btn {
                    width: numKeys.kw; height: Math.round(150 * page.u); u: page.u
                    textSize: 64
                    quiet: !!page.v && page.v.complete.indexOf(index + 1) >= 0
                    text: index + 1
                    keys: "" + (index + 1)
                    onClicked: page.press(index + 1)
                }
            }
        }
        Flow {
            width: pad.width
            spacing: Math.round(14 * page.u)
            Btn { u: page.u; text: "Notes"; on: page.notes; onClicked: page.notes = !page.notes }
            Btn { u: page.u; text: "Erase"; onClicked: page.press(0) }
            Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "Check"; visible: !Prefs.markWrong; enabled: !page.done; onClicked: page.app.act({ check: true }) }
            Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.done; onClicked: page.app.act({ hint: true, at: page.sel }) }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v ? "" : page.v.hint >= 0 ? "Hint, the framed cell: " + page.v.why
                : (page.v.day !== "" ? "Today's puzzle, " : "") + (page.levelNames[page.v.level] || "")
                  + ". Mistakes: " + page.v.mistakes + "."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : page.endText + " "
            + (page.v.mistakes === 0 ? "No mistake." : page.v.mistakes === 1 ? "One mistake." : page.v.mistakes + " mistakes.")
            + (page.v.hints > 0 ? " Hints count as mistakes." : "")
        onAgain: { page.sel = -1; page.app.newGame({ size: page.v.size, level: page.v.level }) }
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New puzzle"
        onOk: { page.sel = -1; page.notes = false; page.app.newGame({ size: sz.value, level: lv.value, today: which.value }) }
        onVisibleChanged: if (visible && page.v) { sz.value = page.v.size; lv.value = page.v.level }
        Choice {
            id: sz; width: parent.width; u: page.u; title: "Size"; value: page.sizes[0]
            options: page.sizes.map(s => [s, s + " × " + s])
        }
        Choice {
            id: lv; width: parent.width; u: page.u; title: "Level"; value: "easy"
            options: [["easy", Levels.name(1, 3)], ["medium", Levels.name(2, 3)], ["hard", Levels.name(3, 3)]]
        }
        Choice {
            id: which; width: parent.width; u: page.u; title: "Puzzle"; value: false
            options: [[false, "A new one"], [true, "Today's: the same all day"]]
        }
    }
}
