import QtQuick
import QtTest
import "../../shell"
import "../../games/wordsearch" as Game
import "views_wordsearch.js" as Views

// The Word search page over the views of views_wordsearch.js (written by TestQmlViews,
// games/wordsearch/views_test.go): "gentle" (8 by 8, German), "play" (12 by 12, 4 words found, a hint) and "end".
// Each scene, upright and on its side: every cell drawn once with its letter and on the page, a ring for each found
// word, each listed word on the page and struck through once found, the hint frame where the view says, the end
// card only at the end, the widest band of bare paper under 15 % of the height. At 12 by 12 a cell is at least a
// finger large (Theme.touch; logged in mm at 229 dpi). Then the marks: a drag along a word sends its first and
// last cell, a thin ring follows the finger; a drag held to a straight line; two taps (the first gets a frame);
// a second tap on the first cell takes it back; Hint; a solved square takes no mark; the end card's words.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_wordsearch.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "wordsearch" }
    Game.Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    // The buttons whose words do not fit their frame (cut with an ellipsis).
    function cutButtons() {
        return all(page, o => o.strong !== undefined && o.clicked !== undefined && o.visible && o.width > 0, [])
            .filter(b => { const t = find(b, x => x.truncated !== undefined); return t !== null && t.truncated }).map(b => b.text)
    }
    function cells() { return all(page, o => o.firstTap !== undefined && o.hinted !== undefined, []) }
    function rings() { return all(page, o => o.live !== undefined && o.len !== undefined, []) }
    function listed() { return all(page, o => o.got !== undefined, []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    function band() {
        const inked = cells().concat(all(page, o => o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, []))
        const spans = inked.map(o => { const p = o.mapToItem(root, 0, 0); return [p.y, p.y + o.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Word search" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }
    // Where a listed word stands in the square: its first and last cell.
    function place(v, w) {
        const n = v.size, ls = [...w]
        for (let a = 0; a < n * n; a++)
            for (const d of [[1, 0], [0, 1], [1, 1], [-1, 1], [-1, 0], [0, -1], [-1, -1], [1, -1]]) {
                let ok = true
                for (let k = 0; k < ls.length && ok; k++) {
                    const x = a % n + d[0] * k, y = Math.floor(a / n) + d[1] * k
                    ok = x >= 0 && y >= 0 && x < n && y < n && v.grid[y * n + x].toLowerCase() === ls[k].toLowerCase()
                }
                if (ok) return [a, a + (d[1] * n + d[0]) * (ls.length - 1)]
            }
        return null
    }

    TestCase {
        name: "WordsearchPage"
        when: windowShown

        function shoot(name) {
            wait(0); waitForPolish(root.Window.window, 20000)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000) }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["gentle", "play", "end"]) {
                    show(name)
                    const v = fake.view, at = "wordsearch " + name + ", " + (land ? "on its side" : "upright")
                    const cs = cells()
                    compare(cs.length, v.size * v.size, at + ": every cell drawn once")
                    cs.forEach((c, i) => {
                        verify(onPage(c), at + ": cell " + i + " lies on the page")
                        verify(find(c, o => o.text === v.grid[i] && o.font !== undefined) !== null, at + ": cell " + i + " shows its letter")
                        compare(c.hinted, v.hint === i, at + ": cell " + i + " framed only as the hint")
                    })
                    compare(rings().filter(r => !r.live).length, v.rings.length, at + ": a ring for each found word")
                    const ws = listed()
                    compare(ws.length, v.words.length, at + ": every word listed")
                    ws.forEach((w, i) => {
                        verify(onPage(w), at + ": word " + i + " lies on the page")
                        compare(w.got, v.found[i], at + ": word " + i + " struck through only when found")
                    })
                    v.words.forEach(w => verify(place(v, w) !== null, at + ": " + w + " stands in the square"))
                    if (name === "end") tryVerify(() => endCard() !== null, 20000, at + ": the end card comes")
                    const card = endCard()
                    compare(card !== null ? card.result : "", name === "end" ? "win" : "", at + ": the end card only at the end")
                    verify(button("Hint") !== null && onPage(button("Hint")) && button("Hint").height >= Theme.touch, at + ": Hint on the page, a finger high")
                    if (name !== "end") verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                    compare(cutButtons(), [], at + ": every button word whole")
                    const w = cs[0].width
                    if (v.size === 12) verify(w >= Theme.touch, at + ": a cell of " + w + " px is smaller than a finger")
                    console.log(at + ": " + v.size + " by " + v.size + ", cell " + w + " px, " + (w / 229 * 25.4).toFixed(1)
                        + " mm; widest bare band " + band() + " px of " + root.height + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                    shoot("wordsearch-" + name + (land ? "-side" : ""))
                    if (name === "play") {
                        // A finger on its way along a word: the thin ring follows it.
                        const p = place(v, v.words[v.found.indexOf(false)])
                        mousePress(cs[p[0]]); mouseMove(cs[p[1]])
                        verify(rings().filter(r => r.live).length === 1, at + ": a thin ring follows the finger")
                        shoot("wordsearch-drag" + (land ? "-side" : ""))
                        mouseRelease(cs[p[1]])
                        compare(lastAct(), { mark: p }, at + ": the drag marks the word")
                    }
                }
            }
            turn(false)
        }

        function test_marks() {
            turn(false)
            show("gentle")
            const v = fake.view
            const p = place(v, v.words[0]), q = place(v, v.words[1])
            let cs = cells()
            mousePress(cs[p[0]]); mouseMove(cs[p[1]]); mouseRelease(cs[p[1]])
            compare(lastAct(), { mark: p }, "a drag from the first letter to the last sends both")
            verify(rings().filter(r => r.live).length === 0, "the thin ring goes with the finger")
            mouseClick(cs[q[0]])
            verify(cs[q[0]].firstTap, "the first tap gets its frame")
            const n = fake.acts.length
            compare(fake.acts.length, n, "one tap sends nothing")
            mouseClick(cs[q[1]])
            compare(lastAct(), { mark: q }, "two taps mark the word")
            verify(!cs[q[0]].firstTap, "the frame goes with the second tap")
            mouseClick(cs[5]); mouseClick(cs[5])
            verify(!cs[5].firstTap, "a second tap on the same cell takes the first back")
            compare(fake.acts.length, n + 1, "and sends nothing")
            // A slanting drag that strays is held to a straight line: from cell 0 towards (3, 2) gives (3, 3).
            mousePress(cs[0]); mouseMove(cs[2 * v.size + 3]); mouseRelease(cs[2 * v.size + 3])
            compare(lastAct(), { mark: [0, 3 * v.size + 3] }, "a drag is held to one of the eight lines")
            // A finger that runs past the edge of the square still marks: along the top row and out to the right.
            const edge = cs[v.size - 1], sq = edge.parent
            mousePress(cs[0])
            mouseMove(edge)
            mouseMove(sq, edge.x + edge.width + 40, edge.y + edge.height / 2)
            mouseRelease(sq, edge.x + edge.width + 40, edge.y + edge.height / 2)
            compare(lastAct(), { mark: [0, v.size - 1] }, "a drag that ends past the edge marks up to the edge")
            button("Hint").clicked()
            compare(lastAct(), { hint: true }, "Hint")
            show("play")
            verify(cells()[fake.view.hint].hinted, "the hint frames a first letter")
            show("end")
            tryVerify(() => endCard() !== null, 20000)
            compare(endCard().result, "win")
            compare(endCard().winWord, "Solved")
            compare(endCard().text, "All 14 words found. 2 hints.")
            verify(!button("Hint").enabled, "no hint once solved")
            const m = fake.acts.length
            cs = cells()
            mouseClick(cs[0]); mouseClick(cs[1])
            compare(fake.acts.length, m, "a solved square takes no mark")
            endCard().again()
            compare(fake.lastNew, { lang: "en", level: 3 }, "Again: a new puzzle of the same kind")
        }
    }
}
