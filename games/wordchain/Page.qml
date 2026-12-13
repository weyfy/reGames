import QtQuick
import "../../shell"

// Word chain. The chain of this round stands in a list, newest at the bottom: its number, the word in capitals
// and who entered it. The newest word has a heavy frame and its last letter underlined: the next word begins
// with it. Older words lie behind Older and Newer, a page at a time, so nothing scrolls; the places still
// empty on the newest page show their number and a ruled line. Under the list the word
// being typed shows large; Enter sends it, and the helper (or the room on two tablets) checks it against the
// list and says the reason of a refusal. The keys are those of Word steps. "I have none" gives the round away.
// After a round a card shows how it ended and three words that would have fitted. The person to move is bold
// and underlined, with colour also green: the mark reads without colour.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property bool land: app.landscape
    // On two tablets (v.duo, kit/duo) the game room checks each word; this tablet plays one side only.
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool de: !!v && v.lang === "de"
    readonly property var chain: v ? v.chain : []
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk) && !app.busy
        && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === 0)
    property string typed: ""
    // A new word in the chain or a new round clears the typed word and the paging; a view sent again (a refused
    // word) keeps both, so the player mends the word instead of typing it anew.
    readonly property string chainKey: v ? v.round + ":" + chain.join(" ") : ""
    onChainKeyChanged: { typed = ""; back = 0 }

    function up(c) { return c === "ß" ? "ß" : c.toUpperCase() }
    function upWord(w) { return [...w].map(up).join("") }
    // The name of a side: "You", the other person, the tablet with its level, or a numbered player.
    function nameOf(side) {
        if (!v || side < 0) return ""
        if (duo) return side === duo.side ? "You" : duoThey
        if (v.mode === "tablet") return side === 0 ? "You" : "Tablet, " + Levels.seat(v.level, 3)
        return "Player " + (side + 1)
    }
    function shortName(side) { return v && v.mode === "tablet" && side === 1 ? "The tablet" : nameOf(side) }
    function type(c) {
        if (!myTurn) { app.notice(page.waitLine(), false); return }
        if ([...typed].length < 24) typed += c
    }
    function erase() { typed = [...typed].slice(0, -1).join("") }
    function enter() {
        if (!myTurn) { app.notice(page.waitLine(), false); return }
        if ([...typed].length < 3) { app.notice("A word has at least 3 letters.", false); return }
        app.act({ word: typed })
    }
    function waitLine() {
        if (!v || v.over) return "The game is over."
        if (lk && !card.free) return "Wait: the game room is busy."
        if (v.mode === "tablet") return v.turn === 1 ? "Wait: the tablet is thinking." : "Wait a moment."
        if (duo) return duoThey === "They" ? "Wait for the other player's word." : "Wait for " + duoThey + "'s word."
        return "Wait: " + nameOf(v.turn) + " is at turn."
    }
    function status() {
        if (!v || v.over) return ""
        const who = nameOf(v.turn)
        if (v.mode === "tablet" && v.turn === 1) return "The tablet looks for a word with " + v.need.toUpperCase() + "."
        return (who === "You" ? "Your" : who + ":") + " word with " + v.need.toUpperCase() + "."
    }
    // The round before: how it ended, and the words that would have fitted.
    function roundLine(l) {
        if (!l) return ""
        const loser = shortName(l.loser), winner = shortName(1 - l.loser)
        const fits = l.fits && l.fits.length ? " Words that would have fitted: " + l.fits.map(upWord).join(", ") + "." : ""
        if (l.why === "long") return "The chain is 500 words long. " + winner + " entered the last word and wins the round."
        return loser + " had no word after " + upWord(l.word) + "." + fits
    }

    readonly property var kbRows: de ? ["qwertzuiopü", "asdfghjklöä", "yxcvbnmß"] : ["qwertyuiop", "asdfghjkl", "zxcvbnm"]
    readonly property int gap: Math.round(14 * u)
    readonly property int margin: Math.round(40 * u)
    readonly property int kbW: land ? Math.round(width * 0.5) - margin : width - 2 * margin
    readonly property int perRow: de ? 11 : 10
    readonly property int key: Math.floor((kbW - (perRow - 1) * gap) / perRow)
    readonly property int keyH: Math.round((land ? 150 : 124) * u) // on its side the keys are narrow: taller to aim at
    readonly property int kbH: 3 * keyH + 2 * gap
    // The chain's side: upright above the typed word and the keys, on its side the left half.
    readonly property int areaY: bar.height + Math.round(24 * u)
    readonly property int areaW: land ? width - kbW - 3 * margin : width - 2 * margin
    readonly property int areaH: (land ? height - Math.round(40 * u) : typing.y - Math.round(24 * u)) - areaY
    readonly property int rowH: Math.round((land ? 84 : 96) * u)
    // The rows of the list: what fits between the score line and the page buttons.
    readonly property int rows: Math.max(3, Math.floor((areaH - score.height - pager.height - 2 * Math.round(20 * u)) / rowH))
    property int back: 0 // pages back from the newest
    readonly property int pageEnd: Math.max(0, chain.length - back * rows)
    readonly property int pageStart: Math.max(0, pageEnd - rows)

    Bar {
        id: bar
        app: page.app; title: "Word chain"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.bar(page.status()))
            : page.lk ? card.note : page.status()
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    // A keyboard cover types too.
    Item {
        focus: true
        Component.onCompleted: forceActiveFocus()
        Keys.onPressed: (e) => {
            if (e.key === Qt.Key_Backspace) { page.erase(); e.accepted = true }
            else if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter) { page.enter(); e.accepted = true }
            else if (e.text.length === 1 && page.v && page.v.alpha.indexOf(e.text.toLowerCase()) >= 0) { page.type(e.text.toLowerCase()); e.accepted = true }
        }
    }

    Item {
        id: area
        visible: !!page.v
        x: page.margin; y: page.areaY; width: page.areaW; height: page.areaH

        // The score: rounds won by each side, the side at turn bold and underlined.
        Row {
            id: score
            spacing: Math.round(24 * page.u)
            Repeater {
                model: 2
                Rectangle {
                    readonly property bool atTurn: !!page.v && !page.v.over && page.v.turn === index
                    width: Math.round(Math.min(nameL.implicitWidth + 60 * page.u, (area.width - 3 * score.spacing) / 2.6)); height: Math.round(96 * page.u)
                    radius: height / 2; antialiasing: true
                    color: Theme.paper
                    border.width: atTurn ? Theme.outline * 2 : Theme.outline
                    border.color: atTurn && Theme.on ? Theme.good : Theme.ink
                    Label {
                        id: nameL
                        anchors.centerIn: parent; width: Math.min(implicitWidth, parent.width - Math.round(40 * page.u)); elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.body * page.u); font.bold: parent.atTurn; font.underline: parent.atTurn
                        text: page.v ? page.nameOf(index) + "  " + page.v.wins[index] : ""
                    }
                }
            }
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
                text: page.v ? "Round " + page.v.round + ". Three rounds win." : ""
            }
        }

        // The chain: one page of words, newest at the bottom.
        Column {
            id: list
            y: score.height + Math.round(20 * page.u)
            width: parent.width
            Repeater {
                id: rep
                model: page.rows
                Item {
                    readonly property int i: page.pageStart + index
                    readonly property bool filled: i < page.pageEnd
                    readonly property string w: filled ? page.chain[i] || "" : ""
                    readonly property bool newest: filled && i === page.chain.length - 1
                    width: list.width; height: page.rowH
                    // A place for a word still to come: its number and a thin ruled line.
                    Rectangle {
                        visible: !parent.filled
                        x: Math.round(118 * page.u); width: parent.width - x - Math.round(24 * page.u)
                        y: Math.round(parent.height * 0.72); height: Theme.line; color: Theme.grey2
                    }
                    Rectangle {
                        visible: parent.newest
                        anchors.fill: parent; anchors.margins: Math.round(4 * page.u)
                        radius: Math.round(10 * page.u); antialiasing: true
                        color: "transparent"; border.width: Theme.outline * 2; border.color: Theme.ink
                    }
                    Label {
                        id: no
                        x: Math.round(14 * page.u); width: Math.round(80 * page.u); anchors.verticalCenter: parent.verticalCenter
                        horizontalAlignment: Text.AlignRight
                        font.pixelSize: Math.round(Theme.body * page.u); text: parent.i + 1
                        color: parent.filled ? Theme.grey3 : Theme.grey2
                    }
                    Row {
                        id: letters
                        x: no.x + no.width + Math.round(24 * page.u); anchors.verticalCenter: parent.verticalCenter
                        readonly property var ls: [...parent.w]
                        readonly property bool mark: parent.newest
                        Repeater {
                            model: letters.ls.length
                            Label {
                                readonly property bool tail: letters.mark && index === letters.ls.length - 1
                                font.pixelSize: Math.round((page.land ? 54 : 62) * page.u); font.bold: letters.mark
                                font.underline: tail
                                color: tail && Theme.on ? Theme.good : Theme.ink
                                text: page.up(letters.ls[index])
                            }
                        }
                    }
                    Label {
                        anchors.right: parent.right; anchors.rightMargin: Math.round(24 * page.u); anchors.verticalCenter: parent.verticalCenter
                        width: Math.max(0, parent.width - letters.x - letters.width - Math.round(60 * page.u)); horizontalAlignment: Text.AlignRight
                        elide: Text.ElideRight; color: Theme.grey3
                        font.pixelSize: Math.round(Theme.small * page.u)
                        text: !page.v || !parent.filled ? "" : parent.i === 0 ? "drawn" : page.nameOf((page.v.first + parent.i - 1) % 2)
                    }
                }
            }
        }

        // Older and Newer page through the chain; "I have none" gives the round away.
        Row {
            id: pager
            y: parent.height - height
            spacing: Math.round(20 * page.u)
            Btn { u: page.u; text: "Older"; enabled: page.pageStart > 0; onClicked: page.back++ }
            Btn { u: page.u; text: "Newer"; enabled: page.back > 0; onClicked: page.back = Math.max(0, page.back - 1) }
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
                text: page.chain.length > page.rows ? "Words " + (page.pageStart + 1) + " to " + page.pageEnd + " of " + page.chain.length : ""
            }
        }
        Btn {
            anchors.right: parent.right; y: pager.y
            u: page.u; text: "I have none"; enabled: page.myTurn
            onClicked: page.app.act({ none: true })
        }
    }

    // The word being typed, large, with the letter it must begin with.
    Column {
        id: typing
        visible: !!page.v
        x: page.land ? page.width - page.kbW - page.margin : page.margin
        width: page.land ? page.kbW : page.width - 2 * page.margin
        y: page.land ? page.areaY + Math.round(20 * page.u) : kb.y - height - Math.round(40 * page.u)
        spacing: Math.round(10 * page.u)
        Label {
            width: parent.width; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v || page.v.over ? "" : page.myTurn ? (page.v.mode === "two" && !page.duo ? page.nameOf(page.v.turn) + ", your" : "Your") + " word begins with " + page.v.need.toUpperCase() + ":"
                : page.waitLine()
        }
        Item {
            width: parent.width; height: Math.round(150 * page.u)
            Label {
                id: big
                anchors.horizontalCenter: parent.horizontalCenter; anchors.bottom: baseLine.top
                width: Math.min(implicitWidth, parent.width); elide: Text.ElideLeft
                font.pixelSize: Math.round(120 * page.u); font.bold: true
                text: page.upWord(page.typed)
            }
            Rectangle {
                id: baseLine
                anchors.bottom: parent.bottom; anchors.horizontalCenter: parent.horizontalCenter
                width: Math.max(Math.round(500 * page.u), big.width + Math.round(40 * page.u)); height: Math.round(6 * page.u)
                color: page.myTurn ? Theme.ink : Theme.grey2
            }
        }
    }

    // The width of the longer word of the two wide keys at the body size.
    TextMetrics { id: wideWord; font.family: Theme.sans; font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: "Delete" }

    // The keys of Word steps; grey while it is not your turn.
    Column {
        id: kb
        visible: !!page.v
        spacing: page.gap
        x: page.land ? page.width - page.kbW - page.margin + Math.round((page.kbW - width) / 2) : Math.round((page.width - width) / 2)
        y: page.height - height - Math.round(40 * page.u)
        Repeater {
            model: page.kbRows
            Row {
                id: keyRow
                readonly property bool lastRow: index === 2
                readonly property string keys: modelData
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: page.gap
                Repeater {
                    model: keyRow.keys.length
                    Rectangle {
                        readonly property string ch: keyRow.keys[index]
                        readonly property bool down: keyTouch.pressed && page.myTurn
                        width: page.key; height: page.keyH; antialiasing: true; radius: Math.round(8 * page.u)
                        color: down ? Theme.pressed : Theme.paper
                        border.width: Theme.outline; border.color: page.myTurn ? Theme.ink : Theme.grey2
                        Label {
                            anchors.centerIn: parent; text: page.up(parent.ch)
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                            color: parent.down ? Theme.paper : page.myTurn ? Theme.ink : Theme.grey3 // as a shell button that cannot be pressed
                        }
                        MouseArea { id: keyTouch; anchors.fill: parent; anchors.margins: -page.gap / 2; onClicked: page.type(parent.ch) }
                    }
                }
                readonly property int wide: Math.floor(((page.perRow - modelData.length) * page.key + (page.perRow - modelData.length - 2) * page.gap) / 2)
                // On its side in German the two wide keys are narrow: their words go a size smaller, whole.
                readonly property real wideText: wideWord.width > wide - 20 * page.u ? Theme.small : Theme.body
                Btn { visible: keyRow.lastRow; u: page.u; text: "Delete"; textSize: keyRow.wideText; width: keyRow.wide; height: page.keyH
                      enabled: page.typed.length > 0; onClicked: page.erase() }
                Btn { visible: keyRow.lastRow; u: page.u; text: "Enter"; textSize: keyRow.wideText; strong: true; width: keyRow.wide; height: page.keyH
                      enabled: page.myTurn && [...page.typed].length >= 3; onClicked: page.enter() }
            }
        }
    }

    // The round before: how it ended. It stays until OK; the next round has begun under it.
    property int seenRound: 0
    Rectangle {
        id: roundCard
        visible: !!page.v && !!page.v.last && !page.v.over && page.seenRound !== page.v.round
        width: Math.min(page.width - 2 * page.margin, Math.round(1200 * page.u)); height: roundCol.height + Math.round(80 * page.u)
        anchors.centerIn: parent
        radius: Math.round(20 * page.u); antialiasing: true
        color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
        MouseArea { anchors.fill: parent } // a tap on the card does not reach the keys under it
        Column {
            id: roundCol
            x: Math.round(40 * page.u); y: Math.round(40 * page.u); width: parent.width - 2 * x
            spacing: Math.round(24 * page.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.title * page.u); font.bold: true
                text: !page.v || !page.v.last ? "" : "Round " + (page.v.round - 1) + ": " + page.shortName(1 - page.v.last.loser) + (page.shortName(1 - page.v.last.loser) === "You" ? " win" : " wins")
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u)
                text: !page.v || !page.v.last ? "" : page.roundLine(page.v.last) + " " + page.shortName(page.v.last.loser)
                    + (page.shortName(page.v.last.loser) === "You" ? " begin" : " begins") + " the next round with " + page.upWord(page.chain[0] || "") + "."
            }
            Btn { u: page.u; strong: true; text: "OK"; onClicked: page.seenRound = page.v.round }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over || page.duo ? "" : page.v.mode === "two" || page.v.winner === 0 ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? page.nameOf(page.v.winner) + " wins" : "You win"
        lossWord: "The tablet wins"
        text: !page.v ? "" : "Rounds: " + page.nameOf(0) + " " + page.v.wins[0] + ", " + page.nameOf(1) + " " + page.v.wins[1] + ". "
            + page.roundLine(page.v.last)
        onAgain: page.app.newGame({ mode: page.v.mode, lang: page.v.lang, level: page.v.level })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk
        text: !page.duo || !page.v ? "" : together ? waiting : "Games: you " + page.duo.me + ", they " + page.duo.they + ". "
            + page.roundLine(page.v.last) + (waiting !== "" ? " " + waiting : "") }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Word chain"; onNewGame: newSheet.open() }

    WhoSheet {
        id: newSheet
        app: page.app; game: "wordchain"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked", lang: lang.value })
        onStart: (way) => page.app.newGame({ mode: way, lang: lang.value, level: lv.value })
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && page.v.mode === "tablet" ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.v ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
    }
}
