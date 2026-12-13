import QtQuick
import "../../shell"

// Neighbours. A tap on a cell blacks it out, a second tap rings it (it stays white), a third clears it. Any cell
// may be black, a number cell too: its number then shows in grey. A number with all its black cells turns grey
// and gets a check (green on white, light on black). A number with too many black cells, or too few open cells
// left for them, gets a small box with a cross: at once with "Show wrong entries" on, else after Check. A wrong
// mark is struck through the same way. Hint frames one cell and says why. Each cell reads its own entry of the
// view: only what changed draws again (docs/refresh.md).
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
        (height - bar.height - toolsH - (land ? 30 : 50) * u) / n))
    readonly property int line: Math.max(2, Math.round(cell * 0.012))
    readonly property int heavy: Math.max(7, Math.round(cell * 0.045))
    property int down: -1
    readonly property bool done: !!v && v.solved
    readonly property var wrongs: !v ? [] : (Prefs.markWrong ? v.off : v.wrong)
    readonly property bool showBroken: !!v && (Prefs.markWrong || v.checked)
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })

    Bar {
        id: bar
        app: page.app; title: "Neighbours"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Rectangle {
        id: grid
        width: page.n * page.cell + 2 * page.heavy; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.ink
        Repeater {
            model: page.n * page.n
            Item {
                id: c
                readonly property int k: page.v ? page.v.nums[index] : -1 // -1 no number, else 0 to 9
                readonly property int m: page.v ? page.v.marks[index] : 0 // 0 open, 1 black, 2 a ring
                readonly property bool met: !!page.v && page.v.met.indexOf(index) >= 0
                readonly property bool broken: page.showBroken && page.v.broken.indexOf(index) >= 0
                readonly property bool wrong: page.wrongs.indexOf(index) >= 0
                x: page.heavy + (index % page.n) * page.cell
                y: page.heavy + Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    anchors.fill: parent; anchors.margins: -Math.floor(page.line / 2)
                    color: page.down === index && !page.app.calm || c.m === 1 ? Theme.ink : Theme.paper
                    border.width: page.line; border.color: Theme.grey2
                }
                // A ring: the cell stays white.
                Rectangle {
                    visible: c.m === 2
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.78); height: width; radius: width / 2
                    antialiasing: true; color: "transparent"
                    border.width: Math.max(5, Math.round(page.cell * 0.04)); border.color: Theme.ink
                }
                Label {
                    visible: c.k >= 0
                    anchors.centerIn: parent
                    font.family: Theme.serif; font.bold: true
                    font.pixelSize: Math.round(page.cell * 0.5)
                    color: c.m === 1 || c.met ? Theme.grey2 : Theme.ink
                    text: c.k >= 0 ? c.k : ""
                }
                // A number with all its black cells: a check at the lower right.
                Sign {
                    visible: c.met && !c.broken
                    x: Math.round(page.cell * 0.66); y: Math.round(page.cell * 0.62)
                    width: Math.round(page.cell * 0.28); height: width
                    kind: "check"; colour: c.m === 1 ? Theme.goodFill : Theme.good
                }
                // A broken number: a small box with a cross.
                Rectangle {
                    visible: c.broken
                    width: Math.round(page.cell * 0.3); height: width
                    anchors.right: parent.right; anchors.top: parent.top; anchors.margins: Math.round(page.cell * 0.04)
                    color: Theme.paper; border.width: Math.max(4, Math.round(page.cell * 0.025)); border.color: Theme.bad
                    Sign {
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width
                        kind: "cross"; colour: Theme.bad
                    }
                }
                // A wrong mark: a heavy diagonal line, edged in paper so it shows on a black cell too.
                Rectangle {
                    visible: c.wrong
                    anchors.centerIn: parent; width: page.cell * 1.1; height: Math.max(12, Math.round(page.cell * 0.08))
                    rotation: -45; color: Theme.paper
                    Rectangle {
                        anchors.centerIn: parent; width: parent.width; height: Math.max(6, Math.round(page.cell * 0.04))
                        color: Theme.bad
                    }
                }
                // The cell of the last hint: a thick frame (green with colour, grey on a black cell).
                Rectangle {
                    visible: !!page.v && page.v.hint === index
                    anchors.fill: parent; color: "transparent"
                    border.width: Math.max(8, Math.round(page.cell * 0.06)); border.color: c.m === 1 ? Theme.grey2 : Theme.good
                }
                Clean { look: c.k + " " + c.m + " " + c.met + " " + c.broken + " " + c.wrong }
            }
        }
        MouseArea {
            anchors.fill: parent; anchors.margins: page.heavy
            enabled: !!page.v && !page.done
            function at(m) {
                const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                return c >= 0 && c < page.n && r >= 0 && r < page.n ? r * page.n + c : -1
            }
            onPressed: (m) => page.down = at(m)
            onCanceled: page.down = -1
            onReleased: (m) => {
                const i = at(m), was = page.down
                page.down = -1
                if (i < 0 || i !== was) return
                page.app.act({ mark: { I: i, M: (page.v.marks[i] + 1) % 3 } })
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : grid.y + grid.height + Math.round(30 * page.u)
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
            text: !page.v ? "" : page.v.hint >= 0 ? "Hint, the framed cell: " + page.v.why
                : (page.v.day !== "" ? "Today's puzzle, " : "") + (page.levelNames[page.v.level] || "")
                  + ". Mistakes: " + page.v.mistakes + ". Tap: black, ring, clear."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "Every number has its black cells. "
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
            options: [[5, "5 × 5"], [8, "8 × 8"], [9, "9 × 9"]]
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
