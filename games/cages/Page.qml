import QtQuick
import "../../shell"

// Cages. Tap a cell, then a number (shell/NumberSquare.qml: notes, Erase, Undo, Check, Hint). Thick black lines
// cut the square into cages; a cell line is thin and grey. The top left cell of each cage shows its result and
// sign in small bold type. A number that repeats or a full cage that misses its result gets a black corner (red
// with colour).
NumberSquare {
    id: sq
    title: "Cages"
    sizes: [4, 5, 6]
    walls: true
    endText: "Every cage makes its result."
    Repeater {
        model: sq.n * sq.n
        Item {
            id: w
            readonly property int wall: sq.v ? sq.v.wall[index] : 0
            readonly property string label: sq.v ? sq.v.label[index] : ""
            x: sq.cellX(index); y: sq.cellY(index)
            width: sq.cell; height: sq.cell
            // The cage line on the right and below.
            Rectangle {
                visible: w.wall & 1
                x: sq.cell - Math.floor(sq.heavy / 2); y: -Math.floor(sq.heavy / 2)
                width: sq.heavy; height: sq.cell + sq.heavy; color: Theme.ink
            }
            Rectangle {
                visible: w.wall & 2
                x: -Math.floor(sq.heavy / 2); y: sq.cell - Math.floor(sq.heavy / 2)
                width: sq.cell + sq.heavy; height: sq.heavy; color: Theme.ink
            }
            Label {
                visible: w.label !== ""
                x: Math.round(sq.heavy / 2 + sq.cell * 0.05); y: Math.round(sq.heavy / 2 + sq.cell * 0.02)
                font.bold: true; font.pixelSize: Math.round(sq.cell * 0.21)
                color: Theme.ink
                text: w.label
            }
        }
    }
}
