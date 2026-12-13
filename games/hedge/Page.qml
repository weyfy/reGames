import QtQuick
import "../../shell"

// Hedge. Dots at the cell corners; the player draws one closed hedge along the cell sides (shell/LineBoard.qml:
// a tap on a side draws hedge, a second tap a cross, a third clears it; a drag draws, a drag back over hedge takes
// it away). A number says how many of its cell's sides are hedge: it turns grey once met, and with "Show wrong
// entries" on, a number that can no longer be met gets a small box with a cross (red with colour). A wrong piece
// gets a slash: at once with the setting on, else after Check. Hint frames one piece and says why.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 5
    readonly property int toolsW: land ? Math.round(520 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(Theme.touch * u) + Math.round(150 * u)
    readonly property int cell: Math.floor(Math.min((width - toolsW - 60 * u) / n,
        (height - bar.height - toolsH - 40 * u) / n))
    readonly property bool done: !!v && v.solved
    readonly property var wrongs: !v ? [] : (Prefs.markWrong ? v.off : v.wrong)
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })

    Bar {
        id: bar
        app: page.app; title: "Hedge"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    LineBoard {
        id: board
        app: page.app
        rows: page.n + 1; cols: page.n + 1; cell: page.cell; dots: true
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        marks: page.v ? page.v.marks : []
        given: page.v ? page.v.given : []
        wrongs: page.wrongs
        branch: page.v ? page.v.branch : []
        hint: page.v ? page.v.hint : -1
        active: !!page.v && !page.done
        // The numbers, one a cell.
        Repeater {
            model: page.n * page.n
            Item {
                id: c
                readonly property int k: page.v ? page.v.clues[index] : -1
                readonly property bool met: !!page.v && page.v.met.indexOf(index) >= 0
                readonly property bool bad: Prefs.markWrong && !!page.v && page.v.bad.indexOf(index) >= 0
                x: (index % page.n) * page.cell; y: Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                Label {
                    anchors.centerIn: parent
                    font.family: Theme.serif; font.bold: true
                    font.pixelSize: Math.round(page.cell * 0.5)
                    color: c.met ? Theme.grey2 : Theme.ink
                    text: c.k >= 0 ? c.k : ""
                }
                // A number that can no longer be met: a small box with a cross.
                Rectangle {
                    visible: c.bad
                    width: Math.round(page.cell * 0.26); height: width
                    anchors.right: parent.right; anchors.top: parent.top; anchors.margins: Math.round(page.cell * 0.14)
                    color: Theme.paper; border.width: Math.max(4, Math.round(page.cell * 0.025)); border.color: Theme.bad
                    Sign {
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width
                        kind: "cross"; colour: Theme.bad
                    }
                }
                Item {
                    anchors.fill: parent; anchors.margins: Math.round(page.cell * 0.15)
                    Clean { look: c.k + " " + c.met + " " + c.bad }
                }
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(40 * page.u)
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
                  + ". Mistakes: " + page.v.mistakes + ". Tap a side: hedge, cross, clear. Drag to draw."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "One closed hedge. "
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
            id: sz; width: parent.width; u: page.u; title: "Size"; value: 5
            options: [[5, "5 × 5"], [7, "7 × 7"], [9, "9 × 9"]]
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
