import QtQuick
import "../../shell"

// Star jumps: the old jumping race on a star of 121 holes or a square of 16 by 16 holes. The helper holds every
// rule (starjumps.go); the page draws the view and sends the taps. A tap on an own peg shows its reach: every hole
// a step or a chain of jumps can end in carries a ring; a tap on a ring moves the peg there. The way of each other
// side's last move is a thin line, with a small open circle where it began.
// The holes stand on a lattice: the view gives each hole's column in half steps and its row. The star's rows are
// √3/2 apart, the square's 1. The buttons stand in the top line, so the board gets the most height. Upright, the
// star's seats stand in the four empty corners beside its top and bottom points, each near its side's start; the
// square's seats stand under it in two columns. On its side, the board stands left and the seats and the line
// stand in a column on the right. A hole's distance: star 119 px upright, 97 on its side; square 98 and 90 (the
// square's 16 holes cannot get more on a side of 1620 px).
// Each hole is its own item: a move changes only the holes it touches and the line drawing. The camps are one
// drawing that changes only with the board, the size or the colour setting. Colour off: each camp is hatched,
// each peg carries its side's sign (shell/Piece.qml), a ring is a shape. Nothing moves by itself: no animation
// and no timer.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && app.view.places && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    // The view, or an empty one: a binding that runs while the view changes reads no field of null.
    readonly property var vv: v || ({ shape: "star", places: [], zones: [], pegs: [], players: [], last: [], rank: [], reach: {},
                                     turn: -1, lastBy: -1, moves: 0, over: false, text: "", finish: "first", canUndo: false })
    readonly property bool land: app.landscape
    readonly property bool ready: !!v && !!v.players && v.players.length >= 2
    readonly property var seats: ready ? v.players : []
    readonly property bool star: ready ? v.shape === "star" : true
    readonly property int gap: Math.round(20 * u)
    // The screen rests (shell/main.qml): marks draw in colour; while a finger is down they draw in black.
    readonly property bool calm: app.calm !== false
    // A person may move now: their turn on this tablet, nothing pending.
    readonly property bool myTurn: ready && !!v && !v.over && !app.busy && !(app.thinking && !lk) && (duo ? duo.mine && card.free : v.mine)

    // Three levels: the end card offers the next one (shell/Levels.qml).
    Component.onCompleted: Levels.top = Math.max(Levels.top, 3)
    PointHandler { onActiveChanged: if (active) card.wake() }

    function seatName(i) { return seats[i] ? Theme.seatName(seats[i].colour) : "?" }
    // The helper writes {0}, {1} … for the sides; the screen puts in the colour (with colour off the sign).
    function say(t) { return String(t || "").replace(/\{(\d)\}/g, (m, i) => seatName(+i)) }
    readonly property var zoneNames: star ? ["the bottom point", "the lower left point", "the upper left point", "the top point",
                                             "the upper right point", "the lower right point"]
                                          : ["the bottom left corner", "the top left corner", "the top right corner", "the bottom right corner"]
    function zone(z) { return String(zoneNames[z] || "") }
    function pegsHome(s) {
        if (!ready) return 0
        let n = 0
        for (let h = 0; h < vv.pegs.length; h++) if (vv.pegs[h] === s && vv.zones[h] === seats[s].goal) n++
        return n
    }
    readonly property int perSide: star ? 10 : seats.length === 2 ? 19 : 13

    // ---- The taps ----
    property int pick: -1                       // the peg the person chose; checked against the view
    readonly property var reach: ready && v.reach ? v.reach : ({})
    readonly property int chosen: myTurn && pick >= 0 && !!reach[pick] ? pick : -1
    readonly property var targets: chosen >= 0 ? reach[chosen] : []
    readonly property int moveCount: vv.moves
    onMoveCountChanged: pick = -1
    function tap(h) {
        if (!ready || h < 0) return
        if (!myTurn) {
            if (!vv.over && !app.thinking) app.notice(duo ? "Wait for the other tablet." : "Wait for the tablet.")
            return
        }
        if (chosen >= 0 && targets.indexOf(h) >= 0) { app.act({ move: [chosen, h] }); pick = -1; return }
        if (vv.pegs[h] === vv.turn) {
            if (h === chosen) { pick = -1; return }
            if (!reach[h]) { app.notice("This peg cannot move now."); return }
            pick = h
            return
        }
        app.notice(chosen >= 0 ? "This peg cannot end there: tap a ring." : "Tap one of your pegs first.")
    }

    Bar {
        id: bar
        app: page.app; title: "Star jumps"; width: parent.width
        status: page.duo && page.v ? (card.note !== "" ? card.note : duoEnd.bar(page.say(page.vv.text))) : page.lk ? card.note : page.ready ? page.say(page.vv.text) : ""
        Btn { u: page.u; quiet: true; visible: page.ready && !page.duo; text: "Undo"; enabled: page.ready && page.vv.canUndo && !page.app.thinking && !page.app.busy; onClicked: { page.pick = -1; page.app.act({ undo: true }) } }
        Btn { u: page.u; quiet: true; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: setup.openNew() }
    }

    // ---- Geometry ----
    readonly property real k: star ? Math.sqrt(3) / 2 : 1     // the rows' distance in holes
    readonly property int cols: star ? 13 : 16                 // the board's width in holes
    readonly property real rowsH: star ? 16 * k + 1 : 16       // its height in holes
    // A seat band: two lines of words in the star's corners and the column on the side, one under the square.
    readonly property int bandH: Math.round((land || corners ? 150 : 112) * u)
    // Upright, the star's seats stand in its corners: no row of bands under it.
    readonly property bool corners: !land && star
    readonly property int bandRows: land ? seats.length : corners ? 0 : Math.ceil(Math.max(2, seats.length) / 2)
    readonly property int sideW: Math.round(660 * u)
    readonly property int ctlH: Math.round(190 * u)
    readonly property int top0: bar.height + gap
    readonly property var room: land ? { w: width - sideW - 3 * gap, h: height - top0 - gap }
                                     : { w: width - 2 * gap, h: height - top0 - bandRows * (bandH + gap) - ctlH - 2 * gap }
    // pitch: the distance of two neighbouring holes.
    readonly property real pitch: Math.max(20, Math.min(room.w / cols, room.h / rowsH, 150 * u))

    Item {
        id: board
        visible: page.ready
        width: Math.round(page.cols * page.pitch); height: Math.round(page.rowsH * page.pitch)
        x: page.land ? page.gap + Math.round((page.room.w - width) / 2) : Math.round((page.width - width) / 2)
        y: page.top0 + Math.round((page.room.h - height) / 2)
        readonly property real p: page.pitch
        readonly property var places: page.ready ? page.vv.places : []
        function cx(h) { return (places[h][0] / 2 + 0.5) * p }
        function cy(h) { return (places[h][1] * page.k + 0.5) * p }
        // The hole under a point, or -1.
        function holeAt(x, y) {
            let best = -1, bd = 0.3 * p * p
            for (let h = 0; h < places.length; h++) {
                const dx = cx(h) - x, dy = cy(h) - y, d = dx * dx + dy * dy
                if (d < bd) { bd = d; best = h }
            }
            return best
        }

        // The lattice and the camps: one drawing per board, size and colour setting. Each camp hole is a cell of
        // the lattice (a hexagon on the star, a square on the square); a start camp is filled in its side's
        // light colour, with colour off hatched; every camp has an ink rim.
        Canvas {
            id: camps
            anchors.fill: parent
            readonly property var owner: page.ready ? page.seats.map(s => s.start) : []
            readonly property string look: (page.ready ? page.vv.shape + page.seats.map(s => s.start + ":" + s.colour).join(",") : "")
                + " " + Theme.on + " " + width + "x" + height
            onLookChanged: requestPaint()
            onPaint: {
                const c = getContext("2d")
                c.reset()
                if (!page.ready) return
                const P = board.places, Z = page.vv.zones, p = board.p, n = P.length
                const at = {}
                for (let h = 0; h < n; h++) at[P[h][0] + "," + P[h][1]] = h
                const nb = (h, dx, dy) => { const j = at[(P[h][0] + dx) + "," + (P[h][1] + dy)]; return j === undefined ? -1 : j }
                // The lattice lines, thin, each once.
                const dirs = page.star ? [[2, 0], [1, 1], [-1, 1]] : [[2, 0], [0, 1], [2, 1], [-2, 1]]
                c.strokeStyle = Theme.grey2; c.lineWidth = Math.max(1, Math.round(2 * page.u))
                c.beginPath()
                for (let h = 0; h < n; h++) for (const d of dirs) {
                    const j = nb(h, d[0], d[1])
                    if (j >= 0) { c.moveTo(board.cx(h), board.cy(h)); c.lineTo(board.cx(j), board.cy(j)) }
                }
                c.stroke()
                // The cell of a hole: its corners, and per edge the neighbour across it.
                const corners = (h) => {
                    const x = board.cx(h), y = board.cy(h), out = []
                    if (page.star) {
                        const R = p / Math.sqrt(3)
                        for (let i = 0; i < 6; i++) { const a = -Math.PI / 2 + i * Math.PI / 3; out.push([x + R * Math.cos(a), y + R * Math.sin(a)]) }
                    } else {
                        out.push([x - p / 2, y - p / 2], [x + p / 2, y - p / 2], [x + p / 2, y + p / 2], [x - p / 2, y + p / 2])
                    }
                    return out
                }
                // Edge i runs from corner i to corner i+1; across it lies this neighbour.
                const across = page.star ? [[1, -1], [2, 0], [1, 1], [-1, 1], [-2, 0], [-1, -1]] : [[0, -1], [2, 0], [0, 1], [-2, 0]]
                for (let h = 0; h < n; h++) {
                    const z = Z[h]
                    if (z < 0) continue
                    const s = owner.indexOf(z), cs = corners(h)
                    c.beginPath(); c.moveTo(cs[0][0], cs[0][1])
                    for (let i = 1; i < cs.length; i++) c.lineTo(cs[i][0], cs[i][1])
                    c.closePath()
                    if (s >= 0) {
                        c.fillStyle = Theme.seatFill(page.seats[s].colour); c.fill()
                        if (!Theme.on) { // the hatch: thin slanted lines inside the cell
                            c.save(); c.clip()
                            c.strokeStyle = Theme.grey2; c.lineWidth = Math.max(1, Math.round(2 * page.u))
                            c.beginPath()
                            const x0 = board.cx(h) - p, y0 = board.cy(h) - p
                            for (let t = 0; t < 2 * p; t += p / 4) { c.moveTo(x0 + t, y0); c.lineTo(x0, y0 + t); c.moveTo(x0 + t, y0 + 2 * p); c.lineTo(x0 + 2 * p, y0 + t) }
                            c.stroke(); c.restore()
                        }
                    }
                }
                // The rim of each camp: the cell edges with no hole of the same camp across.
                c.strokeStyle = Theme.ink; c.lineWidth = Math.max(3, Math.round(5 * page.u)); c.lineCap = "round"
                c.beginPath()
                for (let h = 0; h < n; h++) {
                    const z = Z[h]
                    if (z < 0) continue
                    const cs = corners(h)
                    for (let i = 0; i < cs.length; i++) {
                        const j = nb(h, across[i][0], across[i][1])
                        if (j >= 0 && Z[j] === z) continue
                        const a = cs[i], b = cs[(i + 1) % cs.length]
                        c.moveTo(a[0], a[1]); c.lineTo(b[0], b[1])
                    }
                }
                c.stroke()
            }
        }

        // The last move of each other side: a thin line along its way, a small open circle where it began. The
        // side that moved last has the heavier line.
        Canvas {
            id: ways
            anchors.fill: parent
            z: 2
            readonly property var lines: !page.ready ? [] : page.vv.last.map((w, s) => ({ s: s, w: w }))
                .filter(o => o.w.length >= 2 && (page.vv.over || o.s !== page.vv.turn))
            readonly property string look: JSON.stringify(lines.map(o => [o.s === page.vv.lastBy].concat(o.w))) + " " + width + "x" + height
            onLookChanged: requestPaint()
            onPaint: {
                const c = getContext("2d")
                c.reset()
                c.strokeStyle = Theme.ink; c.lineCap = "round"; c.lineJoin = "round"
                for (const o of lines) {
                    c.lineWidth = Math.max(2, Math.round((o.s === page.vv.lastBy ? 7 : 4) * page.u))
                    c.beginPath()
                    c.moveTo(board.cx(o.w[0]), board.cy(o.w[0]))
                    for (let i = 1; i < o.w.length; i++) c.lineTo(board.cx(o.w[i]), board.cy(o.w[i]))
                    c.stroke()
                    c.beginPath(); c.arc(board.cx(o.w[0]), board.cy(o.w[0]), board.p * 0.2, 0, 2 * Math.PI); c.stroke()
                }
            }
        }

        // The holes, each with its peg and its marks.
        Repeater {
            model: page.ready ? board.places.length : 0
            Item {
                id: hole
                readonly property int peg: page.vv.pegs[index] ?? -1
                readonly property bool aim: page.targets.indexOf(index) >= 0
                readonly property bool mine: page.chosen === index
                readonly property bool down: tap.pressed && tap.downHole === index
                readonly property bool can: page.myTurn && page.chosen < 0 && peg === page.vv.turn && !!page.reach[index]
                x: Math.round(board.cx(index) - board.p / 2); y: Math.round(board.cy(index) - board.p / 2)
                width: Math.round(board.p); height: width
                z: 3
                Rectangle { // the empty hole
                    visible: hole.peg < 0
                    anchors.centerIn: parent
                    width: Math.round(board.p * 0.3); height: width; radius: width / 2; antialiasing: true
                    color: Theme.paper; border.width: Math.max(2, Math.round(3 * page.u)); border.color: Theme.ink
                }
                Rectangle { // a hole the chosen peg can reach: a ring round it (pressed: black)
                    visible: hole.aim
                    anchors.centerIn: parent
                    width: Math.round(board.p * 0.76); height: width; radius: width / 2; antialiasing: true
                    color: "transparent"
                    border.width: Math.max(5, Math.round(board.p * 0.09)); border.color: hole.down || !page.calm ? Theme.pressed : Theme.target
                }
                Piece {
                    visible: hole.peg >= 0
                    anchors.centerIn: parent
                    size: Math.round(board.p * 0.84)
                    seat: hole.peg >= 0 && page.seats[hole.peg] ? page.seats[hole.peg].colour : 0
                    marked: hole.can
                    pressed: hole.down && hole.peg === page.vv.turn && page.myTurn
                    calm: page.calm
                }
                Rectangle { // the chosen peg: a heavy square frame
                    visible: hole.mine
                    anchors.centerIn: parent
                    width: Math.round(board.p * 0.98); height: width; radius: Math.round(width * 0.16); antialiasing: true
                    color: "transparent"
                    border.width: Math.max(5, Math.round(board.p * 0.08)); border.color: Theme.select
                }
            }
        }
        MouseArea {
            id: tap
            anchors.fill: parent
            z: 4
            enabled: page.myTurn
            property int downHole: -1
            onPressed: (m) => downHole = board.holeAt(m.x, m.y)
            onReleased: (m) => { const h = board.holeAt(m.x, m.y); if (h >= 0 && h === downHole) page.tap(h); downHole = -1 }
            onCanceled: downHole = -1
        }
    }

    // ---- The seats ----
    readonly property var side: ({ x: width - sideW - gap, y: top0, w: sideW })
    readonly property int bandsY: land ? side.y : board.y + board.height + gap
    // A star corner: its slot per start point (the top point and the upper left share the top left corner, …),
    // slot 0 the outer band, 1 the inner. The corner is free beside the point: 4.5 holes wide, 3.39 rows high.
    readonly property var cornerOf: [[3, 0], [2, 1], [0, 1], [0, 0], [1, 1], [3, 1]] // [corner, slot] per start; corner: 0 TL, 1 TR, 2 BL, 3 BR
    function cornerPlace(start) {
        const c = cornerOf[start] || [0, 0], p = board.p
        const w = Math.floor(board.x + 4.5 * p - 2 * gap), hh = Math.floor((4 * k + 0.5) * p - p / Math.sqrt(3)) - gap
        const left = c[0] === 0 || c[0] === 2, top = c[0] < 2
        const outer = c[1] === 0
        const y0 = top ? board.y : board.y + board.height - hh
        const y = (top === outer) ? y0 : y0 + hh - bandH
        return { x: left ? gap : width - gap - w, y: y, w: w, h: bandH, r: 0 }
    }
    Repeater {
        id: repSeat; readonly property var items: page.seats
        model: items.length
        SeatBand {
            readonly property var modelData: repSeat.items[index]
            app: page.app
            readonly property int col: index % 2
            readonly property int row: Math.floor(index / 2)
            readonly property int bw: Math.floor((page.width - 3 * page.gap) / 2)
            place: page.land ? { x: page.side.x, y: page.bandsY + index * (page.bandH + page.gap), w: page.side.w, h: page.bandH, r: 0 }
                 : page.corners ? page.cornerPlace(modelData.start)
                 : { x: page.gap + col * (bw + page.gap), y: page.bandsY + row * (page.bandH + page.gap), w: bw, h: page.bandH, r: 0 }
            seat: modelData.colour
            // Six bands are too narrow for the place; the end card gives the places.
            name: Theme.seatName(modelData.colour) + (page.duo && page.duo.side === index ? " · you" : "") + (modelData.place > 0 && page.seats.length < 6 ? " · place " + modelData.place : "")
            score: page.pegsHome(index) + "/" + page.perSide
            current: !!page.v && !page.vv.over && page.vv.turn === index
            // The start shows by the camp's colour; the line says who moves the side and its goal.
            line: (modelData.tablet ? "The tablet, " + Levels.seat(modelData.level, 3) + ". " : "")
                + (modelData.home ? "Home in " : "To ") + page.zone(modelData.goal) + "."
        }
    }

    // ---- The line and the buttons ----
    Column {
        visible: page.ready
        x: page.land ? page.side.x : page.gap
        y: page.land ? page.bandsY + page.bandRows * (page.bandH + page.gap) : page.height - page.ctlH - page.gap
        width: page.land ? page.side.w : page.width - 2 * page.gap
        spacing: Math.round(18 * page.u)
        Label {
            width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: page.myTurn
            text: !page.ready ? "" : page.chosen >= 0 ? page.seatName(page.vv.turn) + ": tap a ring to move there, or the peg again to put it back."
                : page.say(page.vv.text)
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.small * page.u)
            text: "A ring round a peg: it may move. A thin line: the last move of a side, from its small circle."
        }
    }

    // ---- Waiting for the first view ----
    Label {
        visible: !page.ready && !page.lk
        x: page.gap * 2; y: bar.height + page.gap * 2; width: page.width - 4 * page.gap
        wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * page.u)
        text: "Tap New to set up a game: two to six sides, people or the tablet."
    }

    EndCard {
        app: page.app; area: board
        readonly property bool on: page.ready && page.vv.over && !page.duo
        // One person against the tablet: that person's win or loss; else a side wins.
        readonly property var people: page.seats.map((s, i) => i).filter(i => !page.seats[i].tablet)
        readonly property bool alone: people.length === 1
        readonly property int first: on && page.vv.rank.length ? page.vv.rank[0] : -1
        result: !on ? "" : alone ? (first === people[0] ? "win" : "loss") : "win"
        winWord: on && !alone ? page.seatName(first) + " wins" : "You win"
        lossWord: on ? page.seatName(first) + " wins" : "You lose"
        text: !on ? "" : page.vv.rank.filter(s => !!page.seats[s]).map((s, i) => (i + 1) + ". " + page.seatName(s) + ": "
            + (page.seats[s].home ? "home" : page.seats[s].left + " steps to go")).join("\n")
        onAgain: page.app.newGame({ players: page.seats.map(s => ({ side: s.side, colour: s.colour, tablet: s.tablet, level: s.level })),
            board: page.vv.shape, finish: page.vv.finish })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk; area: board }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Star jumps"; onNewGame: setup.openNew() }

    // ---- New game: the seats say who plays (shell/WhoSheet.qml with cards off), then the board and the end. ----
    // A seat is "A person", "The tablet" with a level, or for the second of two seats "The other tablet": then
    // the game goes to the other tablet through the lobby (or with a code) and the first seat is "This tablet".
    WhoSheet {
        id: setup
        app: page.app; game: "starjumps"; lk: page.lk
        cards: false
        seatWay: seatList.length === 2 && seatList[1].remote ? "tablets" : "two"
        linkOpts: ({ mode: "linked", board: shape.value })
        onStart: (way) => page.app.newGame({ players: seatList.map((p, i) => ({ side: sides[i % 4], colour: p.colour, tablet: p.tablet, level: p.level })),
            board: shape.value, finish: seatList.length > 2 ? finish.value : "first" })
        readonly property var sides: ["near", "left", "far", "right"]
        property var seatList: []
        readonly property bool linked: seatWay === "tablets"
        readonly property var counts: shape.value === "square" ? [2, 4] : [2, 3, 4, 6]
        // fill sets the seats from the game on screen, else for the way the list chose.
        function fill(w) {
            const cur = page.ready && !page.duo ? page.seats.map(s => ({ colour: s.colour, tablet: s.tablet, level: s.level })) : []
            let ps = cur.length >= 2 && w !== "tablets" ? cur
                : [{ colour: 0, tablet: false, level: 0 }, { colour: 1, tablet: w !== "two", level: w !== "two" ? 2 : 0 }]
            ps.forEach(p => p.remote = false)
            if (w === "tablets") { ps = ps.slice(0, 2); ps[1].remote = true; ps[1].tablet = false; ps[1].level = 0 }
            seatList = ps
            if (page.ready && !page.duo) { shape.value = page.vv.shape; finish.value = page.vv.finish }
        }
        property bool filled: false
        function openNew() { fill(page.lk ? "tablets" : ""); filled = true; open() }
        onOpening: (w) => { if (!filled) fill(w); filled = false }
        function setCount(n) {
            const ps = seatList.slice(0, n).map(p => Object.assign({}, p))
            while (ps.length < n) ps.push({ colour: freeColour(ps, -1, 5), tablet: true, level: 2, remote: false })
            if (n > 2) ps.forEach(p => { if (p.remote) { p.remote = false; p.tablet = true; p.level = 2 } })
            seatList = ps
        }
        function freeColour(list, skip, from) {
            for (let k = 1; k <= 6; k++) {
                const c = (from + k) % 6
                if (!list.some((p, i) => i !== skip && p.colour === c)) return c
            }
            return from
        }
        // A tap on a seat's who: A person, the tablet at levels 1 to 3, the other tablet (second of two seats), again.
        function change(i, what) {
            const ps = seatList.map(p => Object.assign({}, p)), p = ps[i]
            if (what === "colour") p.colour = freeColour(ps, i, p.colour)
            else if (p.remote) { p.remote = false; p.tablet = false; p.level = 0 }
            else if (!p.tablet) { p.tablet = true; p.level = 1 }
            else if (p.level < 3) p.level++
            else if (i === 1 && ps.length === 2) { p.remote = true; p.tablet = false; p.level = 0 }
            else { p.tablet = false; p.level = 0 }
            if (p.remote) { ps[0].tablet = false; ps[0].level = 0 }
            seatList = ps
        }
        // The shared seat words (shell/TableSetup.qml): A person, The tablet, Fair (shell/Levels.qml), The other tablet, This tablet.
        function whoText(i, p) {
            if (linked && i === 0) return "This tablet"
            if (p.remote) return "The other tablet"
            return p.tablet ? "The tablet, " + Levels.seat(Math.max(1, p.level), 3) : "A person"
        }
        Choice {
            id: shape
            width: parent.width; u: page.u; title: "Board"; value: "star"
            options: [["star", "Star, 10 pegs a side"], ["square", "Square, 19 or 13 pegs a side"]]
            onValueChanged: if (setup.counts.indexOf(setup.seatList.length) < 0) setup.setCount(setup.seatList.length > 2 ? 4 : 2)
        }
        Choice {
            width: parent.width; u: page.u; title: "Sides"
            value: setup.seatList.length
            options: setup.counts.map(n => [n, String(n)])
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
            id: finish
            visible: setup.seatList.length > 2
            width: parent.width; u: page.u; title: "The game ends"; value: "first"
            options: [["first", "At the first side home"], ["places", "When the places are clear"]]
        }
    }
}
