import QtQuick
import "../../shell"

// Plus and minus. The board is cut into pieces of two cells, drawn with heavy lines between them. A tap on a piece
// gives it a plus on its first cell (the left or top one) and a minus on the other; a second tap turns it round; a
// third marks it empty with a grey cross; a fourth clears it. The numbers stand in strips round the board: the
// pluses of each row at the left and of each column at the top (a plus in the corner between them), the minuses
// at the right and the bottom (a minus in their corner). A number its line meets turns grey and gets a check. A
// number with too many signs in its line, or too few pieces left for them, gets a box; two equal signs side by
// side get a small box with a cross on both pieces: at once with "Show wrong entries" on, else after Check. A
// wrong mark is struck through. Hint frames one piece and says why. Each piece and each number reads its own
// entry of the view: only what changed draws again (docs/refresh.md).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int cols: v ? v.w : 6
    readonly property int rows: v ? v.h : 5
    readonly property int toolsW: land ? Math.round(520 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(Theme.touch * u) + Math.round(150 * u)
    // The strips of numbers take 0.45 of a cell on each side; 20 px are for the heavy frame.
    readonly property int cell: Math.floor(Math.min((width - toolsW - 50 * u - 20) / (cols + 0.9),
        (height - bar.height - toolsH - (land ? 30 : 50) * u - 20) / (rows + 0.9)))
    readonly property int strip: Math.round(cell * 0.45)
    readonly property int line: Math.max(2, Math.round(cell * 0.012))
    readonly property int heavy: Math.max(7, Math.round(cell * 0.045))
    readonly property int sign: Math.round(cell * 0.42)
    property int down: -1
    readonly property bool done: !!v && v.solved
    readonly property var wrongs: !v ? [] : (Prefs.markWrong ? v.off : v.wrong)
    readonly property bool showBroken: !!v && (Prefs.markWrong || v.checked)
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })
    // The piece of each cell.
    readonly property var owner: {
        const o = []
        if (v) for (let p = 0; p < v.pieces.length; p++) { o[v.pieces[p][0]] = p; o[v.pieces[p][1]] = p }
        return o
    }

    Bar {
        id: bar
        app: page.app; title: "Plus and minus"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Item {
        id: board
        width: page.cols * page.cell + 2 * page.heavy + 2 * page.strip
        height: page.rows * page.cell + 2 * page.heavy + 2 * page.strip
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)

        // The corners: a plus where the plus numbers meet, a minus where the minus numbers meet.
        Sign {
            width: Math.round(page.strip * 0.6); height: width
            x: Math.round((page.strip - width) / 2); y: x
            kind: "plus"
        }
        Rectangle {
            width: Math.round(page.strip * 0.54); height: Math.max(3, Math.round(width * 0.24))
            x: board.width - page.strip + Math.round((page.strip - width) / 2)
            y: board.height - page.strip + Math.round((page.strip - height) / 2)
            color: Theme.ink
        }

        // The numbers: per line (the rows, then the columns) its pluses, then its minuses.
        Repeater {
            model: page.v ? page.v.counts.length : 0
            Item {
                id: num
                readonly property int l: Math.floor(index / 2)
                readonly property int g: index % 2 // 0 pluses, 1 minuses
                readonly property bool isRow: l < page.rows
                readonly property int k: page.v ? page.v.counts[index] : -1
                readonly property bool met: !!page.v && page.v.met.indexOf(index) >= 0
                readonly property bool broken: page.showBroken && page.v.broken.indexOf(index) >= 0
                width: isRow ? page.strip : page.cell
                height: isRow ? page.cell : page.strip
                x: isRow ? (g === 0 ? 0 : board.width - page.strip) : page.strip + page.heavy + (l - page.rows) * page.cell
                y: isRow ? page.strip + page.heavy + l * page.cell : (g === 0 ? 0 : board.height - page.strip)
                // A broken number: a box round it.
                Rectangle {
                    visible: num.broken && num.k >= 0
                    anchors.centerIn: parent
                    width: Math.round(page.strip * 0.86); height: width
                    color: Theme.paper; border.width: Math.max(4, Math.round(page.cell * 0.025)); border.color: Theme.bad
                }
                Label {
                    visible: num.k >= 0
                    anchors.centerIn: parent
                    anchors.horizontalCenterOffset: !num.isRow && num.met && !num.broken ? -Math.round(page.strip * 0.3) : 0
                    anchors.verticalCenterOffset: num.isRow && num.met && !num.broken ? -Math.round(page.strip * 0.3) : 0
                    font.family: Theme.serif; font.bold: true
                    font.pixelSize: Math.round(page.strip * 0.62)
                    color: num.met && !num.broken ? Theme.grey2 : Theme.ink
                    text: num.k >= 0 ? num.k : ""
                }
                // A met number: a check beside it (below it at a row).
                Sign {
                    visible: num.met && !num.broken && num.k >= 0
                    width: Math.round(page.strip * 0.45); height: width
                    x: num.isRow ? Math.round((page.strip - width) / 2) : Math.round(page.cell / 2 + page.strip * 0.15)
                    y: num.isRow ? Math.round(page.cell / 2 + page.strip * 0.15) : Math.round((page.strip - height) / 2)
                    kind: "check"; colour: Theme.good
                }
                Clean { look: num.k + " " + num.met + " " + num.broken }
            }
        }

        Rectangle {
            id: grid
            x: page.strip; y: page.strip
            width: page.cols * page.cell + 2 * page.heavy
            height: page.rows * page.cell + 2 * page.heavy
            color: Theme.ink
            Repeater {
                model: page.v ? page.v.pieces.length : 0
                Item {
                    id: pc
                    readonly property int a: page.v ? page.v.pieces[index][0] : 0
                    readonly property int b: page.v ? page.v.pieces[index][1] : 1
                    readonly property bool across: b === a + 1
                    readonly property int m: page.v ? page.v.marks[index] : 0 // 0 open, 1 plus first, 2 minus first, 3 empty
                    readonly property bool clash: page.showBroken && page.v.clash.indexOf(index) >= 0
                    readonly property bool wrong: page.wrongs.indexOf(index) >= 0
                    x: page.heavy + (a % page.cols) * page.cell
                    y: page.heavy + Math.floor(a / page.cols) * page.cell
                    width: page.cell * (across ? 2 : 1); height: page.cell * (across ? 1 : 2)
                    // The ground, inset so the ink between pieces shows as a heavy line.
                    Rectangle {
                        anchors.fill: parent; anchors.margins: Math.round(page.heavy / 2)
                        color: page.down === index && !page.app.calm ? Theme.ink : Theme.paper
                    }
                    // The thin line between the piece's two cells.
                    Rectangle {
                        color: Theme.grey2
                        x: pc.across ? page.cell - Math.floor(page.line / 2) : page.heavy
                        y: pc.across ? page.heavy : page.cell - Math.floor(page.line / 2)
                        width: pc.across ? page.line : page.cell - 2 * page.heavy
                        height: pc.across ? page.cell - 2 * page.heavy : page.line
                    }
                    // The two signs: plus on the first cell for 1, on the second for 2.
                    Repeater {
                        model: 2
                        Item {
                            readonly property int s: pc.m === 1 || pc.m === 2 ? ((index === 0) === (pc.m === 1) ? 0 : 1) : -1
                            x: pc.across ? index * page.cell : 0
                            y: pc.across ? 0 : index * page.cell
                            width: page.cell; height: page.cell
                            Sign {
                                visible: parent.s === 0
                                anchors.centerIn: parent; width: page.sign; height: width
                                kind: "plus"
                            }
                            Rectangle {
                                visible: parent.s === 1
                                anchors.centerIn: parent; width: Math.round(page.sign * 0.9); height: Math.max(3, Math.round(page.sign * 0.22))
                                color: Theme.ink
                            }
                        }
                    }
                    // Empty: a grey cross over the middle of the piece.
                    Sign {
                        visible: pc.m === 3
                        anchors.centerIn: parent; width: Math.round(page.cell * 0.5); height: width
                        kind: "cross"; colour: Theme.grey2
                    }
                    // Equal signs side by side: a small box with a cross.
                    Rectangle {
                        visible: pc.clash
                        width: Math.round(page.cell * 0.3); height: width
                        anchors.right: parent.right; anchors.top: parent.top; anchors.margins: Math.round(page.cell * 0.06)
                        color: Theme.paper; border.width: Math.max(4, Math.round(page.cell * 0.025)); border.color: Theme.bad
                        Sign {
                            anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width
                            kind: "cross"; colour: Theme.bad
                        }
                    }
                    // A wrong mark: a heavy line along the piece, edged in paper.
                    Rectangle {
                        visible: pc.wrong
                        anchors.centerIn: parent; width: page.cell * 1.6; height: Math.max(12, Math.round(page.cell * 0.08))
                        rotation: pc.across ? -25 : -65; color: Theme.paper
                        Rectangle {
                            anchors.centerIn: parent; width: parent.width; height: Math.max(6, Math.round(page.cell * 0.04))
                            color: Theme.bad
                        }
                    }
                    // The piece of the last hint: a thick frame.
                    Rectangle {
                        visible: !!page.v && page.v.hint === index
                        anchors.fill: parent; anchors.margins: Math.round(page.heavy / 2); color: "transparent"
                        border.width: Math.max(8, Math.round(page.cell * 0.06)); border.color: Theme.good
                    }
                    Clean { look: pc.a + " " + pc.b + " " + pc.m + " " + pc.clash + " " + pc.wrong }
                }
            }
            MouseArea {
                anchors.fill: parent; anchors.margins: page.heavy
                enabled: !!page.v && !page.done
                function at(m) {
                    const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                    return c >= 0 && c < page.cols && r >= 0 && r < page.rows ? page.owner[r * page.cols + c] : -1
                }
                onPressed: (m) => page.down = at(m)
                onCanceled: page.down = -1
                onReleased: (m) => {
                    const p = at(m), was = page.down
                    page.down = -1
                    if (p < 0 || p !== was) return
                    page.app.act({ mark: { P: p, M: (page.v.marks[p] + 1) % 4 } })
                }
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(30 * page.u)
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
                  + ". Mistakes: " + page.v.mistakes + ". Tap a piece: + −, − +, cross, clear."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "Every magnet is in place. "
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
            options: [[6, "6 × 5"], [8, "8 × 7"]]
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
