import QtQuick
import "../../shell"

// Word search. The square of letters, and the list of words under it (beside it on its side). A word is marked by a
// drag from its first letter to its last: while the finger is down a thin ring follows it, held to one of the
// eight straight lines. Or tap the first letter (it gets a frame and a grey fill) and then the last. A found word
// gets a heavy ring in the square and is struck through in the list with a tick. Hint frames the first letter
// of a word not yet found with a double frame. With colour the rings are green and the first tap blue; the
// shapes carry the meaning without colour. Each cell reads its own entry of the view (docs/refresh.md).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 8
    readonly property bool done: !!v && v.solved
    readonly property int m: Math.round(40 * u)
    readonly property int listCols: land ? 1 : 3
    readonly property int listRowH: Math.round((land ? 62 : 70) * u)
    readonly property int listRows: v ? Math.ceil(v.words.length / listCols) : 4
    readonly property int toolsW: land ? Math.round(600 * u) : 0
    readonly property int toolsH: land ? 0 : listRows * listRowH + Math.round(Theme.touch * u) + Math.round(110 * u)
    readonly property int cell: Math.floor(Math.min((width - toolsW - 2 * m) / n, (height - bar.height - toolsH - 2 * m) / n))
    readonly property int line: Math.max(2, Math.round(cell * 0.02))
    property int first: -1      // the first of two taps
    property int from: -1       // a drag: where it began
    property int to: -1         //   and where the finger is, held to a straight line
    onVChanged: first = -1

    // The cell under a point of the square, or -1.
    function cellAt(x, y) {
        const c = Math.floor(x / cell), r = Math.floor(y / cell)
        return c < 0 || r < 0 || c >= n || r >= n ? -1 : r * n + c
    }
    // Hold the line from a to b to one of the eight directions, inside the square.
    function snap(a, b) {
        if (a < 0 || b < 0) return a
        const ax = a % n, ay = Math.floor(a / n)
        let dx = b % n - ax, dy = Math.floor(b / n) - ay
        if (Math.abs(dx) > 2 * Math.abs(dy)) dy = 0
        else if (Math.abs(dy) > 2 * Math.abs(dx)) dx = 0
        else { const k = Math.max(Math.abs(dx), Math.abs(dy)); dx = Math.sign(dx) * k; dy = Math.sign(dy) * k }
        const k = Math.max(Math.abs(dx), Math.abs(dy))
        if (k === 0) return a
        const sx = dx / k, sy = dy / k
        let j = k
        while (j > 0 && (ax + sx * j < 0 || ax + sx * j >= n || ay + sy * j < 0 || ay + sy * j >= n)) j--
        return (ay + sy * j) * n + ax + sx * j
    }
    function mark(a, b) { first = -1; app.act({ mark: [a, b] }) }

    Bar {
        id: bar
        app: page.app; title: "Word search"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // A ring from cell a to cell b: a long round frame along the line.
    component Ring: Rectangle {
        property int a: 0
        property int b: 0
        property bool live: false
        readonly property real ax: (a % page.n + 0.5) * page.cell
        readonly property real ay: (Math.floor(a / page.n) + 0.5) * page.cell
        readonly property real bx: (b % page.n + 0.5) * page.cell
        readonly property real by: (Math.floor(b / page.n) + 0.5) * page.cell
        readonly property real len: Math.sqrt((bx - ax) * (bx - ax) + (by - ay) * (by - ay))
        width: len + page.cell * 0.84; height: page.cell * 0.84
        x: (ax + bx) / 2 - width / 2; y: (ay + by) / 2 - height / 2
        rotation: Math.atan2(by - ay, bx - ax) * 180 / Math.PI
        radius: height / 2; antialiasing: true
        color: "transparent"
        border.width: live ? Math.max(3, Math.round(page.cell * 0.04)) : Math.max(5, Math.round(page.cell * 0.075))
        border.color: live ? Theme.select : Theme.good
    }

    Rectangle {
        id: grid
        visible: !!page.v
        width: page.n * page.cell; height: width
        x: page.land ? page.m : Math.round((page.width - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
        Repeater {
            model: page.n * page.n
            Item {
                readonly property bool firstTap: page.first === index
                readonly property bool hinted: !!page.v && page.v.hint === index
                x: (index % page.n) * page.cell; y: Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    visible: parent.firstTap
                    anchors.fill: parent; anchors.margins: Math.round(page.cell * 0.06)
                    radius: Math.round(page.cell * 0.12); antialiasing: true
                    color: Theme.selectFill; border.width: Math.max(4, Math.round(page.cell * 0.06)); border.color: Theme.select
                }
                // The hint: a double frame.
                Rectangle {
                    visible: parent.hinted
                    anchors.fill: parent; anchors.margins: Math.round(page.cell * 0.03)
                    color: "transparent"; border.width: Math.max(3, Math.round(page.cell * 0.04)); border.color: Theme.good
                    Rectangle {
                        anchors.fill: parent; anchors.margins: Math.round(page.cell * 0.1)
                        color: "transparent"; border.width: Math.max(3, Math.round(page.cell * 0.04)); border.color: Theme.good
                    }
                }
                Label {
                    anchors.centerIn: parent
                    font.pixelSize: Math.round(page.cell * 0.56); font.bold: true
                    text: page.v ? page.v.grid[index] || "" : ""
                }
            }
        }
        Repeater {
            model: page.v ? page.v.rings.length : 0
            Ring { a: page.v.rings[index][0]; b: page.v.rings[index][1] }
        }
        Ring { visible: page.from >= 0 && page.to >= 0 && page.to !== page.from; live: true; a: Math.max(0, page.from); b: Math.max(0, page.to) }
        MouseArea {
            anchors.fill: parent
            enabled: !page.done
            onPressed: (e) => { page.from = page.cellAt(e.x, e.y); page.to = page.from }
            // A finger that runs past the edge still marks: the point is held inside the square.
            onPositionChanged: (e) => {
                if (page.from < 0) return
                const last = page.n * page.cell - 1
                page.to = page.snap(page.from, page.cellAt(Math.max(0, Math.min(last, e.x)), Math.max(0, Math.min(last, e.y))))
            }
            onReleased: (e) => {
                const a = page.from, b = page.to
                page.from = -1; page.to = -1
                if (a < 0) return
                if (b >= 0 && b !== a) page.mark(a, b)
                else if (page.first >= 0 && page.first !== a) page.mark(page.first, a)
                else page.first = page.first === a ? -1 : a
            }
            onCanceled: { page.from = -1; page.to = -1 }
        }
    }

    // The list: found words struck through with a tick.
    Column {
        id: tools
        visible: !!page.v
        x: page.land ? grid.x + grid.width + page.m : page.m
        y: page.land ? bar.height + page.m : grid.y + grid.height + Math.round(40 * page.u)
        width: page.land ? page.width - x - page.m : page.width - 2 * page.m
        spacing: Math.round(20 * page.u)
        Grid {
            columns: page.listCols
            columnSpacing: Math.round(24 * page.u)
            flow: Grid.TopToBottom
            rows: page.listRows
            Repeater {
                id: words
                readonly property var items: page.v ? page.v.words : []
                model: items.length
                Item {
                    readonly property bool got: !!page.v && page.v.found[index]
                    width: Math.floor((tools.width - (page.listCols - 1) * Math.round(24 * page.u)) / page.listCols); height: page.listRowH
                    Label {
                        id: tick
                        width: Math.round(50 * page.u); anchors.verticalCenter: parent.verticalCenter
                        font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; color: Theme.good
                        text: parent.got ? "✓" : ""
                    }
                    Label {
                        id: word
                        x: tick.width; anchors.verticalCenter: parent.verticalCenter
                        width: Math.min(implicitWidth, parent.width - x); elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.body * page.u); font.bold: !parent.got
                        color: parent.got ? Theme.grey3 : Theme.ink
                        text: words.items[index]
                    }
                    Rectangle {
                        visible: parent.got
                        x: word.x - Math.round(4 * page.u); width: word.width + Math.round(8 * page.u); height: Math.max(3, Math.round(5 * page.u))
                        y: Math.round(word.y + word.height / 2); color: Theme.ink
                    }
                }
            }
        }
        Row {
            spacing: Math.round(24 * page.u)
            Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.done; onClicked: page.app.act({ hint: true }) }
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
                text: !page.v ? "" : (page.v.day !== "" ? "Today's puzzle, " : "") + Levels.name(page.v.level, 3) + ". Hints: " + page.v.hints + "."
            }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.small * page.u)
            text: "Drag from the first letter of a word to its last, or tap both."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "All " + page.v.words.length + " words found. "
            + (page.v.hints === 0 ? "No hint." : page.v.hints === 1 ? "One hint." : page.v.hints + " hints.")
        onAgain: page.app.newGame({ lang: page.v.lang, level: page.v.level })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New puzzle"
        onOk: page.app.newGame({ lang: lang.value, level: lv.value, today: which.value })
        onVisibleChanged: if (visible && page.v) { lang.value = page.v.lang; lv.value = page.v.level }
        Choice {
            id: lang; width: parent.width; u: page.u; title: "Language"; value: "de"
            options: [["de", "German"], ["en", "English"]]
        }
        Choice {
            id: lv; width: parent.width; u: page.u; title: "Level"; value: 1
            options: [[1, "1"], [2, "2"], [3, "3"]]
        }
        Choice {
            id: which; width: parent.width; u: page.u; title: "Puzzle"; value: false
            options: [[false, "A new one"], [true, "Today's: the same all day"]]
        }
    }
}
