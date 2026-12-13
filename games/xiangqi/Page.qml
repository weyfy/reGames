import QtQuick
import "../../shell"

// Xiangqi: Red below moves first. Tap a piece: the points it may reach get a ring with a dot (a piece it may take a
// thick ring); tap one to move there. Red pieces are rose discs drawn in red with a double rim, Black pieces white
// discs drawn in black with a heavy rim, so with colour off the two sides differ by the rim and the fill (grey and
// white). The pieces show small pictures or the traditional signs (the "Pieces" setting, kept on this tablet).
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
    readonly property int toolsW: land ? Math.round(560 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(330 * u)
    // The board is 9 points wide and 10 high: the step is what fits both ways.
    readonly property int step: Math.floor(Math.min(Math.round(1560 * u) / 10, (width - toolsW - 2 * m) / 9, (height - bar.height - toolsH - 2 * m) / 10))
    // The own side below: Black's player sees the board turned.
    readonly property bool flip: !!v && (duo ? duo.side === 1 : v.mode === "tablet" && v.human === 2)

    property int pick: -1 // the piece the player chose
    onVChanged: if (!v || pick < 0 || v.cells[pick] === 0 || !myTurn) pick = -1

    function sideName(p) { return p === 1 ? "Red" : "Black" }
    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + sideName(p).toLowerCase()
        if (v.mode === "tablet") return p === v.human ? "You, " + sideName(p).toLowerCase() : "Tablet, " + Levels.seat(v.level, 3)
        return sideName(p)
    }
    function mine(c) { return !!v && c > 0 && (v.turn === 1 ? c < 8 : c > 8) }
    function movesFrom(f) {
        const out = []
        if (!v || f < 0) return out
        for (let i = 0; i < v.moves.length; i++) if (v.moves[i][0] === f) out.push(v.moves[i][1])
        return out
    }
    function tap(q) {
        if (q < 0 || !myTurn) return
        if (pick >= 0 && movesFrom(pick).indexOf(q) >= 0) { const f = pick; pick = -1; app.act({ move: [f, q] }); return }
        if (mine(v.cells[q])) {
            if (pick === q) pick = -1
            else if (movesFrom(q).length > 0) pick = q
            else app.notice(v.check >= 0 ? "This piece cannot stop the check" : "This piece has no move now")
            return
        }
        if (pick < 0) app.notice(v.cells[q] === 0 ? "Tap one of your pieces first" : "That piece is not yours")
        pick = -1
    }

    Bar {
        id: bar
        app: page.app; title: "Xiangqi"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.bar(page.v.status))
            : page.lk ? card.note : page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "Pieces"; onClicked: lookSheet.open() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    XqBoard {
        id: board
        visible: !!page.v
        u: page.u; calm: page.app.calm
        step: page.step
        flip: page.flip
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        cells: page.v ? page.v.cells : []
        last: page.v ? page.v.last : []
        check: page.v ? page.v.check : -1
        targets: page.myTurn ? page.movesFrom(page.pick) : []
        hint: page.v ? page.v.hint : []
        sel: page.myTurn ? page.pick : -1
        active: page.myTurn
        onTapped: (q) => page.tap(q)
    }

    // One side's line: its general, the name, and the pieces it has lost.
    component Side: Item {
        id: line
        property int who: 1
        readonly property bool toMove: !!page.v && !page.v.over && page.v.turn === line.who
        readonly property var lost: page.v ? page.v.lost[line.who] : []
        readonly property int small: board.ev(48 * page.u)
        height: Math.max(row.height, Math.round(80 * page.u))
        Row {
            id: row
            width: parent.width
            spacing: Math.round(16 * page.u)
            XqPiece {
                anchors.verticalCenter: parent.verticalCenter
                kind: 1; side: line.who
                width: board.ev(72 * page.u); height: width
            }
            Column {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - x
                spacing: Math.round(6 * page.u)
                Label { font.pixelSize: Math.round(Theme.body * page.u); font.bold: line.toMove; text: page.playerName(line.who) }
                Rectangle { width: Math.round(120 * page.u); height: Math.round(5 * page.u); color: Theme.ink; visible: line.toMove }
                Label {
                    visible: line.lost.length === 0
                    font.pixelSize: Math.round(Theme.small * page.u)
                    text: "Nothing lost yet."
                }
                // The pieces this side has lost, small, in the order of their worth.
                Flow {
                    visible: line.lost.length > 0
                    width: parent.width
                    spacing: Math.round(4 * page.u)
                    Repeater {
                        model: line.lost.length
                        XqPiece { kind: line.lost[index] || 0; side: line.who; width: line.small; height: line.small }
                    }
                }
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(24 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(20 * page.u)
        // The side away from the player first, the own side next, as on the board.
        Side { who: page.flip ? 1 : 2; width: parent.width }
        Side { who: page.flip ? 2 : 1; width: parent.width }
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
        winWord: page.v && page.v.mode === "two" ? (page.v.winner === 1 ? "Red wins" : "Black wins") : "You win"
        text: page.v ? page.v.status : ""
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk; area: board }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Xiangqi"; onNewGame: newSheet.open() }

    WhoSheet {
        id: newSheet
        app: page.app; game: "xiangqi"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked" })
        onStart: (way) => page.app.newGame({ mode: way, human: plays.value, level: lv.value })
        onVisibleChanged: if (visible) pieces.value = Prefs.xiangqiPieces
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, "Red (moves first)"], [2, "Black"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
        // The pieces are this tablet's own setting, also for a game on two tablets.
        Choice {
            id: pieces; width: parent.width; u: page.u; title: "Pieces"; value: Prefs.xiangqiPieces
            options: [["pictures", "Pictures"], ["characters", "Characters"]]
            onValueChanged: if (newSheet.visible && value !== Prefs.xiangqiPieces) Prefs.xiangqiPieces = value
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: newSheet.way === "tablet" ? "You play " + page.sideName(plays.value).toLowerCase() + ". Goal: checkmate the other general."
                : newSheet.way === "two" ? "Red moves first. Goal: checkmate the other general."
                : "Who starts plays red. Goal: checkmate the other general."
        }
    }

    // The game's own settings.
    Sheet {
        id: lookSheet
        app: page.app; title: "Pieces"; okText: "Done"
        onOk: { Prefs.xiangqiPieces = look.value; page.app.redraw() }
        onVisibleChanged: if (visible) look.value = Prefs.xiangqiPieces
        Choice {
            id: look; width: parent.width; u: page.u; title: "Pieces show"
            options: [["pictures", "Pictures"], ["characters", "Characters (the traditional signs)"]]
        }
    }
}
