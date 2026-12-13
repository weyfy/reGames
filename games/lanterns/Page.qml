import QtQuick
import "../../shell"

// Lanterns. A tap on a white cell sets a lantern, a second tap marks it "no lantern" (a dot), a third clears it.
// A lantern is a black disc with a light core. Lit cells get a light tone (yellow with colour, light grey
// without) and a short grey dash the way the light runs: across for a row, down for a column, a plus for both.
// A number with all its lanterns turns grey and gets a check. A number with too many lanterns or no room left
// for them, and a lantern in another's light, get a small box with a cross: at once with "Show wrong entries"
// on, else after Check. A wrong mark is struck through the same way. Hint frames one cell and says why. Each
// cell reads its own entry of the view: only what changed draws again (docs/refresh.md).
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
        app: page.app; title: "Lanterns"; width: parent.width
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
                readonly property int g: page.v ? page.v.grid[index] : -1 // -1 white, 0 to 4 a number, 5 black
                readonly property int m: page.v ? page.v.marks[index] : 0 // 0 open, 1 a lantern, 2 a dot
                readonly property int lit: page.v ? page.v.lit[index] : 0 // 1 along the row, 2 along the column, 4 a lantern
                readonly property bool met: !!page.v && page.v.met.indexOf(index) >= 0
                readonly property bool broken: page.showBroken && page.v.broken.indexOf(index) >= 0
                readonly property bool wrong: page.wrongs.indexOf(index) >= 0
                x: page.heavy + (index % page.n) * page.cell
                y: page.heavy + Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    anchors.fill: parent; anchors.margins: -Math.floor(page.line / 2)
                    color: c.g >= 0 ? Theme.ink : page.down === index && !page.app.calm ? Theme.pressed
                        : c.lit !== 0 ? Theme.litFill : Theme.paper
                    border.width: page.line; border.color: Theme.grey2
                }
                // The way the light runs: a short dash across (a row) and down (a column), a plus for both.
                Rectangle {
                    visible: c.g < 0 && (c.lit & 1) !== 0
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.44); height: Math.max(4, Math.round(page.cell * 0.03))
                    color: Theme.grey2
                }
                Rectangle {
                    visible: c.g < 0 && (c.lit & 2) !== 0
                    anchors.centerIn: parent; height: Math.round(page.cell * 0.44); width: Math.max(4, Math.round(page.cell * 0.03))
                    color: Theme.grey2
                }
                // A lantern: a black disc with a light core.
                Rectangle {
                    visible: c.g < 0 && c.m === 1
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.6); height: width; radius: width / 2
                    antialiasing: true; color: Theme.ink
                    Rectangle {
                        anchors.centerIn: parent
                        width: Math.round(parent.width * 0.46); height: width; radius: width / 2
                        antialiasing: true; color: Theme.litFill
                    }
                }
                Sign {
                    visible: c.g < 0 && c.m === 2
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.2); height: width
                    kind: "dot"; colour: Theme.grey3
                }
                Label {
                    visible: c.g >= 0 && c.g <= 4
                    anchors.centerIn: parent
                    font.family: Theme.serif; font.bold: true
                    font.pixelSize: Math.round(page.cell * 0.5)
                    color: c.met ? Theme.grey2 : Theme.paper
                    text: c.g >= 0 && c.g <= 4 ? c.g : ""
                }
                // A number with all its lanterns: a check at the lower right.
                Sign {
                    visible: c.met && !c.broken
                    x: Math.round(page.cell * 0.66); y: Math.round(page.cell * 0.62)
                    width: Math.round(page.cell * 0.28); height: width
                    kind: "check"; colour: Theme.goodFill
                }
                // A broken rule: a small box with a cross.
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
                // A wrong mark: a heavy diagonal line, edged in paper so it shows on a lantern too.
                Rectangle {
                    visible: c.wrong
                    anchors.centerIn: parent; width: page.cell * 1.1; height: Math.max(12, Math.round(page.cell * 0.08))
                    rotation: -45; color: Theme.paper
                    Rectangle {
                        anchors.centerIn: parent; width: parent.width; height: Math.max(6, Math.round(page.cell * 0.04))
                        color: Theme.bad
                    }
                }
                // The cell of the last hint: a thick frame (green with colour).
                Rectangle {
                    visible: !!page.v && page.v.hint === index
                    anchors.fill: parent; color: "transparent"
                    border.width: Math.max(8, Math.round(page.cell * 0.06)); border.color: Theme.good
                }
                Clean { look: c.m + " " + c.lit + " " + c.met + " " + c.broken + " " + c.wrong }
            }
        }
        MouseArea {
            anchors.fill: parent; anchors.margins: page.heavy
            enabled: !!page.v && !page.done
            function at(m) {
                const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                return c >= 0 && c < page.n && r >= 0 && r < page.n ? r * page.n + c : -1
            }
            onPressed: (m) => { const i = at(m); page.down = i >= 0 && page.v.grid[i] < 0 ? i : -1 }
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
                  + ". Mistakes: " + page.v.mistakes + ". Tap: lantern, dot, clear."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "Every white cell is lit. "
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
