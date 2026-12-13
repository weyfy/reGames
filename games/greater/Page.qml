import QtQuick
import "../../shell"

// Greater than. Tap a cell, then a number (shell/NumberSquare.qml: notes, Erase, Undo, Check, Hint). A sign between
// two cells points at the smaller number, like "less than". A sign that two numbers do not meet stands in a light
// red box (grey) and is drawn thick and red (black); both its numbers get a black corner (red with colour).
NumberSquare {
    id: sq
    title: "Greater than"
    sizes: [4, 5, 6, 7]
    gap: 0.3
    endText: "Every sign is met."

    // A sign as two strokes from a tip: dir 0 points left, 1 right, 2 up, 3 down (at the smaller number).
    component Chevron: Item {
        id: ch
        property int dir: 0
        property bool bad: false
        readonly property int stroke: Math.max(6, Math.round(width * (bad ? 0.22 : 0.15)))
        readonly property real reach: width * 0.6 // from the tip to the open end, across the gap
        readonly property real half: height * 0.4 // along the gap
        readonly property real len: Math.sqrt(reach * reach + half * half)
        readonly property real angle: Math.atan2(half, reach) * 180 / Math.PI
        rotation: [0, 180, 90, 270][dir]
        Repeater {
            model: [-1, 1]
            Rectangle {
                x: Math.round((ch.width - ch.reach) / 2); y: Math.round(ch.height / 2 - ch.stroke / 2)
                width: ch.len; height: ch.stroke; radius: ch.stroke / 2
                transformOrigin: Item.Left; rotation: modelData * ch.angle
                antialiasing: true; color: ch.bad ? Theme.bad : Theme.ink
            }
        }
    }

    Repeater {
        model: 2 * sq.n * sq.n
        Item {
            id: s
            readonly property int i: Math.floor(index / 2)
            readonly property bool below: index % 2 === 1
            readonly property int sign: sq.v ? sq.v.signs[index] : 0 // 1: cell i is smaller, 2: larger
            readonly property bool bad: !!sq.v && sq.v.bad.indexOf(index) >= 0
            visible: sign !== 0
            x: below ? sq.cellX(i) : sq.cellX(i) + sq.cell
            y: below ? sq.cellY(i) + sq.cell : sq.cellY(i)
            width: below ? sq.cell : sq.gapPx
            height: below ? sq.gapPx : sq.cell
            Rectangle {
                // In the gap only: it leaves the cells' frames whole.
                anchors.centerIn: parent
                width: s.below ? Math.round(sq.gapPx * 1.6) : sq.gapPx - 4
                height: s.below ? sq.gapPx - 4 : Math.round(sq.gapPx * 1.6)
                radius: Math.round(Math.min(width, height) * 0.2)
                visible: s.bad; antialiasing: true; color: Theme.badFill
            }
            Chevron {
                anchors.centerIn: parent
                width: sq.gapPx; height: Math.round(sq.gapPx * 1.3)
                bad: s.bad
                dir: s.below ? (s.sign === 1 ? 2 : 3) : (s.sign === 1 ? 0 : 1)
            }
            Clean { look: String(s.bad) }
        }
    }
}
