import QtQuick
import "../../shell"

// Tafl: the king and his defenders in the middle, the attackers round them. Tap a piece: the squares it may reach
// get a ring with a dot; tap one to move there. The attackers are red diamonds, the defenders blue discs, the king a
// disc with a crown, so with colour off the three differ by shape (black diamond, white disc, white disc with a
// black crown). The king's squares carry a cross in a frame; his goal is green (the corners, or on the large board
// the edge ring behind a thick line).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool land: app.landscape
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk) && !app.busy && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === v.human)

    readonly property int m: Math.round(30 * u)
    readonly property int toolsW: land ? Math.round(600 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(380 * u)
    readonly property int n: v ? v.size : 7
    readonly property int boardS: Math.min(Math.round(1520 * u), width - toolsW - 2 * m, height - bar.height - toolsH - 2 * m)

    property int pick: -1 // the piece the player chose
    onVChanged: if (!v || pick < 0 || v.cells[pick] === 0 || !myTurn) pick = -1

    function sideName(p) { return p === 1 ? "the attackers" : "the defenders" }
    // What a side must do, in one line.
    function goalOf(p, size) {
        if (p === 1) return "Shut the king in."
        return size === 9 ? "Bring the king to any edge square." : "Bring the king to a corner."
    }
    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + sideName(p)
        if (v.mode === "tablet") return p === v.human ? "You, " + sideName(p) : "Tablet, " + Levels.seat(v.level, 3)
        return p === 1 ? "Attackers" : "Defenders"
    }
    function mine(c) { return !!v && (v.turn === 1 ? c === 1 : c === 2 || c === 3) }
    function movesFrom(f) {
        const out = []
        if (!v || f < 0) return out
        for (let i = 0; i < v.moves.length; i++) if (v.moves[i][0] === f) out.push(v.moves[i][1])
        return out
    }
    function tap(q) {
        if (q < 0 || !myTurn) return
        if (mine(v.cells[q])) {
            if (pick === q) pick = -1
            else if (movesFrom(q).length > 0) pick = q
            else app.notice("This piece has no free square in a straight line")
            return
        }
        if (pick >= 0 && movesFrom(pick).indexOf(q) >= 0) { const f = pick; pick = -1; app.act({ move: [f, q] }); return }
        if (pick >= 0 && v.special.indexOf(q) >= 0 && v.cells[pick] !== 3) app.notice("Only the king may stop there")
        else if (pick < 0) app.notice(v.cells[q] === 0 ? "Tap one of your pieces first" : "That piece is not yours")
        pick = -1
    }

    // The pieces, drawn once each time one lands on a square: 1 an attacker, 2 a defender, 3 the king.
    Component {
        id: drawn
        Canvas {
            readonly property int who: parent ? parent.who : 0
            readonly property string look: [who, width, Theme.on].join(",")
            antialiasing: true
            onLookChanged: requestPaint()
            onPaint: {
                const g = getContext("2d")
                g.reset()
                const s = width
                const lw = Math.max(3, Math.round(s * 0.06))
                g.lineJoin = "round"
                if (who === 1) {
                    // An attacker: a diamond with a short bar across, like a spear head.
                    g.beginPath()
                    g.moveTo(s * 0.5, s * 0.04); g.lineTo(s * 0.92, s * 0.5); g.lineTo(s * 0.5, s * 0.96); g.lineTo(s * 0.08, s * 0.5); g.closePath()
                    g.fillStyle = Theme.player1; g.fill()
                    g.lineWidth = lw; g.strokeStyle = Theme.ink; g.stroke()
                    g.beginPath(); g.moveTo(s * 0.32, s * 0.5); g.lineTo(s * 0.68, s * 0.5)
                    g.lineWidth = lw; g.strokeStyle = Theme.paper; g.stroke()
                    return
                }
                // A defender and the king: a disc with a heavy rim.
                g.beginPath(); g.arc(s / 2, s / 2, s * 0.44, 0, 2 * Math.PI)
                g.fillStyle = Theme.player2; g.fill()
                g.lineWidth = 2 * lw; g.strokeStyle = Theme.ink; g.stroke()
                if (who === 3) {
                    // The king: a crown of three points.
                    g.beginPath()
                    g.moveTo(s * 0.24, s * 0.7); g.lineTo(s * 0.2, s * 0.32); g.lineTo(s * 0.37, s * 0.48); g.lineTo(s * 0.5, s * 0.24)
                    g.lineTo(s * 0.63, s * 0.48); g.lineTo(s * 0.8, s * 0.32); g.lineTo(s * 0.76, s * 0.7); g.closePath()
                    g.fillStyle = Theme.on ? Theme.paper : Theme.ink; g.fill()
                    g.lineWidth = lw; g.strokeStyle = Theme.ink; g.stroke()
                }
            }
        }
    }

    Bar {
        id: bar
        app: page.app; title: "Tafl"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.bar(page.v.status))
            : page.lk ? card.note : page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    TaflBoard {
        id: board
        visible: !!page.v
        u: page.u; calm: page.app.calm
        n: page.n
        step: Math.floor(page.boardS / page.n)
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        piece: drawn
        cells: page.v ? page.v.cells : []
        special: page.v ? page.v.special : []
        winAt: page.v ? page.v.escape : "corner"
        last: page.v ? page.v.last : []
        taken: page.v ? page.v.took : []
        targets: page.myTurn ? page.movesFrom(page.pick) : []
        hint: page.v ? page.v.hint : []
        sel: page.myTurn ? page.pick : -1
        active: page.myTurn
        onTapped: (q) => page.tap(q)
    }

    // One side's line: its piece, the name, what is left and what it must do.
    component Side: Item {
        id: side
        property int who: 1
        readonly property bool toMove: !!page.v && !page.v.over && page.v.turn === side.who
        height: Math.max(row.height, Math.round(80 * page.u))
        Row {
            id: row
            width: parent.width
            spacing: Math.round(16 * page.u)
            Loader {
                anchors.verticalCenter: parent.verticalCenter
                readonly property int who: side.who === 1 ? 1 : 3
                width: board.ev(64 * page.u); height: width
                sourceComponent: drawn
            }
            Column {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - x
                Label { font.pixelSize: Math.round(Theme.body * page.u); font.bold: side.toMove; text: page.playerName(side.who) }
                Rectangle { width: Math.round(120 * page.u); height: Math.round(5 * page.u); color: Theme.ink; visible: side.toMove }
                Label {
                    width: parent.width; wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.small * page.u)
                    text: !page.v ? "" : (side.who === 1 ? page.v.att + " attackers. " : "The king and " + page.v.def + " defenders. ")
                        + page.goalOf(side.who, page.v.size)
                }
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(30 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(22 * page.u)
        Side { who: 1; width: parent.width }
        Side { who: 2; width: parent.width }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Hint"; enabled: page.myTurn; onClicked: page.app.act({ hint: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
    }

    EndCard {
        app: page.app; area: board
        result: !page.v || !page.v.over || page.duo ? "" : page.v.draw ? "draw"
            : page.v.mode === "two" || page.v.winner === page.v.human ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? (page.v.winner === 1 ? "The attackers win" : "The defenders win") : "You win"
        text: page.v ? page.v.status : ""
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level, size: page.v.size })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk; area: board }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Tafl"; onNewGame: newSheet.open() }

    WhoSheet {
        id: newSheet
        app: page.app; game: "tafl"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked", size: size.value })
        onStart: (way) => page.app.newGame({ mode: way, human: plays.value, level: lv.value, size: size.value })
        Choice { id: size; width: parent.width; u: page.u; title: "Board"; value: page.v ? page.v.size : 7; options: [[7, "Small, 7 by 7"], [9, "Large, 9 by 9"]] }
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 2; options: [[1, "The attackers (first)"], [2, "The king and defenders"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
        // Before the game: the side and its goal, one line each.
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            text: newSheet.way === "tablet" ? "You play " + page.sideName(plays.value) + "."
                : newSheet.way === "two" ? "Attackers: " + page.goalOf(1, size.value).toLowerCase()
                : "Who starts plays the attackers."
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: newSheet.way === "tablet" ? "Your goal: " + page.goalOf(plays.value, size.value).toLowerCase()
                : "Defenders: " + page.goalOf(2, size.value).toLowerCase()
        }
    }
}
