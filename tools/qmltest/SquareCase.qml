import QtQuick
import QtTest
import "../../shell"

// The page test of a number square (shell/NumberSquare.qml), shared by tst_cages.qml, tst_skyline.qml and
// tst_greater.qml. The views come from the Go game (views_<id>.js, written by its TestQmlViews): "fresh" (the
// smallest size), "play" (the largest: right numbers, one wrong after Check, notes in two cells), "hint" and
// "end"; Skyline and Greater than also "broken" (a clue drawn as broken). Each scene, upright and on its side: every
// cell drawn once with its number, on the page; the crossed-out cells are the wrong ones; the notes show in
// their cells; the end card only at the end. At the largest size a cell is at least as large as the 9 by 9
// sudoku cell (173 px upright, 160 px on its side; logged in mm at 229 dpi), and the widest band of bare paper
// is under 15 % of the height. Then the taps: a cell and a number, a tap in the gap between two cells (the
// nearer cell), a note, Erase on notes, a given cell that takes nothing, Undo, "Show wrong entries" off with
// Check, Hint with the selected cell, the hint's cell chosen, the end card's words.
// With GAMESPAPER_QMLTEST_SHOTS set (tools/qml-test.sh), each scene is saved as a picture.
TestCase {
    id: tc
    property Item root
    property Item page
    property QtObject fake
    property var views
    property string game
    property string endText
    when: windowShown

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function cells() { return all(page, o => o.marks !== undefined && o.at !== undefined && o.given !== undefined, []) }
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
        for (const b of all(page, o => o.title !== undefined && o.status !== undefined && o.app !== undefined && o.y === 0, []))
            top = Math.max(top, b.mapToItem(root, 0, 0).y + b.height)
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }
    function shoot(name) {
        wait(450) // after the 300 ms of black a changed cell shows (Clean)
        try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
    }
    function turn(land) {
        fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
    }
    // "broken" (Skyline, Greater than): the play scene with its first clue drawn as broken.
    function show(name) {
        const v = JSON.parse(JSON.stringify(views[name === "broken" ? "play" : name]))
        if (name === "broken") v.bad = [(v.edges || v.signs).findIndex(x => x !== 0)]
        fake.view = v
        wait(0); waitForPolish(root.Window.window, 20000)
    }
    function names() { return ["fresh", "play", "hint", "end"].concat(views.play.bad !== undefined ? ["broken"] : []) }
    function empty(v, i) { return v.givens[i] === 0 && v.cells[i] === 0 }

    function test_scenes() {
        for (const land of [false, true]) {
            turn(land)
            for (const name of names()) {
                show(name)
                const v = fake.view, side = land ? "on its side" : "upright", at = game + " " + name + ", " + side
                const cs = cells()
                compare(cs.length, v.size * v.size, at + ": every cell drawn once")
                for (const c of cs) verify(onPage(c), at + ": cell " + c.at + " lies on the page")
                for (const c of cs) compare(c.k, v.givens[c.at] || v.cells[c.at], at + ": cell " + c.at + " shows its number")
                compare(cs.filter(c => c.wrong).length, (Prefs.markWrong ? v.off : v.wrong).length, at + ": the crossed-out cells are the wrong ones")
                compare(cs.filter(c => c.marks !== 0).length, v.notes.filter((x, i) => x !== 0 && empty(v, i)).length,
                    at + ": the notes show in their cells")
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
                if (name === "broken")
                    verify(find(page, o => o.bad === true && (o.want !== undefined || o.sign !== undefined)) !== null, at + ": the broken clue is drawn so")
                if (name === "play" || name === "hint")
                    verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                for (const k of ["Notes", "Erase", "Undo", "Hint"])
                    verify(button(k) !== null && onPage(button(k)) && button(k).height >= Theme.touch, at + ": " + k + " on the page, a finger high")
                for (let k = 1; k <= v.size; k++)
                    verify(button(k) !== null && onPage(button(k)), at + ": the key " + k)
                shoot(game + "-" + name + (land ? "-side" : ""))
            }
        }
        turn(false)
    }

    function test_taps() {
        turn(false)
        show("fresh")
        page.notes = false
        let v = fake.view
        const i = v.givens.findIndex((g, j) => empty(v, j))
        mouseClick(cells()[i])
        compare(page.sel, i, "a tap chooses the cell")
        button(2).clicked()
        compare(lastAct(), { set: { I: i, N: 2 } }, "a key writes its number")
        // The gap between two cells of a row (signs stand in it): its left half belongs to the left cell, its
        // right half to the next. A page without gaps: a tap just either side of the line between two cells.
        const a = cells()[0], gap = page.gapPx
        const left = gap >= 4 ? a.width + gap * 0.25 : a.width - 2
        const right = gap >= 4 ? a.width + gap * 0.75 : a.width + 2
        mouseClick(a, left, a.height / 2)
        compare(page.sel, 0, "a tap in the left half of a gap chooses the cell on the left")
        mouseClick(a, right, a.height / 2)
        compare(page.sel, 1, "a tap in the right half of a gap chooses the cell on the right")
        mouseClick(a, a.width / 2, gap >= 4 ? a.height + gap * 0.75 : a.height + 2)
        compare(page.sel, v.size, "a tap in the lower half of a gap chooses the cell below")
        mouseClick(cells()[i])
        compare(page.sel, i)
        button("Notes").clicked()
        verify(page.notes, "Notes is on")
        button(3).clicked()
        compare(lastAct(), { note: { I: i, N: 3 } }, "with Notes on a key writes a note")
        button("Notes").clicked()
        verify(!page.notes)
        const before = fake.acts.length
        button("Erase").clicked()
        compare(fake.acts.length, before, "Erase in an empty cell sends nothing")
        const gi = v.givens.findIndex(g => g !== 0)
        mouseClick(cells()[gi])
        compare(page.sel, gi)
        button(1).clicked()
        compare(fake.acts.length, before, "a given cell takes no number")
        verify(!button("Undo").enabled, "Undo is grey before the first move")
        show("play")
        verify(button("Undo").enabled)
        button("Undo").clicked()
        compare(lastAct(), { undo: true })
        // Erase on a cell with notes only: the page asks to clear them.
        v = fake.view
        const ni = v.notes.findIndex((m, j) => m !== 0 && v.cells[j] === 0)
        verify(ni >= 0, "the play scene has notes")
        mouseClick(cells()[ni])
        button("Erase").clicked()
        compare(lastAct(), { set: { I: ni, N: 0 } }, "Erase clears the notes of a cell")
        // "Show wrong entries" off: Check is there and the crossing waits for it.
        verify(button("Check") === null, "no Check while wrong entries show at once")
        Prefs.markWrong = false
        verify(button("Check") !== null && onPage(button("Check")), "Check with the setting off")
        compare(cells().filter(c => c.wrong).length, fake.view.wrong.length, "with the setting off only the checked cells are crossed out")
        button("Check").clicked()
        compare(lastAct(), { check: true })
        Prefs.markWrong = true
        button("Hint").clicked()
        compare(lastAct(), { hint: true, at: ni }, "Hint names the selected cell")
        show("hint")
        compare(page.sel, fake.view.hint, "the hint's cell is chosen")
        show("end")
        tryVerify(() => endCard() !== null, 20000, "the end card comes")
        const card = endCard()
        compare(card.result, "win")
        compare(card.text.indexOf(endText), 0, "the end card says " + endText)
        verify(card.text.indexOf("No mistake.") > 0)
        verify(!button("Hint").enabled, "no hint once solved")
    }
}
