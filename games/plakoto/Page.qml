import QtQuick
import "../../shell"

// Plakoto on the board of the tables games. White's home board lies at the bottom right; the board turns half
// round for the player of black (black against the tablet, or black's seat on two tablets). White men are paper
// discs with a ring inside, black men ink discs with a paper dot. A pinned man lies at the foot of its point under
// the men that pin it and carries a cross. A point draws at most five men; the outer one of a taller stack shows
// the number of men on top. Portrait: the bar, the far player's line, the board, the near player's
// line, the dice and the buttons. Landscape: the board on the left at full height, a side panel with the rest.
// After the roll the men that may move carry a ring; a tap on one shows where it may go (rings on the points, a
// frame on the tray); a tap there moves it. One tap moves one man by one die. Marks at the edge show the last
// turn: filled where a man arrived, open where it left. On two devices (v.duo, kit/duo) the room checks each step.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool land: app.landscape
    readonly property int gap: Math.round(10 * u)
    // While a pinned mother has not yet ended the game, the line that says what ends it comes first; upright the
    // bar holds two lines, so there it stands alone while a side moves (the dice show the roll) and gives way to
    // the news of a turn just ended ("no move", what the other side played) until the next roll.
    readonly property string waits: v && !v.over && v.waits ? v.waits : ""
    readonly property bool turnNews: !!v && /\. Now (White|Black)\.$/.test(v.status)
    function withWaits(t) { return waits === "" ? t : land ? (waits + " " + t).trim() : turnNews ? t : waits }
    readonly property string statusText: duo ? (card.note !== "" ? card.note : withWaits(duoEnd.bar(v.status)))
        : lk ? card.note : v ? withWaits(v.status) : ""

    // Whose turn the screen may take.
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk) && !app.busy
        && (duo ? duo.mine && card.free : v.roll || v.moves.length > 0)
    readonly property bool personMoves: myTurn && v.moves.length > 0
    // Black's player sees the board from black's side.
    readonly property bool flipped: !!v && (duo ? duo.side === 1 : v.mode === "tablet" && v.human === "b")
    property int sel: -1 // the chosen point 1..24
    onVChanged: sel = -1

    function froms() { return v ? v.moves.map(m => m[0]) : [] }
    function targets() { return v && sel >= 0 ? v.moves.filter(m => m[0] === sel).map(m => m[1]) : [] }
    function sideName(s) {
        if (!v) return ""
        const colour = s === 0 ? "White" : "Black"
        if (duo) return (s === duo.side ? "You" : duoThey) + ", " + colour.toLowerCase()
        if (v.mode === "two") return colour
        if ((v.human === "w") === (s === 0)) return "You, " + colour.toLowerCase()
        return "Tablet, " + Levels.seat(v.level, 3)
    }
    function infoOf(s) {
        if (!v) return ""
        const p = v.sides[s]
        let t = p.pips + " pips"
        if (p.off > 0) t += " · " + p.off + " off"
        if (p.pinned > 0) t += " · " + p.pinned + " pinned"
        if (p.motherPinned && !v.over) t += " · mother pinned"
        else if (p.mother && !v.over) t += " · mother alone"
        return t
    }

    // A man: white is a paper disc with a ring inside, black an ink disc with a paper dot. `pinned`: a cross.
    component Man: Item {
        id: m
        property bool black: false
        property real size: 80
        property bool marked: false
        property bool pressed: false
        property bool pinned: false
        width: size; height: size
        Rectangle {
            visible: m.marked || m.pressed
            anchors.centerIn: parent
            width: Math.round(m.size); height: width; radius: width / 2; antialiasing: true
            color: "transparent"
            border.width: Math.max(7, Math.round(m.size * 0.09))
            border.color: m.pressed || !page.app.calm ? Theme.pressed : Theme.target
        }
        Rectangle {
            id: disc
            anchors.centerIn: parent
            width: Math.round(m.size * (m.marked || m.pressed ? 0.7 : 0.84)); height: width; radius: width / 2; antialiasing: true
            color: m.pressed || m.black ? Theme.ink : Theme.paper
            border.width: Math.max(3, Math.round(m.size * 0.05)); border.color: Theme.ink
            Rectangle { // the sign: a ring on white, a dot on black
                anchors.centerIn: parent
                width: Math.round(parent.width * (m.black ? 0.3 : 0.5)); height: width; radius: width / 2; antialiasing: true
                color: m.black ? Theme.paper : "transparent"
                border.width: m.black ? 0 : Math.max(2, Math.round(m.size * 0.04)); border.color: Theme.ink
            }
            Repeater { // the cross of a pinned man
                model: m.pinned ? [45, -45] : []
                Rectangle {
                    anchors.centerIn: parent
                    width: Math.round(disc.width * 1.05); height: Math.max(4, Math.round(m.size * 0.09))
                    rotation: modelData; antialiasing: true
                    color: m.black ? Theme.paper : Theme.ink
                    border.width: 1; border.color: Theme.ink
                }
            }
        }
    }

    // One player's line: the side to move has a black bar at the left. `stacked` (the side panel): the counts
    // stand under the name; else at the right end.
    component PlayerLine: Rectangle {
        id: pl
        property int side: 0
        property bool stacked: false
        readonly property bool toMove: !!page.v && !page.v.over && page.v.turn === side
        // Stacked in the side panel, the facts wrap under the name and the line grows with them.
        height: stacked ? Math.max(Math.round(136 * page.u), info.y + info.height + Math.round(10 * page.u)) : Math.round(96 * page.u)
        color: Theme.paper
        Rectangle { visible: pl.toMove; width: Math.round(16 * page.u); height: parent.height; color: Theme.ink }
        Man {
            id: icon
            x: Math.round(28 * page.u); anchors.verticalCenter: parent.verticalCenter
            size: Math.round(72 * page.u); black: pl.side === 1
        }
        Label {
            id: nameL
            anchors.left: icon.right; anchors.leftMargin: Math.round(14 * page.u)
            anchors.right: pl.stacked ? parent.right : info.left; anchors.rightMargin: Math.round(12 * page.u)
            y: pl.stacked ? Math.round(10 * page.u) : Math.round((pl.height - height) / 2)
            elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.big * page.u); font.bold: pl.toMove
            text: page.sideName(pl.side)
        }
        Label {
            id: info
            x: pl.stacked ? nameL.x : pl.width - width - Math.round(12 * page.u)
            y: pl.stacked ? nameL.y + nameL.height + Math.round(4 * page.u) : Math.round((pl.height - height) / 2)
            width: pl.stacked ? pl.width - x - Math.round(12 * page.u) : implicitWidth
            wrapMode: pl.stacked ? Text.Wrap : Text.NoWrap
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            text: page.infoOf(pl.side)
        }
    }

    // The dice of the turn, or the Roll button.
    component DiceRow: Row {
        spacing: Math.round(16 * page.u)
        Btn {
            u: page.u; strong: true; text: "Roll"
            visible: page.myTurn && !!page.v && page.v.roll
            onClicked: page.app.act({ roll: true })
        }
        Repeater {
            model: page.v ? page.v.faces.length : 0
            DieFace {
                size: Math.round(96 * page.u); value: page.v.faces[index]
                opacity: page.v.used[index] ? 0.3 : 1
            }
        }
    }

    // bar.height, not a fixed height: on two tablets the bar grows by the line of names and scores.
    readonly property int lineH: Math.round(96 * u)
    readonly property int ctrlH: Math.round(Math.max(96, Theme.touch + 24) * u)
    readonly property int sideW: Math.round(520 * u)
    readonly property int roomW: land ? width - sideW - 3 * gap : width - 2 * gap
    readonly property int roomH: land ? height - 2 * gap : height - bar.height - 2 * lineH - ctrlH - 5 * gap

    // ---- portrait ----
    Bar {
        id: bar
        visible: !page.land
        app: page.app; title: "Plakoto"
        width: parent.width
        status: page.statusText
    }
    PlayerLine {
        visible: !page.land
        side: page.flipped ? 0 : 1
        x: board.x; width: board.width
        y: bar.height + page.gap
    }

    Rectangle {
        id: board
        // Seen from white: points 12..7, the middle, points 6..1, the tray at the bottom; 13..18, the middle,
        // 19..24, the tray at the top. All sizes are whole pixels.
        readonly property int c: Math.floor((width - 2 * side) / 14.2)
        readonly property int side: Math.round(10 * page.u)
        readonly property int edge: Math.round(c * 0.42)   // the margin for the last-turn marks
        readonly property int mid: Math.round(c * 0.6)
        readonly property int h: Math.floor((height - 2 * edge - mid) / 2)
        readonly property int trayX: side + 13 * c + Math.round(c * 0.2)
        readonly property int d: c - 4                        // a man
        width: Math.max(0, Math.min(page.roomW, Math.round(page.roomH * 1.45)))
        height: Math.max(0, Math.min(page.roomH, Math.round(width * 1.2)))
        x: page.land ? page.gap : Math.round((page.width - width) / 2)
        y: page.land ? Math.round((page.height - height) / 2) : bar.height + page.lineH + 2 * page.gap + Math.round((page.roomH - height) / 2)
        rotation: page.flipped ? 180 : 0
        radius: Math.round(16 * page.u); antialiasing: true
        color: Theme.tableBoard; border.width: Theme.outline; border.color: Theme.ink

        function col(b) { return b <= 12 ? 12 - b : b - 13 }
        function low(b) { return b <= 12 }
        function colX(k) { return side + (k < 6 ? k : k + 1) * c }
        function step(n) { return n <= 1 ? c : Math.min(c, Math.floor((h - d) / (n - 1))) }
        function px(b) { return colX(col(b)) + 2 }
        function py(b, k, n) {
            const s = step(Math.max(n, k + 1))
            return low(b) ? height - edge - d - k * s : edge + k * s
        }
        // A spot from a touch: 1..24, 0 the tray; -1 elsewhere.
        function spotAt(x, y) {
            const low = y > height / 2
            if (x >= trayX) return 0
            const k = Math.floor((x - side) / c)
            if (k < 0 || k > 12 || k === 6) return -1
            const cc = k < 6 ? k : k - 1
            return low ? 12 - cc : 13 + cc
        }

        // The 24 points and the middle: painted once.
        Canvas {
            anchors.fill: parent
            readonly property color fillA: Theme.paper
            readonly property color fillB: Theme.grey1
            readonly property string look: fillA + " " + fillB + " " + width + "x" + height
            onLookChanged: requestPaint()
            onPaint: {
                const g = getContext("2d"), c = board.c, h = board.h
                g.reset()
                g.lineWidth = Theme.line; g.strokeStyle = Theme.ink; g.lineJoin = "round"
                for (let b = 1; b <= 24; b++) {
                    const x = board.colX(board.col(b)), low = board.low(b)
                    const y0 = low ? board.height - board.edge : board.edge
                    const y1 = low ? y0 - h : y0 + h
                    g.beginPath(); g.moveTo(x + 1, y0); g.lineTo(x + c / 2, y1); g.lineTo(x + c - 1, y0); g.closePath()
                    g.fillStyle = (board.col(b) % 2 === 0) !== low ? fillA : fillB
                    g.fill(); g.stroke()
                }
                g.fillStyle = Theme.grey1
                g.beginPath(); g.rect(board.side + 6 * c, board.edge, c, board.height - 2 * board.edge); g.fill(); g.stroke()
                g.beginPath(); g.rect(board.side, board.edge, 13 * c, board.height - 2 * board.edge); g.stroke()
            }
        }
        // The tray: each side's borne-off men, white's below.
        Repeater {
            model: 2
            Rectangle {
                readonly property int s: index
                readonly property int off: page.v ? page.v.sides[s].off : 0
                readonly property bool last: !!page.v && page.v.lastBy === s && page.v.last.some(x => x[1] === 0)
                readonly property bool target: !!page.v && s === page.v.turn && page.targets().indexOf(0) >= 0
                x: board.trayX; width: board.width - board.side - x
                y: s === 0 ? Math.round(board.height / 2 + board.mid / 2) : board.edge
                height: board.h
                radius: Math.round(8 * page.u); antialiasing: true
                color: tap.down === 0 && target ? Theme.pressed : last ? Theme.lastFill : Theme.paper
                border.width: target ? Math.max(7, Math.round(board.c * 0.08)) : Theme.line
                border.color: target ? (page.app.calm ? Theme.target : Theme.pressed) : Theme.ink
                Repeater {
                    model: parent.off
                    Rectangle {
                        readonly property int sh: Math.max(6, Math.floor((board.h - 16) / 15) - 3)
                        x: 6; width: parent.width - 12; height: sh
                        y: parent.s === 0 ? parent.height - 8 - (index + 1) * (sh + 3) : 8 + index * (sh + 3)
                        radius: Math.round(sh / 3); antialiasing: true
                        color: parent.s === 1 ? Theme.ink : Theme.paper
                        border.width: Theme.line; border.color: Theme.ink
                    }
                }
            }
        }
        // The marks of the last turn at the foot of each point: filled where a man arrived.
        Repeater {
            id: lastRep; readonly property var items: page.v ? page.v.last : []
            model: items.length
            Item {
                readonly property var st: lastRep.items[index]
                Repeater {
                    model: [parent.st[0], parent.st[1]]
                    Rectangle {
                        readonly property bool arrive: index === 1
                        readonly property bool alsoArrive: page.v.last.some(s => s[1] === modelData)
                        visible: modelData >= 1 && modelData <= 24 && (arrive || !alsoArrive)
                        x: board.colX(board.col(Math.max(1, Math.min(24, modelData)))) + Math.round(board.c * 0.15)
                        width: board.c - 2 * Math.round(board.c * 0.15)
                        height: Math.round(board.edge * 0.6)
                        y: board.low(modelData) ? board.height - board.edge + Math.round(board.edge * 0.15) : Math.round(board.edge * 0.25)
                        radius: Math.round(height / 2); antialiasing: true
                        color: arrive ? Theme.lastFill : Theme.paper
                        border.width: arrive ? Theme.outline : Theme.line; border.color: Theme.ink
                    }
                }
            }
        }
        // The chosen point: a frame round it.
        Rectangle {
            visible: page.sel >= 1 && page.sel <= 24
            readonly property int b: Math.max(1, Math.min(24, page.sel))
            x: board.colX(board.col(b)) - 2; width: board.c + 4
            y: board.low(b) ? board.height - board.edge - board.h - 4 : board.edge - 4
            height: board.h + 8
            radius: Math.round(10 * page.u); antialiasing: true
            color: "transparent"; border.width: Math.max(6, Math.round(board.c * 0.06)); border.color: Theme.select
        }
        // The men on the points: a pinned man at the foot, the men on top after it.
        Repeater {
            id: ptRep; readonly property var items: page.v ? page.v.points : []
            model: items.length
            Item {
                readonly property var pt: ptRep.items[index]
                readonly property int b: index + 1
                readonly property int under: pt.pin >= 0 ? 1 : 0
                readonly property int total: pt.n + under
                readonly property int n: Math.min(5, total) // at most five drawn; the outer one carries the count
                readonly property bool can: page.personMoves && pt.who === page.v.turn && page.froms().indexOf(b) >= 0
                Repeater {
                    model: parent.n
                    Man {
                        readonly property bool pinnedMan: index < parent.under
                        readonly property bool outer: index === parent.n - 1
                        x: board.px(parent.b); y: board.py(parent.b, index, parent.n)
                        size: board.d
                        black: (pinnedMan ? parent.pt.pin : parent.pt.who) === 1
                        pinned: pinnedMan
                        marked: outer && parent.can
                        pressed: outer && parent.can && tap.down === parent.b
                    }
                }
                // More than five: the number of men on top, on the outer man.
                Rectangle {
                    visible: parent.total > 5
                    width: Math.round(board.d * 0.56); height: width; radius: width / 2; antialiasing: true
                    x: board.px(parent.b) + Math.round((board.d - width) / 2)
                    y: board.py(parent.b, Math.max(0, parent.n - 1), parent.n) + Math.round((board.d - height) / 2)
                    rotation: page.flipped ? 180 : 0
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                    Label {
                        anchors.centerIn: parent; font.bold: true
                        font.pixelSize: Math.round(Theme.body * page.u); text: parent.parent.pt.n
                    }
                }
            }
        }
        // Where the chosen man may go: a ring at its place on the point.
        Repeater {
            id: tgRep; readonly property var items: page.targets().filter(t => t >= 1 && t <= 24)
            model: items.length
            Rectangle {
                readonly property int b: tgRep.items[index]
                readonly property var pt: page.v.points[b - 1]
                readonly property int total: pt.n + (pt.pin >= 0 ? 1 : 0)
                x: board.px(b); y: board.py(b, Math.min(total, 5), Math.min(total, 5) + 1) // on top of what lies there
                width: board.d; height: width; radius: width / 2; antialiasing: true
                color: tap.down === b ? Theme.pressed : "transparent"
                border.width: Math.max(7, Math.round(board.d * 0.1))
                border.color: page.app.calm ? Theme.target : Theme.pressed
            }
        }
        MouseArea {
            id: tap
            anchors.fill: parent
            enabled: page.personMoves
            property int down: -1
            function useful(s) { return s >= 0 && (page.froms().indexOf(s) >= 0 || page.targets().indexOf(s) >= 0) }
            onPressed: (m) => { const s = board.spotAt(m.x, m.y); down = useful(s) ? s : -1 }
            onReleased: (m) => {
                const s = board.spotAt(m.x, m.y)
                const was = down
                down = -1
                if (s !== was || s < 0) return
                page.tapSpot(s)
            }
            onCanceled: down = -1
        }
    }
    // A tap on spot s (1..24, 0 the tray): choose a man, or move the chosen one there.
    function tapSpot(s) {
        if (sel >= 0 && targets().indexOf(s) >= 0) {
            const from = sel
            sel = -1
            app.act({ move: [from, s] })
        } else if (froms().indexOf(s) >= 0) {
            sel = sel === s ? -1 : s
        } else sel = -1
    }

    PlayerLine {
        visible: !page.land
        side: page.flipped ? 1 : 0
        x: board.x; width: board.width
        y: board.y + board.height + page.gap
    }
    Item {
        id: controls
        visible: !page.land
        x: board.x; width: board.width; height: page.ctrlH
        y: page.height - height - page.gap
        DiceRow { anchors.verticalCenter: parent.verticalCenter }
        Row {
            anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
            spacing: Math.round(14 * page.u)
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive && (!page.v || page.v.over || page.v.faces.length < 4 || page.width > 1500 * page.u); onClicked: newSheet.open() }
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.busy; onClicked: page.app.act({ undo: true }) }
            Btn {
                u: page.u; text: "Resign"
                visible: !page.duo || !page.duo.over
                enabled: !!page.v && !page.v.over && (!page.duo || page.myTurn)
                onClicked: confirmSheet.open()
            }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
        }
    }

    // ---- landscape: the side panel ----
    Item {
        id: sidePanel
        visible: page.land
        x: board.x + board.width + 2 * page.gap
        width: page.width - x - page.gap
        height: page.height
        Rectangle { x: -page.gap; width: Theme.line; height: parent.height; color: Theme.ink }
        Column {
            width: parent.width
            y: Math.round(20 * page.u)
            spacing: Math.round(16 * page.u)
            Flow {
                width: parent.width; spacing: Math.round(14 * page.u)
                Btn { u: page.u; quiet: true; text: "‹ Games"; onClicked: page.app.back() }
                Btn { u: page.u; quiet: true; text: "Rules"; onClicked: page.app.showRules("plakoto") }
                Btn { u: page.u; quiet: true; text: "Turn"; onClicked: page.app.rotate() }
                Btn { u: page.u; quiet: true; text: "Redraw"; onClicked: page.app.redraw() }
            }
            Label { font.bold: true; font.pixelSize: Math.round(Theme.title * page.u); text: "Plakoto" }
            PlayerLine { width: parent.width; stacked: true; side: page.flipped ? 0 : 1 }
            PlayerLine { width: parent.width; stacked: true; side: page.flipped ? 1 : 0 }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                text: page.statusText
            }
            Rectangle { width: parent.width; height: Theme.line; color: Theme.ink }
            Item {
                width: parent.width; height: Math.round(110 * page.u)
                DiceRow { anchors.verticalCenter: parent.verticalCenter }
            }
        }
        Grid {
            id: sideButtons
            anchors.bottom: parent.bottom; anchors.bottomMargin: Math.round(24 * page.u)
            width: parent.width
            columns: 2; spacing: Math.round(14 * page.u)
            readonly property int bw: Math.floor((width - spacing) / 2)
            Btn { width: sideButtons.bw; u: page.u; text: "New game"; strong: true; visible: !page.app.togetherLive; onClicked: newSheet.open() }
            Btn { width: sideButtons.bw; u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.busy; onClicked: page.app.act({ undo: true }) }
            Btn {
                width: sideButtons.bw; u: page.u; text: "Resign"
                visible: !page.duo || !page.duo.over
                enabled: !!page.v && !page.v.over && (!page.duo || page.myTurn)
                onClicked: confirmSheet.open()
            }
            Btn { width: sideButtons.bw; u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
        }
    }

    // The end of a game. Against the tablet: win or loss from your side; two players: the winner's colour.
    EndCard {
        app: page.app; area: board
        result: !page.v || !page.v.over || page.duo ? "" : page.v.won < 0 ? "draw"
            : page.v.mode === "two" ? "win" : ((page.v.won === 0) === (page.v.human === "w") ? "win" : "loss")
        winWord: page.v && page.v.mode === "two" ? (page.v.won === 0 ? "White wins" : "Black wins") : "You win"
        text: page.v ? page.v.prompt : ""
        onAgain: {
            const o = { mode: page.v.mode }
            if (page.v.mode === "tablet") { o.side = page.v.human; o.level = page.v.level }
            page.app.newGame(o)
        }
    }
    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk; area: board
        resigned: !!page.v && page.v.reason === "resign" }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Plakoto"; onNewGame: newSheet.open() }

    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "plakoto"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked" })
        onStart: (way) => { const o = { mode: way }; if (way === "tablet") { o.side = sideChoice.value; o.level = level.value }; page.app.newGame(o) }
        Choice {
            id: sideChoice; width: parent.width; u: page.u; title: "Your men"; value: "w"; visible: newSheet.way === "tablet"
            options: [["w", "White (begins)"], ["b", "Black"], ["random", "Random"]]
        }
        Choice {
            id: level; width: parent.width; u: page.u; title: "Level of the tablet (1 for children, 3 strong)"; value: 2
            visible: newSheet.way === "tablet"
            options: [[1, "1"], [2, "2"], [3, "3"]]
        }
    }
    Sheet {
        id: confirmSheet
        app: page.app
        title: "Resign this game?"
        okText: "Resign"
        onOk: page.app.act({ resign: true })
        Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u); text: page.duo ? "The other player wins this game." : "The other side wins a single game. Undo can take it back." }
    }
}
