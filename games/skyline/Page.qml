import QtQuick
import "../../shell"

// Skyline. Tap a cell, then a number (shell/NumberSquare.qml: notes, Erase, Undo, Check, Hint). A number is the
// height of a tower. The numbers round the square say how many towers you see from there, looking along the
// line: a taller tower hides the lower ones behind it. An edge number that a full line does not meet stands
// in a light red box (grey) with a thick red (black) frame.
NumberSquare {
    id: sq
    title: "Skyline"
    sizes: [4, 5, 6]
    edge: 0.7
    endText: "Every edge sees its towers."
    Repeater {
        model: 4 * sq.n
        Item {
            id: e
            readonly property int side: Math.floor(index / sq.n) // 0 top, 1 bottom, 2 left, 3 right
            readonly property int k: index % sq.n
            readonly property int want: sq.v ? sq.v.edges[index] : 0
            readonly property bool bad: !!sq.v && sq.v.bad.indexOf(index) >= 0
            readonly property int far: sq.edgePx + sq.n * sq.cell
            x: side < 2 ? sq.cellX(k) : side === 2 ? 0 : far
            y: side >= 2 ? sq.cellY(k * sq.n) : side === 0 ? 0 : far
            width: side < 2 ? sq.cell : sq.edgePx
            height: side < 2 ? sq.edgePx : sq.cell
            visible: want !== 0
            Rectangle {
                // Clear of the square's thick frame: the box keeps to its own side of it.
                anchors.centerIn: parent
                anchors.horizontalCenterOffset: e.side === 2 ? -sq.heavy / 2 : e.side === 3 ? sq.heavy / 2 : 0
                anchors.verticalCenterOffset: e.side === 0 ? -sq.heavy / 2 : e.side === 1 ? sq.heavy / 2 : 0
                width: Math.round(Math.min(sq.cell, sq.edgePx - sq.heavy) * 0.9); height: width
                radius: Math.round(width * 0.2); antialiasing: true
                color: e.bad ? Theme.badFill : "transparent"
                border.width: e.bad ? Math.max(7, Math.round(sq.cell * 0.05)) : 0
                border.color: Theme.bad
                Label {
                    anchors.centerIn: parent
                    font.bold: true; font.pixelSize: Math.round(sq.cell * 0.4)
                    color: Theme.ink; text: e.want
                }
                Clean { look: String(e.bad) }
            }
        }
    }
}
