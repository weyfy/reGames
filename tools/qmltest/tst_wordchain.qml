import QtQuick
import QtTest
import "../../shell"
import "../../games/wordchain" as Game
import "views_wordchain.js" as Views

// The Word chain page over the views of views_wordchain.js (written by TestQmlViews, games/wordchain/views_test.go):
// "play" (15 words against the tablet), "round" (the card of the round before), "two" (two people, German),
// "end" (you win) and "loss" (the tablet wins). Each scene, upright and on its side: the page of the chain lies
// on the page without scroll, newest at the bottom with its frame; every key lies on the page, a finger high; the
// end card only at the end and the round card only after a round; the widest band of bare paper is under 15 %.
// Then the typing: keys and a keyboard cover type, the word shows large before Enter, Enter sends it; a word under
// 3 letters and a key out of turn are refused at once with their reason and send nothing; a word the helper
// refuses stays typed; Older and Newer page through the chain; "I have none"; the round card's OK; the end card's words.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_wordchain.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "wordchain" }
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
    function rows() { return all(page, o => o.w !== undefined && o.newest !== undefined && o.filled, []) }
    function keys() { return all(page, o => o.ch !== undefined && o.down !== undefined, []) }
    function keyOf(c) { return find(page, o => o.ch === c && o.down !== undefined) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function label(text) { return find(page, o => o.text === String(text) && o.font !== undefined && o.contentHeight !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    function roundCard() { return find(page, o => o.color !== undefined && find(o, b => b.text === "OK" && b.strong !== undefined) !== null && o.radius !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The widest band across the page, under the bar, where no word, key or button lies.
    function band() {
        const inked = keys().concat(all(page, o => o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, []))
        const spans = inked.filter(o => !find(page, c => c.winWord !== undefined) || true)
            .map(o => { const p = o.mapToItem(root, 0, 0); return [p.y, p.y + o.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Word chain" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }

    TestCase {
        name: "WordchainPage"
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
                for (const name of ["play", "round", "two", "end", "loss"]) {
                    page.seenRound = 0
                    show(name)
                    const v = fake.view, at = "wordchain " + name + ", " + (land ? "on its side" : "upright")
                    const rs = rows()
                    verify(page.rows >= 3, at + ": at least 3 words to a page")
                    compare(rs.length, Math.min(v.chain.length, page.rows), at + ": one page of the chain")
                    rs.forEach(r => verify(onPage(r), at + ": word " + (r.i + 1) + " lies on the page"))
                    compare(rs.filter(r => r.newest).length, 1, at + ": the newest word is shown and framed")
                    compare(rs[rs.length - 1].w, v.chain[v.chain.length - 1], at + ": the newest word at the bottom")
                    verify(find(rs[rs.length - 1], o => o.font !== undefined && o.font.underline) !== null, at + ": the last letter underlined")
                    const ks = keys()
                    compare(ks.length, v.lang === "de" ? 30 : 26, at + ": every key once")
                    compare(cutButtons(), [], at + ": every button word whole")
                    ks.forEach(k => verify(onPage(k) && k.height >= Theme.touch && k.width + page.gap >= 0.95 * Theme.touch, at + ": key " + k.ch + " on the page, a finger large with its touch margin"))
                    for (const b of ["Enter", "Delete", "I have none", "Older", "Newer"])
                        verify(button(b) !== null && onPage(button(b)) && button(b).height >= Theme.touch, at + ": " + b + " on the page, a finger high")
                    const over = name === "end" || name === "loss"
                    if (over) tryVerify(() => endCard() !== null, 20000, at + ": the end card comes")
                    const card = endCard()
                    compare(card !== null ? card.result : "", name === "end" ? "win" : name === "loss" ? "loss" : "", at + ": the end card only at the end")
                    compare(roundCard() !== null, name === "round", at + ": the round card only after a round")
                    if (name === "round") {
                        verify(onPage(roundCard()), at + ": the round card lies on the page")
                        verify(find(roundCard(), o => String(o.text).indexOf("Words that would have fitted: ") >= 0) !== null, at + ": the round card names words that fitted")
                    }
                    if (!over) {
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                        if (name === "play") console.log(at + ": " + page.rows + " words to a page, key " + ks[0].width + " by " + ks[0].height
                            + " px (" + (ks[0].width / 229 * 25.4).toFixed(1) + " mm); widest bare band " + band() + " px of " + root.height
                            + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                    }
                    shoot("wordchain-" + name + (land ? "-side" : ""))
                    if (name === "play") {
                        for (const c of ["t", "i", "m", "e"]) mouseClick(keyOf(c))
                        verify(label("TIME") !== null && label("TIME").font.pixelSize >= 100, at + ": the typed word shows large")
                        shoot("wordchain-typed" + (land ? "-side" : ""))
                    }
                }
            }
            turn(false)
        }

        // On two tablets the view says mode "two" and the room's seat: the prompt speaks to this tablet's player
        // ("Your word"), and the other side carries the other person's name.
        function test_linked() {
            turn(false)
            page.seenRound = 0
            const v = JSON.parse(JSON.stringify(Views.views["play"]))
            v.mode = "two"; v.turn = 0
            v.link = { state: "play", together: true, with: "Ben", text: "", note: "", pending: false, trying: false }
            v.duo = { side: 0, mine: true }
            fake.view = v; fake.noticeText = ""; wait(0); waitForPolish(root.Window.window, 20000)
            const p = find(page, o => o.font !== undefined && String(o.text).indexOf("word begins with") >= 0)
            verify(p !== null, "the prompt shows")
            compare(String(p.text).indexOf("Your word begins with "), 0, "the prompt speaks to this tablet's player: " + p.text)
            compare(page.nameOf(1), "Ben", "the other side is the other person")
            fake.view = null; wait(0); waitForPolish(root.Window.window, 20000)
        }

        function test_typing() {
            turn(false)
            page.seenRound = 0
            show("play")
            const v = fake.view, n = fake.acts.length
            for (const c of [v.need, "o", "p"]) mouseClick(keyOf(c))
            const want = v.need + "op"
            verify(label(want.toUpperCase()) !== null, "the typed word shows in capitals")
            compare(fake.acts.length, n, "typing sends nothing")
            button("Delete").clicked()
            compare(page.typed, v.need + "o", "Delete takes the last letter back")
            verify(!button("Enter").enabled, "Enter is grey under 3 letters")
            keyClick(Qt.Key_Return)
            compare(fake.noticeText, "A word has at least 3 letters.", "a short word is refused at once with its reason")
            compare(fake.acts.length, n, "a short word sends nothing")
            keyClick(Qt.Key_P)
            compare(page.typed, want, "a keyboard cover types too")
            button("Enter").clicked()
            compare(lastAct(), { word: want }, "Enter sends the word")
            compare(page.typed, want, "a word the helper refuses stays typed, to be put right")
            // The app shows the refusal with the same view sent anew: the word stays typed.
            fake.view = JSON.parse(JSON.stringify(v)); wait(0); waitForPolish(root.Window.window, 20000)
            compare(page.typed, want, "the view sent anew after a refusal keeps the typed word")
            // The helper answers with a longer chain: the typed word goes.
            const w = JSON.parse(JSON.stringify(v)); w.chain = w.chain.concat(["power"]); w.need = "r"
            fake.view = w; wait(0); waitForPolish(root.Window.window, 20000)
            compare(page.typed, "", "a new word in the chain clears the typed one")
            // Older and Newer.
            show("play")
            verify(fake.view.chain.length > page.rows, "the play scene needs more than one page of words")
            verify(!button("Newer").enabled && button("Older").enabled, "on the newest page only Older")
            button("Older").clicked()
            verify(rows().every(r => r.i < fake.view.chain.length - 1), "Older shows older words")
            const older = page.back
            fake.view = JSON.parse(JSON.stringify(fake.view)); wait(0); waitForPolish(root.Window.window, 20000)
            compare(page.back, older, "the view sent anew keeps the older page")
            verify(button("Newer").enabled, "then Newer comes")
            while (button("Older").enabled) button("Older").clicked()
            compare(rows()[0].w, fake.view.chain[0], "the first page begins with the drawn word")
            verify(label("drawn") !== null, "the first word is marked as drawn")
            while (button("Newer").enabled) button("Newer").clicked()
            compare(rows()[rows().length - 1].w, fake.view.chain[fake.view.chain.length - 1], "back to the newest word")
            button("I have none").clicked()
            compare(lastAct(), { none: true }, "I have none gives the round away")
            // Out of turn: the keys answer with the reason and send nothing.
            const t = JSON.parse(JSON.stringify(Views.views.play)); t.turn = 1
            fake.view = t; wait(0); waitForPolish(root.Window.window, 20000)
            const m = fake.acts.length
            mouseClick(keyOf("a"))
            compare(fake.noticeText, "Wait: the tablet is thinking.", "a key out of turn says why")
            compare(page.typed, "", "and types nothing")
            verify(!button("I have none").enabled, "I have none is grey out of turn")
            compare(fake.acts.length, m)
            // The round card: OK lays it away.
            show("round")
            verify(roundCard() !== null, "the round card shows")
            mouseClick(button("OK"))
            verify(roundCard() === null, "OK lays the round card away")
            // Two people at one tablet: both type.
            show("two")
            mouseClick(keyOf(fake.view.need)); mouseClick(keyOf("e")); mouseClick(keyOf("u"))
            button("Enter").clicked()
            compare(lastAct(), { word: fake.view.need + "eu" }, "player 2 types at the same tablet")
            // The end cards.
            show("end")
            tryVerify(() => endCard() !== null, 20000)
            compare(endCard().result, "win")
            compare(endCard().text.indexOf("Rounds: You 3, Tablet"), 0, "the end card names the rounds")
            verify(endCard().text.indexOf("Words that would have fitted: ") > 0, "and the words that would have fitted")
            show("loss")
            tryVerify(() => endCard() !== null, 20000)
            compare(endCard().result, "loss")
            compare(endCard().lossWord, "The tablet wins")
            verify(/ You had no word after [A-Z]+\. /.test(endCard().text), "the loss card says why: " + endCard().text)
        }
    }
}
