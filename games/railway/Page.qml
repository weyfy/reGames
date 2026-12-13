import QtQuick
import "../../shell"

// Railway. A square of cells with a number above each column and left of each row; gates A and B at the edge.
// The player draws one track from gate to gate, from cell middle to cell middle (shell/LineBoard.qml: a tap
// between two cell middles draws track, a second tap a cross, a third clears it; a drag draws, a drag back over
// track takes it away). Given pieces are thick and black and take no tap. A number turns grey once its row or
// column has its count; with "Show wrong entries" on, a number that can no longer be met gets a frame with a
// cross (red with colour). A wrong piece gets a slash: at once with the setting on, else after Check. Hint
// frames one piece and says why.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 6
    readonly property int toolsW: land ? Math.round(520 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(Theme.touch * u) + Math.round(150 * u)
    // The board is n cells, a band of 0.65 cell for the numbers above and left, 0.25 cell for the gates right
    // and below.
    readonly property real units: n + 0.9
    readonly property int cell: Math.floor(Math.min((width - toolsW - 60 * u) / units,
        (height - bar.height - toolsH - 40 * u) / units))
    readonly property int line: Math.max(2, Math.round(cell * 0.012))
    readonly property bool done: !!v && v.solved
    readonly property var wrongs: !v ? [] : (Prefs.markWrong ? v.off : v.wrong)
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })
    // Edge side k (games/railway/rules.go, outCells): its cell's row and column and its way out (0 up, 1
    // right, 2 down, 3 left).
    function sideOf(k) {
        const s = Math.floor(k / n), i = k % n
        return s === 0 ? [0, i, 0] : s === 1 ? [i, n - 1, 1] : s === 2 ? [n - 1, i, 2] : [i, 0, 3]
    }

    Bar {
        id: bar
        app: page.app; title: "Railway"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // The cells: thin grey lines, a black frame round the board.
    Rectangle {
        id: grid
        width: page.n * page.cell; height: width
        x: Math.round((page.width - page.toolsW - page.units * page.cell) / 2 + 0.65 * page.cell)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - page.units * page.cell) / 2 + 0.65 * page.cell)
        color: Theme.paper
        Repeater {
            model: page.n - 1
            Rectangle { x: (index + 1) * page.cell - Math.floor(page.line / 2); width: page.line; height: grid.height; color: Theme.grey2 }
        }
        Repeater {
            model: page.n - 1
            Rectangle { y: (index + 1) * page.cell - Math.floor(page.line / 2); height: page.line; width: grid.width; color: Theme.grey2 }
        }
        Rectangle {
            anchors.fill: parent; anchors.margins: -Math.round(page.line * 2); color: "transparent"
            border.width: Math.round(page.line * 2); border.color: Theme.ink
        }
        // The gates: the track leaves the board there, a short stub through the frame; a letter in the corner of the cell.
        Repeater {
            model: page.v ? 2 : 0
            Item {
                id: gt
                readonly property var s: page.sideOf(page.v.gates[index])
                readonly property int w: Math.max(12, Math.round(page.cell * 0.1))
                x: gt.s[1] * page.cell; y: gt.s[0] * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    readonly property bool flat: gt.s[2] % 2 === 1
                    width: flat ? Math.round(page.cell * 0.62) + gt.w : gt.w; height: flat ? gt.w : Math.round(page.cell * 0.62) + gt.w
                    radius: gt.w / 2; antialiasing: true; color: Theme.ink
                    x: gt.s[2] === 3 ? Math.round(-page.cell * 0.12 - gt.w / 2) : Math.round(page.cell / 2 - gt.w / 2)
                    y: gt.s[2] === 0 ? Math.round(-page.cell * 0.12 - gt.w / 2) : Math.round(page.cell / 2 - gt.w / 2)
                }
                Label {
                    readonly property bool flat: gt.s[2] % 2 === 1
                    font.family: Theme.serif; font.bold: true
                    font.pixelSize: Math.round(page.cell * 0.26)
                    text: index === 0 ? "A" : "B"
                    // Beside the stub, at the edge.
                    x: Math.round(flat ? (gt.s[2] === 1 ? page.cell * 0.88 : page.cell * 0.12) - width / 2 : page.cell * 0.78 - width / 2)
                    y: Math.round(flat ? page.cell * 0.22 - height / 2 : (gt.s[2] === 2 ? page.cell * 0.86 : page.cell * 0.14) - height / 2)
                }
            }
        }
        // The numbers: a row's left of it, a column's above it.
        Repeater {
            model: page.v ? 2 * page.n : 0
            Item {
                id: num
                readonly property bool row: index < page.n
                readonly property bool met: page.v.met.indexOf(index) >= 0
                readonly property bool bad: Prefs.markWrong && page.v.bad.indexOf(index) >= 0
                width: Math.round(page.cell * 0.55); height: width
                x: row ? -Math.round(page.cell * 0.45 + width / 2) : (index - page.n) * page.cell + Math.round((page.cell - width) / 2)
                y: row ? index * page.cell + Math.round((page.cell - height) / 2) : -Math.round(page.cell * 0.45 + height / 2)
                Label {
                    anchors.centerIn: parent
                    font.family: Theme.serif; font.bold: true
                    font.pixelSize: Math.round(page.cell * 0.4)
                    color: num.met ? Theme.grey2 : Theme.ink
                    text: page.v.count[index]
                }
                // A number that can no longer be met: a frame, a cross in its corner.
                Rectangle {
                    visible: num.bad
                    anchors.fill: parent; radius: Math.round(page.cell * 0.06); antialiasing: true; color: "transparent"
                    border.width: Math.max(4, Math.round(page.cell * 0.025)); border.color: Theme.bad
                    Sign {
                        x: parent.width - width / 2; y: -height / 2
                        width: Math.round(page.cell * 0.16); height: width; kind: "cross"; colour: Theme.bad
                    }
                }
                Clean { look: num.met + " " + num.bad + " " + page.v.count[num.index] }
            }
        }
    }

    LineBoard {
        id: board
        app: page.app
        rows: page.n; cols: page.n; cell: page.cell
        x: grid.x + Math.round(page.cell / 2); y: grid.y + Math.round(page.cell / 2)
        marks: page.v ? page.v.marks : []
        given: page.v ? page.v.given : []
        wrongs: page.wrongs
        branch: page.v ? page.v.branch : []
        hint: page.v ? page.v.hint : -1
        active: !!page.v && !page.done
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : grid.y + grid.height + Math.round(0.25 * page.cell + 40 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Flow {
            width: parent.width
            spacing: Math.round(24 * page.u)
            Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "Check"; visible: !Prefs.markWrong; enabled: !page.done; onClicked: page.app.act({ check: true }) }
            Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.done; onClicked: page.app.act({ hint: true }) }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v ? "" : page.v.hint >= 0 ? "Hint, the framed piece: " + page.v.why
                : (page.v.day !== "" ? "Today's puzzle, " : "") + (page.levelNames[page.v.level] || "")
                  + ". Mistakes: " + page.v.mistakes + ". Tap between two cells: track, cross, clear. Drag to draw."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "One track from A to B. "
            + (page.v.mistakes === 0 ? "No mistake." : page.v.mistakes === 1 ? "One mistake." : page.v.mistakes + " mistakes.")
            + (page.v.hints > 0 ? " Hints count as mistakes." : "")
        onAgain: page.app.newGame({ size: page.v.size, level: page.v.level })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New puzzle"
        onOk: page.app.newGame({ size: sz.value, level: lv.value, today: which.value })
        onVisibleChanged: if (visible && page.v) { sz.value = page.v.size; lv.value = page.v.level }
        Choice {
            id: sz; width: parent.width; u: page.u; title: "Size"; value: 6
            options: [[6, "6 × 6"], [7, "7 × 7"], [8, "8 × 8"]]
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
