import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "../../../tools/qmltest/endcard.js" as EndCheck
import "views.js" as Views

// Losing chess lies whole on the page in every scene (testdata/views.js, written by TestQmlViews), upright and on
// its side: every piece of the view is drawn on its square; the board turns for black's player; a square is at least
// 110 px (the smallest board cell of the app, Go 13 by 13 on its side); the widest band of bare paper is under 15 %
// of the height in play; the end card names the winner and, on its side, stands over the board. Then the taps: a
// compulsory capture, where only the capture is marked; a promotion to a king; the New sheet's rows: your pieces and
// the level. Last a resigned game on two tablets from both seats: the card's words and the bar's, the card whole.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/losingchess/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "losingchess"; property string inkMethod: ""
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
    function board() { return find(page, o => o.nameAt !== undefined) }
    function cells() { return all(board(), o => o.piece !== undefined && o.target !== undefined, []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, Qt.rect(0, 0, o.width, o.height))
        return p.x >= -0.5 && p.y >= -0.5 && p.x + p.width <= root.width + 0.5 && p.y + p.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The widest band across the page, under the bar, where no board, line, word or button lies.
    function band() {
        const inked = all(page, o => o.nameAt !== undefined || o.toMove !== undefined
            || o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, [])
        const spans = inked.map(o => { const p = o.mapToItem(root, Qt.rect(0, 0, o.width, o.height)); return [p.y, p.y + p.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Losing chess" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }
    // A tap on square name (e.g. "e4") of the board.
    function tapSquare(t, name) {
        const bd = board(), f = name.charCodeAt(0) - 97, r = Number(name[1]) - 1
        const c = bd.flipped ? 7 - f : f, row = bd.flipped ? r : 7 - r
        t.mouseClick(bd, c * bd.sq + bd.sq / 2, row * bd.sq + bd.sq / 2)
    }

    TestCase {
        name: "LosingChessPage"
        when: windowShown

        function shoot(name) {
            wait(fake.view && fake.view.result !== "" ? 900 : 450) // the end card waits up to 0.7 s for the helper's reading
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
                for (const name of ["start", "must", "promo", "over", "black", "duo"]) {
                    show(name)
                    const v = fake.view, side = land ? "on its side" : "upright", at = name + ", " + side
                    const bd = board()
                    verify(bd !== null && onPage(bd), at + ": the board lies on the page")
                    verify(bd.sq >= 110, at + ": a square is " + bd.sq + " px")
                    const cs = cells()
                    compare(cs.length, 64)
                    for (const c of cs) {
                        const want = v.board["abcdefgh".indexOf(c.name[0]) + 8 * (Number(c.name[1]) - 1)]
                        compare(c.piece, want, at + ": square " + c.name)
                    }
                    const flip = v.duo ? v.duo.side === 1 : v.mode === "tablet" && v.human === "b"
                    compare(bd.flipped, flip, at + ": black's player sees the board from black's side")
                    const corner = bd.mapToItem(root, Qt.rect(0, 0, bd.sq, bd.sq))
                    verify(corner.width >= 110, at + ": a square on the page")
                    console.log("losingchess " + at + ": square " + bd.sq + " px (" + (bd.sq / 229 * 25.4).toFixed(1) + " mm); widest bare band "
                        + band() + " px of " + root.height + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                    if (v.result === "")
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                    else {
                        const end = page.children.filter(o => o.winWord !== undefined)[0]
                        compare(end.result, "win", at + ": the end card")
                        compare(end.winWord, "Black wins", at + ": the end card names the winner")
                        compare(end.text, "Black wins: no pieces left.", at + ": and says why")
                        // On its side the card stands over the board, left of the side panel (review AB, L3: its left
                        // edge covered the side's status line and the move numbers).
                        const box = end.children.filter(o => o.radius !== undefined && o.border !== undefined && o.border.width > 0)[0]
                        const b = box.mapToItem(root, Qt.rect(0, 0, box.width, box.height))
                        const r = bd.mapToItem(root, Qt.rect(0, 0, bd.width, bd.height))
                        verify(onPage(box), at + ": the card lies on the page")
                        if (land) verify(b.x >= r.x - 0.5 && b.x + b.width <= r.x + r.width + 0.5, at + ": the card (x " + Math.round(b.x)
                            + " w " + Math.round(b.width) + ") stays over the board (x " + Math.round(r.x) + " w " + Math.round(r.width) + ")")
                    }
                    const btns = all(page, o => o.strong !== undefined && o.clicked !== undefined, [])
                    verify(btns.length >= 3, at + ": the buttons are found")
                    for (const b of btns) // every button, also under the line of names on two tablets
                        verify(onPage(b), at + ": " + b.text + " lies on the page")
                    shoot("losingchess-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        function test_taps() {
            turn(false)
            show("must")
            tapSquare(this, "g1")
            compare(board().sel, "", "a quiet move cannot start while a capture is due")
            tapSquare(this, "e4")
            compare(board().sel, "e4")
            compare(cells().filter(c => c.target).map(c => c.name), ["d5"], "only the capture is marked")
            tapSquare(this, "d5")
            compare(lastAct(), { move: "e4d5" })
            show("promo")
            tapSquare(this, "b7")
            tapSquare(this, "a8")
            compare(page.pending, "b7a8", "the piece is asked for")
            const king = find(page, o => o.source !== undefined && String(o.source).endsWith("pieces/wK.png") && o.width > 150)
            verify(king !== null, "a king is among the pieces")
            mouseClick(king)
            compare(lastAct(), { move: "b7a8k" })
            compare(page.pending, "")
            show("duo")
            tapSquare(this, "e7")
            tapSquare(this, "e5")
            compare(lastAct(), { move: "e7e5" }, "black's seat moves on its turn")
        }

        // The New sheet against the tablet: your pieces and the level go into the new game's options.
        function test_newSheet() {
            turn(false)
            show("start")
            button("New game").clicked()
            wait(0); waitForPolish(root.Window.window, 20000)
            const mine = find(page, o => o.title === "Your pieces" && o.options !== undefined)
            const level = find(page, o => o.options !== undefined && String(o.title).indexOf("Level of the tablet") === 0)
            verify(mine !== null && level !== null, "the rows Your pieces and Level")
            compare(level.options.length, 4, "four levels")
            find(mine, o => o.text === "Black" && o.clicked !== undefined).clicked()
            find(level, o => String(o.text).indexOf("4") === 0 && o.clicked !== undefined).clicked()
            button("Start").clicked()
            compare(fake.lastNew, { mode: "tablet", side: "b", level: 4 })
            button("New game").clicked()
            wait(0); waitForPolish(root.Window.window, 20000)
            find(find(page, o => o.title === "Your pieces" && o.options !== undefined), o => o.text === "Random" && o.clicked !== undefined).clicked()
            find(find(page, o => o.options !== undefined && String(o.title).indexOf("Level") === 0), o => String(o.text).indexOf("1") === 0 && o.clicked !== undefined).clicked()
            button("Start").clicked()
            compare(fake.lastNew, { mode: "tablet", side: "random", level: 1 })
        }

        // A resigned game on two tablets (review of T2, note 5): Ben (black) resigned on his turn. Both seats, upright
        // and on its side: the result word and the card's sentence word for word, from shell/DuoEnd.qml ("Ben
        // resigned." on Anna's tablet, "You resigned." on Ben's), the same in the bar; the card whole on the
        // page, below the bar, over the board on its side, nothing in it overlapping (tools/qmltest/endcard.js).
        function test_resign_card() {
            const want = { resignWon: ["You win", "Ben resigned.", "You win. Ben resigned."],
                           resignLost: ["Anna wins", "You resigned.", "Anna wins. You resigned."] }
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
                    const bar = find(page, o => o.title === "Losing chess" && o.status !== undefined)
                    // Upright the page has its bar; on its side the title stands in the side panel and no bar shows.
                    verify(land ? !bar : (bar && bar.height > 0), tag + ": the bar is found upright, and only there")
                    const top = bar ? bar.mapToItem(root, 0, bar.height).y : 0
                    verify(land || top > 0, tag + ": the bar has a lower edge")
                    compare(EndCheck.problems(root, de, top, land).join("; "), "", tag + ": the card lies whole, nothing overlapping")
                    console.log("losingchess " + tag + ": card " + JSON.stringify(lines) + ", bar \"" + page.statusText + "\"")
                    shoot("losingchess-" + name + (land ? "-side" : ""))
                }
            }
            show("duo")
            turn(false)
        }

        // From each scene straight to each other, and to no view: the page warns of nothing (review AT, N7: from a
        // finished game on two tablets to a game on one tablet, page.v is null for a moment, while the end card's
        // result still read page.v.mode). Any warning of the page or a read of something absent fails the test.
        function test_no_warning() {
            failOnWarning(/Page\.qml|TypeError|ReferenceError/)
            const scenes = ["start", "must", "promo", "over", "black", "duo", "resignWon", "resignLost"]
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
