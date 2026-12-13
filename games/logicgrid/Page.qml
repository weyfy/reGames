import QtQuick
import "../../shell"

// Logic grid. The grid is a staircase of blocks: one block for each pair of groups. A tap on a cell crosses it,
// a second tap ticks it, a third clears it. A tick crosses the open cells of its row and column in its block;
// Undo takes the tick and those crosses back in one step. A tap on a sentence strikes it through and greys it.
// Wrong entries (a cell that breaks the one-each rule, a sentence the marks make false, a mark the answer does
// not hold) get a red sign of their own shape: at once with "Show wrong entries" on, else after Check. Hint
// frames one cell and says why. Each cell and each sentence reads its own entry of the view: only what changed
// draws again (docs/refresh.md).
//
// Upright the sentences stand in the empty corner of the staircase, the buttons under the first column of
// blocks; on its side the sentences stand in a column at the right and the buttons in the empty corner.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int nb: v ? v.groups - 1 : 2 // blocks along a side
    readonly property int k: v ? v.k : 3             // words in a group
    readonly property int cells: nb * k               // cells along a side
    readonly property int m: Math.round(30 * u)       // the margin
    readonly property int gap: Math.round(24 * u)
    readonly property int pad: Math.round(14 * u)
    readonly property int wordPx: Math.round(Theme.body * u)
    // The words beside and over the grid, measured: the widest row word and the widest column word.
    FontMetrics { id: words; font.family: Theme.sans; font.pixelSize: page.wordPx }
    function widest(list) {
        let w = 0
        for (let i = 0; list && i < list.length; i++) w = Math.max(w, words.advanceWidth(list[i]))
        return Math.ceil(w)
    }
    readonly property int rowW: widest(v ? v.rows : []) + 2 * pad
    readonly property int colH: widest(v ? v.cols : []) + 2 * pad
    // Upright: room under the grid for the buttons and two lines of text. On its side: the sentence column.
    readonly property int toolsMin: Math.round(Theme.touch * u) + gap + Math.round(2 * 46 * u)
    readonly property int sentW: land ? Math.round(660 * u) : 0
    readonly property int cell: Math.floor(Math.min(
        (width - sentW - (land ? 3 : 2) * m - rowW) / cells,
        (height - bar.height - 2 * m - colH - (land ? 0 : toolsMin + gap)) / cells))
    readonly property int line: Math.max(2, Math.round(cell * 0.015))
    readonly property int heavy: Math.max(4, Math.round(cell * 0.04))
    readonly property int gx: m + rowW                 // the grid's top left corner
    readonly property int gy: bar.height + m + colH
    // The empty corner of the staircase: right of the first column of blocks, under all but the last row of blocks.
    readonly property int cornerX: gx + k * cell + gap
    readonly property int cornerY: gy + (nb - 1) * k * cell + gap
    property int down: -1      // the cell under the finger
    property int downClue: -1  // the sentence under the finger
    readonly property bool done: !!v && v.solved
    readonly property var wrongs: !v ? [] : (Prefs.markWrong ? v.off : v.wrong)
    readonly property bool showBroken: !!v && (Prefs.markWrong || v.checked)
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })

    Bar {
        id: bar
        app: page.app; title: "Logic grid"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // The words: at the left of each row, and over each column turned a quarter, read from the bottom up. The
    // turn is about a whole pixel, so the letters stay on the pixel grid.
    Repeater {
        model: page.v ? page.v.rows.length : 0
        Label {
            x: page.m; y: page.gy + index * page.cell
            width: page.rowW - page.pad; height: page.cell
            horizontalAlignment: Text.AlignRight; verticalAlignment: Text.AlignVCenter
            font.pixelSize: page.wordPx
            text: page.v ? page.v.rows[index] : ""
        }
    }
    Repeater {
        model: page.v ? page.v.cols.length : 0
        Item {
            x: page.gx + index * page.cell; y: page.gy - page.colH
            width: page.cell; height: page.colH
            Label {
                y: parent.height - page.pad; width: parent.height - 2 * page.pad; height: parent.width
                transform: Rotation { angle: -90 }
                verticalAlignment: Text.AlignVCenter
                font.pixelSize: page.wordPx
                text: page.v ? page.v.cols[index] : ""
            }
        }
    }

    Item {
        id: grid
        x: page.gx; y: page.gy
        width: page.cells * page.cell; height: width
        Repeater {
            model: page.v ? page.v.marks.length : 0
            Item {
                id: c
                readonly property int mk: page.v ? page.v.marks[index] : 0 // 0 open, 1 cross, 2 tick
                readonly property bool clash: page.showBroken && page.v.clash.indexOf(index) >= 0
                readonly property bool wrong: page.wrongs.indexOf(index) >= 0
                readonly property bool hinted: !!page.v && page.v.hint === index
                readonly property bool pressed: page.down === index && !page.app.calm
                x: page.v ? page.v.at[2 * index + 1] * page.cell : 0
                y: page.v ? page.v.at[2 * index] * page.cell : 0
                width: page.cell; height: page.cell
                Rectangle {
                    anchors.fill: parent; anchors.margins: -Math.floor(page.line / 2)
                    color: c.pressed ? Theme.ink : Theme.paper
                    border.width: page.line; border.color: Theme.grey2
                }
                Sign {
                    visible: c.mk === 1 && !c.pressed
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.36); height: width
                    kind: "cross"; colour: Theme.grey3
                }
                Sign {
                    visible: c.mk === 2 && !c.pressed
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.6); height: width
                    kind: "check"; colour: Theme.ink
                }
                // A cell that breaks the one-each rule: a small box with a cross.
                Rectangle {
                    visible: c.clash
                    width: Math.round(page.cell * 0.3); height: width
                    anchors.right: parent.right; anchors.top: parent.top; anchors.margins: Math.round(page.cell * 0.05)
                    color: Theme.paper; border.width: Math.max(3, Math.round(page.cell * 0.025)); border.color: Theme.bad
                    Sign {
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width
                        kind: "cross"; colour: Theme.bad
                    }
                }
                // A wrong mark: a heavy bar under the sign (level, so it never lies along a stroke of the cross).
                Rectangle {
                    visible: c.wrong
                    anchors.horizontalCenter: parent.horizontalCenter
                    anchors.bottom: parent.bottom; anchors.bottomMargin: Math.round(page.cell * 0.08)
                    width: Math.round(page.cell * 0.8); height: Math.max(6, Math.round(page.cell * 0.06))
                    color: Theme.bad
                }
                // The cell of the last hint: a thick frame.
                Rectangle {
                    visible: c.hinted
                    anchors.fill: parent; color: "transparent"
                    border.width: Math.max(6, Math.round(page.cell * 0.07)); border.color: Theme.good
                }
                Clean { look: c.mk + " " + c.clash + " " + c.wrong + " " + c.hinted }
            }
        }
        // The blocks' heavy frames, over the cells.
        Repeater {
            model: page.nb * page.nb
            Rectangle {
                readonly property int br: Math.floor(index / page.nb)
                readonly property int bc: index % page.nb
                visible: br + bc < page.nb
                x: bc * page.k * page.cell - Math.floor(page.heavy / 2); y: br * page.k * page.cell - Math.floor(page.heavy / 2)
                width: page.k * page.cell + page.heavy; height: width
                color: "transparent"; border.width: page.heavy; border.color: Theme.ink
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: !!page.v && !page.done
            function at(e) {
                const c = Math.floor(e.x / page.cell), r = Math.floor(e.y / page.cell)
                if (c < 0 || r < 0 || c >= page.cells || r >= page.cells) return -1
                const a = page.v.at
                for (let i = 0; 2 * i < a.length; i++) if (a[2 * i] === r && a[2 * i + 1] === c) return i
                return -1 // the empty corner
            }
            onPressed: (e) => page.down = at(e)
            onCanceled: page.down = -1
            onReleased: (e) => {
                const i = at(e), was = page.down
                page.down = -1
                if (i < 0 || i !== was) return
                page.app.act({ mark: { I: i, M: (page.v.marks[i] + 1) % 3 } })
            }
        }
    }

    // The sentences, numbered. Their type shrinks a step at a time until all of them fit their box; where even
    // the smallest step is too large (12 long sentences beside the largest grid, upright), they stand on pages
    // with Back and Next under them.
    Item {
        id: sentBox
        x: page.land ? page.width - page.m - page.sentW : page.cornerX
        y: page.land ? bar.height + page.m : page.cornerY
        width: page.land ? page.sentW : page.width - page.m - x
        height: page.height - page.m - y
        property int px: Math.round(34 * page.u)
        readonly property int signW: Math.round(px * 1.1)
        readonly property int numW: Math.round(px * 1.6)
        readonly property int space: Math.round(px * 0.45)
        property var starts: [0] // the first sentence of each page
        property int sheet: 0    // the page shown
        readonly property int pagerH: Math.round(Theme.touch * page.u)
        function heights() {
            const hs = []
            for (let i = 0; i < sentences.count; i++) {
                const it = sentences.itemAt(i)
                hs.push(it ? it.height : 0)
            }
            return hs
        }
        function fit() {
            for (const s of [34, 32, 30, 28]) {
                px = Math.round(s * page.u)
                const hs = heights()
                let h = 0
                hs.forEach((x, i) => h += x + (i > 0 ? space : 0))
                if (h <= height) { starts = [0]; sheet = 0; return }
            }
            // Pages: as many sentences on each as fit over the row of Back and Next.
            const hs = heights(), room = height - pagerH - space, st = [0]
            let h = 0
            hs.forEach((x, i) => {
                const add = x + (i > st[st.length - 1] ? space : 0)
                if (h + add > room && i > st[st.length - 1]) { st.push(i); h = x } else h += add
            })
            starts = st
            sheet = Math.min(sheet, st.length - 1)
        }
        function first() { return starts[sheet] }
        function end() { return sheet + 1 < starts.length ? starts[sheet + 1] : sentences.count }
        onWidthChanged: fit()
        onHeightChanged: fit()
        readonly property string key: page.v ? page.v.clues.join("\n") : ""
        onKeyChanged: { sheet = 0; Qt.callLater(fit) }
        Row {
            visible: sentBox.starts.length > 1
            anchors.bottom: parent.bottom
            spacing: Math.round(24 * page.u)
            Btn { u: page.u; text: "Back"; enabled: sentBox.sheet > 0; onClicked: sentBox.sheet-- }
            Btn { u: page.u; text: "Next"; enabled: sentBox.sheet + 1 < sentBox.starts.length; onClicked: sentBox.sheet++ }
            Label {
                height: Math.round(Theme.touch * page.u); verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Theme.small * page.u)
                text: "Sentences " + (sentBox.first() + 1) + " to " + sentBox.end() + " of " + sentences.count
            }
        }
        Column {
            width: parent.width
            spacing: sentBox.space
            Repeater {
                id: sentences
                model: page.v ? page.v.clues.length : 0
                Item {
                    id: s
                    visible: index >= sentBox.starts[sentBox.sheet] && (sentBox.sheet + 1 >= sentBox.starts.length
                        || index < sentBox.starts[sentBox.sheet + 1])
                    readonly property bool used: page.v.used[index]
                    readonly property bool broken: page.showBroken && page.v.broken.indexOf(index) >= 0
                    readonly property bool pressed: page.downClue === index && !page.app.calm
                    width: parent.width; height: Math.max(words1.height, sentBox.signW)
                    Rectangle { anchors.fill: parent; color: s.pressed ? Theme.ink : Theme.paper }
                    // A sentence the marks make false: a small box with a cross before its number.
                    Rectangle {
                        visible: s.broken
                        y: Math.round(sentBox.px * 0.12)
                        width: Math.round(sentBox.px * 0.9); height: width
                        color: Theme.paper; border.width: Math.max(3, Math.round(sentBox.px * 0.08)); border.color: Theme.bad
                        Sign {
                            anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width
                            kind: "cross"; colour: Theme.bad
                        }
                    }
                    Label {
                        x: sentBox.signW; width: sentBox.numW
                        font.pixelSize: sentBox.px; font.bold: true
                        color: s.used ? Theme.grey2 : Theme.ink
                        text: (index + 1) + "."
                    }
                    Label {
                        id: words1
                        x: sentBox.signW + sentBox.numW; width: parent.width - x
                        wrapMode: Text.Wrap
                        font.pixelSize: sentBox.px; font.strikeout: s.used
                        color: s.used ? Theme.grey2 : Theme.ink
                        text: page.v.clues[index]
                    }
                    MouseArea {
                        anchors.fill: parent
                        enabled: !page.done
                        onPressed: page.downClue = index
                        onCanceled: page.downClue = -1
                        onReleased: (e) => {
                            const was = page.downClue
                            page.downClue = -1
                            if (was === index && contains(Qt.point(e.x, e.y))) page.app.act({ use: index })
                        }
                    }
                    Clean { look: s.used + " " + s.broken + " " + sentBox.px + " " + sentBox.sheet + " " + words1.text }
                }
            }
        }
    }

    // The buttons and a line or two: upright under the first column of blocks, on its side in the empty corner.
    Column {
        x: page.land ? page.cornerX : page.m
        y: page.land ? page.cornerY : page.gy + page.cells * page.cell + page.gap
        width: page.land ? sentBox.x - page.m - x : page.cornerX - page.gap - x
        spacing: Math.round(20 * page.u)
        Flow {
            width: parent.width
            visible: !page.done
            spacing: Math.round(20 * page.u)
            Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "Check"; visible: !Prefs.markWrong; enabled: !page.done; onClicked: page.app.act({ check: true }) }
            Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.done; onClicked: page.app.act({ hint: true }) }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.small * page.u)
            text: !page.v || page.done ? ""   // the end card shows the answer
                : page.v.hint >= 0 ? "Hint, the framed cell: " + page.v.why
                : page.v.world + ". " + (page.v.day !== "" ? "Today's puzzle, " : "") + (page.levelNames[page.v.level] || "")
                  + ". Mistakes: " + page.v.mistakes + ". Tap a cell: cross, tick, clear. Tap a sentence: strike it."
        }
    }

    EndCard {
        app: page.app
        area: grid
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "Every sentence holds. "
            + (page.v.mistakes === 0 ? "No mistake." : page.v.mistakes === 1 ? "One mistake." : page.v.mistakes + " mistakes.")
            + (page.v.hints > 0 ? " Hints count as mistakes." : "")
        extra: Component {
            Column {
                spacing: Math.round(8 * page.u)
                Repeater {
                    model: page.v ? page.v.answer.length : 0
                    Label {
                        width: parent.width; wrapMode: Text.Wrap
                        font.pixelSize: Math.round(Theme.body * page.u)
                        text: page.v ? page.v.answer[index] : ""
                    }
                }
            }
        }
        onAgain: page.app.newGame({ level: page.v.level })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New puzzle"
        onOk: page.app.newGame({ level: lv.value, today: which.value })
        onVisibleChanged: if (visible && page.v) lv.value = page.v.level
        Choice {
            id: lv; width: parent.width; u: page.u; title: "Level"; value: "easy"
            options: [["easy", Levels.name(1, 3) + ": 3 groups of 3"], ["medium", Levels.name(2, 3) + ": 3 groups of 4"],
                ["hard", Levels.name(3, 3) + ": 4 groups of 4"]]
        }
        Choice {
            id: which; width: parent.width; u: page.u; title: "Puzzle"; value: false
            options: [[false, "A new one"], [true, "Today's: the same all day"]]
        }
    }
}
