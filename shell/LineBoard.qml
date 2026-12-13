import QtQuick

// The board of a line puzzle (games/linegrid: Hedge, Beads, Railway): a grid of `rows` by `cols` points, `cell`
// apart, and the pieces of line between neighbours, numbered as games/linegrid/grid.go does (first the pieces
// across, row by row, then the pieces down). The game's page puts its clues as children (they lie under the
// line) and places them with pointX() and pointY().
//
// Entry: a tap on a piece (the square of half a cell round its middle) draws line, a second tap a cross, a third
// clears it. A tap in the middle between pieces, or on a point, does nothing. A drag draws every piece it passes
// and takes nothing away; a drag that starts on line and goes on over line takes those pieces away instead. The
// pieces of a drag show grey under the finger and go to the game in one step on release, so one Undo takes the
// drag back. Nothing moves under a drag: no scroll.
// Look: line is thick (given line thicker, in ink; your line in the own colour), a cross is small, a wrong mark
// gets a slash (red with colour), the hint's piece a frame (green with colour), a point with three or four pieces
// a small box with a cross. Each piece reads its own mark: only what changed draws again (Clean).
Item {
    id: lb
    property var app
    property int rows: 2
    property int cols: 2
    property int cell: 100
    property var marks: []
    property var given: []
    property var wrongs: []
    property var branch: []
    property int hint: -1
    property bool dots: false    // draw the points (Hedge: the dots at the cell corners)
    property bool active: true
    default property alias clues: under.data

    readonly property int across: rows * (cols - 1)
    readonly property int pieces: across + (rows - 1) * cols
    readonly property int thick: Math.max(8, Math.round(cell * 0.07))
    readonly property int thicker: Math.max(12, Math.round(cell * 0.1))
    function pointX(p) { return (p % cols) * cell }
    function pointY(p) { return Math.floor(p / cols) * cell }
    // The middle of piece e, in points: [x, y].
    function mid(e) {
        if (e < across) return [e % (cols - 1) + 0.5, Math.floor(e / (cols - 1))]
        const d = e - across
        return [d % cols, Math.floor(d / cols) + 0.5]
    }
    // The piece whose hit square (half a cell, round its middle) holds the spot x, y (pixels), or -1.
    function pieceAt(x, y) {
        const fx = x / cell, fy = y / cell
        const c = Math.floor(fx + 0.5), r = Math.floor(fy + 0.5)   // the nearest point
        const dx = fx - c, dy = fy - r
        if (Math.abs(dy) < 0.25 && Math.abs(Math.abs(dx) - 0.5) < 0.25) {
            const cc = dx > 0 ? c : c - 1
            if (r >= 0 && r < rows && cc >= 0 && cc < cols - 1) return r * (cols - 1) + cc
        }
        if (Math.abs(dx) < 0.25 && Math.abs(Math.abs(dy) - 0.5) < 0.25) {
            const rr = dy > 0 ? r : r - 1
            if (c >= 0 && c < cols && rr >= 0 && rr < rows - 1) return across + rr * cols + c
        }
        return -1
    }
    // The point within a third of a cell of x, y, or -1.
    function pointAt(x, y) {
        const c = Math.round(x / cell), r = Math.round(y / cell)
        if (r < 0 || r >= rows || c < 0 || c >= cols) return -1
        return Math.hypot(x / cell - c, y / cell - r) < 0.34 ? r * cols + c : -1
    }
    function between(p, q) {
        const pr = Math.floor(p / cols), pc = p % cols, qr = Math.floor(q / cols), qc = q % cols
        if (pr === qr && Math.abs(pc - qc) === 1) return pr * (cols - 1) + Math.min(pc, qc)
        if (pc === qc && Math.abs(pr - qr) === 1) return across + Math.min(pr, qr) * cols + pc
        return -1
    }

    // The drag: the pieces passed, in order; erase: it started on line and went on over line.
    property var passed: []
    property bool erase: false
    property int lastPoint: -1
    property point last: Qt.point(0, 0)
    function pass(e) {
        if (e < 0 || passed.indexOf(e) >= 0 || given.length > e && given[e] !== 0) return
        if (passed.length === 1 && marks[passed[0]] === 1 && marks[e] === 1) erase = true
        if (erase && marks[e] !== 1) return
        passed = passed.concat([e])
    }
    // Every spot from the last to x, y, a tenth of a cell apart: the pieces and the steps from point to point.
    function track(x, y) {
        const steps = Math.max(1, Math.ceil(Math.hypot(x - last.x, y - last.y) / (cell * 0.1)))
        for (let k = 1; k <= steps; k++) {
            const sx = last.x + (x - last.x) * k / steps, sy = last.y + (y - last.y) * k / steps
            pass(pieceAt(sx, sy))
            const p = pointAt(sx, sy)
            if (p >= 0 && lastPoint >= 0 && p !== lastPoint) pass(between(lastPoint, p))
            if (p >= 0) lastPoint = p
        }
        last = Qt.point(x, y)
    }

    width: (cols - 1) * cell
    height: (rows - 1) * cell

    Item { id: under; anchors.fill: parent }

    Repeater {
        model: lb.pieces
        Item {
            id: pc
            readonly property var m2: lb.mid(index)
            readonly property bool flat: index < lb.across
            readonly property int m: lb.marks.length > index ? lb.marks[index] : 0
            readonly property bool fixed: lb.given.length > index && lb.given[index] !== 0
            readonly property bool wrong: lb.wrongs.indexOf(index) >= 0
            readonly property bool drag: lb.passed.indexOf(index) >= 0
            readonly property bool hinted: lb.hint === index
            // The area of the piece: a cell long, half a cell wide, round its middle.
            x: Math.round((m2[0] - (flat ? 0.5 : 0.25)) * lb.cell)
            y: Math.round((m2[1] - (flat ? 0.25 : 0.5)) * lb.cell)
            width: Math.round((flat ? 1 : 0.5) * lb.cell); height: Math.round((flat ? 0.5 : 1) * lb.cell)
            // Line: from point to point; while a drag passes: grey (or open again, when it takes line away).
            Rectangle {
                readonly property int w: pc.fixed ? lb.thicker : lb.thick
                visible: pc.m === 1 && !(pc.drag && lb.erase) || pc.drag && !lb.erase
                anchors.centerIn: parent
                width: pc.flat ? lb.cell + w : w; height: pc.flat ? w : lb.cell + w
                radius: w / 2; antialiasing: true
                color: pc.drag ? Theme.grey2 : pc.fixed ? Theme.ink : Theme.select
            }
            // A cross: no line here.
            Sign {
                visible: pc.m === 2 && !pc.drag
                anchors.centerIn: parent; width: Math.round(lb.cell * 0.2); height: width
                kind: "cross"; colour: pc.fixed ? Theme.ink : Theme.grey3
            }
            // A wrong mark: a heavy slash across the middle.
            Rectangle {
                visible: pc.wrong
                anchors.centerIn: parent; width: Math.round(lb.cell * 0.32); height: Math.max(6, Math.round(lb.cell * 0.04))
                rotation: pc.flat ? -60 : -30; color: Theme.bad; antialiasing: true
            }
            // The hint's piece: a thick frame.
            Rectangle {
                visible: pc.hinted
                anchors.fill: parent; anchors.margins: -Math.round(lb.cell * 0.04)
                radius: Math.round(lb.cell * 0.08); antialiasing: true; color: "transparent"
                border.width: Math.max(8, Math.round(lb.cell * 0.05)); border.color: Theme.good
            }
            Clean { look: pc.m + " " + pc.wrong + " " + pc.hinted; radius: 0 }
        }
    }
    // The points: dots (Hedge), and a box with a cross where the line branches.
    Repeater {
        model: lb.dots ? lb.rows * lb.cols : 0
        Rectangle {
            width: Math.max(10, Math.round(lb.cell * 0.09)); height: width; radius: width / 2; antialiasing: true
            x: Math.round(lb.pointX(index) - width / 2); y: Math.round(lb.pointY(index) - height / 2)
            color: Theme.ink
        }
    }
    Repeater {
        // Counted, so a new list keeps the items whose point stays (docs/refresh.md).
        model: lb.branch ? lb.branch.length : 0
        Rectangle {
            readonly property int at: lb.branch && lb.branch[index] !== undefined ? lb.branch[index] : 0
            width: Math.round(lb.cell * 0.3); height: width
            x: Math.round(lb.pointX(at) + lb.cell * 0.1); y: Math.round(lb.pointY(at) - lb.cell * 0.4)
            color: Theme.paper; border.width: Math.max(4, Math.round(lb.cell * 0.025)); border.color: Theme.bad
            Sign { anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width; kind: "cross"; colour: Theme.bad }
        }
    }

    MouseArea {
        anchors.fill: parent; anchors.margins: -Math.round(lb.cell * 0.3)
        enabled: lb.active
        preventStealing: true
        readonly property real ox: -anchors.margins
        property int first: -1
        onPressed: (m) => {
            lb.erase = false; lb.lastPoint = -1; lb.passed = []
            lb.last = Qt.point(m.x - ox, m.y - ox)
            first = lb.pieceAt(m.x - ox, m.y - ox)
            lb.track(m.x - ox, m.y - ox)
            if (lb.app) lb.app.inkMethod = "Fast"
        }
        onPositionChanged: (m) => lb.track(m.x - ox, m.y - ox)
        onCanceled: { lb.passed = []; if (lb.app) lb.app.inkMethod = "" }
        onReleased: (m) => {
            lb.track(m.x - ox, m.y - ox)
            const p = lb.passed, e = lb.erase
            lb.passed = []
            if (lb.app) lb.app.inkMethod = ""
            if (!lb.app || p.length === 0) return
            if (p.length === 1 && p[0] === first && lb.pieceAt(m.x - ox, m.y - ox) === first) lb.app.act({ tap: first })
            else if (e) lb.app.act({ erase: p })
            else if (p.some(k => lb.marks[k] !== 1)) lb.app.act({ draw: p })
        }
    }
}
