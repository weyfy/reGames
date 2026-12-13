import QtQuick
import QtTest
import "../../shell"
import "../../games/logicgrid" as Game
import "views_logicgrid.js" as Views

// The logic grid page over the views of views_logicgrid.js (written by TestQmlViews, games/logicgrid/views_test.go):
// "fresh" and "small" (3 groups of 3, the second solved), "medium" (3 groups of 4), "play" (4 groups of 4: ticks, auto-crosses, one wrong mark after Check, a
// struck sentence), "hint" and "end". Each scene, upright and on its side: every cell drawn once, on the page,
// none in another's place; a tick and a cross exactly where the marks say; the struck sentences are the used
// ones; every sentence lies on the page, clear of the grid, the words and the buttons; the end card only at the
// end, with one line per key word. The cell size is logged in mm at 229 dpi; the widest band of bare paper is
// under 15 % of the height. Then the taps: cross, tick, clear; a finger that slides to another cell does nothing;
// a tap on a sentence strikes it; Undo, Check, Hint; the end card's words. The longest what-if hint stays on the
// page and clear of the rest.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_logicgrid.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "logicgrid" }
    Game.Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function cells() { return all(page, o => o.mk !== undefined && o.clash !== undefined && o.hinted !== undefined, []) }
    function sentences() { return all(page, o => o.used !== undefined && o.broken !== undefined && o.pressed !== undefined, []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    function box(o) { const p = o.mapToItem(root, 0, 0); return { x: p.x, y: p.y, r: p.x + o.width, b: p.y + o.height } }
    function onPage(o) { const b = box(o); return b.x >= -0.5 && b.y >= -0.5 && b.r <= root.width + 0.5 && b.b <= root.height + 0.5 }
    function meets(a, b) { return a.x < b.r - 0.5 && b.x < a.r - 0.5 && a.y < b.b - 0.5 && b.y < a.b - 0.5 }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The words and lines on the page; a word turned a quarter counts as the upright box it stands in.
    function texts() {
        return all(page, o => o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, [])
            .map(o => o.transform.length > 0 ? o.parent : o)
    }
    // The widest band across the page, under the bar, where no cell, word or button lies.
    function band() {
        const inked = cells().concat(all(page, o => o.strong !== undefined && o.clicked !== undefined, []), texts())
        const spans = inked.map(o => { const p = o.mapToItem(root, 0, 0); return [p.y, p.y + o.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Logic grid" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }
    // A cell's parts in the order of Page.qml: ground, cross, tick.
    function ground(c) { return c.children[0].color }
    function crossed(c) { return c.children[1].visible }
    function ticked(c) { return c.children[2].visible }

    TestCase {
        name: "LogicGridPage"
        when: windowShown

        function shoot(name) {
            wait(450) // after the 300 ms of black a changed cell shows (Clean)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000) }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["fresh", "small", "medium", "play", "hint", "end"]) {
                    show(name)
                    shoot("logicgrid-" + name + (land ? "-side" : ""))
                    const v = fake.view, side = land ? "on its side" : "upright", at = "logicgrid " + name + ", " + side
                    const cs = cells(), n = v.k * (v.groups - 1)
                    compare(cs.length, v.marks.length, at + ": every cell drawn once")
                    compare(v.marks.length, v.k * v.k * v.groups * (v.groups - 1) / 2, at + ": a block for each pair of groups")
                    const seen = {}
                    cs.forEach((c, i) => {
                        verify(onPage(c), at + ": cell " + i + " lies on the page")
                        const b = box(c), key = Math.round(b.x) + "," + Math.round(b.y)
                        verify(!seen[key], at + ": cell " + i + " has a place of its own")
                        seen[key] = true
                        compare(c.mk, v.marks[i], at + ": cell " + i + " has its mark")
                        compare(crossed(c), v.marks[i] === 1, at + ": cell " + i + " has a cross only when marked so")
                        compare(ticked(c), v.marks[i] === 2, at + ": cell " + i + " has a tick only when marked so")
                        verify(Qt.colorEqual(ground(c), Theme.paper), at + ": cell " + i + " is white")
                        compare(c.hinted, v.hint === i, at + ": only the hint's cell is framed")
                    })
                    compare(cs.filter(c => c.wrong).length, (Prefs.markWrong ? v.off : v.wrong).length, at + ": the struck-out cells are the wrong ones")
                    compare(cs.filter(c => c.clash).length, Prefs.markWrong || v.checked ? v.clash.length : 0, at + ": the clashing cells are boxed")
                    // The sentences: each on the page, clear of the grid, of the words and of the buttons.
                    const ss = sentences()
                    compare(ss.length, v.clues.length, at + ": every sentence shown once")
                    const others = cs.concat(all(page, o => o.strong !== undefined && o.clicked !== undefined, []),
                        texts().filter(t => !ss.some(s => t.parent === s) && t.parent !== null
                            && t.parent.title === undefined && t.parent.text === undefined))
                    ss.forEach((s, i) => {
                        verify(onPage(s), at + ": sentence " + (i + 1) + " lies on the page")
                        compare(s.used, v.used[i], at + ": sentence " + (i + 1) + " is struck only when used")
                        compare(s.children[3].font.strikeout, v.used[i], at + ": sentence " + (i + 1) + "'s words are struck only when used")
                        for (const o of others)
                            verify(!meets(box(s), box(o)), at + ": sentence " + (i + 1) + " is clear of " + o + " " + (o.text || ""))
                    })
                    if (v.solved) tryVerify(() => endCard() !== null, 20000, at + ": the end card comes")
                    const card = endCard()
                    compare(card !== null && card.result === "win", v.solved, at + ": the end card only at the end")
                    if (name === "play" || name === "medium" || name === "fresh") {
                        const w = cs[0].width
                        console.log(at + ": " + v.groups + " groups of " + v.k + ", cell " + w + " px, " + (w / 229 * 25.4).toFixed(1)
                            + " mm; sentences at " + ss[0].children[3].font.pixelSize + " px; widest bare band " + band() + " px of "
                            + root.height + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                        verify(w >= (v.groups === 4 ? 100 : 150), at + ": a cell of " + w + " px")
                    }
                    if (!v.solved)
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                    if (!v.solved)
                        for (const k of ["Undo", "Hint"])
                            verify(button(k) !== null && onPage(button(k)) && button(k).height >= Theme.touch, at + ": " + k + " on the page, a finger high")
                }
            }
            turn(false)
        }

        // The longest what-if hint the worlds make (216 letters): three sentences of 18, 13 and 14 words, after "Hint,
        // the framed cell: ". It lies on the page, clear of the cells, the sentences and the buttons, upright and on
        // its side.
        function test_longHint() {
            const why = "A cross here means that the treat with cherries on top does not sit on the orange plate. "
                + "Later, no slice count is left for the treat with cherries on top. "
                + "So the treat with cream on top does not sit on the red plate."
            for (const land of [false, true]) {
                turn(land)
                const v = JSON.parse(JSON.stringify(Views.views.hint))
                v.why = why
                fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
                shoot("logicgrid-long-hint" + (land ? "-side" : ""))
                const at = "the longest hint, " + (land ? "on its side" : "upright")
                const h = find(page, o => o.text !== undefined && String(o.text) === "Hint, the framed cell: " + why)
                verify(h !== null, at + ": shown")
                verify(onPage(h), at + ": lies on the page")
                verify(h.contentWidth <= h.width + 0.5 && h.contentHeight <= h.height + 0.5, at + ": the words stay in their box")
                for (const o of cells().concat(sentences(), all(page, o => o.strong !== undefined && o.clicked !== undefined, [])))
                    verify(!meets(box(h), box(o)), at + ": clear of " + o + " " + (o.text || ""))
            }
            turn(false)
        }

        // The most sentences a level allows (maxClues in logicgrid.go: 7, 10, 12), each among the longest the
        // worlds make: their type shrinks to no less than 28 px; where that is not enough they stand on pages, and
        // Next and Back reach every one. Each shown sentence lies on the page, clear of the grid and the buttons.
        function test_longest() {
            const longest = [
                "The vehicle painted yellow leaves exactly four hours earlier than the vehicle going to the school.",
                "Of the kite and the ball, one is wrapped in purple paper and the other is wrapped in brown paper.",
                "The treat on the orange plate has one slice more than the treat with cream on top, or one fewer.",
                "The treat on the blue plate has one slice more than the treat on the white plate, or one fewer.",
                "The toy with a moon sticker costs one coin more than the toy with a bell sticker, or one less.",
                "The vehicle going to the farm leaves exactly four hours later than the vehicle painted white.",
                "The boat with an anchor flag is one metre longer or shorter than the boat that carries mail.",
                "The animal that likes oats wakes one hour earlier or later than the animal that likes beans."]
            for (const land of [false, true]) {
                turn(land)
                for (const sc of [["fresh", 7], ["medium", 10], ["play", 12]]) {
                    const v = JSON.parse(JSON.stringify(Views.views[sc[0]]))
                    v.clues = []; v.used = []; v.broken = []; v.hint = -1
                    for (let i = 0; i < sc[1]; i++) { v.clues.push(longest[i % longest.length]); v.used.push(false) }
                    fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
                    const at = "logicgrid " + v.level + " with " + sc[1] + " long sentences, " + (land ? "on its side" : "upright")
                    const fixed = cells().concat(all(page, o => o.strong !== undefined && o.clicked !== undefined
                        && o.text !== "Back" && o.text !== "Next", []))
                    const seen = []
                    let pages = 1, px = 0
                    const firsts = []
                    for (;;) {
                        const ss = sentences()
                        firsts.push(ss.length ? ss[0].children[2].text : "")
                        verify(ss.length > 0, at + ": a page with sentences")
                        px = ss[0].children[3].font.pixelSize
                        verify(px >= 28, at + ": the type is " + px + " px")
                        for (const s of ss) {
                            const i = s.children[2].text
                            verify(seen.indexOf(i) < 0, at + ": sentence " + i + " shows once")
                            seen.push(i)
                            verify(onPage(s), at + ": sentence " + i + " lies on the page")
                            for (const o of fixed) verify(!meets(box(s), box(o)), at + ": sentence " + i + " is clear of " + o)
                            for (const o of [button("Back"), button("Next")])
                                if (o) verify(!meets(box(s), box(o)), at + ": sentence " + i + " is clear of " + o.text)
                        }
                        const next = button("Next")
                        if (!next || !next.enabled) break
                        verify(button("Back") !== null && onPage(next) && next.height >= Theme.touch, at + ": Back and Next, a finger high")
                        next.clicked(); wait(0); waitForPolish(root.Window.window, 20000); pages++
                        verify(pages <= 4, at + ": at most 4 pages")
                    }
                    compare(seen.length, sc[1], at + ": every sentence reached")
                    console.log(at + ": " + pages + (pages === 1 ? " page" : " pages") + ", type " + px + " px")
                    if (pages > 1) {
                        button("Back").clicked(); wait(0); waitForPolish(root.Window.window, 20000)
                        compare(sentences()[0].children[2].text, firsts[pages - 2], at + ": Back goes one page back")
                    } else verify(button("Next") === null, at + ": no Next when all fit")
                }
            }
            turn(false)
            show("fresh")
            verify(button("Next") === null && sentences()[0].children[2].text === "1.", "a new puzzle starts on its first sentence")
        }

        function test_taps() {
            turn(false)
            show("play")
            const v = fake.view
            for (const want of [[0, 1], [1, 2], [2, 0]]) {
                const i = v.marks.indexOf(want[0])
                verify(i >= 0, "the play scene has a cell marked " + want[0])
                mouseClick(cells()[i])
                compare(lastAct(), { mark: { I: i, M: want[1] } }, "a tap on a cell marked " + want[0] + " makes it " + want[1])
            }
            let before = fake.acts.length
            const cs = cells()
            mousePress(cs[0]); mouseMove(cs[1]); mouseRelease(cs[1])
            compare(fake.acts.length, before, "a finger that slides to another cell marks nothing")
            // The empty corner of the staircase takes no tap.
            const last = box(cs[cs.length - 1])
            mouseClick(root, last.r + 10, last.y + 10)
            compare(fake.acts.length, before, "a tap beside the staircase marks nothing")
            mouseClick(sentences()[1])
            compare(lastAct(), { use: 1 }, "a tap on a sentence strikes it")
            mouseClick(sentences()[0])
            compare(lastAct(), { use: 0 }, "a tap on a struck sentence takes the stroke away")
            button("Undo").clicked()
            compare(lastAct(), { undo: true })
            verify(button("Check") === null, "no Check while wrong entries show at once")
            Prefs.markWrong = false
            verify(button("Check") !== null && onPage(button("Check")), "Check with the setting off")
            compare(cells().filter(c => c.wrong).length, fake.view.wrong.length, "with the setting off only the checked cells are struck out")
            button("Check").clicked()
            compare(lastAct(), { check: true })
            Prefs.markWrong = true
            button("Hint").clicked()
            compare(lastAct(), { hint: true })
            // A struck sentence: the view says so, the page greys it and strikes its words.
            const struck = JSON.parse(JSON.stringify(Views.views.play))
            struck.used = struck.used.map((u, i) => i === 2 ? true : u)
            fake.view = struck; wait(0); waitForPolish(root.Window.window, 20000)
            const s = sentences()[2]
            verify(s.used && s.children[3].font.strikeout && Qt.colorEqual(s.children[3].color, Theme.grey2), "the struck sentence is grey and struck")
            verify(!sentences()[3].children[3].font.strikeout, "the others stay as they are")
            show("hint")
            verify(cells()[fake.view.hint].hinted, "the hint frames its cell")
            verify(find(page, o => o.text !== undefined && String(o.text).indexOf("Hint, the framed cell: ") === 0) !== null, "the hint says why")
            show("fresh")
            verify(!button("Undo").enabled, "Undo is grey before the first move")
            show("end")
            tryVerify(() => endCard() !== null, 20000, "the end card comes")
            const card = endCard()
            compare(card.result, "win")
            compare(card.text.indexOf("Every sentence holds."), 0)
            for (const a of fake.view.answer)
                verify(find(card, o => o.text === a) !== null, "the end card shows " + a)
            verify(button("Hint") === null, "no hint once solved")
            const n = fake.acts.length
            mouseClick(cells()[0])
            compare(fake.acts.length, n, "a solved board takes no tap")
            for (const x of sentences())
                verify(!x.children[4].enabled, "a solved board takes no strike")
            card.again()
            compare(fake.lastNew, { level: "hard" }, "Again: a new puzzle of the same level")
        }
    }
}
