import QtQuick
import "../../shell"

// The Xiangqi board: 9 by 10 points on the lines, the river across the middle (the inner lines stop at its banks)
// and the two palaces with their slanted lines. One item per point stays for the whole game and reads its own
// value from `cells`, so a move draws only the points it changes (docs/refresh.md). flip turns the board so that
// Black sits below (the river and the palaces look the same either way).
// Marks, each with its own shape: the last move a yellow disc under the piece and a small open square where it
// came from; the chosen piece a thick ring; where it may go a ring with a dot; a hint a double ring; a general in
// check a red diamond round it (the status line says "Check." too); the point under the finger a black ring.
Item {
    id: b
    property real u: 1
    property bool calm: true
    property int step: 100
    property bool flip: false
    property var cells: []
    property var last: []
    property var targets: []
    property var hint: []
    property int check: -1
    property int sel: -1
    property bool active: false
    property int pend: -1
    property string pieces: Prefs.xiangqiPieces
    signal tapped(int p)

    width: 9 * step; height: 10 * step
    function ev(x) { return 2 * Math.round(x / 2) }
    function has(list, p) { return !!list && list.indexOf(p) >= 0 }
    // A point of the game for a point on the screen, and back (the same map both ways).
    function q(d) { return flip ? 89 - d : d }
    function pointAt(x, y) {
        const c = Math.floor(x / step), r = Math.floor(y / step)
        return c < 0 || r < 0 || c >= 9 || r >= 10 ? -1 : q(r * 9 + c)
    }
    readonly property int lw: Math.max(2, Math.round(3 * u))

    Rectangle {
        anchors.fill: parent
        color: Theme.board
    }
    // The lines across: ten rows.
    Repeater {
        model: 10
        Rectangle {
            x: b.step / 2; y: Math.round((index + 0.5) * b.step - b.lw / 2)
            width: 8 * b.step; height: (index === 0 || index === 9) ? 2 * b.lw : b.lw
            color: Theme.ink
        }
    }
    // The lines down: the two edges run through; the inner seven stop at the river.
    Repeater {
        model: 9
        Item {
            readonly property bool edge: index === 0 || index === 8
            readonly property int w: edge ? 2 * b.lw : b.lw
            Rectangle { x: Math.round((index + 0.5) * b.step - parent.w / 2); y: b.step / 2; width: parent.w; height: (parent.edge ? 9 : 4) * b.step; color: Theme.ink }
            Rectangle { visible: !parent.edge; x: Math.round((index + 0.5) * b.step - parent.w / 2); y: 5.5 * b.step; width: parent.w; height: 4 * b.step; color: Theme.ink }
        }
    }
    // The palaces: two slanted lines each.
    Repeater {
        model: 4
        Rectangle {
            readonly property real cy: index < 2 ? 1.5 * b.step : 8.5 * b.step
            width: Math.round(2 * Math.SQRT2 * b.step); height: b.lw; antialiasing: true
            x: 4.5 * b.step - width / 2; y: cy - height / 2
            rotation: index % 2 === 0 ? 45 : -45
            color: Theme.ink
        }
    }
    // The river's name, twice and small: between files 1 and 2 and between files 6 and 7 (counted from 0), each in
    // the gap of four points, so no piece on a point covers it (review T, L5: one label across the river lay under
    // the pieces on its banks). Its size follows the step; testdata/tst_board.qml checks the gap.
    Repeater {
        model: [2, 7]
        Label {
            readonly property bool riverName: true
            x: Math.round(modelData * b.step - width / 2); y: Math.round(5 * b.step - height / 2)
            font.pixelSize: Math.round(0.18 * b.step); font.italic: true; color: Theme.grey3
            text: "River"
        }
    }

    Repeater {
        model: 90
        Item {
            id: pt
            readonly property int at: b.q(index)
            readonly property int c: b.cells.length > at ? b.cells[at] : 0
            readonly property int d: b.ev(b.step * 0.86)
            readonly property bool isLast: b.last.length === 2 && b.last[1] === at
            readonly property bool isFrom: b.last.length === 2 && b.last[0] === at
            x: (index % 9 + 0.5) * b.step; y: (Math.floor(index / 9) + 0.5) * b.step
            Rectangle {
                visible: pt.isLast
                width: b.ev(b.step * 0.98); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: Theme.lastFill; border.width: Theme.line; border.color: Theme.ink
            }
            Rectangle {
                visible: pt.isFrom && pt.c === 0
                width: b.ev(pt.d * 0.36); height: width; x: -width / 2; y: -height / 2
                color: Theme.paper; border.width: Math.max(5, Math.round(8 * b.u)); border.color: Theme.lastMark
            }
            // A general in check: a diamond round it.
            Rectangle {
                visible: b.check === pt.at
                width: b.ev(b.step * 0.9); height: width; x: -width / 2; y: -height / 2; rotation: 45; antialiasing: true
                color: Theme.badFill; border.width: Math.max(6, Math.round(10 * b.u)); border.color: Theme.bad
            }
            XqPiece {
                visible: pt.c > 0
                kind: pt.c & 7; side: pt.c >= 8 ? 2 : 1; pieces: b.pieces
                width: pt.d; height: pt.d; x: -pt.d / 2; y: -pt.d / 2
            }
            // A target: a ring with a dot, or a thick ring round a piece it may take.
            Rectangle {
                visible: b.calm && b.has(b.targets, pt.at)
                readonly property bool onPiece: pt.c > 0
                width: onPiece ? b.ev(b.step * 0.98) : b.ev(b.step * 0.4); height: width; radius: width / 2; antialiasing: true
                x: -width / 2; y: -height / 2
                color: onPiece ? "transparent" : Theme.paper
                border.width: Math.max(7, Math.round(12 * b.u)); border.color: Theme.target
                Rectangle {
                    visible: !parent.onPiece
                    anchors.centerIn: parent; width: b.ev(parent.width * 0.3); height: width; radius: width / 2; antialiasing: true
                    color: Theme.target
                }
            }
            Rectangle {
                visible: b.sel === pt.at
                width: b.ev(b.step * 1.0); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: "transparent"; border.width: Math.max(8, Math.round(14 * b.u))
                border.color: b.calm ? Theme.select : Theme.pressed
            }
            Repeater {
                model: b.has(b.hint, pt.at) ? 2 : 0
                Rectangle {
                    width: b.ev(b.step * (index === 0 ? 1.0 : 0.84)); height: width; radius: width / 2; antialiasing: true
                    x: -width / 2; y: -height / 2
                    color: "transparent"; border.width: Math.max(4, Math.round(6 * b.u)); border.color: Theme.good
                }
            }
            Rectangle {
                visible: b.pend === pt.at
                width: b.ev(b.step * 0.94); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: "transparent"; border.width: Math.max(6, Math.round(10 * b.u)); border.color: Theme.pressed
            }
        }
    }
    MouseArea {
        anchors.fill: parent
        enabled: b.active
        onPressed: (e) => b.pend = b.pointAt(e.x, e.y)
        onPositionChanged: (e) => { const p = b.pointAt(e.x, e.y); if (p !== b.pend) b.pend = p }
        onCanceled: b.pend = -1
        onReleased: (e) => { const p = b.pointAt(e.x, e.y); b.pend = -1; b.tapped(p) }
    }
}
