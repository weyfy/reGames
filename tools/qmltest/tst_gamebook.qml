import QtQuick
import QtTest
import "../../shell"
import "views_gamebook.js" as Views

import "../../games/gamebook" as Game

// The Gamebook page over the views of views_gamebook.js (written by TestQmlViews, games/gamebook/views_test.go):
// every layout-different page of the book in German and English, the longest sheet line, four who take turns, an
// ending, the bookmarks, a changed book and the empty pack. Each scene, upright and on its side, Colour on and off,
// and each page that is not an ending also with the longest chooser line (test_1_scenes, the gate of the page fit): the text whole
// and clear of the choices (upright) or of the page's foot (on its side); on its side the sheet clear of the
// choices in the right column; each choice at least Theme.touch high, its words whole (never cut), 20 px apart;
// the ending's buttons whole; Page back exactly where the view allows it (never at a chapter start or an ending)
// and never beside the bar's Back; the chooser line only with turns, over the choices; the chapter's title and
// picture only on a chapter's first passage. Then: the changed sentence, the bookmarks with a found and an
// unfound ending, a tap that turns a choice black at once, the redraws of a page turn (one clean step of the
// text, none of the bar, the sheet line only when it changes), an ending told to the helper, the New sheet's
// names, the New sheet over the helper's first reading. The log lines that begin with "G28" give the tightest
// pages. A warning of the page fails the test.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_gamebook.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "gamebook" }
    Game.Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function named(n) { return find(page, o => o.objectName === n) }
    function allNamed(n) { return all(page, o => o.objectName === n, []) }
    // shown or not
    function anyOf(item, pred) {
        if (!item) return null
        if (pred(item)) return item
        for (let i = 0; i < item.children.length; i++) { const r = anyOf(item.children[i], pred); if (r) return r }
        return null
    }
    function obj(n) { return anyOf(page, o => o.objectName === n) }
    function at(o) { return o.mapToItem(root, 0, 0) }
    function onPage(o) {
        const p = at(o)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function bar() { return find(page, o => o.lineH !== undefined && o.title === "Gamebook") }
    function cutButtons(item) {
        return all(item, o => o.strong !== undefined && o.clicked !== undefined && o.width > 0, [])
            .filter(b => { const t = find(b, x => x.truncated !== undefined); return t !== null && t.truncated }).map(b => b.text)
    }
    function button(item, text) { return find(item, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    function sheets() { return all(page, o => o.okText !== undefined && o.tallest !== undefined, []) }

    TestCase {
        name: "GamebookPage"
        when: windowShown

        // Each test starts with every sheet closed (the scene ask-de opens New).
        function init() {
            failOnWarning(/games\/gamebook\//); Prefs.colour = true; fake.busy = false
            for (const s of sheets()) s.visible = false
        }

        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) {
            verify(Views.views[name] !== undefined, "scene " + name)
            fake.view = JSON.parse(JSON.stringify(Views.views[name]))
            settle()
        }
        // The page's columns lay out now (a Column places its children at the next frame).
        function settle() { lay(page) }
        function lay(it) { for (let i = 0; i < it.children.length; i++) lay(it.children[i]); if (it.forceLayout) it.forceLayout() }
        function shoot(name) {
            wait(400) // past the clean step
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }

        // The room a page leaves, in px: upright between the text and the foot; on its side under the text, and in
        // the right column between the sheet and the foot.
        function spare() {
            const story = obj("story"), foot = obj("foot"), sheet = obj("sheet")
            const textEnd = at(story).y + story.height
            const footTop = at(foot).y
            if (!fake.landscape) return { text: footTop - page.gap - textEnd, column: footTop - page.gap - textEnd }
            return { text: root.height - page.gap - textEnd, column: footTop - page.gap - (at(sheet).y + sheet.height) }
        }

        function checkScene(name, where) {
            const v = fake.view
            const s = spare()
            verify(s.text >= 0, where + ": the text runs " + (-s.text) + " px into the foot")
            verify(s.column >= 0, where + ": the sheet runs " + (-s.column) + " px into the choices")
            const story = obj("story")
            verify(onPage(story) && at(story).y >= bar().height, where + ": the text on the page under the bar")
            if (fake.landscape) {
                const col = Math.min(at(obj("foot")).x, at(obj("sheet")).x)
                verify(at(story).x + story.width + page.gap <= col, where + ": the text clear of the right column")
                compare(Math.round(story.width), 1300, where + ": the text 1300 px wide on its side")
                compare(Math.round(obj("foot").width), 640, where + ": the right column 640 px wide")
            }
            for (const p of allNamed("para")) verify(!p.truncated, where + ": a paragraph is cut")
            const boxes = allNamed("choice")
            compare(boxes.length, v.choices.length, where + ": every choice shown")
            for (let i = 0; i < boxes.length; i++) {
                const b = boxes[i], w = find(b, o => o.objectName === "choiceText")
                verify(b.height >= Theme.touch - 0.5, where + ": a choice is lower than a finger")
                verify(!w.truncated && w.elide === Text.ElideNone, where + ": \"" + w.text + "\" is cut")
                verify(w.height <= b.height, where + ": \"" + w.text + "\" runs out of its box")
                verify(onPage(b), where + ": a choice lies off the page")
                compare(w.text, v.choices[i].text, where + ": the choice's words")
                if (i > 0) compare(Math.round(at(b).y - at(boxes[i - 1]).y - boxes[i - 1].height), 20, where + ": 20 px between choices")
            }
            const back = named("pageBack")
            compare(back !== null, v.back, where + ": Page back as the view allows")
            if (v.chapter !== "" || v.end) verify(back === null, where + ": no Page back at a chapter start or an ending")
            if (back) verify(at(back).y > bar().height + 200, where + ": Page back is not beside the bar's Back")
            const chooser = named("chooser")
            compare(chooser !== null, v.chooser !== "", where + ": the chooser line only with turns")
            if (chooser && boxes.length) verify(at(chooser).y + chooser.height <= at(boxes[0]).y, where + ": the chooser over the choices")
            compare(named("chapterHead") !== null, v.chapter !== "", where + ": the chapter's head only on its first passage")
            compare(named("picture") !== null, v.picture !== "", where + ": the picture only with the chapter")
            if (v.picture !== "") compare(named("picture").status, Image.Ready, where + ": the picture is there")
            compare(named("endHead") !== null, !!v.end, where + ": the ending's head only at an ending")
            if (v.end) {
                const eb = named("endButtons")
                verify(eb !== null && onPage(eb), where + ": the ending's buttons")
                compare(cutButtons(eb), [], where + ": the ending's buttons whole")
                verify(button(eb, v.lang === "de" ? "Kapitel nochmal" : "Read the chapter again") !== null, where + ": chapter again")
                verify(button(eb, v.lang === "de" ? "Von vorn" : "From the beginning") !== null, where + ": from the beginning")
                compare(named("found").text, v.lang === "de" ? v.found + " von " + v.of + " Enden gefunden" : v.found + " of " + v.of + " endings found")
            }
            compare(cutButtons(named("foot")), [], where + ": every page button whole")
            compare(named("sheet").text, v.sheet.join(fake.landscape ? "\n" : "   ·   "), where + ": the sheet line")
            return s
        }

        // The gate of the page fit (check 8 of the story checks only estimates it): every scene, upright and on
        // its side, Colour on and off, each page that is not an ending also with the longest chooser line (12 wide
        // letters), as when four take turns. Any overflow fails. The scenes come from the book in story/; for
        // another book only the views file is written again.
        function test_1_scenes() {
            const names = Object.keys(Views.views)
            const pages = names.filter(n => /^page-/.test(n)).length
            verify(pages > 50, "every layout-different page: " + pages)
            const longest = "Wwwwwwwwwwww"
            compare([...longest].length, 12, "the longest name the New sheet takes")
            const t0 = Date.now()
            let drawn = 0
            for (const colour of [true, false]) {
                Prefs.colour = colour
                for (const land of [false, true]) {
                    turn(land)
                    const tight = []
                    for (const name of names) {
                        const base = Views.views[name]
                        const whos = base.end ? [base.chooser] : [base.chooser, longest]
                        for (const who of whos) {
                            const v = JSON.parse(JSON.stringify(base))
                            v.chooser = who
                            fake.view = v
                            settle()
                            const where = "gamebook " + name + (land ? " on its side" : " upright") + (colour ? "" : ", Colour off") +
                                (who !== base.chooser ? ", " + who + " chooses" : "")
                            const s = checkScene(name, where)
                            drawn++
                            tight.push([Math.min(s.text, s.column), name + (who !== base.chooser ? " +chooser" : "") + " text " + s.text + " column " + s.column])
                        }
                    }
                    tight.sort((a, b) => a[0] - b[0])
                    const how = (land ? "side" : "upright") + (colour ? "" : " grey")
                    console.log("G28 scenes", how, names.length, "pages", pages)
                    for (const x of tight.slice(0, 4)) console.log("G28 tightest", how, "spare-px", x[0], x[1])
                }
            }
            Prefs.colour = true
            console.log("G28 scenes drawn", drawn, "time ms", Date.now() - t0)
        }

        // The words of the page: the kind word of each ending, the empty pack, the chooser.
        function test_2_words() {
            turn(false)
            show("turns-en")
            compare(named("chooser").text, "Anna chooses.")
            compare(allNamed("choice").length, 4, "four choices with turns")
            show("turns-de")
            compare(named("chooser").text, "Anna wählt.")
            show("empty-de")
            verify(/: leer/.test(named("sheet").text), "the empty pack in German: " + named("sheet").text)
            show("empty-en")
            verify(/: empty/.test(named("sheet").text), "the empty pack in English: " + named("sheet").text)
            const words = { good: ["Geschafft", "Well done"], mixed: ["Fast", "Nearly"], bad: ["Nach Hause", "Home again"], open: ["", ""] }
            for (const k of Object.keys(words)) {
                compare(page.kindWord(k), "" + words[k][1], "kind word " + k)
            }
            show("end-de")
            const k = fake.view.end.kind
            compare(page.kindWord(k), words[k][0])
            compare(named("kindWord") !== null, k !== "open", "the kind word but for an open ending")
            compare(named("endTitle").text, fake.view.end.title)
        }

        function test_3_changed() {
            turn(false)
            show("changed-de")
            compare(named("changed").text, "Das Buch hat sich geändert. Die Geschichte beginnt von vorn.")
            show("changed-en")
            compare(named("changed").text, "The book has changed. The story starts again.")
            show("first-en")
            compare(named("changed"), null, "no changed sentence on a page of a book that did not change")
        }

        function test_4_bookmarks() {
            turn(false)
            for (const lang of ["de", "en"]) {
                show("bookmarks-" + lang)
                const v = fake.view
                mouseClick(named("bookmarks"))
                const s = sheets().filter(x => x.visible)
                compare(s.length, 1, "the bookmarks sheet opens")
                compare(s[0].title, lang === "de" ? "Lesezeichen" : "Bookmarks")
                const marks = all(s[0], o => o.objectName === "endingMark", [])
                compare(marks.length, v.of, "every ending has its line")
                const found = marks.filter(m => m.text !== "· · ·")
                compare(found.length, 1, "one ending found")
                const e = v.endings.filter(x => x.found)[0]
                verify(found[0].text.indexOf(e.title) === 0, "the found ending's title: " + found[0].text)
                verify(marks.filter(m => m.text === "· · ·").length === v.of - 1, "the endings not found show no title")
                const chapters = find(s[0], o => o.objectName === "chapterMarks")
                const btns = all(chapters, o => o.strong !== undefined && o.clicked !== undefined, [])
                compare(btns.length, v.chapters.length, "a button per chapter reached")
                compare(cutButtons(s[0]), [], "every button of the bookmarks whole")
                shoot("gamebook-bookmarks-" + lang)
                mouseClick(btns[1])
                compare(lastAct(), { a: "chapter", n: v.chapters[1].n }, "a chapter's button starts there")
                verify(!s[0].visible, "the sheet closes")
            }
        }

        // A tap turns its choice black at once and sends the pick; a second tap sends nothing until the next view.
        function test_5_tap() {
            turn(false)
            show("page-de-1")
            const n = fake.acts.length
            const box = allNamed("choice")[0]
            mouseClick(box)
            verify(Qt.colorEqual(box.color, Theme.pressed), "the tapped choice turns black at once")
            compare(lastAct(), { a: "pick", i: fake.view.choices[0].i })
            mouseClick(allNamed("choice")[1])
            compare(fake.acts.length, n + 1, "one pick until the next view")
            show("page-de-2")
            verify(allNamed("choice").every(b => !Qt.colorEqual(b.color, Theme.pressed)), "the next page's choices are white")
        }

        // A page turn: one clean step of the text; the bar draws nothing again; the sheet line only when it changes.
        function test_6_redraws() {
            turn(false)
            const clean = obj("textClean")
            let cleans = 0
            const onClean = () => { if (clean.visible) cleans++ }
            clean.visibleChanged.connect(onClean)
            const barTexts = all(bar(), o => o.text !== undefined && o.font !== undefined, [])
            let barChanges = 0
            const onBar = () => barChanges++
            for (const t of barTexts) t.textChanged.connect(onBar)
            const sheet = obj("sheet")
            let sheetChanges = 0
            const onSheet = () => sheetChanges++
            sheet.textChanged.connect(onSheet)

            show("page-de-1"); wait(400)
            cleans = 0; sheetChanges = 0; barChanges = 0
            let expectSheet = 0, turns = 0
            let last = fake.view.sheet.join("|")
            const seq = ["page-de-2", "page-de-3", "page-de-4", "page-de-5", "page-de-6", "end-de", "page-de-1"]
            for (const name of seq) {
                show(name); wait(400)
                turns++
                if (fake.view.sheet.join("|") !== last) expectSheet++
                last = fake.view.sheet.join("|")
            }
            console.log("G28 redraws page-turns", turns, "text-cleans", cleans, "bar", barChanges, "sheet", sheetChanges, "sheet-changed", expectSheet)
            compare(cleans, turns, "one clean step of the text per page turn")
            compare(barChanges, 0, "the bar draws nothing again")
            compare(sheetChanges, expectSheet, "the sheet line draws again only when it changes")
            // the same view again: no clean step
            const before = cleans
            fake.view = JSON.parse(JSON.stringify(fake.view)); wait(400)
            compare(cleans, before, "the same page again draws nothing")
            clean.visibleChanged.disconnect(onClean)
            for (const t of barTexts) t.textChanged.disconnect(onBar)
            sheet.textChanged.disconnect(onSheet)
        }

        // An ending is told to the helper once per view of it; a page is not.
        function test_7_ended() {
            turn(false)
            show("page-de-1")
            fake.endeds = []
            show("end-de")
            compare(fake.endeds.length, 1, "the ending is told")
            const m = JSON.parse(fake.endeds[0])
            compare(m.game, "gamebook"); compare(m.result, "draw"); compare(m.together, false)
            show("end-de")
            compare(fake.endeds.length, 1, "the same ending again is not told again")
            show("page-de-1")
            compare(fake.endeds.length, 1, "a page is not told")
        }

        // The New sheet: the language and who chooses; the names are tonight's two, then Player 3 and 4.
        function test_8_newSheet() {
            turn(false)
            show("first-de")
            fake.records = { evenings: [], pair: ["Anna", "Ben"] }
            mouseClick(button(bar(), "New"))
            const s = sheets().filter(x => x.visible)[0]
            verify(s !== undefined, "the New sheet opens")
            compare(cutButtons(s), [], "every button of the New sheet whole")
            shoot("gamebook-start-sheet")
            mouseClick(button(s, "Start"))
            compare(fake.lastNew.lang, "de"); compare(fake.lastNew.names, [], "only me")
            mouseClick(button(bar(), "New"))
            const s2 = sheets().filter(x => x.visible)[0]
            mouseClick(button(s2, "4"))
            mouseClick(button(s2, "English"))
            compare(find(s2, o => o.objectName === "turnNames").text, "Anna, Ben, Player 3, Player 4")
            mouseClick(button(s2, "Start"))
            compare(fake.lastNew.names, ["Anna", "Ben", "Player 3", "Player 4"])
            compare(fake.lastNew.lang, "en")
            verify(fake.lastNew.keep !== undefined, "the keep goes to the new reading")
            fake.records = { evenings: [], pair: ["", ""] }
        }

        // A name is counted in signs, as the game counts it: twelve signs outside the basic plane (two code units
        // each in JavaScript) are a name, thirteen are not. (Array.from of a string counts code units in this
        // engine; the spread counts signs.)
        function test_8c_longNames() {
            turn(false)
            show("first-de")
            const twelve = "\u{1D49C}\u{1D4C3}\u{1D4C3}\u{1D4B6}".repeat(3)
            const thirteen = twelve + "\u{1D4B6}"
            compare([...twelve].length, 12); compare(twelve.length, 24)
            fake.records = { evenings: [], pair: [twelve, thirteen] }
            mouseClick(button(bar(), "New"))
            const s = sheets().filter(x => x.visible)[0]
            mouseClick(button(s, "We take turns: 2"))
            mouseClick(button(s, "English"))
            compare(find(s, o => o.objectName === "turnNames").text, twelve + ", Player 2")
            mouseClick(button(s, "Start"))
            compare(fake.lastNew.names, [twelve, "Player 2"])
            fake.records = { evenings: [], pair: ["", ""] }
        }

        // The helper's first reading (the defaults) asks first: the New sheet stands over the first page. A reading
        // from the New sheet, or one under way, opens no sheet.
        function test_8b_asks() {
            turn(false)
            show("first-de")
            compare(sheets().filter(x => x.visible).length, 0, "a reading from the New sheet opens no sheet")
            show("ask-de")
            const s = sheets().filter(x => x.visible)
            compare(s.length, 1, "the New sheet opens over the helper's first reading")
            compare(s[0].title, "New reading")
            verify(button(s[0], "Deutsch") !== null && button(s[0], "Only me") !== null, "it asks the language and who chooses")
            s[0].visible = false
            show("page-de-2")
            compare(sheets().filter(x => x.visible).length, 0, "a page under way opens no sheet")
        }

        // The pictures for the report.
        function test_9_shots() {
            turn(false)
            show("first-de")
            shoot("gamebook-de-chapter1-upright")
            show("turns-en")
            shoot("gamebook-turns-en")
            show("end-de")
            shoot("gamebook-end-de")
            // the tightest page on its side, English, with colour off
            turn(true)
            let worst = null, least = 1e9
            for (const name of Object.keys(Views.views).filter(n => /^page-en-/.test(n))) {
                show(name)
                const s = spare()
                if (s.text < least) { least = s.text; worst = name }
            }
            Prefs.colour = false
            show(worst)
            console.log("G28 tightest side English", worst, "spare-px", least)
            shoot("gamebook-en-tightest-side-off")
            Prefs.colour = true
            turn(false)
        }
    }
}
