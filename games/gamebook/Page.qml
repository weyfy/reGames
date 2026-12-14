import QtQuick
import "../../shell"

// Gamebook: a story where the reader chooses the way. Upright: the bar, the sheet line (the pack and the counts
// the story shows), the story text, and at the foot the choices over the page buttons. On its side: the text in
// a column of 1300 px on the left; the sheet, the choices and the page buttons in a column of 640 px on the
// right. A chapter's first passage shows its picture and title over the text. With turns, "Anna chooses." stands
// over the choices. An ending shows its title with a kind word, the endings found, and two buttons: the chapter
// again, or from the beginning. "Page back" goes one page back within the chapter; it is a page button at the
// foot, never beside the bar's Back, and hidden at a chapter start and at an ending. "Bookmarks" opens a sheet
// with the chapters reached and the endings: an ending's title only once found.
// The story's words come in the book's language (German or English); the bar, the New sheet and the tile stay
// English. The helper holds the book and every rule (gamebook.go); the view holds only what the page shows.
// E-ink: a page turn cleans the text once (shell/Clean.qml); the bar never changes; the sheet line draws again
// only when its words change; a tapped choice turns black at once. No animation, no scrolling.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view && app.view.text !== undefined ? app.view : null
    readonly property bool land: app.landscape
    readonly property bool de: !v || v.lang !== "en"
    function t(deText, enText) { return de ? deText : enText }

    readonly property var choices: v && v.choices ? v.choices : []
    readonly property var paras: v && v.text ? v.text : []
    readonly property bool ending: !!v && !!v.end
    readonly property bool chapterHead: !!v && v.chapter !== ""
    // The choice tapped last: black until the next view comes.
    property int tapped: -1
    onVChanged: tapped = -1

    // The kind word of an ending (an open ending has none).
    function kindWord(k) {
        return ({ good: t("Geschafft", "Well done"), mixed: t("Fast", "Nearly"), bad: t("Nach Hause", "Home again") })[k] || ""
    }
    function foundLine() {
        return v ? t(v.found + " von " + v.of + " Enden gefunden", v.found + " of " + v.of + " endings found") : ""
    }
    readonly property string sheetText: v && v.sheet ? v.sheet.join(land ? "\n" : "   ·   ") : ""
    readonly property string chooserText: v && v.chooser !== "" ? t(v.chooser + " wählt.", v.chooser + " chooses.") : ""
    readonly property string changedText: v && v.changed ? t("Das Buch hat sich geändert. Die Geschichte beginnt von vorn.",
        "The book has changed. The story starts again.") : ""

    function pick(i) {
        if (!v || app.busy || tapped >= 0) return
        tapped = i
        app.act({ a: "pick", i: i })
    }

    // An ending reached is told to the helper (records.go: the endings found, a round played); the helper counts
    // one save and result once, so a view that comes again tells nothing new.
    readonly property string endKey: v && v.end ? v.book + ":" + v.lang + ":" + v.id + ":" + v.found : ""
    onEndKeyChanged: if (endKey !== "") tellEnd()
    // The helper's first reading (made with the defaults, nothing done yet) asks first: the New sheet opens over
    // the first page with the language and who chooses.
    readonly property bool ask: !!v && !!v.ask
    onAskChanged: if (ask) newSheet.open()
    Component.onCompleted: {
        if (endKey !== "") tellEnd()
        if (ask) newSheet.open()
    }
    function tellEnd() {
        app.ended({ game: "gamebook", result: "draw", top: 0, together: false, me: "", other: "" })
    }

    // The sizes: upright the text is 1400 px wide in the middle; on its side 1300 px on the left and a right
    // column of 640 px.
    readonly property int m: Math.round(80 * u)
    readonly property int gap: Math.round(40 * u)
    readonly property int rightW: Math.round(640 * u)
    readonly property int textW: land ? width - 2 * m - Math.round(60 * u) - rightW : Math.min(Math.round(1400 * u), width - 2 * m)
    readonly property int textX: land ? m : Math.round((width - textW) / 2)
    readonly property int colW: land ? rightW : textW
    readonly property int colX: land ? width - m - rightW : textX
    readonly property int topY: bar.height + gap
    readonly property int textSize: Math.round(Theme.big * u)
    readonly property int choiceGap: Math.round(20 * u)

    Bar {
        id: bar
        app: page.app; title: "Gamebook"; width: parent.width
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // The sheet: upright one line under the bar; on its side the head of the right column, a line per part.
    Label {
        id: sheetLine
        objectName: "sheet"
        visible: !!page.v
        x: page.colX; y: page.topY; width: page.colW
        wrapMode: Text.Wrap
        font.pixelSize: Math.round(Theme.small * page.u)
        lineHeight: 1.15
        text: page.sheetText
    }

    // The story: the changed sentence, the chapter's picture and title or the ending's title, the paragraphs.
    Item {
        id: story
        objectName: "story"
        visible: !!page.v
        x: page.textX
        y: page.land ? page.topY : sheetLine.y + sheetLine.height + page.gap
        width: page.textW
        height: textCol.implicitHeight
        Column {
            id: textCol
            objectName: "textCol"
            width: parent.width
            spacing: Math.round(page.textSize * 0.6)
            Label {
                objectName: "changed"
                visible: text !== ""
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                text: page.changedText
            }
            Row {
                objectName: "chapterHead"
                visible: page.chapterHead
                spacing: Math.round(32 * page.u)
                Image {
                    id: chapterPic
                    objectName: "picture"
                    visible: source !== ""
                    width: Math.round(144 * page.u); height: width
                    smooth: false; mipmap: false; asynchronous: false
                    source: page.v && page.v.picture !== "" ? "pics/" + page.v.picture + "-144" + (Theme.on ? "" : "-grey") + ".png" : ""
                }
                Label {
                    objectName: "chapterTitle"
                    anchors.verticalCenter: parent.verticalCenter
                    width: page.textW - (chapterPic.visible ? chapterPic.width + parent.spacing : 0)
                    wrapMode: Text.Wrap
                    font.family: Theme.serif; font.bold: true
                    font.pixelSize: Math.round(Theme.title * page.u)
                    text: page.v ? page.v.chapter : ""
                }
            }
            Column {
                objectName: "endHead"
                visible: page.ending
                width: parent.width
                spacing: Math.round(8 * page.u)
                Label {
                    objectName: "kindWord"
                    visible: text !== ""
                    width: parent.width; wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                    text: page.v && page.v.end ? page.kindWord(page.v.end.kind) : ""
                }
                Label {
                    objectName: "endTitle"
                    width: parent.width; wrapMode: Text.Wrap
                    font.family: Theme.serif; font.bold: true
                    font.pixelSize: Math.round(Theme.title * page.u)
                    text: page.v && page.v.end ? page.v.end.title : ""
                }
            }
            // A count of paragraphs: an item stays while the count stays (docs/refresh.md).
            Repeater {
                id: paraRep
                model: page.paras.length
                Label {
                    readonly property string para: page.paras[index] || ""
                    objectName: "para"
                    width: page.textW
                    wrapMode: Text.Wrap
                    font.family: Theme.serif
                    font.pixelSize: page.textSize
                    lineHeight: 1.2
                    text: para
                }
            }
        }
        // One clean step per page turn: the text draws from black, so no ghost of the last page stays.
        Clean {
            id: textClean
            objectName: "textClean"
            // read from the view alone, so a new view changes it once
            look: page.v ? page.v.lang + "|" + page.v.id + "|" + page.v.text.join("\n") + "|" + page.v.chapter + "|" + (page.v.end ? page.v.end.title : "") : ""
        }
    }

    // The foot: the chooser, the choices or the ending's lines and buttons, and the page buttons. Upright under
    // the text across the page; on its side at the foot of the right column.
    Column {
        id: foot
        objectName: "foot"
        visible: !!page.v
        x: page.colX; width: page.colW
        y: page.height - page.gap - height
        spacing: page.choiceGap
        Label {
            objectName: "chooser"
            visible: text !== ""
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            text: page.chooserText
        }
        // A count of choices; each box reads its own entry.
        Repeater {
            id: choiceRep
            model: page.choices.length
            Rectangle {
                id: box
                readonly property var entry: page.choices[index] || ({ i: -1, text: "" })
                readonly property bool dark: tap.pressed || page.tapped === entry.i
                objectName: "choice"
                width: foot.width
                height: Math.max(Math.round(Theme.touch * page.u), word.implicitHeight + Math.round(32 * page.u))
                radius: Math.round(10 * page.u); antialiasing: true
                color: dark ? Theme.pressed : Theme.paper
                border.width: Theme.outline; border.color: Theme.ink
                Label {
                    id: word
                    objectName: "choiceText"
                    x: Math.round(28 * page.u); width: parent.width - Math.round(56 * page.u)
                    anchors.verticalCenter: parent.verticalCenter
                    wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * page.u)
                    color: box.dark ? Theme.paper : Theme.ink
                    text: box.entry.text
                }
                MouseArea { id: tap; anchors.fill: parent; enabled: !page.app.busy && page.tapped < 0; onClicked: page.pick(box.entry.i) }
            }
        }
        Label {
            objectName: "found"
            visible: page.ending
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.ending ? page.foundLine() : ""
        }
        Flow {
            objectName: "endButtons"
            visible: page.ending
            width: parent.width
            spacing: page.choiceGap
            Btn {
                u: page.u; strong: true; text: page.t("Kapitel nochmal", "Read the chapter again")
                onClicked: page.app.act({ a: "again", from: "chapter" })
            }
            Btn {
                u: page.u; text: page.t("Von vorn", "From the beginning")
                onClicked: page.app.act({ a: "again", from: "start" })
            }
        }
        Item {
            width: parent.width; height: Math.round(Theme.touch * page.u)
            Btn {
                objectName: "pageBack"
                u: page.u; quiet: true
                visible: !!page.v && page.v.back
                text: page.t("Seite zurück", "Page back")
                onClicked: page.app.act({ a: "back" })
            }
            Btn {
                objectName: "bookmarks"
                anchors.right: parent.right
                u: page.u; quiet: true
                text: page.t("Lesezeichen", "Bookmarks")
                onClicked: marks.open()
            }
        }
    }

    // Bookmarks: the chapters reached (a tap starts there) and the endings, found or not.
    Sheet {
        id: marks
        app: page.app
        title: page.t("Lesezeichen", "Bookmarks")
        okText: "Close" // the shell's word, as on every sheet
        Label {
            width: parent.width
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            text: page.t("Kapitel", "Chapters")
        }
        Flow {
            objectName: "chapterMarks"
            width: parent.width
            spacing: Math.round(16 * page.u)
            Repeater {
                id: chapterRep
                readonly property var items: page.v ? page.v.chapters : []
                model: items.length
                Btn {
                    readonly property var entry: chapterRep.items[index]
                    u: page.u
                    text: entry ? entry.title : ""
                    onClicked: { marks.visible = false; page.app.act({ a: "chapter", n: entry.n }) }
                }
            }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            text: page.foundLine()
        }
        Column {
            objectName: "endingMarks"
            width: parent.width
            spacing: Math.round(10 * page.u)
            Repeater {
                id: endingRep
                readonly property var items: page.v ? page.v.endings : []
                model: items.length
                Label {
                    readonly property var entry: endingRep.items[index]
                    objectName: "endingMark"
                    width: parent.width; wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: !entry || !entry.found ? "· · ·"
                        : entry.title + (page.kindWord(entry.kind) !== "" ? " (" + page.kindWord(entry.kind) + ")" : "")
                }
            }
        }
    }

    // New: the book (when there are more), the language, and who chooses. The names are tonight's names of the
    // shell (Names for tonight's sheet); a third and a fourth are Player 3 and Player 4. Nothing is typed here.
    Sheet {
        id: newSheet
        app: page.app
        title: "New reading"
        pic: "gamebook"
        function nameOf(i) {
            const p = page.app.records && page.app.records.pair ? page.app.records.pair : ["", ""]
            const n = i < 2 && p[i] ? String(p[i]).trim() : ""
            const word = lang.value === "de" ? "Spieler " : "Player "
            // 12 signs, as the game counts them; Array.from counts code units in this engine, the spread counts signs
            return n !== "" && [...n].length <= 12 ? n : word + (i + 1)
        }
        function names() {
            if (who.value === 1) return []
            const out = []
            for (let i = 0; i < who.value; i++) out.push(nameOf(i))
            return out
        }
        onOk: {
            page.app.newGame({ book: book.value, lang: lang.value, names: names(), keep: page.v ? page.v.keep : {} })
        }
        Choice {
            id: book
            visible: options.length > 1
            width: parent.width; u: page.u; title: "Book"
            value: page.v ? page.v.book : ""
            options: page.v && page.v.books ? page.v.books.map(b => [b.id, lang.value === "de" ? b.de : b.en]) : []
        }
        Choice {
            id: lang
            width: parent.width; u: page.u; title: "Language"
            value: page.v ? page.v.lang : "de"
            options: [["de", "Deutsch"], ["en", "English"]] // German first, as the other word games
        }
        Choice {
            id: who
            width: parent.width; u: page.u; title: "Who chooses?"
            value: page.v && page.v.names.length > 1 ? page.v.names.length : 1
            options: [[1, "Only me"], [2, "We take turns: 2"], [3, "3"], [4, "4"]]
        }
        Label {
            objectName: "turnNames"
            visible: who.value > 1
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: newSheet.names().join(", ")
        }
        Btn {
            visible: who.value > 1
            u: page.u; quiet: true; text: "Names"
            onClicked: page.app.askPair()
        }
    }
}
