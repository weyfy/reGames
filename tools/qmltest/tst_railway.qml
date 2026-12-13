import QtQuick
import QtTest
import "../../shell"
import "../../games/railway" as Game
import "views_railway.js" as Views

// The Railway page over the views of views_railway.js (written by TestQmlViews, games/railway/views_test.go):
// "fresh" (the smallest size), "play" (the largest: line, crosses, one wrong piece after Check), "hint" and
// "end". Each scene, upright and on its side: every piece of line drawn once with its mark (line, cross, open),
// on the page; the slashed pieces are the wrong ones; the hint frames its piece; a number for every row and column, grey once met, and the gates A and B; the end card only at the
// end. At the largest size a cell is at least as large as the 9 by 9 sudoku cell (173 px upright, 160 px on its
// side), the hit area across a piece is at least 7 mm (63 px at 229 dpi; both logged in mm) and the widest band of
// bare paper is under 15 % of the height. Then the entry: a tap on a piece, also off its middle within the hit
// area; a tap on a point or in a cell middle does nothing; a drag sets every piece it passes; a drag that starts
// on line and goes on over line takes those pieces away; Undo, Check, Hint; a clue that can no longer be met is
// framed only with "Show wrong entries" on; the end card's words; a solved board takes no tap.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_railway.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; property string inkMethod: ""; gameId: "railway" }
    Game.Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function board() { return find(page, o => o.pieceAt !== undefined && o.passed !== undefined) }
    function pieces() { return all(board(), o => o.m !== undefined && o.fixed !== undefined && o.drag !== undefined, []) }
    function clues() { return all(page, o => o.row !== undefined && o.met !== undefined && o.bad !== undefined, []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The widest band across the page, under the bar, where no piece, clue, word or button lies.
    function band() {
        const inked = pieces().concat(clues()).concat(all(page, o => o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, []))
        const spans = inked.map(o => { const p = o.mapToItem(root, 0, 0); return [p.y, p.y + o.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Railway" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }

    TestCase {
        name: "RailwayPage"
        when: windowShown

        function shoot(name) {
            wait(450) // after the 300 ms of black a changed piece shows (Clean)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000) }
        function showView(v) { fake.view = JSON.parse(JSON.stringify(v)); wait(0); waitForPolish(root.Window.window, 20000) }
        // A piece's line, cross, slash and frame.
        function lineOn(p) { return p.children[0].visible }
        function crossOn(p) { return p.children[1].visible }
        function slashOn(p) { return p.children[2].visible }
        function frameOn(p) { return p.children[3].visible }
        // The middle of piece e, of point (c, r), in the board's pixels.
        function mid(e) { const b = board(), m = b.mid(e); return [m[0] * b.cell, m[1] * b.cell] }
        function at(c, r) { const b = board(); return [c * b.cell, r * b.cell] }
        function tap(xy) { mouseClick(board(), xy[0], xy[1]) }
        // A drag over the spots, in steps of a fifth of a cell.
        function drag(spots) {
            const b = board()
            mousePress(b, spots[0][0], spots[0][1])
            compare(fake.inkMethod, b.active ? "Fast" : "", "the fast ink mode while the finger is down")
            for (let i = 1; i < spots.length; i++) {
                const a = spots[i - 1], z = spots[i]
                for (let k = 1; k <= 5; k++) mouseMove(b, a[0] + (z[0] - a[0]) * k / 5, a[1] + (z[1] - a[1]) * k / 5)
            }
            const z = spots[spots.length - 1]
            mouseRelease(b, z[0], z[1])
            compare(fake.inkMethod, "", "the usual ink mode once the finger is up")
        }
        // Three pieces across in a row, each open and not given, in view v: the first one's row and column.
        function threeOpen(v) {
            const b = board()
            for (let r = 0; r < b.rows; r++)
                for (let c = 0; c + 3 < b.cols; c++) {
                    const e = r * (b.cols - 1) + c
                    if ([e, e + 1, e + 2].every(k => v.marks[k] === 0 && v.given[k] === 0)) return [r, c, e]
                }
            return null
        }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["fresh", "play", "hint", "end"]) {
                    show(name)
                    const v = fake.view, side = land ? "on its side" : "upright", at = "railway " + name + ", " + side
                    const ps = pieces(), wrongs = Prefs.markWrong ? v.off : v.wrong
                    compare(ps.length, 2 * v.size * (v.size - 1), at + ": every piece drawn once")
                    ps.forEach((p, i) => {
                        verify(onPage(p.children[0]), at + ": piece " + i + " lies on the page")
                        compare(p.m, v.marks[i], at + ": piece " + i + " has its mark")
                        compare(lineOn(p), v.marks[i] === 1, at + ": piece " + i + " shows line only when it is line")
                        compare(crossOn(p), v.marks[i] === 2, at + ": piece " + i + " shows a cross only when it is crossed")
                        compare(slashOn(p), wrongs.indexOf(i) >= 0, at + ": piece " + i + " is slashed only when wrong")
                        compare(frameOn(p), v.hint === i, at + ": piece " + i + " is framed only as the hint")
                    })
                    const cl = clues()
                    compare(cl.length, 2 * v.size, at + ": a number for every row and column")
                    cl.forEach((o, i) => {
                        verify(onPage(o), at + ": number " + i + " lies on the page")
                        const t = find(o, x => x.font !== undefined)
                        compare(String(t.text), String(v.count[i]), at + ": number " + i + " shows its count")
                        compare(Qt.colorEqual(t.color, Theme.grey2), v.met.indexOf(i) >= 0, at + ": number " + i + " is grey only once met")
                    })
                    for (const g of ["A", "B"]) {
                        const l = find(page, o => o.font !== undefined && o.text === g)
                        verify(l !== null && onPage(l), at + ": gate " + g + " shows")
                    }
                    if (name === "end") tryVerify(() => endCard() !== null, 20000, at + ": the end card comes")
                    const card = endCard()
                    compare(card !== null && card.result === "win", name === "end", at + ": the end card only at the end")
                    if (name === "play") {
                        const w = page.cell, hit = Math.min(ps[0].width, ps[0].height)
                        verify(w >= (land ? 160 : 173), at + ": a cell of " + w + " px is smaller than sudoku's")
                        verify(hit >= 63, at + ": the hit area across a piece is " + hit + " px, under 7 mm")
                        console.log(at + ": " + v.size + " by " + v.size + ", cell " + w + " px, " + (w / 229 * 25.4).toFixed(1)
                            + " mm; hit area across a piece " + hit + " px, " + (hit / 229 * 25.4).toFixed(1)
                            + " mm; widest bare band " + band() + " px of " + root.height
                            + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                    }
                    if (name === "play" || name === "hint")
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                    for (const k of ["Undo", "Hint"])
                        verify(button(k) !== null && onPage(button(k)) && button(k).height >= Theme.touch, at + ": " + k + " on the page, a finger high")
                    shoot("railway-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        function test_taps() {
            for (const land of [false, true]) {
                turn(land)
                show("fresh")
                const v = fake.view, b = board(), side = land ? " (on its side)" : ""
                const t = threeOpen(v)
                verify(t !== null, "three open pieces in a row to play with")
                const [r, c, e] = t
                // A tap on a piece: the game turns it to line, cross or open.
                tap(mid(e))
                compare(lastAct(), { tap: e }, "a tap on the middle of a piece" + side)
                const m = mid(e)
                tap([m[0] + 0.1 * b.cell, m[1] + 0.2 * b.cell])
                compare(lastAct(), { tap: e }, "a tap off the middle, inside the hit area, takes the same piece" + side)
                // A tap on a point or in the middle between four pieces does nothing.
                let n = fake.acts.length
                tap(at(c + 1, r))
                tap([(c + 1.5) * b.cell, (Math.min(r, b.rows - 2) + 0.5) * b.cell])
                compare(fake.acts.length, n, "a tap on a point or between pieces does nothing" + side)
                // A drag from point to point sets every piece passed.
                drag([at(c, r), at(c + 3, r)])
                compare(lastAct(), { draw: [e, e + 1, e + 2] }, "a drag along three pieces draws them" + side)
                // With line there: a drag that starts on line and goes on over line takes it away.
                const w = JSON.parse(JSON.stringify(v))
                w.marks[e] = 1; w.marks[e + 1] = 1; w.marks[e + 2] = 1
                showView(w)
                drag([mid(e), mid(e + 1), mid(e + 2)])
                compare(lastAct(), { erase: [e, e + 1, e + 2] }, "a drag back over line takes it away" + side)
                // A drag that starts on line and goes on over open pieces draws, it takes nothing away.
                w.marks[e + 1] = 0; w.marks[e + 2] = 0
                showView(w)
                drag([mid(e), mid(e + 1), mid(e + 2)])
                compare(lastAct(), { draw: [e, e + 1, e + 2] }, "a drag from line over open pieces draws" + side)
                // A drag that starts on line and goes on over line: one act, it takes them away.
                w.marks[e] = 0; w.marks[e + 1] = 1; w.marks[e + 2] = 1
                showView(w)
                n = fake.acts.length
                drag([mid(e + 1), mid(e + 2)])
                compare(fake.acts.length, n + 1, "a drag over line starting on line sends one act" + side)
                compare(lastAct(), { erase: [e + 1, e + 2] })
                // A given piece takes no tap and no drag.
                const fixed = pieces().findIndex(p => p.fixed)
                verify(fixed >= 0, "a given piece to tap")
                n = fake.acts.length
                tap(mid(fixed))
                compare(fake.acts.length, n, "a tap on a given piece does nothing" + side)
            }
            turn(false)
            show("play")
            button("Undo").clicked()
            compare(lastAct(), { undo: true })
            // "Show wrong entries" off: Check is there and the slashes wait for it.
            verify(button("Check") === null, "no Check while wrong entries show at once")
            Prefs.markWrong = false
            verify(button("Check") !== null && onPage(button("Check")), "Check with the setting off")
            compare(pieces().filter(p => slashOn(p)).length, fake.view.wrong.length, "with the setting off only the checked pieces are slashed")
            button("Check").clicked()
            compare(lastAct(), { check: true })
            // A clue that can no longer be met: framed only with the setting on.
            const bv = JSON.parse(JSON.stringify(Views.views["play"]))
            bv.bad = [0]
            showView(bv)
            compare(clues().filter(o => o.bad).length, 0, "with the setting off no clue is framed")
            Prefs.markWrong = true
            compare(clues().filter(o => o.bad).length, 1, "with the setting on the clue that cannot be met is framed")
            button("Hint").clicked()
            compare(lastAct(), { hint: true })
            show("fresh")
            verify(!button("Undo").enabled, "Undo is grey before the first move")
            show("end")
            tryVerify(() => endCard() !== null, 20000, "the end card comes")
            const card = endCard()
            compare(card.result, "win")
            compare(card.text.indexOf("One track from A to B."), 0)
            verify(!button("Hint").enabled, "no hint once solved")
            const n = fake.acts.length
            tap(mid(0))
            drag([at(0, 0), at(2, 0)])
            compare(fake.acts.length, n, "a solved board takes no tap and no drag")
        }
    }
}
