import QtQuick
import "../../shell"
import "../../shell/cards"

// Durak: at the top a box for each other place (its sign, name, cards, its part in the bout and what it did
// last); under it at the left the stock with the trump card under it, the trump suit and the gone cards; at the
// right the table: six places, each attack card with the card that beat it laid over its lower half. My hand is sorted by
// suit with the trumps at the right end; cards I may not lay now are washed out.
// Attack: tap a card (more of one rank: tap each), then Attack. Defend: tap a card; when it beats more than one
// card on the table, tap the card to beat. Add: tap a fitting card. Take and Done are buttons.
CardTable {
    id: t
    gameId: "durak"
    title: "Durak"
    levelNote: "Gentle lays its lowest cards. Fair keeps its trumps and counts the gone cards. Strong also remembers the cards it saw taken and plays the last cards out in its head."
    showThem: false
    // A long hand keeps 9 mm of each card free. Upright the greater height gives it two rows (shell/cards/Hand.qml).
    // On its side that hand stays in one row at any height the table allows, so from 25 cards the page lays two rows of
    // its own in the same place, and the shared hand is left empty.
    handShare: land ? 0.3 : myCards.length > 16 ? 0.34 : 0.24
    readonly property var myCards: vv.hand || []
    readonly property bool twoRows: land && myCards.length > 24
    readonly property int rowCards: Math.ceil(myCards.length / 2)
    handCards: twoRows ? [] : myCards
    handActive: !!v && !over // a tap while another plays says who
    handMax: 250 * u
    readonly property var vv: v || ({})
    readonly property string step: vv.step || ""
    readonly property bool over: vv.phase === "over"
    readonly property var others: vv.others || []
    readonly property var tableCards: vv.table || []
    readonly property var playable: vv.playable || []
    readonly property var suitWords: ["spades", "hearts", "diamonds", "clubs"]
    property var sel: []        // faces picked for an attack of one rank
    property string beater: ""  // a card picked to beat, when it beats more than one card on the table

    onVChanged: { sel = []; beater = "" }
    picked: (step === "lead" ? sel : beater !== "" ? [beater] : []).map(f => myCards.indexOf(f)).filter(i => i >= 0)
    dims: {
        if (!canAct) return []
        const d = []
        for (let i = 0; i < myCards.length; i++) if (playable.indexOf(i) < 0) d.push(i)
        return d
    }
    myText: {
        if (!v || over) return over && twoRows ? "Your hand: " + myCards.length : ""
        const role = vv.role || ""
        const room = vv.room || 0
        if (role === "out") return "You are out: safe"
        if (step === "lead" && canAct) return "You attack · at most " + (vv.limit || 0) + (vv.limit === 1 ? " card" : " cards")
        if (role === "defend") return "You defend · " + openCount() + " open"
        if (role === "throw") return "You may add · room for " + room
        if (role === "attack") return "You attack"
        return "Your cards: " + myCards.length
    }
    function openCount() { return tableCards.filter(p => (p.by || []).length === 0).length }
    function rankOf(f) { return f.charAt(0) }
    function beatsOf(face) { const i = myCards.indexOf(face); return i >= 0 && vv.beats && vv.beats[i] ? vv.beats[i] : [] }
    // A box's name: the person by name (or "Player 2" off the room), a tablet place by its side.
    function nameOf(o) { const n = (o.name || "").toLowerCase(); return o.who === "person" ? (named ? lk.with : "Player 2") + " · " + n : "Tablet " + n }
    function roleWord(o) {
        return o.fool ? "the fool" : o.out ? "out" : o.role === "attack" ? "attacks" : o.role === "defend" ? "defends" : ""
    }
    function fill(o) { return o.who === "person" ? Theme.player2Fill : Theme.paper }
    function cardWord(n) { return n === 1 ? "1 card" : n + " cards" }

    onHandTapped: (i, face) => {
        if (over) return
        if (!canAct) {
            const o = others.find(x => x.turn)
            app.notice(vv.role === "out" ? "You are out of cards. The others play on." : o ? "Wait: " + nameOf(o) + " plays." : "Wait for your turn.")
            return
        }
        if (playable.indexOf(i) < 0) {
            app.notice(step === "defend" ? "This card beats no open card: beat with a higher card of the suit, or a trump."
                : "Add only a rank that lies on the table.")
            return
        }
        if (step === "lead") {
            const k = sel.indexOf(face)
            if (k >= 0) sel = sel.filter(f => f !== face)
            else if (sel.length > 0 && rankOf(sel[0]) !== rankOf(face)) sel = [face]
            else if (sel.length >= (vv.limit || 0)) app.notice("This bout holds at most " + cardWord(vv.limit || 0) + ".")
            else sel = sel.concat([face])
            return
        }
        if (step === "defend") {
            const b = beatsOf(face)
            if (b.length === 1) app.act({ beat: face, on: b[0] })
            else beater = beater === face ? "" : face
            return
        }
        app.act({ add: face })
    }
    function tableTapped(i) {
        if (!canAct || step !== "defend") return
        if (beater === "") { app.notice("First tap the card of your hand that beats it."); return }
        if (beatsOf(beater).indexOf(i) < 0) { app.notice("That card does not beat this one."); return }
        app.act({ beat: beater, on: i })
    }

    endText: {
        if (!over) return ""
        const games = vv.games || 0
        return (vv.why || "") + " Fool so far: you " + (vv.fools || 0) + " of " + games + (games === 1 ? " game." : " games.")
    }
    winWord: "You are safe"
    lossWord: v && v.mode === "tablet" ? "You are the fool" : named ? lk.with + " is the fool" : "They are the fool"

    actions: [
        Btn {
            u: t.u; text: "Attack"; strong: t.sel.length > 0
            visible: t.step === "lead" && t.canAct
            onClicked: t.sel.length === 0 ? t.app.notice("Tap a card first, or several of one rank.") : t.app.act({ lead: t.sel })
        },
        Btn {
            u: t.u; text: "Take"
            visible: !!t.vv.canTake && t.canAct
            onClicked: t.app.act({ take: true })
        },
        Btn {
            u: t.u; text: "Done"; strong: true
            visible: !!t.vv.canDone && t.canAct
            onClicked: t.app.act({ done: true })
        }
    ]

    // One other place: sign and name, its cards as a count and a few backs, its part and its last action.
    component Box: Rectangle {
        id: box
        property int r: 0
        readonly property var o: t.others[r] || ({})
        readonly property bool turn: !!o.turn
        readonly property int pad: Math.round(12 * t.u)
        radius: Math.round(14 * t.u); antialiasing: true
        color: t.fill(o)
        border.width: turn ? Math.round(8 * t.u) : Theme.outline
        border.color: turn ? Theme.target : Theme.ink
        Sign {
            id: sign
            x: box.pad + Math.round(4 * t.u); y: box.pad + Math.round(4 * t.u)
            width: Math.round(Theme.body * t.u); height: width
            kind: Theme.seatSigns[box.r + 1]; colour: Theme.ink
        }
        Label {
            anchors.left: sign.right; anchors.leftMargin: box.pad; anchors.right: parent.right; anchors.rightMargin: box.pad
            anchors.verticalCenter: sign.verticalCenter
            elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
            text: t.nameOf(box.o) + (box.turn ? "  ◀" : "")
        }
        Label {
            x: box.pad + Math.round(4 * t.u); width: parent.width - 2 * x
            y: sign.y + sign.height + box.pad
            elide: Text.ElideRight; font.pixelSize: Math.round(Theme.body * t.u)
            text: t.cardWord(box.o.count || 0) + (t.roleWord(box.o) !== "" ? " · " + t.roleWord(box.o) : "")
        }
        Label {
            x: box.pad + Math.round(4 * t.u); width: parent.width - 2 * x
            anchors.bottom: parent.bottom; anchors.bottomMargin: box.pad
            elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u)
            text: (box.o.last || "") !== "" ? box.o.last : "Fool " + (box.o.fools || 0) + " times"
        }
    }

    Item {
        id: table
        anchors.fill: parent
        readonly property int pad: Math.round(16 * t.u)
        readonly property int n: Math.max(1, t.others.length)
        readonly property int boxH: Math.round(Theme.body * t.u * 3.2 + Theme.small * t.u * 1.4 + 4 * pad)
        readonly property int boxW: Math.min(Math.round(560 * t.u), Math.floor((width - (n - 1) * pad) / n))
        // The deck column at the left, the six places of the bout at the right: three by two upright, six in a
        // row on its side.
        readonly property int areaY: boxH + 2 * pad
        readonly property int areaH: height - areaY
        readonly property int deckW: Math.round(Math.min(width * 0.24, 330 * t.u))
        readonly property int cols: t.land ? 6 : 3
        readonly property int rowsN: t.land ? 1 : 2
        readonly property int areaW: width - deckW - 2 * pad
        // a pair takes 1.3 card widths and 1.42 * 1.45 card heights
        readonly property int cw: Math.floor(Math.min((areaW - (cols - 1) * pad) / cols / 1.3, (areaH - (rowsN - 1) * pad) / rowsN / (1.42 * 1.45), 240 * t.u))
        readonly property int ch: Math.round(cw * 1.42)

        Repeater {
            model: 3
            Box {
                r: index
                visible: index < t.others.length
                width: table.boxW; height: table.boxH
                x: Math.round((table.width - table.n * table.boxW - (table.n - 1) * table.pad) / 2) + index * (table.boxW + table.pad)
                y: 0
            }
        }

        // The deck: the stock as a back with its count, the trump card under it while it lies there, else the
        // trump suit's sign; the gone cards as a count.
        Column {
            id: deck
            x: 0; y: table.areaY; width: table.deckW
            spacing: Math.round(10 * t.u)
            readonly property int cw: Math.min(Math.round(table.deckW * 0.62), Math.round(table.areaH / 1.42 / 2.4))
            Item {
                width: parent.width; height: Math.round(deck.cw * 1.42 + deck.cw * 0.5)
                Card {
                    visible: (t.vv.trumpCard || []).length > 0
                    u: t.u; width: deck.cw; height: Math.round(deck.cw * 1.42)
                    x: Math.round(deck.cw * 0.35); y: Math.round(deck.cw * 0.5)
                    face: (t.vv.trumpCard || [""])[0] || ""
                }
                Card {
                    visible: (t.vv.stockCount || 0) > 1 || (t.vv.stockCount || 0) === 1 && (t.vv.trumpCard || []).length === 0
                    u: t.u; width: deck.cw; height: Math.round(deck.cw * 1.42); face: ""
                }
                Rectangle {
                    visible: (t.vv.stockCount || 0) === 0
                    width: deck.cw; height: Math.round(deck.cw * 1.42); radius: Math.round(deck.cw * 0.09); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
                }
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap; font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
                text: "Stock " + (t.vv.stockCount || 0)
            }
            Row {
                spacing: Math.round(10 * t.u)
                Label { font.bold: true; font.pixelSize: Math.round(Theme.body * t.u); text: "Trump" }
                Suit { width: Math.round(Theme.body * t.u); height: width; s: t.vv.trump || 0 }
                Label { font.pixelSize: Math.round(Theme.body * t.u); text: t.suitWords[t.vv.trump || 0] || "" }
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * t.u)
                text: "Gone " + (t.vv.goneCount || 0)
            }
        }

        // The bout: six places; each attack card with its beating card over it, shifted down and right.
        Repeater {
            model: 6
            Item {
                id: slot
                readonly property var p: t.tableCards[index] || null
                readonly property bool open: !!p && (p.by || []).length === 0
                readonly property bool target: open && t.beater !== "" && t.beatsOf(t.beater).indexOf(index) >= 0
                // all six places show: a free one as an outline, so the bout's room is plain to see
                width: Math.round(table.cw * 1.3); height: Math.round(table.ch * 1.45)
                x: table.deckW + 2 * table.pad + (index % table.cols) * (width + table.pad)
                y: table.areaY + Math.floor(index / table.cols) * (height + table.pad)
                Rectangle {
                    visible: !slot.p
                    width: table.cw; height: table.ch; radius: Math.round(table.cw * 0.09); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
                    Label {
                        anchors.centerIn: parent; width: parent.width - 2 * table.pad; wrapMode: Text.Wrap
                        horizontalAlignment: Text.AlignHCenter; font.pixelSize: Math.round(Theme.small * t.u); color: Theme.grey3
                        text: index === 0 ? "The table" : ""
                    }
                }
                Card {
                    visible: !!slot.p
                    u: t.u; width: table.cw; height: table.ch
                    face: slot.p ? slot.p.a : ""
                    selected: slot.target
                }
                Card {
                    visible: !!slot.p && !slot.open
                    u: t.u; width: table.cw; height: table.ch
                    x: Math.round(table.cw * 0.3); y: Math.round(table.ch * 0.45)
                    face: slot.p && (slot.p.by || []).length > 0 ? slot.p.by[0] : ""
                }
                MouseArea {
                    anchors.fill: parent
                    enabled: slot.open && t.canAct && t.step === "defend"
                    onClicked: t.tableTapped(index)
                }
            }
        }
    }

    // The two rows of a long hand on its side; taps, picks and washed-out cards keep their places in the whole hand.
    Repeater {
        model: t.twoRows ? 2 : 0
        Hand {
            required property int index
            readonly property int from: index * t.rowCards
            width: parent.width; height: Math.floor(t.handH / 2)
            y: t.height - t.gap - t.handH + index * height - parent.y
            u: t.u; maxCard: t.handMax
            cards: t.myCards.slice(from, from + t.rowCards)
            picked: t.picked.map(i => i - from)
            dims: t.dims.map(i => i - from)
            active: t.handActive
            onTapped: (i, face) => t.handTapped(from + i, face)
        }
    }

    sheetExtra: [
        Choice {
            id: seats; width: parent ? parent.width : 0; u: t.u; title: "Players"
            value: t.vv.places || 2
            options: [[2, "2"], [3, "3"], [4, "4"]]
        },
        Label {
            width: parent ? parent.width : 0; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * t.u)
            text: "Against the tablet it plays the other places. On two tablets it plays any place beyond the two of you."
        }
    ]
    options: function () { return ({ seats: seats.value }) }
}
