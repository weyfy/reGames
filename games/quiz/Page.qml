import QtQuick
import "../../shell"

// Quiz: a question and four answers, one of them right. Upright: the line "Question 3 of 10" with the scores,
// the prompt, the subject in large type, the four answers in a column, the key's lines and Next. On its side the
// prompt and the subject take the left half and the answers the right. A pick gets a thick frame; the key puts
// a check sign and a bold frame on the right answer and a cross on a wrong pick. No clock, no animation, no
// scrolling. At the end the card stands on the page alone; "Look at the board" shows the last key. The helper
// (or the room on two tablets) holds every rule (quiz.go); a view holds the right answer and the other's pick
// only after the question is answered. Screen words are English; the quiz text is in the language chosen on the
// New sheet. On two tablets the page first sends the stamp of its bank; tablets of different banks (or a room of
// another) say one sentence and play no round.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool together: !!lk && !!lk.together
    readonly property string mode: v ? v.mode : ""
    readonly property bool linked: mode === "linked"
    readonly property string phase: v ? v.phase : ""
    readonly property bool asking: phase === "ask"
    readonly property var q: v ? v.question : null
    // The other side's name: the tablet, the person at the other tablet, or the other player.
    readonly property string other: mode === "tablet" ? "Tablet" : together && lk.with ? lk.with : "The other player"
    readonly property string otherIn: mode === "tablet" ? "the tablet" : together && lk.with ? lk.with : "the other player"
    readonly property var names: mode === "two" ? [pairName(0), pairName(1)] : ["You", other]
    // The evening's names on one tablet, as Cross tiles takes them; else Player 1 and Player 2.
    function pairName(s) {
        const p = app.records && app.records.pair ? app.records.pair : null
        return p && p[s] ? p[s] : "Player " + (s + 1)
    }
    readonly property bool canPick: !!v && asking && v.mine < 0 && !app.busy
    // The stamp of this build's bank (quiz.go Stamp; tools/quiz-bank.sh write sets it, a test holds it).
    readonly property string bankStamp: "d51bf87512fd"
    // Two tablets: a room or a tablet of another bank. One sentence, no question (quiz.go, meet).
    readonly property bool apart: linked && (phase === "apart" || v.bank !== bankStamp)
    readonly property bool meeting: linked && phase === "meet" && !apart
    readonly property bool mustStamp: meeting && !v.stamped && !app.busy && card.free
    onMustStampChanged: if (mustStamp) app.act({ bank: bankStamp })
    Component.onCompleted: if (mustStamp) app.act({ bank: bankStamp })
    function meetLine() {
        if (apart) return "Both tablets need the same version of Games for the quiz."
        return meeting ? "Waiting for " + otherIn + "." : ""
    }

    function choice(i) { return q && i >= 0 && i < 4 ? q.choices[i] : "" }
    function pick(i) {
        if (!canPick) return
        if (linked && !card.free) { app.notice("Wait: the game room is busy.", false); return }
        app.act({ pick: i })
    }
    function topLine() {
        if (!v) return ""
        const n = "Question " + v.number + " of " + v.total
        return mode === "two" ? n + " · " + names[v.seat] : n
    }
    function scoreLine() {
        if (!v) return ""
        if (mode === "") return "Right: " + v.scores[0]
        if (mode === "two") return names[0] + ": " + v.scores[0] + " · " + names[1] + ": " + v.scores[1]
        return "You: " + v.scores[v.seat] + " · " + other + ": " + v.scores[1 - v.seat]
    }
    // The key's first line: right, wrong, or no answer.
    function keyLine() {
        if (!v || asking) return ""
        const r = "It is " + choice(v.right) + "."
        if (v.mine === v.right) return "Right."
        return v.mine < 0 ? "No answer. " + r : "Not this one. " + r
    }
    // The end card's line on the last question (the card stands for its key).
    function lastLine() {
        if (!v || phase !== "end" || v.right === undefined) return ""
        // two on one tablet: whose question it was, the name first as on the score line
        const who = mode === "two" ? names[v.seat] + ", last question: " : "Last question: "
        if (v.mine === v.right) return who + "right."
        return who + "it was " + choice(v.right) + "."
    }
    // The second line: the other's pick under the key; while asking on two tablets, who has answered.
    function otherLine() {
        if (!v) return ""
        if (!asking && (mode === "tablet" || linked)) return other + ": " + (v.other >= 0 ? choice(v.other) : "no answer")
        if (!linked || !asking) return ""
        if (v.mine >= 0 && !v.otherDone) return "Waiting for " + otherIn + "'s answer."
        return v.otherDone ? other + " has answered." : ""
    }
    function nextLine() {
        if (!v || !linked || phase !== "key") return ""
        if (v.next && !v.theyNext) return "Waiting for " + otherIn + " to tap Next."
        return v.theyNext ? other + " is ready." : ""
    }

    Bar {
        id: bar
        app: page.app; title: "Quiz"; width: parent.width
        status: card.note !== "" ? card.note : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: card.hidden && card.st === "waiting"; onClicked: card.show() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }
    PointHandler { onActiveChanged: if (active) card.wake() }

    readonly property int margin: Math.round(40 * u)
    readonly property int gap: Math.round(24 * u)

    // One answer: a full-width box at least two fingers high; its text in at most two lines.
    component Answer: Rectangle {
        id: box
        property int slot: 0
        objectName: "answer" + slot
        readonly property string text: page.choice(slot)
        readonly property bool picked: !!page.v && page.v.mine === slot
        readonly property bool good: !!page.v && !page.asking && page.v.right === slot
        readonly property bool bad: !!page.v && !page.asking && picked && !good
        readonly property alias label: word
        width: parent ? parent.width : 0
        height: Math.max(2 * Theme.touch * page.u, word.contentHeight + Math.round(40 * page.u))
        color: tap.pressed && page.canPick ? Theme.selectFill : good ? Theme.goodFill : Theme.paper
        border.width: picked || good ? 3 * Theme.outline : Theme.line
        border.color: good ? Theme.good : picked ? Theme.select : Theme.ink
        Label {
            id: sign
            x: Math.round(24 * page.u); width: Math.round(60 * page.u)
            anchors.verticalCenter: parent.verticalCenter
            horizontalAlignment: Text.AlignHCenter
            text: box.good ? "✓" : box.bad ? "✗" : ""
            color: box.good ? Theme.good : Theme.bad
            font.bold: true; font.pixelSize: Math.round(Theme.title * page.u)
        }
        Label {
            id: word
            x: sign.x + sign.width + Math.round(16 * page.u)
            width: box.width - x - Math.round(40 * page.u)
            anchors.verticalCenter: parent.verticalCenter
            text: box.text
            wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.big * page.u); font.bold: box.good
        }
        MouseArea { id: tap; anchors.fill: parent; enabled: page.canPick; onClicked: page.pick(box.slot) }
    }

    // The question: the top line, the prompt and the subject.
    component Question: Column {
        id: qc
        spacing: page.gap
        Item {
            width: qc.width; height: top.height
            Label {
                id: top
                objectName: "top"
                width: qc.width * 0.55; elide: Text.ElideRight
                text: page.topLine(); font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            }
            Label {
                objectName: "score"
                anchors.right: parent.right; width: qc.width * 0.45; elide: Text.ElideRight
                horizontalAlignment: Text.AlignRight
                text: page.scoreLine(); font.pixelSize: Math.round(Theme.body * page.u)
            }
        }
        Label {
            objectName: "prompt"
            width: qc.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            text: page.q ? page.q.prompt : ""; font.pixelSize: Math.round(Theme.big * page.u)
        }
        Label {
            objectName: "subject"
            visible: text !== ""
            width: qc.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            text: page.q ? page.q.subject : ""
            font.pixelSize: Math.round(64 * page.u); font.bold: true
        }
    }

    // The answers, the key's lines, and Next or Go on.
    component Answers: Column {
        id: ac
        spacing: page.gap
        Repeater { model: 4; Answer { slot: modelData } }
        Label {
            objectName: "key"
            visible: text !== ""
            width: ac.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            text: page.keyLine(); font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
        }
        Label {
            objectName: "other"
            visible: text !== ""
            width: ac.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            text: page.otherLine(); font.pixelSize: Math.round(Theme.big * page.u)
        }
        Label {
            objectName: "next"
            visible: text !== ""
            width: ac.width; elide: Text.ElideRight
            text: page.nextLine(); font.pixelSize: Math.round(Theme.body * page.u)
        }
        Row {
            spacing: page.gap
            Btn {
                u: page.u; strong: true; text: "Next"
                visible: page.phase === "key"; enabled: !!page.v && !page.v.next
                onClicked: page.app.act({ next: true })
            }
            // Two tablets: the other has gone away and has not answered, or under the key has not tapped Next.
            Btn {
                u: page.u; text: "Go on without " + (page.together && page.lk.with ? page.lk.with : "them")
                visible: page.linked && !!page.v && !!page.lk && page.lk.state === "away"
                    && (page.asking ? !page.v.otherDone : page.phase === "key" && !page.v.theyNext)
                onClicked: page.app.act({ goon: true })
            }
        }
    }

    // While the end card shows, the question and the answers rest behind it (the card says how the last
    // question went): no line of them peeks out cut at the card's edge. "Look at the board" shows them again.
    Item {
        id: area
        visible: !!page.v && !endCard.visible && page.meetLine() === ""
        x: page.margin; y: bar.height + Math.round(24 * page.u)
        width: page.width - 2 * page.margin; height: page.height - y - Math.round(30 * page.u)

        Column {
            visible: !page.land
            width: area.width
            spacing: 2 * page.gap
            Question { width: area.width }
            Answers { width: area.width }
        }
        Row {
            visible: page.land
            spacing: Math.round(60 * page.u)
            Question { width: Math.floor((area.width - 60 * page.u) / 2) }
            Answers { width: Math.floor((area.width - 60 * page.u) / 2) }
        }
    }

    Label {
        objectName: "meet"
        visible: text !== ""
        x: page.margin; y: bar.height + Math.round(60 * page.u)
        width: page.width - 2 * page.margin; wrapMode: Text.Wrap
        text: page.meetLine(); font.pixelSize: Math.round(Theme.big * page.u)
    }

    EndCard {
        id: endCard
        app: page.app
        together: page.together
        result: !page.v || page.phase !== "end" || page.apart || (page.lk && page.lk.state === "ended") ? ""
            : page.mode === "" ? "win" : page.mode === "two" ? (page.v.scores[0] === page.v.scores[1] ? "draw" : "win")
            : page.v.result
        winWord: !page.v || page.mode === "" ? "Round done"
            : page.mode === "two" ? page.names[page.v.scores[0] > page.v.scores[1] ? 0 : 1] + " wins" : "You win"
        lossWord: page.mode === "tablet" ? "The tablet wins" : page.together ? page.other + " wins" : "They win"
        againWaits: !!page.v && !page.together && page.linked && !!page.v.again && !page.v.theyAgain
        text: !page.v ? "" : (page.mode === "" ? page.v.scores[0] + " of " + page.v.total + " right."
            : page.mode === "two" ? page.names[0] + ": " + page.v.scores[0] + ", " + page.names[1] + ": " + page.v.scores[1] + "."
            : "You: " + page.v.scores[page.v.seat] + ", " + page.otherIn + ": " + page.v.scores[1 - page.v.seat] + ".")
            + (page.together || !page.linked ? "" : page.v.theyAgain && !page.v.again ? " The other player wants another round."
                : page.v.again && !page.v.theyAgain ? " Waiting for the other player." : "")
        // The card stands over the last key: it says how the last question went, each seat its own.
        extra: Component {
            Label {
                objectName: "last"
                width: parent ? parent.width : 0; wrapMode: Text.Wrap
                visible: text !== ""
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.lastLine()
            }
        }
        // Another round of the same settings. As in Dice sheets the Level row starts with Alone, so the end card
        // offers no "Try level N?" (helper/nextlevel_test.go).
        onAgain: page.app.act({ again: true })
    }

    LinkCard { id: card; app: page.app; lk: page.lk; game: "Quiz"; onNewGame: newSheet.open() }

    // New: "Who plays?" (shell/WhoSheet.qml). The Level row is the tablet's strength, with "Alone" first: the
    // record game (games/dicesheets/). The questions' level has its own row, not named Level, so it keeps its
    // own words and does not set the tablet's scale (shell/Levels.qml).
    WhoSheet {
        id: newSheet
        app: page.app; game: "quiz"; lk: page.lk
        current: page.mode === "two" ? "two" : page.v && !page.linked ? "tablet" : ""
        linkOpts: ({ mode: "linked", lang: lang.value, level: lv.value })
        onStart: (way) => page.app.newGame(way === "two" ? { mode: "two", lang: lang.value, level: lv.value }
            : { mode: vs.value === 0 ? "alone" : "tablet", vs: vs.value, lang: lang.value, level: lv.value })
        Choice {
            id: vs; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"
            value: page.v ? page.v.vs : 0
            options: [[0, "Alone"], [1, "Gentle"], [2, "Fair"], [3, "Strong"]]
        }
        Choice {
            id: lv; width: parent.width; u: page.u; title: "Questions"
            value: page.v ? page.v.level : 2
            options: [[1, "For children"], [2, "Middle"], [3, "Hard"]]
        }
        Choice {
            id: lang; width: parent.width; u: page.u; title: "Language"
            value: page.v ? page.v.lang : "de"
            options: [["de", "German"], ["en", "English"]] // German first, as the other word games
        }
    }
}
