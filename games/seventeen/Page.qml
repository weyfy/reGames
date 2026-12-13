import QtQuick
import "../../shell"
import "../../shell/cards"

// Seventeen and four: one person against the tablet as the dealer, for play chips only. The dealer's hand lies
// above, one card face down until the person stands; the person's hand (two after a split) lies below, each
// with its count as a number. While a round runs, four large buttons (Card, Stand, Double, Split) stand under
// the hands, only the legal ones black; between rounds the stake row (1, 5, 10, 25) and Deal stand there.
// Upright the tools lie under the table; on its side they lie on the right. The helper holds every rule; this
// page draws the view and sends taps. Each part binds to plain values of the view, so a new view redraws
// only what changed; the dealer's card that turns over draws from black once (Clean).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var vv: v || ({})
    readonly property bool land: app.landscape
    readonly property bool playing: vv.phase === "play"
    readonly property bool broke: vv.phase === "broke"
    readonly property var hands: vv.hands || []
    property int chosen: vv.stake || 10 // the stake the row shows chosen; the next Deal sends it
    // Records (helper/records.go): each finished round counts once and may raise the highest stack. The round
    // that empties the stack is counted by the end card. A game opened again counts nothing new.
    property int seenRounds: -1
    onVChanged: {
        const w = v || ({})
        chosen = w.stake || 10
        const r = w.rounds || 0
        if (seenRounds >= 0 && r > seenRounds && w.phase === "stake")
            app.ended({ game: app.gameId, result: w.net > 0 ? "win" : w.net < 0 ? "loss" : "draw", top: 0, together: false, me: "", other: "" })
        seenRounds = v ? r : -1
    }

    readonly property int gap: Math.round(24 * u)
    readonly property int pad: Math.round(36 * u)
    readonly property int toolsW: land ? Math.round(560 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(Theme.touch * 1.4 * u) * 2 + 3 * gap
    readonly property int sayH: Math.round(Theme.big * 1.5 * u)
    // The table: the dealer's row and up to two rows of hands; a card as large as the height and width allow, so
    // the rows fill the table and leave no wide band of bare paper (with one hand upright about a real card's size).
    readonly property int tableW: width - toolsW - 2 * pad
    readonly property int tableH: height - bar.height - toolsH - 2 * gap
    readonly property int rows: Math.max(2, 1 + hands.length)
    // The longest row: each card in it keeps at least 36 % of its width in sight (the rank and suit in its corner).
    readonly property int most: Math.max(2, (vv.dealer || []).length, ...hands.map(h => (h.cards || []).length))
    readonly property int ch: Math.max(0, Math.min(Math.floor(tableW / (1 + 0.36 * (most - 1)) * 1.42),
        Math.floor((tableH - rows * sayH - (rows + 1) * gap) / rows)))
    // When the width keeps the cards smaller, the height left over goes evenly between the rows.
    readonly property int lift: Math.max(0, Math.floor((tableH - rows * (sayH + ch) - (rows + 1) * gap) / rows))
    readonly property int cw: Math.round(ch / 1.42)

    function say(n) { return n === 1 ? "1 chip" : n + " chips" }
    function resultText(h) {
        switch (h.result) {
        case "win": return "Won " + say(h.back - h.stake)
        case "natural": return "21 from two cards: won " + say(h.back - h.stake)
        case "push": return "Even: stake back"
        case "loss": return h.count > 21 ? "Over 21: lost " + say(h.stake) : "Lost " + say(h.stake)
        }
        return ""
    }

    Bar {
        id: bar
        app: page.app; title: "Seventeen and four"; width: parent.width
        status: page.vv.status || ""
    }

    // One hand of cards in a row: each card overlaps the one before, by as much as the width needs.
    component CardRow: Item {
        id: cardRow
        property var faces: []
        readonly property int n: faces.length
        readonly property int step: n < 2 ? 0 : Math.min(Math.round(page.cw * 0.62), Math.floor((width - page.cw) / (n - 1)))
        height: page.ch
        Repeater {
            id: rep; readonly property var items: cardRow.faces
            readonly property int n: items.length
            onNChanged: fit(); Component.onCompleted: fit()
            function fit() { while (cardRows.count > n) cardRows.remove(cardRows.count - 1); while (cardRows.count < n) cardRows.append({ slot: cardRows.count }) }
            model: ListModel { id: cardRows }
            Card {
                readonly property string modelData: rep.items[index] || ""
                x: index * cardRow.step; width: page.cw; height: page.ch; u: page.u; twoTone: true
                face: modelData
                Clean { look: parent.face }
            }
        }
    }

    // The dealer: the count of the open cards, then the cards.
    Item {
        id: dealer
        x: page.pad; y: bar.height + page.gap
        width: page.tableW; height: page.sayH + page.ch
        Label {
            width: parent.width; height: page.sayH; verticalAlignment: Text.AlignVCenter
            font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
            text: (page.vv.dealer || []).length === 0 ? "Dealer"
                : "Dealer: " + page.vv.dealerCount + (page.playing ? " showing, one card face down" : "")
        }
        CardRow { y: page.sayH; width: parent.width; faces: page.vv.dealer || [] }
    }

    // The person's hands: one row each, with its count, stake and result.
    Repeater {
        id: handRep; readonly property var items: page.hands
        readonly property int n: items.length
        onNChanged: fit(); Component.onCompleted: fit()
        function fit() { while (handRows.count > n) handRows.remove(handRows.count - 1); while (handRows.count < n) handRows.append({ slot: handRows.count }) }
        model: ListModel { id: handRows }
        Rectangle {
            readonly property var h: handRep.items[index] || ({})
            x: page.pad - page.gap / 2; y: dealer.y + dealer.height + page.gap + page.lift + index * (page.sayH + page.ch + page.gap + page.lift)
            width: page.tableW + page.gap; height: page.sayH + page.ch + page.gap / 2
            antialiasing: true; radius: Math.round(14 * page.u)
            // The hand in play wears a heavy frame (blue with colour); the others none.
            color: "transparent"
            border.width: h.now && page.hands.length > 1 ? Theme.outline * 2 : 0
            border.color: Theme.on ? Theme.select : Theme.ink
            Label {
                x: page.gap / 2; width: parent.width - page.gap; height: page.sayH; verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Theme.big * page.u); font.bold: true; elide: Text.ElideRight
                text: (page.hands.length > 1 ? "Hand " + (index + 1) + ": " : "You: ") + (h.count || 0)
                    + (h.soft && h.count < 21 && !h.result ? " (an ace as 11)" : "")
                    + "   Stake " + (h.stake || 0) + (h.doubled ? ", doubled" : "")
                    + (h.result ? "   " + page.resultText(h) : "")
            }
            CardRow { x: page.gap / 2; y: page.sayH; width: parent.width - page.gap; faces: parent.h.cards || [] }
        }
    }
    Label {
        visible: page.hands.length === 0
        x: page.pad; y: dealer.y + dealer.height + page.gap + page.lift; width: page.tableW
        wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
        text: "Choose a stake, then Deal. Come nearer to 21 than the dealer, without going over."
    }

    // The tools: the chips, then the four buttons during a round, or the stake row between rounds.
    Column {
        id: tools
        x: page.land ? page.width - page.toolsW : page.pad
        y: page.land ? bar.height + page.gap : page.height - page.toolsH
        width: page.land ? page.toolsW - page.pad : page.width - 2 * page.pad
        spacing: page.gap
        readonly property int bh: Math.round(Theme.touch * 1.4 * page.u)
        readonly property int cols: page.land ? 2 : 4
        readonly property int bw: Math.floor((width - (cols - 1) * page.gap) / cols)
        Label {
            visible: page.land
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            text: "Chips: " + (page.vv.chips || 0) + "\nHighest: " + (page.vv.high || 0) + "\nRounds: " + (page.vv.rounds || 0)
        }
        Flow {
            visible: page.playing
            width: parent.width; spacing: page.gap
            Btn { width: tools.bw; height: tools.bh; u: page.u; textSize: Theme.big; text: "Card"; enabled: !!page.vv.card; onClicked: page.app.act({ card: true }) }
            Btn { width: tools.bw; height: tools.bh; u: page.u; textSize: Theme.big; text: "Stand"; enabled: !!page.vv.stand; onClicked: page.app.act({ stand: true }) }
            Btn { width: tools.bw; height: tools.bh; u: page.u; textSize: Theme.big; text: "Double"; enabled: !!page.vv.double; onClicked: page.app.act({ double: true }) }
            Btn { width: tools.bw; height: tools.bh; u: page.u; textSize: Theme.big; text: "Split"; enabled: !!page.vv.split; onClicked: page.app.act({ split: true }) }
        }
        Label {
            visible: !page.playing && !page.broke
            width: parent.width; font.pixelSize: Math.round(Theme.body * page.u)
            text: page.land ? "Stake" : "Stake   (chips " + (page.vv.chips || 0) + ", highest " + (page.vv.high || 0) + ", rounds " + (page.vv.rounds || 0) + ")"
        }
        Flow {
            visible: !page.playing && !page.broke
            width: parent.width; spacing: page.gap
            readonly property int sw: Math.floor((width - (page.land ? 1 : 4) * page.gap) / (page.land ? 2 : 5))
            Repeater {
                model: 4
                Btn {
                    readonly property int s: (page.vv.stakes || [1, 5, 10, 25])[index]
                    width: parent.sw; height: tools.bh; u: page.u; textSize: Theme.big
                    text: s; on: page.chosen === s
                    enabled: !!page.vv.stakeOk && !!page.vv.stakeOk[index]
                    onClicked: page.chosen = s
                }
            }
            Btn {
                width: page.land ? parent.width : parent.sw; height: tools.bh; u: page.u; textSize: Theme.big; strong: true
                text: "Deal"; enabled: (page.vv.chips || 0) >= page.chosen
                onClicked: page.app.act({ deal: page.chosen })
            }
        }
        Btn {
            visible: page.broke
            width: parent.width; height: tools.bh; u: page.u; textSize: Theme.big; strong: true
            text: "New stack"; onClicked: page.app.act({ again: true })
        }
    }

    // No chips left: the end card says so; Again gives a new stack.
    EndCard {
        app: page.app
        result: page.broke ? "loss" : ""
        lossWord: "No chips left"
        text: "Highest stack " + (page.vv.high || 0) + " chips, " + (page.vv.rounds || 0) + ((page.vv.rounds || 0) === 1 ? " round" : " rounds") + ". Again gives a new stack of 100."
        onAgain: page.app.act({ again: true })
    }
}
