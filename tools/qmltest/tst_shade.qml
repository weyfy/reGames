import QtQuick
import QtTest
import "../../shell"
import "../../games/shade" as Game
import "views_shade.js" as Views

// The Shade page over the views of views_shade.js (written by TestQmlViews, games/shade/views_test.go):
// "fresh" (5 by 5), "play" (8 by 8: black cells, rings, one wrong black cell after Check), "hint" and "end".
// Each scene, upright and on its side: every cell drawn once with its number, on the page; a cell is black
// exactly where the view says, and ringed where it says; the crossed-out cells are the wrong ones; the end card
// only at the end. At 8 by 8 a cell is at least as large as the 9 by 9 sudoku cell (173 px upright, 160 px on its
// side; logged in mm at 229 dpi) and the widest band of bare paper is under 15 % of the height. Then the taps:
// a tap blacks a cell, on a black cell it rings it, on a ring it clears it; a finger that slides to another cell
// does nothing; Undo, Check, Hint; the end card's words.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_shade.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "shade" }
    Game.Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function cells() { return all(page, o => o.m !== undefined && o.clash !== undefined && o.wrong !== undefined, []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The widest band across the page, under the bar, where no cell, word or button lies.
    function band() {
        const inked = cells().concat(all(page, o => o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, []))
        const spans = inked.map(o => { const p = o.mapToItem(root, 0, 0); return [p.y, p.y + o.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Shade" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }

    TestCase {
        name: "ShadePage"
        when: windowShown

        function shoot(name) {
            wait(450) // after the 300 ms of black a changed cell shows (Clean)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000) }
        // The colour of a cell's ground, its ring and its number.
        function ground(c) { return c.children[0].color }
        function ring(c) { return c.children[1].visible }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["fresh", "play", "hint", "end"]) {
                    show(name)
                    const v = fake.view, side = land ? "on its side" : "upright", at = "shade " + name + ", " + side
                    const cs = cells()
                    compare(cs.length, v.size * v.size, at + ": every cell drawn once")
                    cs.forEach((c, i) => {
                        verify(onPage(c), at + ": cell " + i + " lies on the page")
                        compare(c.m, v.marks[i], at + ": cell " + i + " has its mark")
                        compare(Qt.colorEqual(ground(c), Theme.ink), v.marks[i] === 1, at + ": cell " + i + " is black only when marked so")
                        compare(ring(c), v.marks[i] === 2, at + ": cell " + i + " has a ring only when marked so")
                        verify(find(c, o => o.text === String(v.nums[i]) && o.font !== undefined) !== null, at + ": cell " + i + " shows its number")
                    })
                    compare(cs.filter(c => c.wrong).length, (Prefs.markWrong ? v.off : v.wrong).length, at + ": the crossed-out cells are the wrong ones")
                    compare(cs.filter(c => c.clash).length, v.clash.length, at + ": the cells that break a rule are marked")
                    if (name === "end") tryVerify(() => endCard() !== null, 20000, at + ": the end card comes")
                    const card = endCard()
                    compare(card !== null && card.result === "win", name === "end", at + ": the end card only at the end")
                    if (name === "play") {
                        const w = cs[0].width
                        verify(w >= (land ? 160 : 173), at + ": a cell of " + w + " px is smaller than sudoku's")
                        console.log(at + ": " + v.size + " by " + v.size + ", cell " + w + " px, " + (w / 229 * 25.4).toFixed(1)
                            + " mm; widest bare band " + band() + " px of " + root.height
                            + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                    }
                    if (name === "play" || name === "hint")
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                    for (const k of ["Undo", "Hint"])
                        verify(button(k) !== null && onPage(button(k)) && button(k).height >= Theme.touch, at + ": " + k + " on the page, a finger high")
                    shoot("shade-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        function test_taps() {
            turn(false)
            show("play")
            const v = fake.view
            for (const want of [[0, 1], [1, 2], [2, 0]]) {
                const i = v.marks.indexOf(want[0])
                mouseClick(cells()[i])
                compare(lastAct(), { mark: { I: i, M: want[1] } }, "a tap on a cell marked " + want[0] + " makes it " + want[1])
            }
            const before = fake.acts.length, cs = cells()
            mousePress(cs[0]); mouseMove(cs[1]); mouseRelease(cs[1])
            compare(fake.acts.length, before, "a finger that slides to another cell marks nothing")
            button("Undo").clicked()
            compare(lastAct(), { undo: true })
            // "Show wrong entries" off: Check is there and the crossing waits for it.
            verify(button("Check") === null, "no Check while wrong entries show at once")
            Prefs.markWrong = false
            verify(button("Check") !== null && onPage(button("Check")), "Check with the setting off")
            compare(cells().filter(c => c.wrong).length, fake.view.wrong.length, "with the setting off only the checked cells are crossed out")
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
            compare(card.text.indexOf("No number twice in a line."), 0)
            verify(!button("Hint").enabled, "no hint once solved")
            const n = fake.acts.length
            mouseClick(cells()[0])
            compare(fake.acts.length, n, "a solved board takes no tap")
        }
    }
}
