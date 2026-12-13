import QtQuick
import "../../shell"

// Beads. Black and white beads lie in cells; the player draws one closed string from cell middle to cell middle
// (shell/LineBoard.qml: a tap between two cell middles draws string, a second tap a cross, a third clears it; a
// drag draws, a drag back over string takes it away). A bead whose rule the string keeps turns grey; with "Show
// wrong entries" on, a bead whose rule can no longer be kept gets a small box with a cross (red with colour). A
// wrong piece gets a slash: at once with the setting on, else after Check. Hint frames one piece and says why.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 6
    readonly property int toolsW: land ? Math.round(520 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(Theme.touch * u) + Math.round(150 * u)
    readonly property int cell: Math.floor(Math.min((width - toolsW - 60 * u) / n,
        (height - bar.height - toolsH - 40 * u) / n))
    readonly property int line: Math.max(2, Math.round(cell * 0.012))
    readonly property bool done: !!v && v.solved
    readonly property var wrongs: !v ? [] : (Prefs.markWrong ? v.off : v.wrong)
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })

    Bar {
        id: bar
        app: page.app; title: "Beads"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // The cells: thin grey lines, a black frame round the board.
    Rectangle {
        id: grid
        width: page.n * page.cell; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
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
        // The beads, one a cell, under the string: black filled, white a ring; grey once kept.
        Repeater {
            model: page.n * page.n
            Item {
                id: c
                readonly property int b: page.v ? page.v.beads[index] : 0
                readonly property bool met: !!page.v && page.v.met.indexOf(index) >= 0
                readonly property bool bad: Prefs.markWrong && !!page.v && page.v.bad.indexOf(index) >= 0
                visible: b !== 0
                x: Math.round((index % page.n - 0.5) * page.cell); y: Math.round((Math.floor(index / page.n) - 0.5) * page.cell)
                width: page.cell; height: page.cell
                Rectangle {
                    id: bead
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.5); height: width; radius: width / 2; antialiasing: true
                    color: c.b === 1 ? (c.met ? Theme.grey2 : Theme.ink) : Theme.paper
                    border.width: Math.max(6, Math.round(page.cell * 0.05)); border.color: c.met ? Theme.grey2 : Theme.ink
                }
                // A bead whose rule can no longer be kept: a small box with a cross.
                Rectangle {
                    visible: c.bad
                    width: Math.round(page.cell * 0.26); height: width
                    anchors.right: parent.right; anchors.top: parent.top; anchors.margins: Math.round(page.cell * 0.08)
                    color: Theme.paper; border.width: Math.max(4, Math.round(page.cell * 0.025)); border.color: Theme.bad
                    Sign {
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width
                        kind: "cross"; colour: Theme.bad
                    }
                }
                Item {
                    anchors.fill: parent; anchors.margins: Math.round(page.cell * 0.06)
                    Clean { look: c.b + " " + c.met + " " + c.bad }
                }
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : grid.y + grid.height + Math.round(40 * page.u)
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
                  + ". Mistakes: " + page.v.mistakes + ". Tap between two cells: string, cross, clear. Drag to draw."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "One closed string through every bead. "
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
            options: [[6, "6 × 6"], [8, "8 × 8"], [9, "9 × 9"]]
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
