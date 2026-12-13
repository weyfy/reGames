import QtQuick
import "../../shell"
import "steps.js" as Steps

// Maze. The player draws a way from the start (a ring, the word "Start") to the goal (a square frame, the word
// "Goal") with the pen or a finger. The way is one thick line through the cells' middles, round at its corners
// (blue with colour); its end has a large dot: a new line goes on from there. A line drawn back along the way takes
// it back; a tap on a cell of the way cuts the way back to it. Show me marks the next five cells with rings and
// the numbers 1 to 5 (green with colour), or frames the cell to go back to, and says why below.
// On its side the page shows the same maze turned a quarter to the left: the start at the bottom left, the goal
// on the right edge, so the maze is wider than high and keeps its cells' size.
// Drawing (docs/refresh.md): the walls are one Canvas painted once per maze, size and turn (`look`). The way is kept
// rows: an item per cell of the way, which grows and shrinks at its end, so a step draws one new cell and its
// neighbour's arm, and a cut back draws only the cells it clears. While the pen is down only the cells under it
// draw (steps.js turns the line into steps at once), in the fast ink mode; the game's answer draws nothing more
// when it keeps the same way.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property bool done: !!v && v.solved
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })
    // The maze as the game has it (upright), and as the page shows it.
    readonly property int mw: v ? v.w : 8
    readonly property int mh: v ? v.h : 10
    readonly property int cols: land ? mh : mw
    readonly property int rows: land ? mw : mh
    readonly property int margin: Math.round(30 * u)
    readonly property int wordW: land ? Math.round(150 * u) : 0  // on its side: a word beside the maze, left and right
    readonly property int wordH: land ? 0 : Math.round(64 * u)   // upright: a word above and below the maze
    readonly property int toolsH: Math.round((Theme.touch + 120) * u)
    readonly property int cell: Math.max(8, Math.min(Math.round(200 * u),
        Math.floor((width - 2 * wordW - 2 * margin) / cols),
        Math.floor((height - bar.height - 2 * wordH - toolsH - 2 * margin) / rows)))
    readonly property int wall: Math.max(4, Math.round(cell / 12))      // one thickness for every wall
    readonly property int thick: Math.max(8, Math.round(cell * 0.28))   // the way
    readonly property int off: Math.floor((cell - thick) / 2)
    readonly property int half: off + Math.ceil(thick / 2)            // an arm of the way reaches the dot's middle

    // Cell i of the maze on the page (column, row): on its side the maze is turned a quarter to the left.
    function dcol(i) { return land ? Math.floor(i / mw) : i % mw }
    function drow(i) { return land ? mw - 1 - i % mw : Math.floor(i / mw) }
    // A side of the maze (1 north, 2 east, 4 south, 8 west) as a side on the page.
    function dside(s) { return !land ? s : s === 1 ? 8 : s === 2 ? 1 : s === 4 ? 2 : s === 8 ? 4 : 0 }
    // The side of cell i on the page that cell j lies on, or 0.
    function towards(i, j) { return j === undefined || j < 0 ? 0 : dside(Steps.side(v, i, j)) }
    // A place on the board (pixels) in cells of the maze.
    function mazeX(px, py) { return land ? mw - py / cell : px / cell }
    function mazeY(px, py) { return land ? px / cell : py / cell }
    function cellAt(px, py) {
        const c = Math.floor(mazeX(px, py)), r = Math.floor(mazeY(px, py))
        return c >= 0 && r >= 0 && c < mw && r < mh ? r * mw + c : -1
    }

    // The line under the pen (steps.js), while the pen is down and until the game answers.
    property var draft: null
    property int drawn: 0       // counts the draft's changes: steps.js changes its way in place
    property bool drawing: false
    readonly property var shown: { drawn; return draft ? draft.way.slice() : (v ? v.way : []) }
    // The pieces of line the game has not answered yet. The draft stays until the last answer is here: an answer
    // to an earlier piece holds a shorter way, and showing it would take cells away and bring them back.
    property int inFlight: 0
    // The page's own sentence under the maze, where the game is not asked: a pen that came down away from the
    // way's end, a line that ran off the maze. It goes with the next line or the next answer to a button.
    property string nudge: ""
    readonly property string fromDot: "Draw on from the big dot at the end of your way."
    property string mazeKey: ""
    onVChanged: {
        // The game answers each piece with one view. Another maze or the end: nothing is awaited any more.
        const key = v ? v.key : ""
        if (key !== mazeKey || !v || v.solved) { mazeKey = key; inFlight = 0; nudge = "" }
        else if (inFlight > 0) inFlight--
        else nudge = ""
        if (!drawing && inFlight === 0) draft = null
    }
    Connections {
        target: page.app
        function onNoticeTextChanged() { page.inFlight = 0; if (!page.drawing) page.draft = null }
    }
    // The pieces go to the game; the pieces of one line after its first say "more", so Undo takes the line whole.
    function send() {
        let n = 0
        for (const p of Steps.take(draft)) {
            inFlight++; n++
            app.act(draft.more ? { line: p, more: true } : { line: p })
            draft.more = true
        }
        if (draft && draft.mute) nudge = "A wall stops the line here."
        return n
    }

    Bar {
        id: bar
        app: page.app; title: "Maze"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    readonly property int contentH: 2 * wordH + rows * cell + toolsH
    Item {
        id: board
        width: page.cols * page.cell; height: page.rows * page.cell
        x: Math.round((page.width - width) / 2)
        y: bar.height + Math.max(page.margin, Math.round((page.height - bar.height - page.contentH) / 2)) + page.wordH

        // The start: a ring; the goal: a square frame. Both lie under the way.
        Rectangle {
            visible: !!page.v
            readonly property int at: page.v ? page.v.start : 0
            width: Math.round(page.cell * 0.78); height: width; radius: width / 2; antialiasing: true
            x: page.dcol(at) * page.cell + Math.round((page.cell - width) / 2)
            y: page.drow(at) * page.cell + Math.round((page.cell - width) / 2)
            color: "transparent"; border.width: Math.max(4, Math.round(page.cell * 0.09)); border.color: Theme.ink
        }
        Rectangle {
            visible: !!page.v
            readonly property int at: page.v ? page.v.goal : 0
            width: Math.round(page.cell * 0.7); height: width
            x: page.dcol(at) * page.cell + Math.round((page.cell - width) / 2)
            y: page.drow(at) * page.cell + Math.round((page.cell - width) / 2)
            color: "transparent"; border.width: Math.max(4, Math.round(page.cell * 0.09)); border.color: Theme.ink
            Rectangle {
                anchors.centerIn: parent; width: Math.round(parent.width * 0.34); height: width; color: Theme.ink
            }
        }

        // The walls: sharp, one thickness, on whole pixels, painted once per maze, size and turn.
        Canvas {
            id: walls
            readonly property int half: Math.floor(page.wall / 2)
            x: -half; y: -half
            width: page.cols * page.cell + page.wall; height: page.rows * page.cell + page.wall
            property string look: page.v ? page.v.key + " " + page.cols + "x" + page.rows + " " + page.cell + " " + page.wall : ""
            onLookChanged: requestPaint()
            onPaint: {
                const c = getContext("2d")
                c.reset()
                if (!page.v) return
                c.fillStyle = Theme.ink
                const n = page.cell, w = page.wall, open = page.v.open
                for (let i = 0; i < open.length; i++) {
                    const dc = page.dcol(i), dr = page.drow(i)
                    const o = page.dside(open[i] & 1) | page.dside(open[i] & 2) | page.dside(open[i] & 4) | page.dside(open[i] & 8)
                    if (!(o & 1)) c.fillRect(dc * n, dr * n, n + w, w)
                    if (!(o & 8)) c.fillRect(dc * n, dr * n, w, n + w)
                    if (dr === page.rows - 1 && !(o & 4)) c.fillRect(dc * n, (dr + 1) * n, n + w, w)
                    if (dc === page.cols - 1 && !(o & 2)) c.fillRect((dc + 1) * n, dr * n, w, n + w)
                }
            }
        }

        // Show me: rings with the numbers 1 to 5 on the next cells, or a frame on the cell to go back to.
        Repeater {
            id: hintRep
            readonly property var items: page.v ? page.v.hint : []
            model: items.length
            Rectangle {
                readonly property int at: hintRep.items[index] !== undefined ? hintRep.items[index] : 0
                width: Math.round(page.cell * 0.86); height: width; radius: width / 2; antialiasing: true
                x: page.dcol(at) * page.cell + Math.round((page.cell - width) / 2)
                y: page.drow(at) * page.cell + Math.round((page.cell - width) / 2)
                color: Theme.paper; border.width: Math.max(4, Math.round(page.cell * 0.08)); border.color: Theme.good
                Label {
                    anchors.centerIn: parent; text: String(index + 1); color: Theme.good; font.bold: true
                    font.pixelSize: Math.max(16, Math.round(page.cell * 0.5))
                }
            }
        }
        Rectangle {
            readonly property int at: page.v ? page.v.back : -1
            visible: at >= 0
            width: page.cell - 2 * page.wall; height: width
            x: page.dcol(Math.max(0, at)) * page.cell + page.wall; y: page.drow(Math.max(0, at)) * page.cell + page.wall
            color: "transparent"; border.width: Math.max(6, Math.round(page.cell * 0.12)); border.color: Theme.good
        }

        // The way: one item per cell, kept rows (docs/refresh.md). Each draws the arms to the cells before and after
        // it and a dot in the middle, so the line is round at its corners; the end has a larger dot.
        Repeater {
            id: wayRep
            readonly property var items: page.shown
            readonly property int n: items.length
            onNChanged: fit()
            Component.onCompleted: fit()
            function fit() {
                while (wayRows.count > n) wayRows.remove(wayRows.count - 1)
                while (wayRows.count < n) wayRows.append({ row: wayRows.count })
            }
            model: ListModel { id: wayRows }
            Item {
                id: wc
                readonly property int at: wayRep.items[index] !== undefined ? wayRep.items[index] : 0
                readonly property int arms: index < wayRep.n ? page.towards(at, wayRep.items[index - 1]) | page.towards(at, wayRep.items[index + 1]) : 0
                readonly property bool last: index === wayRep.n - 1
                x: page.dcol(at) * page.cell; y: page.drow(at) * page.cell
                width: page.cell; height: page.cell
                // Each arm reaches the dot's middle, so the dot rounds the outer side of a corner.
                Rectangle { visible: (wc.arms & 1) !== 0; color: Theme.select; x: page.off; y: 0; width: page.thick; height: page.half }
                Rectangle { visible: (wc.arms & 2) !== 0; color: Theme.select; x: page.off + Math.floor(page.thick / 2); y: page.off; width: page.cell - x; height: page.thick }
                Rectangle { visible: (wc.arms & 4) !== 0; color: Theme.select; x: page.off; y: page.off + Math.floor(page.thick / 2); width: page.thick; height: page.cell - y }
                Rectangle { visible: (wc.arms & 8) !== 0; color: Theme.select; x: 0; y: page.off; width: page.half; height: page.thick }
                Rectangle {
                    readonly property int d: wc.last ? Math.round(page.thick * 1.7) : page.thick
                    color: Theme.select; antialiasing: true
                    width: d; height: d; radius: d / 2
                    x: page.off + Math.floor((page.thick - d) / 2); y: x
                }
            }
        }

        // The pen: a line that starts on the way's end draws on; a tap on a cell of the way cuts back to it.
        MouseArea {
            anchors.fill: parent
            enabled: !!page.v && !page.done
            preventStealing: true
            property int tapAt: -1
            onPressed: (m) => {
                tapAt = -1
                page.nudge = ""
                const t = Steps.start(page.v, page.shown, page.mazeX(m.x, m.y), page.mazeY(m.x, m.y))
                if (t) {
                    page.draft = t; page.drawing = true; page.drawn++
                    page.app.inkMethod = "Fast"
                    return
                }
                const k = page.cellAt(m.x, m.y)
                if (k >= 0 && page.shown.indexOf(k) >= 0) tapAt = k
                else page.nudge = page.fromDot
            }
            onPositionChanged: (m) => {
                if (page.drawing) {
                    if (Steps.move(page.draft, page.mazeX(m.x, m.y), page.mazeY(m.x, m.y))) page.drawn++
                    page.send()
                } else if (tapAt >= 0 && page.cellAt(m.x, m.y) !== tapAt) { tapAt = -1; page.nudge = page.fromDot }
            }
            function up(m) {
                if (page.drawing) {
                    if (m && Steps.move(page.draft, page.mazeX(m.x, m.y), page.mazeY(m.x, m.y))) page.drawn++
                    Steps.lift(page.draft)
                    page.send()
                    page.drawing = false
                    page.app.inkMethod = ""
                    if (page.inFlight === 0) page.draft = null
                } else if (m && tapAt >= 0 && page.cellAt(m.x, m.y) === tapAt) page.app.act({ cut: tapAt })
                tapAt = -1
            }
            onReleased: (m) => up(m)
            onCanceled: up(null)
        }
    }

    // The words beside the start and the goal: upright above and below the maze, on its side left and right.
    Label {
        readonly property int at: page.v ? page.v.start : 0
        text: "Start"; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u)
        x: page.land ? board.x - width - page.wall - Math.round(16 * page.u)
            : Math.max(page.margin, board.x + page.dcol(at) * page.cell + Math.round((page.cell - width) / 2))
        y: page.land ? board.y + page.drow(at) * page.cell + Math.round((page.cell - height) / 2)
            : board.y - height - page.wall - Math.round(6 * page.u)
    }
    Label {
        readonly property int at: page.v ? page.v.goal : 0
        text: "Goal"; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u)
        x: page.land ? board.x + board.width + page.wall + Math.round(16 * page.u)
            : Math.min(page.width - page.margin - width, Math.max(page.margin, board.x + page.dcol(at) * page.cell + Math.round((page.cell - width) / 2)))
        y: page.land ? board.y + page.drow(at) * page.cell + Math.round((page.cell - height) / 2)
            : board.y + board.height + page.wall + Math.round(6 * page.u)
    }

    // The tools under the maze: Undo, Show me, Start again, and the sentence of Show me or of a wall.
    Column {
        x: Math.round(40 * page.u)
        y: board.y + board.height + page.wordH + Math.round(24 * page.u)
        width: page.width - 2 * x
        spacing: Math.round(16 * page.u)
        Flow {
            width: parent.width
            spacing: Math.round(24 * page.u)
            Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "Show me"; enabled: !!page.v && !page.done; onClicked: page.app.act({ hint: true }) }
            Btn { u: page.u; text: "Start again"; enabled: !!page.v && !page.done && page.v.steps > 0; onClicked: clearSheet.open() }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v ? "" : page.nudge !== "" ? page.nudge : page.v.say !== "" ? page.v.say
                : (page.v.day !== "" ? "Today's maze, " : "") + (page.levelNames[page.v.level] || "") + ". The shortest way: "
                  + page.v.shortest + " steps."
        }
    }

    EndCard {
        app: page.app
        area: board
        result: page.done ? "win" : ""
        winWord: "Solved"
        // Gentle and Fair have one way only: the shortest way is the player's, so only Strong names both.
        text: !page.v ? "" : (page.v.level === "hard"
                ? "Your way: " + page.v.steps + " steps. The shortest way: " + page.v.shortest + " steps."
                : "Your way: " + page.v.steps + " steps.")
            + (page.v.hints === 1 ? " Show me helped once." : page.v.hints > 1 ? " Show me helped " + page.v.hints + " times." : "")
        onAgain: page.app.newGame({ level: page.v.level })
    }

    Sheet {
        id: clearSheet
        app: page.app; title: "Start again?"; okText: "Start again"
        onOk: page.app.act({ clear: true })
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Your way goes back to the start. Undo can bring it back."
        }
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New maze"
        onOk: page.app.newGame({ level: lv.value, today: which.value })
        onVisibleChanged: if (visible && page.v) lv.value = page.v.level
        Choice {
            id: lv; width: parent.width; u: page.u; title: "Level"; value: "easy"
            options: [["easy", Levels.name(1, 3)], ["medium", Levels.name(2, 3)], ["hard", Levels.name(3, 3)]]
        }
        Choice {
            id: which; width: parent.width; u: page.u; title: "Maze"; value: false
            options: [[false, "A new one"], [true, "Today's: the same all day"]]
        }
    }
}
