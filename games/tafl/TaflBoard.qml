import QtQuick
import "../../shell"

// The Tafl board: n by n squares with kept cells. One item per square stays for the whole game and reads its own
// value from `cells`, so a move draws only the squares it changes (docs/refresh.md).
// The king's squares (the middle, and on the small board the corners) carry a cross in a frame; the goal of the
// king (the corners, or the edge ring on the large board) is green with colour on, and a thick line parts the edge
// ring from the inside on the large board, so it reads with colour off.
// Marks, each with its own shape: the last move a yellow disc under the piece and a small open square where it
// came from; a taken piece a red cross; the chosen piece a thick ring; where it may go a ring with a dot; a hint
// a double ring; the square under the finger a black ring.
Item {
    id: b
    property real u: 1
    property bool calm: true
    property int n: 7
    property int step: 100
    property var cells: []
    property var special: []
    property string winAt: "corner" // where the king wins: "corner" or "edge"
    property var last: []
    property var taken: []
    property var targets: []
    property var hint: []
    property int sel: -1
    property bool active: false
    property Component piece: null
    property int pend: -1
    signal tapped(int p)

    width: n * step; height: n * step
    function ev(x) { return 2 * Math.round(x / 2) }
    function has(list, p) { return !!list && list.indexOf(p) >= 0 }
    function goal(q) {
        const x = q % n, y = Math.floor(q / n)
        const edge = x === 0 || y === 0 || x === n - 1 || y === n - 1
        return winAt === "edge" ? edge : (x === 0 || x === n - 1) && (y === 0 || y === n - 1)
    }
    function squareAt(x, y) {
        const c = Math.floor(x / step), r = Math.floor(y / step)
        return c < 0 || r < 0 || c >= n || r >= n ? -1 : r * n + c
    }

    Rectangle {
        anchors.fill: parent
        color: Theme.on ? Theme.board : Theme.paper
        border.width: Theme.outline; border.color: Theme.ink
    }
    // The fixed squares: the goal and the king's squares, drawn once per board size and colour setting.
    Repeater {
        model: b.n * b.n
        Item {
            id: sq
            readonly property bool isGoal: b.goal(index)
            readonly property bool kings: b.has(b.special, index)
            x: (index % b.n) * b.step; y: Math.floor(index / b.n) * b.step
            width: b.step; height: b.step
            visible: isGoal || kings
            Rectangle {
                anchors.fill: parent
                color: sq.isGoal ? Theme.goodFill : Theme.on ? Theme.player2Fill : Theme.grey1
            }
            // A king's square: a frame with a cross.
            Rectangle {
                visible: sq.kings
                anchors.centerIn: parent
                width: b.ev(b.step * 0.8); height: width
                color: "transparent"; border.width: Math.max(3, Math.round(4 * b.u)); border.color: Theme.ink
            }
            Repeater {
                model: sq.kings ? 2 : 0
                Rectangle {
                    anchors.centerIn: parent
                    width: Math.round(b.step * 1.08); height: Math.max(3, Math.round(4 * b.u)); antialiasing: true
                    rotation: index === 0 ? 45 : -45; color: Theme.ink
                }
            }
        }
    }
    // The lines between the squares.
    Repeater {
        model: 2 * (b.n - 1)
        Rectangle {
            readonly property bool across: index >= b.n - 1
            readonly property int k: across ? index - b.n + 2 : index + 1
            readonly property int w: Math.max(2, Math.round(3 * b.u))
            x: across ? 0 : k * b.step - w / 2; y: across ? k * b.step - w / 2 : 0
            width: across ? b.width : w; height: across ? w : b.height
            color: Theme.ink
        }
    }
    // The large board: a thick frame between the edge ring (the king's goal) and the inside.
    Rectangle {
        visible: b.winAt === "edge"
        readonly property int w: Math.max(6, Math.round(9 * b.u))
        x: b.step - Math.round(w / 2); y: x
        width: (b.n - 2) * b.step + w; height: width
        color: "transparent"; border.width: w; border.color: Theme.ink
    }
    Repeater {
        model: b.n * b.n
        Item {
            id: pt
            readonly property int p: b.cells.length > index ? b.cells[index] : 0
            readonly property int d: b.ev(b.step * 0.78)
            readonly property bool isLast: b.last.length === 2 && b.last[1] === index
            readonly property bool isFrom: b.last.length === 2 && b.last[0] === index
            x: (index % b.n + 0.5) * b.step; y: (Math.floor(index / b.n) + 0.5) * b.step
            // The last move: a disc under the piece; where it came from, a small open square.
            Rectangle {
                visible: pt.isLast
                width: b.ev(b.step * 0.94); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: Theme.lastFill; border.width: Theme.line; border.color: Theme.ink
            }
            Rectangle {
                visible: pt.isFrom && pt.p === 0 && !b.has(b.taken, index)
                width: b.ev(pt.d * 0.4); height: width; x: -width / 2; y: -height / 2
                color: Theme.paper; border.width: Math.max(5, Math.round(8 * b.u)); border.color: Theme.lastMark
            }
            // A target: a ring with a dot.
            Rectangle {
                visible: pt.p === 0 && b.calm && b.has(b.targets, index)
                width: b.ev(b.step * 0.42); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: Theme.paper; border.width: Math.max(7, Math.round(12 * b.u)); border.color: Theme.target
                Rectangle {
                    anchors.centerIn: parent; width: b.ev(parent.width * 0.3); height: width; radius: width / 2; antialiasing: true
                    color: Theme.target
                }
            }
            Loader {
                active: pt.p > 0 && !!b.piece
                sourceComponent: b.piece
                readonly property int who: pt.p
                readonly property int size: pt.d
                width: size; height: size; x: -size / 2; y: -size / 2
            }
            // A piece the last move took: a cross.
            Repeater {
                model: pt.p === 0 && b.has(b.taken, index) ? 2 : 0
                Rectangle {
                    width: b.ev(pt.d * 0.66); height: b.ev(Math.max(8, 12 * b.u)); x: -width / 2; y: -height / 2; antialiasing: true
                    rotation: index === 0 ? 45 : -45; color: Theme.bad
                }
            }
            // The chosen piece: a thick ring round it.
            Rectangle {
                visible: b.sel === index
                width: b.ev(b.step * 0.96); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: "transparent"; border.width: Math.max(8, Math.round(14 * b.u))
                border.color: b.calm ? Theme.select : Theme.pressed
            }
            // A hint: a double ring.
            Repeater {
                model: b.has(b.hint, index) ? 2 : 0
                Rectangle {
                    width: b.ev(b.step * (index === 0 ? 0.96 : 0.8)); height: width; radius: width / 2; antialiasing: true
                    x: -width / 2; y: -height / 2
                    color: "transparent"; border.width: Math.max(4, Math.round(6 * b.u)); border.color: Theme.good
                }
            }
            // The square under the finger.
            Rectangle {
                visible: b.pend === index
                width: b.ev(b.step * 0.9); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: "transparent"; border.width: Math.max(6, Math.round(10 * b.u)); border.color: Theme.pressed
            }
        }
    }
    MouseArea {
        anchors.fill: parent
        enabled: b.active
        onPressed: (e) => b.pend = b.squareAt(e.x, e.y)
        onPositionChanged: (e) => { const p = b.squareAt(e.x, e.y); if (p !== b.pend) b.pend = p }
        onCanceled: b.pend = -1
        onReleased: (e) => { const p = b.squareAt(e.x, e.y); b.pend = -1; b.tapped(p) }
    }
}
