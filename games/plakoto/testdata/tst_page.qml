import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "../../../tools/qmltest/endcard.js" as EndCheck
import "views.js" as Views

// Plakoto lies whole on the page in every scene (testdata/views.js, written by TestQmlViews), upright and on its
// side: up to five men on each point and the number of a taller stack, a pinned man with its cross, the men that may move with
// their ring; a pinned mother that has not ended the game, with "mother pinned" by its side's name and its line whole; the board turns for black's player; a point is at least 110 px wide (the smallest board cell of the
// app, Go 13 by 13 on its side); the widest band of bare paper is under 15 % of the height in play. Then the taps:
// Roll, a man and its ring, bearing off on the tray; the New sheet's rows: your men and the level. Last a resigned
// game on two tablets from both seats: the card's words and the bar's, the card whole.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/plakoto/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "plakoto"
        // As shell/main.qml: a game on two tablets brings the room's link, and the bar grows by the line of names.
        property var together: view && view.link && view.link.together ? view.link : null
    }
    Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function board() { return find(page, o => o.spotAt !== undefined) }
    function men() { return all(board(), o => o.pinned !== undefined && o.marked !== undefined, []) }
    function rings() { return all(board(), o => o.total !== undefined && o.pt !== undefined && o.under === undefined, []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, Qt.rect(0, 0, o.width, o.height)) // also for the board turned half round
        return p.x >= -0.5 && p.y >= -0.5 && p.x + p.width <= root.width + 0.5 && p.y + p.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The widest band across the page, under the bar, where no board, line, die, word or button lies.
    function band() {
        const inked = all(page, o => o.spotAt !== undefined || o.toMove !== undefined
            || o.strong !== undefined && o.clicked !== undefined
            || o.value !== undefined && o.size !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, [])
        const spans = inked.map(o => { const p = o.mapToItem(root, Qt.rect(0, 0, o.width, o.height)); return [p.y, p.y + p.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Plakoto" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }
    // The centre of point b (1..24) on the board, in the board's own coordinates.
    function spot(b) {
        const bd = board()
        return { x: bd.colX(bd.col(b)) + bd.c / 2, y: bd.low(b) ? bd.height - bd.edge - bd.c / 2 : bd.edge + bd.c / 2 }
    }

    TestCase {
        name: "PlakotoPage"
        when: windowShown

        function shoot(name) {
            wait(fake.view && fake.view.over ? 900 : 450) // the end card waits up to 0.7 s for the helper's reading
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) {
            const v = JSON.parse(JSON.stringify(Views.views[name]))
            if (v.duo) // the link the room's side adds: Anna (the first side) and Ben at a table of two tablets; each seat names the other
                v.link = { state: "play", text: "", note: "", pending: false, trying: false, together: true, over: false,
                    with: v.duo.side === 0 ? "Ben" : "Anna", code: "", address: "", hint: "", seat: v.duo.side, names: ["Anna", "Ben"], signs: [0, 1], wins: [0, 0] }
            fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
        }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["start", "rolled", "pinned", "bearoff", "over", "waits", "black", "duo"]) {
                    show(name)
                    const v = fake.view, side = land ? "on its side" : "upright", at = name + ", " + side
                    const bd = board()
                    verify(bd !== null && onPage(bd), at + ": the board lies on the page")
                    verify(bd.c >= 110, at + ": a point is " + bd.c + " px wide")
                    const ms = men()
                    compare(ms.length, v.points.reduce((n, p) => n + Math.min(5, p.n + (p.pin >= 0 ? 1 : 0)), 0), at + ": up to five men on a point")
                    const counts = all(bd, o => o.font !== undefined && o.text !== undefined && /^[0-9]+$/.test(String(o.text)), []).map(o => Number(o.text)).sort((a, b) => a - b)
                    compare(JSON.stringify(counts), JSON.stringify(v.points.filter(p => p.n + (p.pin >= 0 ? 1 : 0) > 5).map(p => p.n).sort((a, b) => a - b)), at + ": a taller stack shows its number")
                    compare(v.points.reduce((n, p) => n + p.n + (p.pin >= 0 ? 1 : 0), 0) + v.sides[0].off + v.sides[1].off, 30, at + ": fifteen men a side")
                    for (const m of ms) verify(onPage(m), at + ": each man lies on the page")
                    compare(ms.filter(m => m.pinned).length, v.points.filter(p => p.pin >= 0).length, at + ": a cross on each pinned man")
                    const mine = !v.over && (v.duo ? v.duo.mine : v.moves.length > 0)
                    const froms = mine ? new Set(v.moves.map(m => m[0])) : new Set()
                    compare(ms.filter(m => m.marked).length, froms.size, at + ": a ring on the outer man of each point that may move")
                    const flip = v.duo ? v.duo.side === 1 : v.mode === "tablet" && v.human === "b"
                    compare(bd.rotation, flip ? 180 : 0, at + ": black's player sees the board from black's side")
                    const dice = all(page, o => o.value !== undefined && o.size !== undefined && o.pinned === undefined, [])
                    compare(dice.length, v.faces.length, at + ": the dice of the turn")
                    compare(dice.filter(d => d.opacity < 1).length, v.used.filter(u => u).length, at + ": used dice are pale")
                    const roll = button("Roll")
                    compare(roll !== null, v.roll && !v.over && (!v.duo || v.duo.mine), at + ": Roll only when the player rolls")
                    if (roll) verify(onPage(roll) && roll.height >= Theme.touch * fake.u, at + ": Roll lies on the page, a finger high")
                    const btns = all(page, o => o.strong !== undefined && o.clicked !== undefined, [])
                    verify(btns.length >= 3, at + ": the buttons are found")
                    for (const b of btns) // every button, also under the line of names on two tablets
                        verify(onPage(b), at + ": " + b.text + " lies on the page")
                    console.log("plakoto " + at + ": point " + bd.c + " px (" + (bd.c / 229 * 25.4).toFixed(1) + " mm), man "
                        + bd.d + " px; widest bare band " + band() + " px of " + root.height + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                    if (!v.over)
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                    // A pinned mother that waits: "mother pinned" by its side's name, the line whole in the status.
                    const infos = all(page, o => o.font !== undefined && o.text !== undefined && /pips/.test(String(o.text)), [])
                    compare(infos.filter(o => /mother pinned/.test(o.text)).length, v.sides.filter(s => s.motherPinned).length, at + ": the sign of a pinned mother")
                    for (const o of infos) verify(onPage(o) && o.contentWidth <= o.width + 0.5, at + ": the line " + o.text + " lies whole on the page")
                    if (v.waits) {
                        const st = all(page, o => o.truncated !== undefined && String(o.text).indexOf(v.waits) === 0, [])
                        verify(st.length === 1, at + ": the line of the waiting mother shows")
                        verify(!st[0].truncated && onPage(st[0]), at + ": the line of the waiting mother shows whole")
                    }
                    if (v.over) {
                        const end = page.children.filter(o => o.winWord !== undefined)[0]
                        compare(end.result, "win", at + ": the end card")
                        compare(end.winWord, "Black wins", at + ": the end card names the winner")
                    }
                    shoot("plakoto-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        // While a mother waits, the upright bar gives the turn's news its place until the next roll: a lost turn
        // is told. On its side the bar holds both.
        function test_waitingMotherNews() {
            const news = "White rolled 5 and 1: no move. Now Black."
            const lines = t => all(page, o => o.truncated !== undefined && o.visible && String(o.text).indexOf(t) >= 0, [])
            for (const land of [false, true]) {
                turn(land)
                const at = land ? "on its side" : "upright"
                show("waits")
                const waits = fake.view.waits
                compare(lines(waits).length, 1, at + ": the line of the waiting mother shows while a side moves")
                const v = JSON.parse(JSON.stringify(Views.views["waits"]))
                v.status = news; v.faces = []; v.used = []; v.moves = []; v.roll = true; v.turn = 1; v.prompt = "Black: tap Roll."
                fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
                const st = lines(news)
                compare(st.length, 1, at + ": the turn without a move is told")
                verify(!st[0].truncated && onPage(st[0]), at + ": the news shows whole")
                compare(lines(waits).length, land ? 1 : 0, at + ": the line of the waiting mother " + (land ? "stays" : "gives way"))
            }
            turn(false)
        }

        function test_taps() {
            turn(false)
            show("start")
            button("Roll").clicked()
            compare(lastAct(), { roll: true })
            show("rolled")
            const a = spot(24)
            mouseClick(board(), a.x, a.y)
            compare(page.sel, 24, "a tap on a ringed man chooses it")
            compare(rings().length, 2, "two rings: where the man may go")
            const b = spot(18)
            mouseClick(board(), b.x, b.y)
            compare(lastAct(), { move: [24, 18] })
            compare(page.sel, -1)
            const c = spot(5)
            mouseClick(board(), c.x, c.y)
            compare(page.sel, -1, "a tap on an empty point chooses nothing")
            show("bearoff")
            const d = spot(22)
            mouseClick(board(), d.x, d.y)
            compare(page.sel, 22)
            const tray = all(board(), o => o.target !== undefined && o.last !== undefined && o.target, [])
            compare(tray.length, 1, "the tray of the side to move is framed")
            const bd = board()
            mouseClick(bd, bd.trayX + 20, bd.edge + 40)
            compare(lastAct(), { move: [22, 0] })
            show("duo")
            const before = fake.acts.length
            const e = spot(24)
            mouseClick(board(), e.x, e.y)
            compare(fake.acts.length, before, "the other seat's turn: no tap moves")
        }

        // The New sheet against the tablet: your men and the level go into the new game's options.
        function test_newSheet() {
            turn(false)
            show("start")
            button("New game").clicked()
            wait(0); waitForPolish(root.Window.window, 20000)
            const men = find(page, o => o.title === "Your men" && o.options !== undefined)
            const level = find(page, o => o.title !== undefined && String(o.title).indexOf("Level of the tablet") === 0 && o.options !== undefined)
            verify(men !== null && level !== null, "the rows Your men and Level")
            compare(level.options.length, 3, "three levels")
            const black = find(men, o => o.text === "Black" && o.clicked !== undefined)
            black.clicked()
            const three = find(level, o => String(o.text).indexOf("3") === 0 && o.clicked !== undefined)
            three.clicked()
            button("Start").clicked()
            compare(fake.lastNew, { mode: "tablet", side: "b", level: 3 })
            button("New game").clicked()
            wait(0); waitForPolish(root.Window.window, 20000)
            find(find(page, o => o.title === "Your men" && o.options !== undefined), o => o.text === "Random" && o.clicked !== undefined).clicked()
            const one = find(find(page, o => o.options !== undefined && String(o.title).indexOf("Level") === 0), o => String(o.text).indexOf("1") === 0 && o.clicked !== undefined)
            one.clicked()
            button("Start").clicked()
            compare(fake.lastNew, { mode: "tablet", side: "random", level: 1 })
        }

        // A resigned game on two tablets (review of T2, note 5): Anna (white) resigned on her turn. Both seats, upright
        // and on its side: the result word and the card's sentence word for word, from shell/DuoEnd.qml ("Anna
        // resigned." on Ben's tablet, "You resigned." on Anna's), the same in the bar; the card whole on the
        // page, below the bar, over the board on its side, nothing in it overlapping (tools/qmltest/endcard.js).
        function test_resign_card() {
            const want = { resignWon: ["You win", "Anna resigned.", "You win. Anna resigned."],
                           resignLost: ["Ben wins", "You resigned.", "Ben wins. You resigned."] }
            for (const name of ["resignWon", "resignLost"]) {
                for (const land of [false, true]) {
                    const tag = name + (land ? ", on its side" : ", upright")
                    turn(land); show(name)
                    const de = page.children.filter(o => o.resigned !== undefined)[0]
                    // the card waits 0.7 s for the helper's reading of the end (shell/EndCard.qml); 20 s is a guard
                    tryVerify(() => de.visible, 20000, tag + ": the card comes")
                    waitForPolish(root.Window.window, 20000) // and its box is laid out (no item waits for its layout)
                    verify(de && de.resigned, tag + ": the page tells the card that a player resigned")
                    compare(de.shown === "win" ? de.winWord : de.lossWord, want[name][0], tag + ": the result word")
                    compare(de.text, want[name][1], tag + ": the card says why")
                    const lines = EndCheck.lines(de)
                    verify(lines.indexOf(want[name][0]) >= 0 && lines.indexOf(want[name][1]) >= 0,
                        tag + ": the card shows both: " + JSON.stringify(lines))
                    compare(page.statusText, want[name][2], tag + ": the bar says why")
                    const bar = find(page, o => o.title === "Plakoto" && o.status !== undefined)
                    // Upright the page has its bar; on its side the title stands in the side panel and no bar shows.
                    verify(land ? !bar : (bar && bar.height > 0), tag + ": the bar is found upright, and only there")
                    const top = bar ? bar.mapToItem(root, 0, bar.height).y : 0
                    verify(land || top > 0, tag + ": the bar has a lower edge")
                    compare(EndCheck.problems(root, de, top, land).join("; "), "", tag + ": the card lies whole, nothing overlapping")
                    console.log("plakoto " + tag + ": card " + JSON.stringify(lines) + ", bar \"" + page.statusText + "\"")
                    shoot("plakoto-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        // From each scene straight to each other, and to no view: the page warns of nothing (review AT, N7, the
        // same check as Losing chess: page.v is null for a moment when a game on two tablets gives way to one on
        // one tablet). Any warning of the page or a read of something absent fails the test.
        function test_no_warning() {
            failOnWarning(/Page\.qml|TypeError|ReferenceError/)
            const scenes = ["start", "rolled", "pinned", "bearoff", "over", "waits", "black", "duo", "resignWon", "resignLost"]
            for (const land of [false, true]) {
                turn(land)
                for (const from of scenes) {
                    for (const to of scenes.concat([""])) {
                        show(from); wait(0); waitForPolish(root.Window.window, 20000)
                        if (to === "") { fake.view = null; wait(0); waitForPolish(root.Window.window, 20000) } else { show(to); wait(0); waitForPolish(root.Window.window, 20000) }
                    }
                }
            }
            show("start")
            turn(false)
        }
    }
}
