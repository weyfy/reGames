import QtQuick
import QtTest
import "../../shell"
import "../../games/plusminus" as Game
import "views_plusminus.js" as Views

// The Plus and minus page over the views of views_plusminus.js (written by TestQmlViews,
// games/plusminus/views_test.go): "fresh" (6 by 5), "play" (8 by 7: magnets, crosses, one wrong magnet after
// Check), "hint" and "end". Each scene, upright and on its side: every piece drawn once, on the page, over its two
// cells; a plus and a minus exactly where the marks put them, a cross exactly on the empty marks; every number in
// its strip, shown where the view has one; the struck-out pieces are the wrong ones, the boxed numbers the broken
// ones, the checked numbers the met ones; the end card only at the end. At 8 by 7 a cell is at least as large as
// the 9 by 9 sudoku cell (173 px upright, 160 px on its side; logged in mm at 229 dpi) and the widest band of
// bare paper is under 15 % of the height. Then the taps: plus first, turned, a cross, clear; a finger that slides
// to another piece does nothing; Undo, Check, Hint; the end card's words.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_plusminus.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "plusminus" }
    Game.Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function pieces() { return all(page, o => o.a !== undefined && o.clash !== undefined && o.wrong !== undefined, []) }
    function numbers() { return all(page, o => o.isRow !== undefined && o.met !== undefined && o.broken !== undefined, []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The widest band across the page, under the bar, where no piece, number, word or button lies.
    function band() {
        const inked = pieces().concat(numbers(), all(page, o => o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, []))
        const spans = inked.map(o => { const p = o.mapToItem(root, 0, 0); return [p.y, p.y + o.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Plus and minus" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }

    TestCase {
        name: "PlusMinusPage"
        when: windowShown

        function shoot(name) {
            wait(450) // after the 300 ms of black a changed piece shows (Clean)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000) }
        // The sign a piece shows on cell k of its two (0 the first): "+", "-" or "".
        function signOn(pc, k) {
            const slot = all(pc, o => o.s !== undefined, []).filter(o => (o.x + o.y === 0) === (k === 0))[0]
            if (!slot) return "?"
            const plus = slot.children[0].visible, minus = slot.children[1].visible
            return plus && !minus ? "+" : minus && !plus ? "-" : !plus && !minus ? "" : "?"
        }
        function crossed(pc) { return find(pc, o => o.kind === "cross" && Qt.colorEqual(o.colour, Theme.grey2)) !== null }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["fresh", "play", "hint", "end"]) {
                    show(name)
                    const v = fake.view, side = land ? "on its side" : "upright", at = "plusminus " + name + ", " + side
                    const ps = pieces()
                    compare(ps.length, v.pieces.length, at + ": every piece drawn once")
                    compare(ps.length * 2, v.w * v.h, at + ": the pieces cover the board")
                    ps.forEach((pc, p) => {
                        const m = v.marks[p], across = v.pieces[p][1] === v.pieces[p][0] + 1
                        verify(onPage(pc), at + ": piece " + p + " lies on the page")
                        compare(pc.width, page.cell * (across ? 2 : 1), at + ": piece " + p + " is two cells " + (across ? "across" : "high"))
                        compare(pc.m, m, at + ": piece " + p + " has its mark")
                        compare(signOn(pc, 0), m === 1 ? "+" : m === 2 ? "-" : "", at + ": piece " + p + "'s first cell")
                        compare(signOn(pc, 1), m === 1 ? "-" : m === 2 ? "+" : "", at + ": piece " + p + "'s second cell")
                        compare(crossed(pc), m === 3, at + ": piece " + p + " has a cross only when empty")
                    })
                    const ns = numbers()
                    compare(ns.length, v.counts.length, at + ": every number has its place")
                    ns.forEach((n, x) => {
                        verify(onPage(n), at + ": number " + x + " lies on the page")
                        const label = n.children[1]
                        compare(label.visible, v.counts[x] >= 0, at + ": number " + x + " shows only where it is given")
                        if (v.counts[x] >= 0) compare(label.text, String(v.counts[x]), at + ": number " + x + " shows its count")
                    })
                    const shown = Prefs.markWrong || v.checked
                    compare(ps.filter(pc => pc.wrong).length, (Prefs.markWrong ? v.off : v.wrong).length, at + ": the struck-out pieces are the wrong ones")
                    compare(ps.filter(pc => pc.clash).length, shown ? v.clash.length : 0, at + ": the pieces with equal signs side by side are boxed")
                    compare(ns.filter(n => n.broken).length, shown ? v.broken.length : 0, at + ": the broken numbers are boxed")
                    compare(ns.filter(n => n.met).length, v.met.length, at + ": the met numbers are checked")
                    if (name === "end") tryVerify(() => endCard() !== null, 20000, at + ": the end card comes")
                    const card = endCard()
                    compare(card !== null && card.result === "win", name === "end", at + ": the end card only at the end")
                    if (name === "play") {
                        const w = page.cell
                        verify(w >= (land ? 160 : 173), at + ": a cell of " + w + " px is smaller than sudoku's")
                        console.log(at + ": " + v.w + " by " + v.h + ", cell " + w + " px, " + (w / 229 * 25.4).toFixed(1)
                            + " mm; widest bare band " + band() + " px of " + root.height
                            + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                    }
                    if (name === "play" || name === "hint")
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                    for (const k of ["Undo", "Hint"])
                        verify(button(k) !== null && onPage(button(k)) && button(k).height >= Theme.touch, at + ": " + k + " on the page, a finger high")
                    shoot("plusminus-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        function test_taps() {
            turn(false)
            show("play")
            const v = fake.view
            for (const want of [[0, 1], [1, 2], [2, 3], [3, 0]]) {
                const p = v.marks.indexOf(want[0])
                verify(p >= 0, "the play scene has a piece marked " + want[0])
                mouseClick(pieces()[p])
                compare(lastAct(), { mark: { P: p, M: want[1] } }, "a tap on a piece marked " + want[0] + " makes it " + want[1])
            }
            // A tap on either cell of a piece names the piece.
            const pc = pieces()[0], across = v.pieces[0][1] === v.pieces[0][0] + 1
            mouseClick(pc, across ? pc.width * 0.75 : pc.width / 2, across ? pc.height / 2 : pc.height * 0.75)
            compare(lastAct().mark.P, 0, "a tap on the second cell names the piece")
            let before = fake.acts.length
            const ps = pieces()
            const other = ps.findIndex((q, k) => k > 0 && (v.pieces[k][0] === v.pieces[0][1] + 1 || v.pieces[k][0] === v.pieces[0][0] + v.w))
            mousePress(ps[0]); mouseMove(ps[other]); mouseRelease(ps[other])
            compare(fake.acts.length, before, "a finger that slides to another piece marks nothing")
            button("Undo").clicked()
            compare(lastAct(), { undo: true })
            verify(button("Check") === null, "no Check while wrong entries show at once")
            Prefs.markWrong = false
            verify(button("Check") !== null && onPage(button("Check")), "Check with the setting off")
            compare(pieces().filter(q => q.wrong).length, fake.view.wrong.length, "with the setting off only the checked pieces are struck out")
            button("Check").clicked()
            compare(lastAct(), { check: true })
            Prefs.markWrong = true
            button("Hint").clicked()
            compare(lastAct(), { hint: true })
            show("fresh")
            verify(!button("Undo").enabled, "Undo is grey before the first move")
            show("end")
            tryVerify(() => endCard() !== null, 20000, "the end card comes")
            const card = endCard()
            compare(card.result, "win")
            compare(card.text.indexOf("Every magnet is in place."), 0)
            verify(!button("Hint").enabled, "no hint once solved")
            const n = fake.acts.length
            mouseClick(pieces()[0])
            compare(fake.acts.length, n, "a solved board takes no tap")
        }
    }
}
