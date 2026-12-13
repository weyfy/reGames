import QtQuick
import "../../shell"

// Ghost. The row of letters stands large in the middle, one tile a letter. A tap on a key puts that letter in a
// dashed tile at the end of the row; Enter adds it, so a slip of the finger costs nothing. Doubt asks the player
// before for a word; that player types a whole word, which shows large, and Enter sends it. Each side's lost
// rounds show as the letters of GHOST (German GEIST): a letter won has a heavy frame and a grey fill, an empty
// place a thin grey one. The side at turn is bold and underlined. After a round a card says how it ended.
// The helper (or the room on two tablets) holds every rule and the word list; the page only shows and sends.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property bool land: app.landscape
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool de: !!v && v.lang === "de"
    readonly property string row: v ? v.row : ""
    readonly property bool doubted: !!v && v.doubt
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk) && !app.busy
        && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === 0)
    // Doubted, I answer with a word: it starts with the row.
    readonly property bool answering: myTurn && doubted
    property string pending: ""   // the letter to add, until Enter
    property string typed: ""     // the word that answers a doubt
    readonly property string stamp: v ? v.round + "/" + row + "/" + doubted : ""
    onStampChanged: { pending = ""; typed = answering ? row : "" }
    onAnsweringChanged: typed = answering ? row : ""

    function up(c) { return c === "ß" ? "ß" : c.toUpperCase() }
    function upWord(w) { return [...w].map(up).join("") }
    function nameOf(side) {
        if (!v || side < 0) return ""
        if (duo) return side === duo.side ? "You" : duoThey
        if (v.mode === "tablet") return side === 0 ? "You" : "Tablet, " + Levels.seat(v.level, 3)
        return "Player " + (side + 1)
    }
    function subj(side) { return v && v.mode === "tablet" && side === 1 ? "The tablet" : nameOf(side) }
    function obj(side) { const s = subj(side); return s === "You" ? "you" : s === "The tablet" ? "the tablet" : s }
    function key(c) {
        if (!myTurn) { app.notice(waitLine(), false); return }
        if (answering) { if ([...typed].length < 24) typed += c }
        else pending = c
    }
    function erase() {
        if (answering) typed = [...typed].slice(0, -1).join("")
        else pending = ""
    }
    function enter() {
        if (!myTurn) { app.notice(waitLine(), false); return }
        if (answering) {
            if ([...typed].length < v.minWord) { app.notice("The word needs at least " + v.minWord + " letters.", false); return }
            app.act({ word: typed })
        } else if (pending === "") app.notice("Tap a letter first, then Enter.", false)
        else app.act({ letter: pending })
    }
    function waitLine() {
        if (!v || v.over) return "The game is over."
        if (lk && !card.free) return "Wait: the game room is busy."
        if (v.mode === "tablet") return v.turn === 1 ? "Wait: the tablet is thinking." : "Wait a moment."
        if (duo) return duoThey === "They" ? "Wait for the other player." : "Wait for " + duoThey + "."
        return "Wait: " + nameOf(v.turn) + " is at turn."
    }
    function status() {
        if (!v || v.over) return ""
        if (v.mode === "tablet" && v.turn === 1) return doubted ? "You doubt the row: the tablet shows a word." : "The tablet adds a letter."
        const who = nameOf(v.turn)
        if (doubted) return (who === "You" ? "Your row is doubted: show a word that begins with " : who + ": show a word that begins with ") + upWord(row) + "."
        return (who === "You" ? "Your turn: add a letter" : who + ": add a letter") + (row !== "" ? ", or doubt the row." : ".")
    }
    // The line under the row: what the player at turn does now.
    function guide() {
        if (!v || v.over) return ""
        if (doubted) return answering ? "Doubted: show a word that begins with " + upWord(row) + "."
            : subj(v.turn) + " must show a word that begins with " + upWord(row) + "."
        if (!myTurn) return waitLine()
        if (row === "") return "The row is empty. Tap a letter, then Enter: it begins the row."
        return "Tap a letter, then Enter: it goes at the end of " + upWord(row) + ". Doubt the row if no word begins with it."
    }
    // How the round before ended.
    function roundLine(l) {
        if (!l || !v) return ""
        const ghost = v.ghost, n = v.marks[l.loser]
        const goes = " Letter " + ghost[Math.max(0, n - 1)] + " goes to " + obj(l.loser) + "."
        const doubter = l.why === "shown" ? l.loser : 1 - l.loser
        switch (l.why) {
        case "word": return upWord(l.row) + " is a word: " + obj(l.loser) + " completed it." + goes
        case "shown": return subj(doubter) + " doubted " + upWord(l.row) + ". " + subj(1 - doubter) + " showed " + upWord(l.word) + "." + goes
        case "failed": return subj(doubter) + " doubted " + upWord(l.row) + ". "
            + (l.word !== "" ? upWord(l.word) + " is not in the list." : "No word came back.") + goes
        }
        return subj(l.loser) + " gave up the round." + goes
    }

    readonly property var kbRows: de ? ["qwertzuiopü", "asdfghjklöä", "yxcvbnmß"] : ["qwertyuiop", "asdfghjkl", "zxcvbnm"]
    readonly property int gap: Math.round(14 * u)
    readonly property int margin: Math.round(40 * u)
    readonly property int kbW: land ? Math.round(width * 0.5) - margin : width - 2 * margin
    readonly property int perRow: de ? 11 : 10
    readonly property int keyW: Math.floor((kbW - (perRow - 1) * gap) / perRow)
    readonly property int keyH: Math.round((land ? 150 : 124) * u) // on its side the keys are narrow: taller to aim at
    readonly property int areaY: bar.height + Math.round(30 * u)
    readonly property int areaW: land ? width - kbW - 3 * margin : width - 2 * margin
    readonly property int areaH: (land ? height - Math.round(40 * u) : kb.y - Math.round(30 * u)) - areaY
    // The row's tiles: as large as the row (with its next place) lets them be.
    readonly property int places: Math.max(8, [...row].length + 1)
    // The places still free after the row and the letter being typed (none once the round ends or the row is doubted).
    readonly property int freePlaces: !v || v.over || doubted ? 0 : Math.max(0, places - [...row].length - (pending !== "" ? 1 : 0))
    readonly property int tile: Math.min(Math.round(190 * u), Math.floor((areaW - (places - 1) * Math.round(8 * u)) / places))
    readonly property int mark: Math.round((land ? 104 : 124) * u) // a place of GHOST

    Bar {
        id: bar
        app: page.app; title: "Ghost"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.bar(page.status()))
            : page.lk ? card.note : page.status()
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Item {
        focus: true
        Component.onCompleted: forceActiveFocus()
        Keys.onPressed: (e) => {
            if (e.key === Qt.Key_Backspace) { page.erase(); e.accepted = true }
            else if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter) { page.enter(); e.accepted = true }
            else if (e.text.length === 1 && page.v && page.v.alpha.indexOf(e.text.toLowerCase()) >= 0) { page.key(e.text.toLowerCase()); e.accepted = true }
        }
    }

    Column {
        id: area
        visible: !!page.v
        x: page.margin; y: page.areaY; width: page.areaW
        // The blocks spread evenly over the height: no wide band of bare paper.
        spacing: {
            let h = 0, n = 0
            for (const c of children) if (c.visible && c.height > 0) { h += c.height; n++ }
            return Math.max(Math.round((page.land ? 30 : 44) * page.u), Math.floor((page.areaH - h) / Math.max(1, n - 1)))
        }

        // Each side's letters of GHOST, the two sides together.
        Column {
          spacing: Math.round(20 * page.u)
          Repeater {
            model: 2
            Row {
                id: side
                readonly property int s: index
                readonly property bool atTurn: !!page.v && !page.v.over && page.v.turn === s
                spacing: Math.round(24 * page.u)
                Column {
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.round(page.areaW - 5 * page.mark - 4 * Math.round(12 * page.u) - 24 * page.u)
                    Label {
                        width: parent.width; elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.body * page.u); font.bold: side.atTurn; font.underline: side.atTurn
                        color: side.atTurn && Theme.on ? Theme.good : Theme.ink
                        text: page.nameOf(side.s)
                    }
                    Label {
                        font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
                        text: !page.v ? "" : (page.v.first === side.s && !page.v.over ? "Began this round. " : "") + page.v.marks[side.s] + " of 5"
                    }
                }
                Row {
                    spacing: Math.round(12 * page.u)
                    Repeater {
                        model: 5
                        Rectangle {
                            readonly property bool got: !!page.v && index < page.v.marks[side.s]
                            width: page.mark; height: width; radius: Math.round(10 * page.u); antialiasing: true
                            color: got ? Theme.badFill : Theme.paper
                            border.width: got ? Theme.outline * 2 : Theme.line; border.color: got ? Theme.ink : Theme.grey2
                            Label {
                                anchors.centerIn: parent
                                font.pixelSize: Math.round(page.mark * 0.64); font.bold: parent.got
                                color: parent.got ? Theme.ink : Theme.grey1
                                text: page.v ? page.v.ghost[index] : ""
                            }
                        }
                    }
                }
            }
          }
        }

        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v ? "" : page.v.over ? "" : "Round " + page.v.round + ". A word of " + page.v.minWord + " letters or more loses; a shorter one does not count."
        }

        // The row, with the letter to add in a dashed tile.
        Row {
            id: rowTiles
            spacing: Math.round(8 * page.u)
            Repeater {
                model: [...page.row].length + (page.pending !== "" ? 1 : 0)
                Rectangle {
                    readonly property bool next: index === [...page.row].length
                    width: page.tile; height: Math.round(page.tile * 1.2); radius: Math.round(10 * page.u); antialiasing: true
                    color: Theme.paper
                    border.width: next ? Theme.line : Theme.outline * 2; border.color: next ? Theme.grey3 : Theme.ink
                    Label {
                        anchors.centerIn: parent
                        font.pixelSize: Math.round(page.tile * 0.62); font.bold: true
                        text: page.up(parent.next ? page.pending : [...page.row][index])
                    }
                    // The dashed frame of a letter not yet added: short white breaks over the thin line.
                    Repeater {
                        model: parent.next ? 4 : 0
                        Rectangle {
                            color: Theme.paper
                            width: index < 2 ? Math.round(page.tile * 0.2) : Theme.line + 2
                            height: index < 2 ? Theme.line + 2 : Math.round(page.tile * 0.24)
                            x: index === 0 || index === 1 ? Math.round((page.tile - width) / 2) : index === 2 ? -1 : page.tile - width + 1
                            y: index === 0 ? -1 : index === 1 ? Math.round(page.tile * 1.2) - height + 1 : Math.round((page.tile * 1.2 - height) / 2)
                        }
                    }
                }
            }
            // The places still free, faint; the next one a little darker.
            Repeater {
                model: page.freePlaces
                Rectangle {
                    readonly property bool slot: true
                    width: page.tile; height: Math.round(page.tile * 1.2); radius: Math.round(10 * page.u); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: index === 0 && page.pending === "" ? Theme.grey3 : Theme.grey2
                }
            }
        }

        // What to do now; doubted, the word that answers, large.
        Column {
            visible: !!page.v && !page.v.over
            width: parent.width
            spacing: Math.round(10 * page.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: page.doubted
                text: page.guide()
            }
            Item {
                visible: page.answering
                width: parent.width; height: Math.round(140 * page.u)
                Label {
                    id: big
                    anchors.horizontalCenter: parent.horizontalCenter; anchors.bottom: baseLine.top
                    width: Math.min(implicitWidth, parent.width); elide: Text.ElideLeft
                    font.pixelSize: Math.round(110 * page.u); font.bold: true
                    text: page.upWord(page.typed)
                }
                Rectangle {
                    id: baseLine
                    anchors.bottom: parent.bottom; anchors.horizontalCenter: parent.horizontalCenter
                    width: Math.max(Math.round(500 * page.u), big.width + Math.round(40 * page.u)); height: Math.round(6 * page.u)
                    color: Theme.ink
                }
            }
        }

        Flow {
            width: parent.width
            spacing: Math.round(20 * page.u)
            Btn { u: page.u; text: "Doubt the row"; visible: !page.doubted; enabled: page.myTurn && page.row !== ""; onClicked: page.app.act({ doubt: true }) }
            Btn { u: page.u; text: "I have none"; visible: page.doubted; enabled: page.answering; onClicked: page.app.act({ none: true }) }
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
        y: page.land ? Math.round((page.height + bar.height - height) / 2) : page.height - height - Math.round(40 * page.u)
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
                        readonly property bool chosen: !page.answering && page.pending === ch
                        readonly property bool down: keyTouch.pressed && page.myTurn
                        width: page.keyW; height: page.keyH; antialiasing: true; radius: Math.round(8 * page.u)
                        color: down || chosen ? Theme.pressed : Theme.paper
                        border.width: Theme.outline; border.color: page.myTurn ? Theme.ink : Theme.grey2
                        Label {
                            anchors.centerIn: parent; text: page.up(parent.ch)
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                            color: parent.down || parent.chosen ? Theme.paper : page.myTurn ? Theme.ink : Theme.grey3 // as a shell button that cannot be pressed
                        }
                        MouseArea { id: keyTouch; anchors.fill: parent; anchors.margins: -page.gap / 2; onClicked: page.key(parent.ch) }
                    }
                }
                readonly property int wide: Math.floor(((page.perRow - modelData.length) * page.keyW + (page.perRow - modelData.length - 2) * page.gap) / 2)
                // On its side in German the two wide keys are narrow: their words go a size smaller, whole.
                readonly property real wideText: wideWord.width > wide - 20 * page.u ? Theme.small : Theme.body
                Btn { visible: keyRow.lastRow; u: page.u; text: "Delete"; textSize: keyRow.wideText; width: keyRow.wide; height: page.keyH
                      enabled: page.answering ? page.typed.length > 0 : page.pending !== ""; onClicked: page.erase() }
                Btn { visible: keyRow.lastRow; u: page.u; text: "Enter"; textSize: keyRow.wideText; strong: true; width: keyRow.wide; height: page.keyH
                      enabled: page.myTurn && (page.answering ? [...page.typed].length >= 4 : page.pending !== ""); onClicked: page.enter() }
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
        MouseArea { anchors.fill: parent }
        Column {
            id: roundCol
            x: Math.round(40 * page.u); y: Math.round(40 * page.u); width: parent.width - 2 * x
            spacing: Math.round(24 * page.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.title * page.u); font.bold: true
                text: !page.v || !page.v.last ? "" : "Round " + (page.v.round - 1) + " lost by " + page.obj(page.v.last.loser)
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u)
                text: !page.v || !page.v.last ? "" : page.roundLine(page.v.last) + " " + page.subj(page.v.first) + " "
                    + (page.subj(page.v.first) === "You" ? "begin" : "begins") + " the next round."
            }
            Btn { u: page.u; strong: true; text: "OK"; onClicked: page.seenRound = page.v.round }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over || page.duo ? "" : page.v.mode === "two" || page.v.winner === 0 ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? page.nameOf(page.v.winner) + " wins" : "You win"
        lossWord: "The tablet wins"
        text: !page.v ? "" : page.roundLine(page.v.last) + " With all five letters, " + page.obj(page.v.last ? page.v.last.loser : 0) + " lost the game."
        onAgain: page.app.newGame({ mode: page.v.mode, lang: page.v.lang, level: page.v.level })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk
        text: !page.duo || !page.v ? "" : together ? waiting : "Games: you " + page.duo.me + ", they " + page.duo.they + ". "
            + page.roundLine(page.v.last) + (waiting !== "" ? " " + waiting : "") }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Ghost"; onNewGame: newSheet.open() }

    WhoSheet {
        id: newSheet
        app: page.app; game: "ghost"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked", lang: lang.value })
        onStart: (way) => page.app.newGame({ mode: way, lang: lang.value, level: lv.value })
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && page.v.mode === "tablet" ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.v ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
    }
}
