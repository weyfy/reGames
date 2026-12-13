import QtQuick
import QtTest
import "../../shell"
import "../../games/ghost" as Game
import "views_ghost.js" as Views

// The Ghost page over the views of views_ghost.js (written by TestQmlViews, games/ghost/views_test.go): "fresh",
// "play" (the row TAB, rounds lost before), "doubted" (you must show a word), "waiting" (you doubted the tablet),
// "two" (two people, German), "end" (you win) and "loss" (the tablet wins). Each scene, upright and on its side:
// one tile a letter of the row, the letters of GHOST (GEIST) each side has lost, every key on the page and a
// finger large, the end card only at the end, the widest band of bare paper under 15 % of the height. Then the
// taps: a key puts its letter in a dashed tile, another key replaces it, Enter adds it; Enter without a letter
// and a key out of turn are refused at once with their reason; Doubt; doubted, the answer is typed from the row,
// shows large, and a word under 4 letters is refused; "I have none"; the round card's OK; the end card's words.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_ghost.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "ghost" }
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
    function tiles() { return all(page, o => o.next !== undefined && o.border !== undefined, []) }
    function lost() { return all(page, o => o.got !== undefined && o.border !== undefined, []) }
    function keys() { return all(page, o => o.ch !== undefined && o.chosen !== undefined, []) }
    function keyOf(c) { return find(page, o => o.ch === c && o.chosen !== undefined) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function label(text) { return find(page, o => o.text === String(text) && o.font !== undefined && o.contentHeight !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    function roundCard() { return find(page, o => o.radius !== undefined && o.got === undefined && find(o, b => b.text === "OK" && b.strong !== undefined) !== null) }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    function band() {
        const inked = keys().concat(tiles(), lost(), all(page, o => o.slot === true, []), all(page, o => o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, []))
        const spans = inked.map(o => { const p = o.mapToItem(root, 0, 0); return [p.y, p.y + o.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Ghost" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }

    TestCase {
        name: "GhostPage"
        when: windowShown

        function shoot(name) {
            wait(0); waitForPolish(root.Window.window, 20000)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); fake.noticeText = ""; wait(0); waitForPolish(root.Window.window, 20000) }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["fresh", "play", "doubted", "waiting", "two", "end", "loss"]) {
                    page.seenRound = 0
                    show(name)
                    const v = fake.view, at = "ghost " + name + ", " + (land ? "on its side" : "upright")
                    const ts = tiles().filter(t => !t.next)
                    compare(ts.length, [...v.row].length, at + ": one tile a letter of the row")
                    ts.forEach((t, i) => {
                        verify(onPage(t), at + ": tile " + i + " lies on the page")
                        verify(find(t, o => o.text === [...v.row][i].toUpperCase()) !== null, at + ": tile " + i + " shows its letter")
                    })
                    const ls = lost()
                    compare(ls.length, 10, at + ": five places a side")
                    compare(ls.filter(t => t.got).length, v.marks[0] + v.marks[1], at + ": the lost letters have their frame")
                    ls.forEach(t => verify(onPage(t), at + ": a place of " + v.ghost + " lies on the page"))
                    const ks = keys()
                    compare(ks.length, v.lang === "de" ? 30 : 26, at + ": every key once")
                    compare(cutButtons(), [], at + ": every button word whole")
                    ks.forEach(k => verify(onPage(k) && k.height >= Theme.touch && k.width + page.gap >= 0.95 * Theme.touch, at + ": key " + k.ch + " on the page, a finger large with its touch margin"))
                    const b = v.doubt ? "I have none" : "Doubt the row"
                    verify(button(b) !== null && onPage(button(b)) && button(b).height >= Theme.touch, at + ": " + b + " on the page, a finger high")
                    const over = name === "end" || name === "loss"
                    if (over) tryVerify(() => endCard() !== null, 20000, at + ": the end card comes")
                    const card = endCard()
                    compare(card !== null ? card.result : "", name === "end" ? "win" : name === "loss" ? "loss" : "", at + ": the end card only at the end")
                    compare(roundCard() !== null, !!v.last && !over, at + ": the round card after a round")
                    if (roundCard() !== null) {
                        verify(onPage(roundCard()), at + ": the round card lies on the page")
                        if (name === "play") shoot("ghost-round" + (land ? "-side" : ""))
                        mouseClick(button("OK"))
                        verify(roundCard() === null, at + ": OK lays the round card away")
                    }
                    if (!over) {
                        if (band() >= 0.15 * root.height) shoot("ghost-" + name + (land ? "-side" : "") + "-band")
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                        if (name === "play") console.log(at + ": tile " + ts[0].width + " px (" + (ts[0].width / 229 * 25.4).toFixed(1) + " mm), key "
                            + ks[0].width + " by " + ks[0].height + " px; widest bare band " + band() + " px of " + root.height
                            + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                    }
                    if (name === "doubted") verify(label("Doubted: show a word that begins with TABQ.") !== null, at + ": the doubt says what to show")
                    if (name === "waiting") verify(label("The tablet must show a word that begins with TA.") !== null, at + ": the doubt says who shows")
                    if (name === "play") {
                        mouseClick(keyOf("l"))
                        shoot("ghost-pending" + (land ? "-side" : ""))
                    }
                    if (name === "doubted") {
                        for (const c of ["u", "e"]) mouseClick(keyOf(c))
                        verify(label("TABQUE") !== null && label("TABQUE").font.pixelSize >= 100, at + ": the answer shows large")
                    }
                    shoot("ghost-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        function test_taps() {
            turn(false)
            show("play")
            page.seenRound = fake.view.round
            const n = fake.acts.length
            keyClick(Qt.Key_Return)
            compare(fake.noticeText, "Tap a letter first, then Enter.", "Enter without a letter says why")
            compare(fake.acts.length, n)
            verify(!button("Enter").enabled, "Enter is grey without a letter")
            mouseClick(keyOf("l"))
            compare(page.pending, "l")
            const dashed = tiles().filter(t => t.next)
            compare(dashed.length, 1, "the letter waits in a dashed tile")
            verify(find(dashed[0], o => o.text === "L") !== null, "the dashed tile shows the letter")
            verify(keyOf("l").chosen, "its key stays black")
            mouseClick(keyOf("e"))
            compare(page.pending, "e", "another key replaces the letter")
            compare(fake.acts.length, n, "a key alone sends nothing")
            button("Delete").clicked()
            compare(page.pending, "", "Delete takes the letter back")
            keyClick(Qt.Key_E)
            compare(page.pending, "e", "a keyboard cover types too")
            button("Enter").clicked()
            compare(lastAct(), { letter: "e" }, "Enter adds the letter")
            button("Doubt the row").clicked()
            compare(lastAct(), { doubt: true }, "Doubt the row")
            // Doubted: the answer begins with the row.
            show("doubted")
            page.seenRound = fake.view.round
            compare(page.typed, "tabq", "the answer begins with the row")
            verify(button("Doubt the row") === null, "no doubt while doubted")
            mouseClick(keyOf("u")); mouseClick(keyOf("e"))
            button("Enter").clicked()
            compare(lastAct(), { word: "tabque" }, "Enter shows the word")
            for (let i = 0; i < 4; i++) button("Delete").clicked()
            compare(page.typed, "ta")
            const m = fake.acts.length
            keyClick(Qt.Key_Return)
            compare(fake.noticeText, "The word needs at least 4 letters.", "a short answer is refused at once with its reason")
            compare(fake.acts.length, m)
            button("I have none").clicked()
            compare(lastAct(), { none: true }, "I have none gives the round away")
            // Waiting for the tablet's word: a key says why and does nothing.
            show("waiting")
            page.seenRound = fake.view.round
            const k = fake.acts.length
            mouseClick(keyOf("a"))
            compare(fake.noticeText, "Wait: the tablet is thinking.", "a key out of turn says why")
            compare(fake.acts.length, k)
            verify(!button("I have none").enabled, "the doubter has no I have none")
            // Two people: the second types at the same tablet.
            show("two")
            page.seenRound = fake.view.round
            mouseClick(keyOf("ß"))
            verify(find(tiles().filter(t => t.next)[0], o => o.text === "ß") !== null, "ß stays ß")
            button("Enter").clicked()
            compare(lastAct(), { letter: "ß" })
            // The end cards.
            show("end")
            tryVerify(() => endCard() !== null, 20000)
            compare(endCard().result, "win")
            compare(endCard().text, "DOGS is a word: the tablet completed it. Letter T goes to the tablet. With all five letters, the tablet lost the game.")
            show("loss")
            tryVerify(() => endCard() !== null, 20000)
            compare(endCard().result, "loss")
            compare(endCard().text, "CATS is a word: you completed it. Letter T goes to you. With all five letters, you lost the game.")
        }
    }
}
