import QtQuick
import "../../shell"

// Sprouts. The drawing lies on a square pad on the grid of the view (grid × grid, 1000): one scale for both
// directions, so the drawing keeps its shape when the tablet turns; only the pad's size changes (upright the
// width of the page, on its side the height under the bar). The pen or a finger draws; the line shows at once
// (`live`). On lift the page sends the line in pieces, then {lift}; the helper (or the room on two tablets)
// judges it. A refused line goes from `live` (one repaint of the pad's top layer) and its sentence shows. A good
// line comes back as the view's pend: a hollow line with its new dot in the middle; a tap or a drag on the pad
// slides the dot along the line, Done sets it. The first piece of a stroke carries start: an unfinished line
// left before (a seat that went away mid-line on two tablets) goes.
// When the tablet finds no line (noRoom), the player draws one or taps "Call a draw". On two tablets the other
// player answers with "Agree" or "A line fits". One call a turn: after "A line fits" the caller draws a line, or
// taps "Show me a line"; then the other player draws the line for them (it counts as the caller's), or agrees.
// A dot's shape tells its free ends: an open ring has three; a ring with a third of a disc inside two; with two
// thirds one; a full disc none.
// The last new dot carries a second ring. The kept lines are ink: `ink` paints only the lines that came, each
// dot is its own small canvas and paints again only when its free ends change. No timer: nothing runs at rest.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool land: app.landscape
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk)
        && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === v.human - 1)
    readonly property bool pending: !!v && v.pend.length > 0
    readonly property bool canDraw: myTurn && !pending && post.idle && !v.called

    readonly property int margin: Math.round(30 * u)
    readonly property int toolsW: land ? Math.round(560 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(330 * u)
    // The pad: a square, as large as the page allows.
    readonly property int side: Math.max(100, Math.min(width - toolsW - 2 * margin, height - bar.height - toolsH - 2 * margin))
    readonly property int grid: v ? v.grid : 1000
    readonly property real s: side / grid                          // pixels a grid unit
    readonly property real dotR: Math.max(10, Math.round(17 * s))  // a dot's radius: 17 units (the judge's DotR is 14)
    readonly property real lineW: Math.max(3, Math.round(3 * s))   // a kept line: 3 units

    // A kept line or the hand's line: x, y pairs on the grid.
    function sx(x) { return x * s }
    function sy(y) { return y * s }
    function sideName(side) {
        if (!v) return ""
        if (duo) return side === duo.side ? "You" : duoThey
        if (v.mode === "tablet") return side === v.human - 1 ? "You" : "Tablet, " + Levels.seat(v.level, 3)
        return "Player " + (side + 1)
    }
    // The answer "A line fits" stays in the note; the bar then says what to do.
    readonly property string fitsNote: "The other player says a line fits."
    // The note as this tablet reads it. On two tablets the note is shared, but only the seat to act draws: a
    // refused line's sentence is for that seat alone (the other seat drew nothing: the caller who asked to see a
    // line, or the player who waits for a turn). The answer "A line fits" is the other seat's own.
    readonly property string myNote: !v ? "" : !duo || duo.mine ? v.note
        : v.note === fitsNote ? "You say a line fits." : ""
    // On two tablets the seat that called a draw or asked to see a line waits for the other's answer.
    readonly property bool callerWaits: !!v && !!duo && !duo.mine && !v.over && (v.called || v.show)
    function ownLine() {
        if (!v) return ""
        if (myNote !== "" && v.note !== fitsNote) return myNote
        if (v.called) return duo && duo.mine ? "The other player calls a draw: agree, or say a line fits."
            : "You called a draw: wait for the answer."
        if (v.show && !(duo && duo.mine)) return "You asked to see a line: wait for it."
        if (pending) return "Slide the new dot along the line, then tap Done."
        if (v.show) return "Draw a line for the other player, or agree to a draw."
        if (v.fits) return "No second call: draw a line, or tap Show me a line."
        if (v.canCall) return "The tablet finds no line: draw one if you see it, or call a draw."
        return "Draw a line from a dot to a dot."
    }

    // The new dot: hk while the finger slides it (a vertex of pend), else where the view has it.
    property int hk: -1
    readonly property string pendSig: v && pending ? v.pend.length + ":" + v.pend.slice(0, 4).join(",") + ":" + v.pend.slice(-2).join(",") : ""
    onPendSigChanged: hk = -1
    readonly property int kNow: !pending ? -1 : hk >= 0 ? hk : v.k
    function nearestSpot(gx, gy) {
        let best = -1, bd = 1e18
        for (const k of v.spots) {
            const dx = v.pend[2 * k] - gx, dy = v.pend[2 * k + 1] - gy, d = dx * dx + dy * dy
            if (d < bd) { bd = d; best = k }
        }
        return best
    }
    function done() {
        if (!pending || kNow < 0) return
        app.act({ done: [v.pend[2 * kNow], v.pend[2 * kNow + 1]] })
    }

    // The post: the hand's line goes out in pieces of at most 40 points, then {lift}. On one tablet each action
    // answers with a view at once, in order. On two tablets the room takes one action at a time: the next waits
    // until the room has the last one (a view without the pending link whose mark differs, as shell/PenPost.qml).
    QtObject {
        id: post
        property var queue: []
        property int waiting: 0
        property bool inflight: false
        property bool sawPending: false
        property string markAtSend: ""
        readonly property bool idle: waiting === 0 && !inflight
        function mark() { return page.v ? page.v.drawn + "/" + page.v.lines.length + "/" + page.v.pend.length + "/" + page.v.note : "" }
        function send(list) { queue = queue.concat(list); waiting = queue.length; pump() }
        function drop() { queue = []; waiting = 0; inflight = false }
        function pump() {
            if (!page.app.view) return
            if (!page.lk) {
                const q = queue
                queue = []; waiting = 0; inflight = false
                for (const a of q) page.app.act(a)
                return
            }
            if (inflight || queue.length === 0 || page.lk.pending || page.lk.state !== "play") return
            const a = queue.shift()
            waiting = queue.length
            inflight = true; sawPending = false; markAtSend = mark()
            page.app.act(a)
        }
        function tick() {
            const lk = page.lk
            if (lk && lk.state === "ended") { drop(); return }
            if (inflight) {
                if (!lk) inflight = false
                else if (lk.pending) sawPending = true
                else if (sawPending || mark() !== markAtSend) inflight = false
            }
            pump()
        }
    }
    // The hand's line leaves `live` once the view has judged it: no piece on its way and no draft in the view.
    function settle() {
        if (!pen.pressed && live.dirty && post.idle && (!v || v.drawn === 0)) live.wipeNow()
    }
    Connections { target: page.app; function onViewChanged() { post.tick(); page.settle() } }

    Bar {
        id: bar
        app: page.app; title: "Sprouts"; width: parent.width
        // The caller who waits on a call or an ask reads one sentence with one wait: their own line stands in for
        // the duo's "Their turn. Wait a moment." (with a code), which would say the same wait twice.
        status: page.duo ? (card.note !== "" ? card.note
                : page.callerWaits && !duoEnd.ended ? page.ownLine()
                : duoEnd.bar(page.ownLine(), page.duo.mine || page.v.called || page.v.show))
            : page.lk ? card.note : !page.v ? "" : page.v.note !== "" ? page.v.note : page.v.status
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Rectangle {
        id: pad
        objectName: "pad"
        width: page.side; height: page.side
        x: page.land ? page.margin : Math.round((page.width - width) / 2)
        y: bar.height + page.margin
        color: Theme.paper
        border.width: Theme.line; border.color: page.myTurn ? Theme.ink : Theme.grey2

        // The kept lines. Each view is a new object: the look names the lines by their count and the ends of
        // the last one, so a new line paints that line only; fewer or other lines (undo, a new game) or a new
        // size paint all again.
        Canvas {
            id: ink
            objectName: "ink"
            anchors.fill: parent
            property int paints: 0
            property int done: 0
            property var sigs: []
            property string drawnFrame: ""
            readonly property var lines: page.v ? page.v.lines : []
            function sig(p) { return p.length + ":" + p.slice(0, 2).join(",") + ":" + p.slice(-2).join(",") }
            readonly property string frame: width + "x" + height + (Theme.on ? " colour" : " grey")
            readonly property string look: frame + " " + lines.length + " " + (lines.length ? sig(lines[lines.length - 1]) : "")
            onLookChanged: requestPaint()
            onPaint: {
                paints++
                const c = getContext("2d")
                let keep = frame === drawnFrame && done <= lines.length
                for (let i = 0; keep && i < done; i++) keep = sigs[i] === sig(lines[i])
                if (!keep) { c.reset(); done = 0; sigs = []; drawnFrame = frame }
                c.lineCap = "round"; c.lineJoin = "round"
                c.strokeStyle = Theme.ink; c.lineWidth = page.lineW
                const ss = sigs.slice()
                for (let i = done; i < lines.length; i++) {
                    const p = lines[i]
                    c.beginPath(); c.moveTo(page.sx(p[0]), page.sy(p[1]))
                    for (let j = 2; j + 1 < p.length; j += 2) c.lineTo(page.sx(p[j]), page.sy(p[j + 1]))
                    c.stroke()
                    ss.push(sig(p))
                }
                sigs = ss; done = lines.length
            }
        }

        // The judged line that waits for its new dot: a hollow line (wide ink, paper inside); with colour its
        // rim is the select colour.
        Canvas {
            id: pendLine
            objectName: "pendLine"
            anchors.fill: parent
            property int paints: 0
            readonly property string look: page.width + "x" + page.height + " " + page.side + (Theme.on ? " colour " : " grey ") + page.pendSig
            onLookChanged: requestPaint()
            onPaint: {
                paints++
                const c = getContext("2d")
                c.reset()
                if (!page.pending) return
                const p = page.v.pend
                c.lineCap = "round"; c.lineJoin = "round"
                for (const [w, col] of [[page.lineW * 3, Theme.on ? Theme.select : Theme.ink], [page.lineW, Theme.paper]]) {
                    c.strokeStyle = col; c.lineWidth = w
                    c.beginPath(); c.moveTo(page.sx(p[0]), page.sy(p[1]))
                    for (let j = 2; j + 1 < p.length; j += 2) c.lineTo(page.sx(p[j]), page.sy(p[j + 1]))
                    c.stroke()
                }
            }
        }

        // The dots. The model is their count: a new line adds one delegate; the others stay and paint again only
        // when their free ends or the last mark change.
        Repeater {
            id: dotRow
            model: page.v ? page.v.pts.length / 3 : 0
            Dot {
                objectName: "dot"
                readonly property int gx: page.v ? page.v.pts[3 * index] : 0
                readonly property int gy: page.v ? page.v.pts[3 * index + 1] : 0
                free: page.v ? page.v.pts[3 * index + 2] : 0
                last: !!page.v && page.v.last === index
                x: Math.round(page.sx(gx) - width / 2); y: Math.round(page.sy(gy) - height / 2)
            }
        }

        // The new dot on the judged line, with a wide ring as the place to drag.
        Dot {
            id: handle
            objectName: "newDot"
            visible: page.pending && page.kNow >= 0
            free: 1; last: true
            readonly property int gx: visible ? page.v.pend[2 * page.kNow] : 0
            readonly property int gy: visible ? page.v.pend[2 * page.kNow + 1] : 0
            x: Math.round(page.sx(gx) - width / 2); y: Math.round(page.sy(gy) - height / 2)
        }

        // The hand's line while it is drawn and on its way.
        Canvas {
            id: live
            objectName: "live"
            anchors.fill: parent
            property var segs: []
            property bool wipe: false
            property bool dirty: false
            property int paints: 0
            function wipeNow() { segs = []; wipe = true; dirty = false; requestPaint() }
            onPaint: {
                paints++
                const c = getContext("2d")
                if (wipe) { c.reset(); wipe = false }
                c.lineCap = "round"; c.strokeStyle = Theme.ink; c.lineWidth = page.lineW
                for (const g of segs) {
                    c.beginPath(); c.moveTo(page.sx(g[0]), page.sy(g[1])); c.lineTo(page.sx(g[2]), page.sy(g[3])); c.stroke()
                }
                segs = []
            }
        }

        // The pen: grid points at least minStep apart (Manhattan), at most maxRaw of them.
        MouseArea {
            id: pen
            anchors.fill: parent
            enabled: page.canDraw
            preventStealing: true
            readonly property int minStep: 4
            readonly property int maxRaw: 3000
            readonly property int maxPiece: 40
            property var raw: []
            property int lx: 0
            property int ly: 0
            function gx(x) { return Math.max(0, Math.min(page.grid - 1, Math.round(x / page.s))) }
            function gy(y) { return Math.max(0, Math.min(page.grid - 1, Math.round(y / page.s))) }
            function add(x, y) {
                if (raw.length >= 2 * maxRaw) return
                live.segs.push([lx, ly, x, y]); live.requestPaint()
                lx = x; ly = y
                raw.push(x, y)
            }
            onPressed: (m) => {
                lx = gx(m.x); ly = gy(m.y)
                raw = [lx, ly]
                live.dirty = true
                live.segs.push([lx, ly, lx, ly]); live.requestPaint()
            }
            onPositionChanged: (m) => {
                const x = gx(m.x), y = gy(m.y)
                if (Math.abs(x - lx) + Math.abs(y - ly) >= minStep) add(x, y)
            }
            onReleased: (m) => {
                const x = gx(m.x), y = gy(m.y)
                if (x !== lx || y !== ly) add(x, y)
                page.sendLine(raw)
                raw = []
            }
            onCanceled: { page.sendLine(raw); raw = [] }
        }

        // The new dot slides: a tap or a drag on the pad puts it on the nearest place of the judged line.
        MouseArea {
            id: slide
            anchors.fill: parent
            enabled: page.myTurn && page.pending
            preventStealing: true
            function move(m) { const k = page.nearestSpot(m.x / page.s, m.y / page.s); if (k >= 0) page.hk = k }
            onPressed: (m) => move(m)
            onPositionChanged: (m) => move(m)
        }
    }
    function sendLine(raw) {
        if (raw.length < 2) { live.wipeNow(); return }
        const list = []
        for (let i = 0; i < raw.length; i += 2 * pen.maxPiece) list.push({ pen: raw.slice(i, i + 2 * pen.maxPiece) })
        list[0].start = true
        list.push({ lift: true })
        post.send(list)
    }

    // A dot: its ring, a pie of the line ends it has (a third each), and a second ring for the last new dot.
    component Dot: Canvas {
        property int free: 3
        property bool last: false
        property int paints: 0
        readonly property real r: page.dotR
        readonly property real ring: Math.max(3, Math.round(r / 5))
        width: Math.ceil(2 * (r + 2 * ring + 2)); height: width
        antialiasing: true
        property string look: width + " " + free + " " + last + (Theme.on ? " colour" : " grey")
        onLookChanged: requestPaint()
        onPaint: {
            paints++
            const c = getContext("2d")
            c.reset()
            const m = width / 2
            const used = 3 - Math.max(0, Math.min(3, free))
            if (used === 3) {
                // No free end: a full disc.
                c.fillStyle = Theme.ink
                c.beginPath(); c.arc(m, m, r, 0, 2 * Math.PI); c.fill()
            } else {
                // A ring, a gap of paper, and inside it a third of a disc for each line end.
                c.fillStyle = Theme.paper
                c.beginPath(); c.arc(m, m, r, 0, 2 * Math.PI); c.fill()
                c.strokeStyle = Theme.ink; c.lineWidth = ring
                c.beginPath(); c.arc(m, m, r - ring / 2, 0, 2 * Math.PI); c.stroke()
                if (used > 0) {
                    c.fillStyle = Theme.ink
                    c.beginPath(); c.moveTo(m, m)
                    c.arc(m, m, r - 1.8 * ring, -Math.PI / 2, -Math.PI / 2 + used * 2 * Math.PI / 3)
                    c.closePath(); c.fill()
                }
            }
            if (last) {
                c.strokeStyle = Theme.on ? Theme.lastMark : Theme.ink; c.lineWidth = Math.max(2, Math.round(ring / 2))
                c.beginPath(); c.arc(m, m, r + ring + 1, 0, 2 * Math.PI); c.stroke()
            }
        }
    }

    // The two sides, the one to draw bold and underlined; the refused line's sentence; then the buttons.
    Column {
        x: page.land ? pad.x + pad.width + page.margin : Math.round(40 * page.u)
        y: page.land ? bar.height + page.margin : pad.y + pad.height + page.margin
        width: page.land ? page.width - x - page.margin : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Flow {
            width: parent.width
            spacing: Math.round(40 * page.u)
            Repeater {
                model: [0, 1]
                Column {
                    Label { font.pixelSize: Math.round(Theme.body * page.u); font.bold: !!page.v && page.v.turn === modelData; text: page.sideName(modelData) }
                    Rectangle { width: parent.width; height: Math.round(5 * page.u); color: Theme.ink; visible: !!page.v && page.v.turn === modelData }
                }
            }
        }
        Label {
            objectName: "count"
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.small * page.u)
            readonly property string drawn: !page.v ? "" : page.v.lines.length === 1 ? "1 line drawn" : page.v.lines.length + " lines drawn"
            text: !page.v ? "" : page.v.over ? drawn + "."
                : drawn + ", at most " + page.v.left + " to go." + (page.v.tight || page.v.noRoom ? " Lines may come closer now." : "")
        }
        Label {
            objectName: "note"
            width: parent.width; wrapMode: Text.Wrap; visible: text !== ""
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            color: Theme.on ? Theme.bad : Theme.ink
            // On two tablets the note is shared: each seat reads it as true for itself (myNote).
            text: page.myNote
        }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; strong: true; text: "Done"; visible: page.pending; enabled: page.myTurn; onClicked: page.done() }
            Btn { u: page.u; objectName: "callDraw"; text: "Call a draw"; visible: !!page.v && page.v.canCall && page.myTurn
                  enabled: post.idle && !pen.pressed; onClicked: page.app.act({ draw: true }) }
            Btn { u: page.u; objectName: "showMe"; text: "Show me a line"
                  visible: !!page.v && page.v.fits && !page.v.show && !page.pending && page.myTurn
                  enabled: post.idle && !pen.pressed; onClicked: page.app.act({ show: true }) }
            Btn { u: page.u; objectName: "agree"; strong: true; text: "Agree"; visible: !!page.v && (page.v.called || page.v.show) && page.myTurn
                  enabled: post.idle && !pen.pressed; onClicked: page.app.act({ agree: true }) }
            Btn { u: page.u; objectName: "fits"; text: "A line fits"; visible: !!page.v && page.v.called && page.myTurn
                  enabled: post.idle && !pen.pressed; onClicked: page.app.act({ fits: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking && post.idle && !pen.pressed
                  onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
    }

    EndCard {
        app: page.app; area: pad
        result: !page.v || !page.v.over || page.duo ? "" : page.v.draw ? "draw"
            : page.v.mode === "two" || page.v.winner === page.v.human - 1 ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? "Player " + (page.v.winner + 1) + " wins" : "You win"
        lossWord: "The tablet wins"
        drawWord: "A draw"
        text: !page.v ? "" : page.v.draw ? page.v.status : "The last line wins: line " + page.v.lines.length + "."
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level, dots: page.v.dots })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk; area: pad }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Sprouts"; onNewGame: newSheet.open() }

    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "sprouts"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked", dots: dots.value })
        onStart: (way) => page.app.newGame({ mode: way, human: plays.value, level: lv.value, dots: dots.value })
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, "First"], [2, "Second"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
        Choice { id: dots; width: parent.width; u: page.u; title: "Dots"; value: page.v ? page.v.dots : 3; options: [[2, "2"], [3, "3"], [4, "4"], [5, "5"]] }
    }
}
