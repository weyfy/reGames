import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "../../../tools/qmltest/layout.js" as Check

// Gin on both forms of the screen: every view (the first turn, a draw, a discard with a knock, gin, a lay-off,
// the count, the end) is whole and on the screen (tools/qmltest/layout.js), with no band of plain paper over
// 15 % of the height; the taps, the drag onto the pile,
// Knock, a lay-off and Next send the acts the helper reads; the sum line names who gets what.
// GAMESPAPER_QMLTEST_SHOTS=dir keeps the shots: gin-<form>-<view>.png.
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "gin" }
    Page { id: page; app: fake; anchors.fill: parent }

    function base() {
        return {
            phase: "play", mode: "tablet", level: 2, seat: 0, myTurn: true, status: "Take the open card, or pass.",
            result: "", again: false, theyAgain: false, score: [0, 0], goal: 100, step: "first",
            hand: ["AS", "2S", "3S", "7H", "7D", "7C", "4D", "9C", "JH", "KD"], theirCount: 10, stockCount: 31,
            shown: [], top: ["5C"], pileCount: 1, taken: [], stockOnly: false,
            melds: [[0, 1, 2], [3, 4, 5]], rest: 33, after: [],
            canTake: true, canPass: true, canDraw: false, canKnock: false, canGin: false,
            dealer: false, ready: false, theyReady: false, open: null, fits: [],
            points: [0, 0], won: [0, 0], totals: [0, 0], sheet: [], last: "", mine: "", games: 0
        }
    }
    function draw() {
        const v = base()
        v.step = "draw"; v.canPass = false; v.canDraw = true; v.top = ["QS"]; v.pileCount = 3; v.stockCount = 28
        v.last = "laid the queen of spades"; v.status = "Draw from the stock or the pile."
        v.sheet = [{ kind: "knock", who: "me", knock: "me", points: 12, rest: [3, 15] },
                   { kind: "void" },
                   { kind: "gin", who: "them", knock: "them", points: 41, rest: [16, 0] }]
        v.points = [12, 41]; v.won = [1, 1]
        return v
    }
    // After a draw from the pile: eleven cards, three melds, the taken six of diamonds marked; KD out leaves 2.
    function discard() {
        const v = base()
        v.step = "discard"; v.canTake = false; v.canPass = false; v.canKnock = true; v.top = ["9H"]; v.pileCount = 2
        v.hand = ["AS", "2S", "3S", "7H", "7D", "7C", "4D", "5D", "6D", "2C", "KD"]
        v.melds = [[0, 1, 2], [3, 4, 5], [6, 7, 8]]; v.rest = 12
        v.after = [14, 14, 14, 19, 19, 19, 27, 27, 27, 10, 2]
        v.taken = ["6D"]; v.status = "Lay a card on the pile, or knock."
        return v
    }
    function gin() {
        const v = discard()
        v.hand = ["AS", "2S", "3S", "7H", "7D", "7C", "4D", "5D", "6D", "8D", "KD"]
        v.melds = [[0, 1, 2], [3, 4, 5], [6, 7, 8, 9]]; v.rest = 10
        v.after = [16, 16, 16, 31, 31, 31, 24, 24, 24, 16, 0]; v.canGin = true
        return v
    }
    // The tablet knocked with 5; my lay-off step: 3H fits its heart run, QD its queens.
    function layoff() {
        const v = base()
        v.step = "layoff"; v.canTake = false; v.canPass = false; v.top = ["4C"]; v.pileCount = 9; v.stockCount = 17
        v.hand = ["AS", "2S", "3S", "7H", "7D", "7C", "3H", "QD", "KD", "9C"]; v.melds = [[0, 1, 2], [3, 4, 5]]; v.rest = 32
        v.last = "knocked with 5"; v.status = "Lay off loose cards on the melds, then Done."
        v.open = { byMe: false, gin: false,
                   melds: [[["AS", "2S", "3S"], ["7H", "7D", "7C"]], [["4H", "5H", "6H"], ["QS", "QH", "QC"]]],
                   dead: [["3H", "QD", "KD", "9C"], ["2D", "3C"]], laid: [], rest: [32, 5] }
        v.fits = [[0], [1], [], []]
        return v
    }
    function score() {
        const v = layoff()
        v.step = "score"; v.myTurn = false; v.status = "The hand is over. Tap Next for the next hand."
        v.open = { byMe: false, gin: false,
                   melds: [[["AS", "2S", "3S"], ["7H", "7D", "7C"]], [["3H", "4H", "5H", "6H"], ["QS", "QH", "QC", "QD"]]],
                   dead: [["KD", "9C"], ["2D", "3C"]], laid: ["3H", "QD"], rest: [19, 5] }
        v.fits = []
        v.sheet = [{ kind: "knock", who: "them", knock: "them", points: 14, rest: [19, 5] }]
        v.points = [0, 14]; v.won = [0, 1]
        return v
    }
    function linked() {
        const v = score()
        v.mode = "linked"
        v.link = { state: "play", text: "", note: "", pending: false, trying: false, together: true, over: false,
            with: "Ben", code: "", address: "", hint: "", seat: 0, names: ["Anna", "Ben"], signs: [0, 1], wins: [0, 0] }
        return v
    }
    function over() {
        const v = score()
        v.phase = "over"; v.result = "win"; v.status = "You win the game."
        v.points = [112, 64]; v.won = [4, 2]; v.totals = [289, 114]
        v.sheet = []
        for (let i = 0; i < 6; i++) v.sheet.push(i % 3 === 2 ? { kind: "gin", who: "me", knock: "me", points: 31, rest: [0, 6] }
                                                               : { kind: "knock", who: i % 3 ? "them" : "me", knock: i % 3 ? "them" : "me", points: 20, rest: [4, 24] })
        return v
    }
    readonly property var views: ({ first: base, draw: draw, discard: discard, gin: gin, layoff: layoff, score: score, linked: linked, over: over })

    TestCase {
        name: "GinPage"
        when: windowShown

        function all(item, pred, out) {
            if (pred(item)) out.push(item)
            for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
            return out
        }
        function shown(item) { for (let it = item; it; it = it.parent) if (!it.visible || it.opacity === 0) return false; return true }
        function settle() { wait(0); waitForPolish(root.Window.window, 20000); wait(350); waitForPolish(root.Window.window, 20000) }
        function form(side) {
            fake.landscape = side
            root.width = side ? 2160 : 1620; root.height = side ? 1620 : 2160
            settle()
        }
        function show(name) { page.sel = ""; fake.acts = []; fake.noticeText = ""; fake.view = base(); wait(0); fake.view = views[name](); settle()
            if (name === "over") tryVerify(() => all(page, it => it.againWaits !== undefined && shown(it), []).length === 1, 5000, "the end card shows")
        }
        function button(text) { const b = all(page, it => it.text === text && it.clicked !== undefined && shown(it), []); compare(b.length, 1, "one button " + text); return b[0] }
        function noButton(text) { compare(all(page, it => it.text === text && it.clicked !== undefined && shown(it), []).length, 0, "no button " + text) }
        // A card on the page by its face; of several (the pile and a hand), the one nearest the bottom.
        function card(face) {
            const cs = all(page, it => it.face === face && it.selected !== undefined && it.width > 0 && shown(it), [])
            verify(cs.length > 0, "the card " + face + " shows")
            cs.sort((a, b) => a.mapToItem(root, 0, 0).y - b.mapToItem(root, 0, 0).y)
            return cs[cs.length - 1]
        }
        // A visible spot of a hand card: its left strip, which the next card does not cover.
        function tapHand(face) { const c = card(face); mouseClick(c, c.width * 0.2, c.height * 0.5); settle() }
        function pileCard() {
            const cs = all(page, it => it.objectName === "pile" && shown(it), [])
            compare(cs.length, 1, "the pile shows")
            return cs[0]
        }
        function lastAct() { return fake.acts.length ? fake.acts[fake.acts.length - 1] : "" }
        function texts() { return all(page, it => typeof it.text === "string" && it.text !== "" && it.font !== undefined && shown(it), []).map(it => it.text) }

        // The widest band of plain paper under the bar, as a share of the height (games/canasta/testdata/tst_fill.qml).
        function widestBand(im) {
            const w = root.width, h = root.height
            const white = (x, y) => { const c = im.pixel(x, y); return c.r >= 250 / 255 && c.g >= 250 / 255 && c.b >= 250 / 255 }
            let top = 0
            for (let y = 0; y < Math.min(400, h); y++) {
                let dark = 0
                for (let x = 0; x < w; x += 4) { const c = im.pixel(x, y); if ((c.r + c.g + c.b) / 3 < 80 / 255) dark++ }
                if (dark > 0.9 * (w / 4)) { top = y + 1; break }
            }
            let best = 0, run = 0
            for (let y = top; y < h; y++) {
                let all = true
                for (let x = 0; x < w && all; x += 2) all = white(x, y)
                run = all ? run + 1 : 0
                best = Math.max(best, run)
            }
            return best / h
        }

        function test_layout() {
            for (const side of [false, true]) {
                form(side)
                for (const name of ["first", "draw", "discard", "gin", "layoff", "score", "linked", "over"]) {
                    show(name)
                    const tag = (side ? "side" : "upright") + "-" + name
                    let img = grabImage(root)
                    try { img.save("/shots/gin-" + tag + ".png") } catch (e) { }
                    if (name === "over") { // the end card (shell code) over the board; the check reads the board behind it
                        button("Look at the board").clicked(); settle()
                        img = grabImage(root)
                        try { img.save("/shots/gin-" + tag + "-board.png") } catch (e) { }
                    }
                    compare(Check.problems(root, img, Theme.ink, Theme.paper).join("; "), "", tag)
                    const b = widestBand(img)
                    console.log(tag + ": widest band of plain paper " + (100 * b).toFixed(1) + " %")
                    verify(b < 0.15, tag + ": the widest band of plain paper is " + (100 * b).toFixed(1) + " %")
                }
            }
            form(false)
        }

        function test_firstTurn() {
            form(false); show("first")
            mouseClick(pileCard()); settle()
            compare(lastAct(), JSON.stringify({ take: true }), "a tap on the pile takes it")
            button("Pass").clicked(); compare(lastAct(), JSON.stringify({ pass: true }))
            noButton("Draw"); noButton("Knock"); noButton("Gin")
            tapHand("KD"); compare(fake.noticeText, "Take the open card, or pass.", "no card is picked yet")
        }

        function test_draw() {
            form(true); show("draw")
            verify(texts().indexOf("Stock 28") >= 0, "the stock count")
            verify(texts().indexOf("3. gin") >= 0 && texts().indexOf("+41") >= 0 && texts().indexOf("2. no score") >= 0, "the sheet's rows: " + texts())
            const stock = all(page, it => it.objectName === "stock" && shown(it), [])[0]
            mouseClick(stock); settle()
            compare(lastAct(), JSON.stringify({ draw: true }), "a tap on the stock draws")
            mouseClick(pileCard()); settle()
            compare(lastAct(), JSON.stringify({ take: true }), "a tap on the pile takes it")
            form(false)
        }

        function test_discardTapTap() {
            form(false); show("discard")
            noButton("Lay"); button("Knock")
            tapHand("KD")
            verify(card("KD").selected, "the picked card stands up")
            verify(texts().indexOf("Rest 12 · without it 2") >= 0, "the rest without it: " + texts())
            button("Lay")
            mouseClick(pileCard()); settle()
            compare(lastAct(), JSON.stringify({ discard: "KD" }), "tap, then the pile")
        }

        function test_discardTaken() {
            form(false); show("discard")
            verify(card("6D").dim, "the taken card is dimmed")
            verify(card("6D").last, "and marked")
            tapHand("6D"); mouseClick(pileCard()); settle()
            compare(fake.acts.length, 0, "the taken card does not go back")
            compare(fake.noticeText, "The card you just took from the pile may not go back now.")
        }

        function test_drag() {
            for (const side of [false, true]) {
                form(side); show("discard")
                const c = card("KD"), p = pileCard()
                const a = c.mapToItem(root, c.width * 0.2, c.height * 0.5), b = p.mapToItem(root, p.width / 2, p.height / 2)
                mousePress(root, a.x, a.y)
                for (let i = 1; i <= 8; i++) mouseMove(root, a.x + (b.x - a.x) * i / 8, a.y + (b.y - a.y) * i / 8)
                mouseRelease(root, b.x, b.y); settle()
                compare(lastAct(), JSON.stringify({ discard: "KD" }), (side ? "side" : "upright") + ": a drag onto the pile")
                compare(page.dragFace, "", "the ghost is gone")
            }
            // A drag let go far from the pile lays nothing.
            form(false); show("discard")
            const c = card("2C"), a = c.mapToItem(root, c.width * 0.2, c.height * 0.5)
            mousePress(root, a.x, a.y)
            for (let i = 1; i <= 4; i++) mouseMove(root, a.x + 60 * i, a.y - 40 * i)
            mouseRelease(root, a.x + 240, a.y - 160); settle()
            compare(fake.acts.length, 0, "no act")
        }

        function test_knock() {
            form(false); show("discard")
            button("Knock").clicked(); settle()
            compare(lastAct(), JSON.stringify({ knock: "KD" }), "with no pick: the card that leaves the lowest rest")
            show("discard"); tapHand("2C"); button("Knock").clicked(); settle()
            compare(lastAct(), JSON.stringify({ knock: "2C" }), "the picked card, rest 10")
            show("discard"); tapHand("AS"); button("Knock").clicked(); settle()
            compare(fake.noticeText, "Without that card your rest is 14: a knock needs 10 or less.")
            show("gin"); noButton("Knock"); button("Gin").clicked(); settle()
            compare(lastAct(), JSON.stringify({ knock: "KD" }), "gin")
        }

        function test_layoff() {
            for (const side of [false, true]) {
                form(side); show("layoff")
                verify(card("KD").dim, "a card that fits nothing is dimmed")
                verify(!card("3H").dim, "3H fits")
                tapHand("KD"); compare(fake.acts.length, 0); compare(fake.noticeText, "This card fits none of the melds.")
                tapHand("3H")
                compare(lastAct(), JSON.stringify({ layoff: "3H", onto: 0 }), "a card that fits one meld goes there")
                button("Done").clicked(); compare(lastAct(), JSON.stringify({ done: true }))
            }
            form(false)
        }

        function test_score() {
            form(false); show("score")
            verify(texts().indexOf("The tablet 5, you 19: the tablet gets 14.") >= 0, "the sum line: " + texts())
            verify(texts().indexOf("You · rest 19 · laid off 2 cards, dotted") >= 0 && texts().indexOf("The tablet knocked · rest 5") >= 0, "the titles: " + texts())
            verify(card("3H").last && card("QD").last, "the laid-off cards are marked")
            verify(!card("4H").last, "the knocker's own cards are not")
            button("Next").clicked(); compare(lastAct(), JSON.stringify({ next: true }))
            const v = score(); v.ready = true; fake.view = v; settle()
            noButton("Next")
            show("linked")
            verify(texts().indexOf("Ben 5, you 19: Ben gets 14.") >= 0, "by name on two tablets: " + texts())
        }

        function test_over() {
            form(false); show("over")
            const s = texts().join(" | ")
            verify(s.indexOf("Points: you 112, the tablet 64. With 100 for the game and 25 a hand won: you 289, the tablet 114.") >= 0, s)
            verify(s.indexOf("doubled") < 0, "the loser won hands: no doubling")
            const v = over(); v.won = [4, 0]; fake.view = v; settle()
            verify(texts().join(" | ").indexOf("The loser won no hand: the total is doubled.") >= 0, "a shut-out doubles")
            noButton("Next")
        }
    }
}
