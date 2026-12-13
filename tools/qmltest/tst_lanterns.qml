import QtQuick
import QtTest
import "../../shell"
import "../../games/lanterns" as Game
import "views_lanterns.js" as Views

// The Lanterns page over the views of views_lanterns.js (written by TestQmlViews, games/lanterns/views_test.go):
// "fresh" (6 by 6), "play" (9 by 9: lanterns, dots, one wrong lantern after Check), "hint" and "end". Each scene,
// upright and on its side: every cell drawn once, on the page; a cell is black exactly where the grid says, with
// its number; a lantern and a dot exactly where the marks say; a cell has the light tone exactly where the view
// says it is lit, and the line of its light the way the light runs; the struck-out cells are the wrong ones, the
// boxed cells the broken ones, the checked numbers the met ones; the end card only at the end. At 9 by 9 a cell
// is at least as large as the 9 by 9 sudoku cell (173 px upright, 160 px on its side; logged in mm at 229 dpi)
// and the widest band of bare paper is under 15 % of the height. Then the taps: lantern, dot, clear; a tap on a
// black cell and a finger that slides to another cell do nothing; Undo, Check, Hint; the end card's words.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_lanterns.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "lanterns" }
    Game.Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function cells() { return all(page, o => o.m !== undefined && o.lit !== undefined && o.wrong !== undefined, []) }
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
        for (const b of all(page, o => o.title === "Lanterns" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }

    TestCase {
        name: "LanternsPage"
        when: windowShown

        function shoot(name) {
            wait(450) // after the 300 ms of black a changed cell shows (Clean)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000) }
        // A cell's parts in the order of Page.qml: ground, the row's light, the column's light, a lantern, a dot.
        function ground(c) { return c.children[0].color }
        function rowLine(c) { return c.children[1].visible }
        function colLine(c) { return c.children[2].visible }
        function lantern(c) { return c.children[3].visible }
        function dot(c) { return c.children[4].visible }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["fresh", "play", "hint", "end"]) {
                    show(name)
                    const v = fake.view, side = land ? "on its side" : "upright", at = "lanterns " + name + ", " + side
                    const cs = cells()
                    compare(cs.length, v.size * v.size, at + ": every cell drawn once")
                    cs.forEach((c, i) => {
                        const g = v.grid[i], white = g < 0
                        verify(onPage(c), at + ": cell " + i + " lies on the page")
                        compare(c.m, v.marks[i], at + ": cell " + i + " has its mark")
                        compare(Qt.colorEqual(ground(c), Theme.ink), !white, at + ": cell " + i + " is black only where the grid says")
                        if (white)
                            compare(Qt.colorEqual(ground(c), Theme.litFill), v.lit[i] !== 0, at + ": cell " + i + " has the light tone only when lit")
                        compare(rowLine(c), white && (v.lit[i] & 1) !== 0, at + ": cell " + i + " shows the row's light")
                        compare(colLine(c), white && (v.lit[i] & 2) !== 0, at + ": cell " + i + " shows the column's light")
                        compare(lantern(c), white && v.marks[i] === 1, at + ": cell " + i + " has a lantern only when marked so")
                        compare(dot(c), white && v.marks[i] === 2, at + ": cell " + i + " has a dot only when marked so")
                        if (g >= 0 && g <= 4)
                            verify(find(c, o => o.text === String(g) && o.font !== undefined) !== null, at + ": cell " + i + " shows its number")
                    })
                    compare(cs.filter(c => c.wrong).length, (Prefs.markWrong ? v.off : v.wrong).length, at + ": the struck-out cells are the wrong ones")
                    compare(cs.filter(c => c.broken).length, Prefs.markWrong || v.checked ? v.broken.length : 0, at + ": the cells that break a rule are boxed")
                    compare(cs.filter(c => c.met).length, v.met.length, at + ": the numbers with all their lanterns are checked")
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
                    shoot("lanterns-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        function test_taps() {
            turn(false)
            show("play")
            const v = fake.view
            for (const want of [[0, 1], [1, 2], [2, 0]]) {
                let i = -1
                for (let k = 0; k < v.grid.length; k++)
                    if (v.grid[k] < 0 && v.marks[k] === want[0]) { i = k; break }
                verify(i >= 0, "the play scene has a white cell marked " + want[0])
                mouseClick(cells()[i])
                compare(lastAct(), { mark: { I: i, M: want[1] } }, "a tap on a cell marked " + want[0] + " makes it " + want[1])
            }
            let before = fake.acts.length
            mouseClick(cells()[v.grid.findIndex(g => g >= 0)])
            compare(fake.acts.length, before, "a tap on a black cell sends nothing")
            const cs = cells()
            mousePress(cs[0]); mouseMove(cs[1]); mouseRelease(cs[1])
            compare(fake.acts.length, before, "a finger that slides to another cell marks nothing")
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
            show("fresh")
            verify(!button("Undo").enabled, "Undo is grey before the first move")
            show("end")
            tryVerify(() => endCard() !== null, 20000, "the end card comes")
            const card = endCard()
            compare(card.result, "win")
            compare(card.text.indexOf("Every white cell is lit."), 0)
            verify(!button("Hint").enabled, "no hint once solved")
            const n = fake.acts.length
            mouseClick(cells()[v.grid.findIndex(g => g < 0)])
            compare(fake.acts.length, n, "a solved board takes no tap")
        }
    }
}
