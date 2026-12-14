import QtQuick
import "../../shell"

// Goose race: the old race of 63 fields with two dice. The helper holds every rule (goose.go); the page draws the
// view and sends the throws. The board is a square spiral of 8 by 8 cells: the start in the bottom left corner,
// field 1 beside it, the fields run along the edge and inwards to 63 in the middle. Heavy walls between cells
// that do not follow each other make the way read as a path. Each special field carries its word and a small ink
// drawing, so it needs no colour; a goose field is tinted when colour is on. Each goose is a disc in its colour
// with its seat's sign. The field the last goose came from carries a heavy frame, the field it reached the
// last-move fill. A tap on a field shows its rule under the board. Nothing moves by itself: no animation and no
// timer. Upright, the line and the dice pad stand under the board and the seats under them in two columns; on
// its side the board stands left and the rest in a column on the right.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && app.view.fields && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    // The view, or an empty one: a binding that runs while the view changes reads no field of null.
    readonly property var vv: v || ({ fields: [], players: [], turn: 0, thrown: [], roll: false, dice: "real", finish: "first",
                                     last: [], sent: [], text: "", prompt: "", won: -1, over: false, rank: [], moves: 0, canUndo: false })
    readonly property bool land: app.landscape
    readonly property bool ready: !!v && !!v.players && v.players.length >= 2
    readonly property var seats: ready ? v.players : []
    readonly property int gap: Math.round(20 * u)
    readonly property bool calm: app.calm !== false
    // A person throws now on this tablet: the pad shows.
    readonly property bool padOn: ready && vv.roll && !vv.over && !app.busy && (duo ? duo.mine && card.free : true)

    PointHandler { onActiveChanged: if (active) card.wake() }

    function seatName(i) { return seats[i] ? Theme.seatName(seats[i].colour) : "?" }
    // The helper writes {0}, {1} … for the players; the screen puts in the colour (with colour off the sign).
    function say(t) { return String(t || "").replace(/\{(\d)\}/g, (m, i) => seatName(+i)) }

    // ---- The fields ----
    readonly property var words: ({ start: "start", goose: "goose", bridge: "bridge", inn: "inn", well: "well", maze: "maze",
                                    prison: "prison", death: "death", end: "end" })
    function kind(f) { return vv.fields[f] || "" }
    // The rule of field f, and who stands there.
    function ruleOf(f) {
        const k = kind(f)
        let t = k === "start" ? "The start: every goose begins here. From here 6 and 3 goes to field 26, 5 and 4 to field 53."
            : k === "goose" ? "Field " + f + ", a goose: move the same throw again."
            : k === "bridge" ? "Field 6, the bridge: go on to field 12."
            : k === "inn" ? "Field 19, the inn: miss one turn."
            : k === "well" ? "Field 31, the well: wait until another goose lands here; that one waits and you are free."
            : k === "maze" ? "Field 42, the maze: go back to field 30."
            : k === "prison" ? "Field 52, the prison: wait until another goose lands here; that one waits and you are free."
            : k === "death" ? "Field 58, death: go back to the start."
            : k === "end" ? "Field 63, the end: the exact throw wins; the rest counts back from 63."
            : "Field " + f + ": a goose that ends here sends the goose already here back to where the mover came from."
        const here = seats.map((p, i) => i).filter(i => seats[i].at === f).map(i => seatName(i))
        return here.length ? t + " Here: " + here.join(", ") + "." : t
    }
    // The spiral: the cell [row, column] of each field 0..63; the start bottom left, 63 in the middle.
    readonly property var cells: {
        const out = []
        let top = 0, bot = 7, left = 0, right = 7
        while (out.length < 64) {
            for (let c = left; c <= right; c++) out.push([bot, c])
            bot--
            for (let r = bot; r >= top; r--) out.push([r, right])
            right--
            for (let c = right; c >= left && top <= bot; c--) out.push([top, c])
            top++
            for (let r = top; r <= bot && left <= right; r++) out.push([r, left])
            left++
        }
        return out.slice(0, 64)
    }
    // The tapped field, its rule under the board until the next throw.
    property int info: -1
    readonly property int moveCount: vv.moves
    onMoveCountChanged: info = -1

    Bar {
        id: bar
        app: page.app; title: "Goose race"; width: parent.width
        status: page.duo && page.v ? (card.note !== "" ? card.note : duoEnd.bar(page.say(page.vv.prompt))) : page.lk ? card.note : page.ready ? page.say(page.vv.prompt) : ""
        Btn { u: page.u; quiet: true; visible: page.ready && !page.duo; text: "Undo"; enabled: page.ready && page.vv.canUndo && !page.app.thinking && !page.app.busy; onClicked: page.app.act({ undo: true }) }
        Btn { u: page.u; quiet: true; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: setup.openNew() }
    }

    // ---- Geometry ----
    readonly property int top0: bar.height + gap
    readonly property int sideW: Math.round(620 * u)
    readonly property int bandH: Math.round(112 * u)
    readonly property int bandRows: land ? seats.length : Math.ceil(Math.max(2, seats.length) / 2)
    readonly property int lineH: Math.round((land ? 200 : 140) * u)
    readonly property int padH: Math.round((vv.dice === "tablet" ? 170 : land ? 330 : 150) * u)
    readonly property int cellW: land ? Math.floor((width - sideW - 3 * gap) / 8) : Math.floor((width - 2 * gap) / 8)
    readonly property int cellH: Math.max(20, Math.min(cellW, land ? Math.floor((height - top0 - gap) / 8)
        : Math.floor((height - top0 - lineH - padH - bandRows * (bandH + gap) - 3 * gap) / 8)))
    readonly property var side: ({ x: board.x + board.width + gap, y: top0, w: width - board.x - board.width - 2 * gap })
    readonly property var lineBox: land ? { x: side.x, y: side.y, w: side.w, h: lineH }
                                        : { x: gap, y: board.y + board.height + gap, w: width - 2 * gap, h: lineH }
    readonly property var padBox: ({ x: lineBox.x, y: lineBox.y + lineH + gap, w: lineBox.w, h: padH })
    readonly property int bandsY: padBox.y + padH + gap

    Item {
        id: board
        visible: page.ready
        width: 8 * page.cellW; height: 8 * page.cellH
        x: page.land ? page.gap : Math.round((page.width - width) / 2)
        y: page.top0
        function fx(f) { return page.cells[f][1] * page.cellW }
        function fy(f) { return page.cells[f][0] * page.cellH }

        // The fields: their fill, their number and word, a drawing for a special field.
        Repeater {
            model: page.ready ? 64 : 0
            Rectangle {
                id: field
                readonly property string kind: page.kind(index)
                readonly property bool reached: page.vv.last.length === 3 && page.vv.last[2] === index
                x: board.fx(index); y: board.fy(index); width: page.cellW; height: page.cellH
                color: reached ? Theme.lastFill : kind === "goose" && Theme.on ? Theme.mint
                    : kind === "start" || kind === "end" ? Theme.tableBoard : Theme.paper
                Label {
                    id: num
                    x: Math.round(8 * page.u); y: Math.round(4 * page.u)
                    width: parent.width - 2 * x; elide: Text.ElideRight
                    font.pixelSize: Math.round(Theme.small * page.u); font.bold: true
                    text: index === 0 ? "Start" : index + (field.kind !== "" && field.kind !== "goose" ? " " + page.words[field.kind] : "")
                }
                // The drawing: ink lines, painted once per size and colour setting.
                Canvas {
                    visible: field.kind !== ""
                    readonly property int s: Math.round(Math.min(field.width * 0.62, field.height - num.height - 10 * page.u))
                    width: s; height: s
                    x: Math.round((field.width - s) / 2); y: Math.round(num.y + num.height + (field.height - num.y - num.height - s) / 2)
                    readonly property string look: field.kind + " " + s + " " + Theme.on
                    onLookChanged: requestPaint()
                    onPaint: page.draw(getContext("2d"), field.kind, s)
                }
            }
        }
        // The grid and the walls: a thin line round every cell, a heavy one where the way does not go on.
        Canvas {
            id: walls
            anchors.fill: parent
            z: 1
            readonly property string look: page.ready + " " + page.cellW + "x" + page.cellH
            onLookChanged: requestPaint()
            onPaint: {
                const c = getContext("2d")
                c.reset()
                if (!page.ready) return
                const w = page.cellW, h = page.cellH, at = {}
                page.cells.forEach((rc, f) => at[rc[0] * 8 + rc[1]] = f)
                c.strokeStyle = Theme.ink; c.lineCap = "round"
                c.lineWidth = Math.max(1, Math.round(2 * page.u))
                c.beginPath()
                for (let i = 1; i < 8; i++) { c.moveTo(i * w, 0); c.lineTo(i * w, 8 * h); c.moveTo(0, i * h); c.lineTo(8 * w, i * h) }
                c.stroke()
                c.lineWidth = Math.max(4, Math.round(9 * page.u))
                c.beginPath()
                c.rect(0, 0, 8 * w, 8 * h)
                for (let r = 0; r < 8; r++) for (let col = 0; col < 8; col++) {
                    const f = at[r * 8 + col]
                    if (col < 7 && Math.abs(at[r * 8 + col + 1] - f) !== 1) { c.moveTo((col + 1) * w, r * h); c.lineTo((col + 1) * w, (r + 1) * h) }
                    if (r < 7 && Math.abs(at[(r + 1) * 8 + col] - f) !== 1) { c.moveTo(col * w, (r + 1) * h); c.lineTo((col + 1) * w, (r + 1) * h) }
                }
                c.stroke()
            }
        }
        // The field the last goose came from: a heavy frame; the tapped field: a frame in the choice colour.
        Rectangle {
            readonly property int f: page.vv.last.length === 3 && page.vv.last[1] !== page.vv.last[2] ? page.vv.last[1] : -1
            visible: f >= 0
            z: 2
            x: f >= 0 ? board.fx(f) : 0; y: f >= 0 ? board.fy(f) : 0; width: page.cellW; height: page.cellH
            color: "transparent"; border.width: Math.max(6, Math.round(page.cellH * 0.06)); border.color: Theme.ink
        }
        Rectangle {
            readonly property int f: page.info
            visible: f >= 0
            z: 2
            readonly property int m: Math.round(12 * page.u)
            x: f >= 0 ? board.fx(f) + m : 0; y: f >= 0 ? board.fy(f) + m : 0; width: page.cellW - 2 * m; height: page.cellH - 2 * m
            radius: Math.round(10 * page.u); antialiasing: true
            color: "transparent"; border.width: Math.max(5, Math.round(7 * page.u)); border.color: Theme.select
        }
        // The geese: several on one field share the space under its number.
        Repeater {
            id: repGoose; readonly property var items: page.seats
            model: items.length
            Piece {
                readonly property var p: repGoose.items[index]
                readonly property var mates: page.seats.map((q, i) => i).filter(i => page.seats[i].at === p.at)
                readonly property int m: mates.length
                readonly property int k: mates.indexOf(index)
                readonly property int numH: Math.round(Theme.small * 1.3 * page.u)
                readonly property real aw: page.cellW - 8 * page.u
                readonly property real ah: page.cellH - numH - 6 * page.u
                // The columns that give the biggest geese.
                readonly property int cols: {
                    let best = 1, bs = 0
                    for (let c = 1; c <= m; c++) { const s = Math.min(aw / c, ah / Math.ceil(m / c)); if (s > bs) { bs = s; best = c } }
                    return best
                }
                readonly property int rows: Math.ceil(m / cols)
                z: 3
                size: Math.round(Math.min(aw / cols, ah / rows) * (m === 1 ? 0.8 : 0.96))
                x: Math.round(board.fx(p.at) + (page.cellW - cols * size) / 2 + (k % cols) * size)
                y: Math.round(board.fy(p.at) + numH + (ah - rows * size) / 2 + Math.floor(k / cols) * size)
                seat: p.colour
                marked: !page.vv.over && page.vv.turn === index
                calm: page.calm
            }
        }
        MouseArea {
            anchors.fill: parent
            z: 4
            onClicked: (m) => {
                const r = Math.floor(m.y / page.cellH), c = Math.floor(m.x / page.cellW)
                const f = page.cells.findIndex(rc => rc[0] === r && rc[1] === c)
                page.info = f === page.info ? -1 : f
            }
        }
    }

    // The small drawings, in ink on the field: s is the side of the square they fill.
    function draw(c, k, s) {
        c.reset()
        c.strokeStyle = Theme.ink; c.fillStyle = Theme.ink
        c.lineWidth = Math.max(2, Math.round(s * 0.045)); c.lineCap = "round"; c.lineJoin = "round"
        const L = (pts) => { c.beginPath(); c.moveTo(pts[0][0] * s, pts[0][1] * s); for (let i = 1; i < pts.length; i++) c.lineTo(pts[i][0] * s, pts[i][1] * s); c.stroke() }
        const ring = (x, y, r, fill) => { c.beginPath(); c.arc(x * s, y * s, r * s, 0, 2 * Math.PI); if (fill) c.fill(); c.stroke() }
        if (k === "goose") {
            // A goose walking right: body, neck, head, beak, legs.
            c.fillStyle = Theme.paper
            c.beginPath(); c.ellipse(0.12 * s, 0.45 * s, 0.56 * s, 0.32 * s); c.fill(); c.stroke()
            c.beginPath(); c.moveTo(0.62 * s, 0.52 * s); c.quadraticCurveTo(0.78 * s, 0.4 * s, 0.72 * s, 0.22 * s); c.stroke()
            ring(0.74, 0.18, 0.07, true)
            c.fillStyle = Theme.ink
            c.beginPath(); c.moveTo(0.8 * s, 0.15 * s); c.lineTo(0.94 * s, 0.19 * s); c.lineTo(0.8 * s, 0.22 * s); c.closePath(); c.fill()
            L([[0.22, 0.58], [0.4, 0.62]])
            L([[0.36, 0.77], [0.34, 0.92], [0.28, 0.94]]); L([[0.46, 0.77], [0.48, 0.92], [0.42, 0.94]])
        } else if (k === "bridge") {
            // An arch over water.
            c.beginPath(); c.moveTo(0.06 * s, 0.6 * s); c.lineTo(0.18 * s, 0.6 * s); c.arc(0.5 * s, 0.75 * s, 0.32 * s, Math.PI * 1.15, Math.PI * 1.85); c.lineTo(0.94 * s, 0.6 * s); c.stroke()
            L([[0.06, 0.42], [0.94, 0.42]]); L([[0.06, 0.42], [0.06, 0.6]]); L([[0.94, 0.42], [0.94, 0.6]])
            for (const x of [0.28, 0.5, 0.72]) L([[x, 0.42], [x, 0.5]])
            L([[0.12, 0.86], [0.28, 0.82], [0.44, 0.86], [0.6, 0.82], [0.76, 0.86], [0.9, 0.82]])
        } else if (k === "inn") {
            // A house with a door and a sign.
            L([[0.12, 0.45], [0.5, 0.12], [0.88, 0.45]])
            L([[0.2, 0.38], [0.2, 0.9], [0.8, 0.9], [0.8, 0.38]])
            c.beginPath(); c.rect(0.42 * s, 0.62 * s, 0.16 * s, 0.28 * s); c.fill()
            c.beginPath(); c.rect(0.26 * s, 0.5 * s, 0.12 * s, 0.12 * s); c.stroke()
            c.beginPath(); c.rect(0.62 * s, 0.5 * s, 0.12 * s, 0.12 * s); c.stroke()
        } else if (k === "well") {
            // A round well with a roof and a bucket on its rope.
            c.beginPath(); c.ellipse(0.16 * s, 0.6 * s, 0.68 * s, 0.14 * s); c.stroke()
            L([[0.16, 0.67], [0.16, 0.88]]); L([[0.84, 0.67], [0.84, 0.88]])
            c.beginPath(); c.ellipse(0.16 * s, 0.81 * s, 0.68 * s, 0.14 * s); c.stroke()
            L([[0.22, 0.62], [0.22, 0.3]]); L([[0.78, 0.62], [0.78, 0.3]])
            L([[0.1, 0.32], [0.5, 0.08], [0.9, 0.32]])
            L([[0.5, 0.3], [0.5, 0.48]])
            c.beginPath(); c.rect(0.43 * s, 0.48 * s, 0.14 * s, 0.1 * s); c.fill()
        } else if (k === "maze") {
            // Walls of a small maze.
            L([[0.1, 0.1], [0.9, 0.1], [0.9, 0.9], [0.3, 0.9]])
            L([[0.1, 0.1], [0.1, 0.9]])
            L([[0.25, 0.25], [0.75, 0.25], [0.75, 0.75], [0.45, 0.75]])
            L([[0.25, 0.25], [0.25, 0.75]])
            L([[0.4, 0.4], [0.6, 0.4], [0.6, 0.6]])
            ring(0.5, 0.52, 0.035, true)
        } else if (k === "prison") {
            // A window with bars.
            c.beginPath(); c.rect(0.14 * s, 0.14 * s, 0.72 * s, 0.72 * s); c.stroke()
            for (const x of [0.32, 0.5, 0.68]) L([[x, 0.14], [x, 0.86]])
            L([[0.14, 0.5], [0.86, 0.5]])
        } else if (k === "death") {
            // A grave stone with a cross.
            c.beginPath(); c.moveTo(0.24 * s, 0.9 * s); c.lineTo(0.24 * s, 0.4 * s); c.arc(0.5 * s, 0.4 * s, 0.26 * s, Math.PI, 0); c.lineTo(0.76 * s, 0.9 * s); c.stroke()
            L([[0.1, 0.9], [0.9, 0.9]])
            L([[0.5, 0.3], [0.5, 0.72]]); L([[0.38, 0.44], [0.62, 0.44]])
        } else if (k === "start") {
            // A flag.
            L([[0.25, 0.92], [0.25, 0.1]])
            c.beginPath(); c.moveTo(0.25 * s, 0.12 * s); c.lineTo(0.82 * s, 0.26 * s); c.lineTo(0.25 * s, 0.42 * s); c.closePath(); c.fill()
        } else if (k === "end") {
            // A star.
            c.beginPath()
            for (let i = 0; i < 10; i++) {
                const a = -Math.PI / 2 + i * Math.PI / 5, r = i % 2 === 0 ? 0.44 : 0.19
                const x = (0.5 + r * Math.cos(a)) * s, y = (0.54 + r * Math.sin(a)) * s
                if (i === 0) c.moveTo(x, y); else c.lineTo(x, y)
            }
            c.closePath(); c.fillStyle = Theme.on ? Theme.yellow : Theme.paper; c.fill(); c.stroke()
        }
    }

    // ---- The line: the last throw, and what it did or the rule of the tapped field ----
    Item {
        visible: page.ready
        x: page.lineBox.x; y: page.lineBox.y; width: page.lineBox.w; height: page.lineBox.h
        Row {
            id: lastDice
            anchors.verticalCenter: parent.verticalCenter
            spacing: Math.round(12 * page.u)
            visible: page.vv.thrown.length === 2 && page.info < 0
            Repeater {
                model: 2
                DieFace { size: Math.round(Math.min(page.lineBox.h * 0.62, 100 * page.u)); value: page.vv.thrown[index] || 0 }
            }
        }
        Label {
            x: lastDice.visible ? lastDice.width + Math.round(24 * page.u) : 0
            width: parent.width - x; height: parent.height
            verticalAlignment: Text.AlignVCenter
            wrapMode: Text.Wrap; maximumLineCount: page.land ? 4 : 3; elide: Text.ElideRight
            font.pixelSize: Math.round((page.land ? Theme.small : Theme.body) * page.u)
            text: page.info >= 0 ? page.ruleOf(page.info) : page.vv.moves === 0 ? page.say(page.vv.text) + " Tap a field to read its rule." : page.say(page.vv.text)
        }
    }

    DicePad {
        app: page.app
        visible: page.padOn
        place: ({ x: page.padBox.x, y: page.padBox.y, w: page.padBox.w, h: page.padBox.h, r: 0 })
        count: 2
        roll: page.vv.dice === "tablet"
        onEntered: (d) => page.app.act({ roll: d })
        onRolled: page.app.act({ roll: [] })
    }

    // ---- The seats ----
    Repeater {
        id: repSeat; readonly property var items: page.seats
        model: items.length
        SeatBand {
            readonly property var modelData: repSeat.items[index]
            app: page.app
            readonly property int bw: Math.floor((page.width - 3 * page.gap) / 2)
            place: page.land ? { x: page.side.x, y: page.bandsY + index * (page.bandH + page.gap), w: page.side.w, h: page.bandH, r: 0 }
                 : { x: page.gap + (index % 2) * (bw + page.gap), y: page.bandsY + Math.floor(index / 2) * (page.bandH + page.gap), w: bw, h: page.bandH, r: 0 }
            seat: modelData.colour
            name: Theme.seatName(modelData.colour) + (page.duo && page.duo.side === index ? " · you" : "") + (modelData.tablet ? " · tablet" : "")
            score: modelData.place > 0 ? "Place " + modelData.place : modelData.at === 0 ? "Start" : "Field " + modelData.at
            current: !page.vv.over && page.vv.turn === index
            line: modelData.held ? (modelData.at === 31 ? "Waits in the well." : "Waits in the prison.")
                : modelData.miss ? "Misses the next turn at the inn."
                : modelData.place === 1 ? "Home first." : modelData.place > 0 && modelData.at === 63 ? "Home."
                // The last racer takes the last place where it stands.
                : modelData.place > 0 ? "Last, on " + (modelData.at === 0 ? "the start." : "field " + modelData.at + ".") : ""
        }
    }

    // ---- Waiting for the first view ----
    Label {
        visible: !page.ready && !page.lk
        x: page.gap * 2; y: bar.height + page.gap * 2; width: page.width - 4 * page.gap
        wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * page.u)
        text: "Tap New to set up a game: two to six geese, people or the tablet."
    }

    EndCard {
        app: page.app; area: board
        readonly property bool on: page.ready && page.vv.over && !page.duo
        // One person against the tablet: that person's win or loss; else a goose wins.
        readonly property var people: page.seats.map((s, i) => i).filter(i => !page.seats[i].tablet)
        readonly property bool alone: people.length === 1
        readonly property int first: on ? page.vv.won : -1
        result: !on ? "" : alone ? (first === people[0] ? "win" : "loss") : "win"
        winWord: on && !alone ? page.seatName(first) + " wins" : "You win"
        lossWord: on ? page.seatName(first) + " wins" : "You lose"
        text: !on ? "" : page.vv.rank.filter(s => !!page.seats[s]).map((s, i) => (i + 1) + ". " + page.seatName(s) + ": "
            + (page.seats[s].at === 0 ? "at the start" : "field " + page.seats[s].at)).join("\n")
        onAgain: page.app.newGame({ players: page.seats.map(s => ({ side: s.side, colour: s.colour, tablet: s.tablet, level: s.level })),
            dice: page.vv.dice, finish: page.vv.finish })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk; area: board }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Goose race"; onNewGame: setup.openNew() }

    // ---- New game: the seats say who plays (shell/WhoSheet.qml with cards off), then the dice and the end. ----
    // A seat is "A person", "The tablet" (it only throws) or for the second of two seats "The other tablet": then
    // the game goes to the other tablet through the lobby (or with a code) and the tablet throws the dice there.
    WhoSheet {
        id: setup
        app: page.app; game: "goose"; lk: page.lk
        cards: false
        seatWay: seatList.length === 2 && seatList[1].remote ? "tablets" : "two"
        linkOpts: ({ mode: "linked" })
        onStart: (way) => page.app.newGame({ players: seatList.map((p, i) => ({ side: sides[i % 4], colour: p.colour, tablet: p.tablet, level: p.tablet ? 1 : 0 })),
            dice: dice.value, finish: seatList.length > 2 ? finish.value : "first" })
        readonly property var sides: ["near", "left", "far", "right"]
        property var seatList: []
        readonly property bool linked: seatWay === "tablets"
        function fill(w) {
            const cur = page.ready && !page.duo ? page.seats.map(s => ({ colour: s.colour, tablet: s.tablet })) : []
            let ps = cur.length >= 2 && w !== "tablets" ? cur : [{ colour: 0, tablet: false }, { colour: 1, tablet: w !== "two" }]
            ps.forEach(p => p.remote = false)
            if (w === "tablets") { ps = ps.slice(0, 2); ps[1].remote = true; ps[1].tablet = false }
            seatList = ps
            if (page.ready && !page.duo) { dice.value = page.vv.dice; finish.value = page.vv.finish }
        }
        property bool filled: false
        function openNew() { fill(page.lk ? "tablets" : ""); filled = true; open() }
        onOpening: (w) => { if (!filled) fill(w); filled = false }
        function setCount(n) {
            const ps = seatList.slice(0, n).map(p => Object.assign({}, p))
            while (ps.length < n) ps.push({ colour: freeColour(ps, -1, 5), tablet: false, remote: false })
            if (n > 2) ps.forEach(p => { if (p.remote) { p.remote = false; p.tablet = true } })
            seatList = ps
        }
        function freeColour(list, skip, from) {
            for (let k = 1; k <= 6; k++) {
                const c = (from + k) % 6
                if (!list.some((p, i) => i !== skip && p.colour === c)) return c
            }
            return from
        }
        // A tap on a seat's who: A person, the tablet, the other tablet (second of two seats), again.
        function change(i, what) {
            const ps = seatList.map(p => Object.assign({}, p)), p = ps[i]
            if (what === "colour") p.colour = freeColour(ps, i, p.colour)
            else if (p.remote) { p.remote = false; p.tablet = false }
            else if (!p.tablet) p.tablet = true
            else if (i === 1 && ps.length === 2) { p.remote = true; p.tablet = false }
            else p.tablet = false
            if (p.remote) ps[0].tablet = false
            seatList = ps
        }
        // The shared seat words (shell/TableSetup.qml): A person, The tablet, The other tablet, This tablet.
        function whoText(i, p) {
            if (linked && i === 0) return "This tablet"
            if (p.remote) return "The other tablet"
            return p.tablet ? "The tablet" : "A person"
        }
        Choice {
            width: parent.width; u: page.u; title: "Geese"
            value: setup.seatList.length
            options: [2, 3, 4, 5, 6].map(n => [n, String(n)])
            onValueChanged: if (value !== setup.seatList.length) setup.setCount(value)
        }
        Column {
            width: parent.width; spacing: Math.round(14 * page.u)
            Repeater {
                id: repWho; readonly property var items: setup.seatList
                model: items.length
                Row {
                    readonly property var modelData: repWho.items[index]
                    spacing: Math.round(14 * page.u)
                    Rectangle {
                        width: Math.round(400 * page.u); height: Math.round(Theme.touch * page.u)
                        radius: Math.round(10 * page.u); antialiasing: true
                        border.width: Theme.line * 2 - 1; border.color: Theme.ink
                        color: colTap.pressed ? Theme.pressed : Theme.paper
                        Piece {
                            x: Math.round(10 * page.u); anchors.verticalCenter: parent.verticalCenter
                            size: Math.round(80 * page.u); seat: modelData.colour; pressed: colTap.pressed
                        }
                        Label {
                            x: Math.round(104 * page.u); anchors.verticalCenter: parent.verticalCenter
                            width: parent.width - x - Math.round(10 * page.u); elide: Text.ElideRight
                            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                            color: colTap.pressed ? Theme.paper : Theme.ink
                            text: Theme.seatColourNames[modelData.colour] + " " + Theme.seatSignNames[modelData.colour].toLowerCase()
                        }
                        MouseArea { id: colTap; anchors.fill: parent; onClicked: setup.change(index, "colour") }
                    }
                    Btn {
                        objectName: "who"; u: page.u; quiet: true; width: Math.round(520 * page.u)
                        enabled: !(setup.linked && index === 0)
                        text: setup.whoText(index, modelData); onClicked: setup.change(index, "who")
                    }
                }
            }
        }
        Choice {
            id: dice
            visible: !setup.linked
            width: parent.width; u: page.u; title: "Dice"; value: "real"
            options: [["real", "Real dice: tap the numbers"], ["tablet", "The tablet throws"]]
        }
        Choice {
            id: finish
            visible: setup.seatList.length > 2
            width: parent.width; u: page.u; title: "The game ends"; value: "first"
            options: [["first", "At the first goose home"], ["places", "When the places are clear"]]
        }
    }
}
