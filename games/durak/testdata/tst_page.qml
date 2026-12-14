import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "../../../tools/qmltest/layout.js" as Check

// Durak on both forms of the screen, with two and four places: every view (an attack, a defence, an add, the
// end) is whole and on the screen (tools/qmltest/layout.js) with no band of plain paper over 15 % of the height; the taps send the acts the helper reads: an attack
// of one rank, a beat on the only card it beats, a beat on a picked table card, an add, Take and Done. A long hand
// of 24 and of 30 cards keeps 9 mm of each card free.
// GAMESPAPER_QMLTEST_SHOTS=dir keeps the shots: durak-<form>-<view>.png.
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "durak" }
    Page { id: page; app: fake; anchors.fill: parent }

    function other(name, count, role, turn) {
        return { name: name, who: "tablet", count: count, role: role, turn: turn, out: false, fool: false, last: "", fools: 0 }
    }
    function lead() {
        return {
            phase: "play", mode: "tablet", level: 2, seat: 0, myTurn: true, status: "Attack: tap a card, or more of one rank.",
            result: "", again: false, theyAgain: false, score: [0, 0],
            hand: ["7S", "7H", "9D", "QS", "KC", "AH"], theirCount: 6, stockCount: 23,
            places: 2, trump: 1, trumpCard: ["6H"], table: [], goneCount: 0,
            others: [other("Left", 6, "defend", false)],
            role: "attack", step: "lead", limit: 5, room: 5, playable: [0, 1, 2, 3, 4, 5], beats: [],
            canTake: false, canDone: false, mine: "", fools: 0, games: 0, why: ""
        }
    }
    // I defend: 7S on the table is beaten by 9S or by a trump; KC and the open 8C: KC beats the club only.
    function defend() {
        const v = lead()
        v.myTurn = true; v.role = "defend"; v.step = "defend"; v.status = "Beat each card, or take them."
        v.hand = ["9S", "TH", "KC", "6D", "QD", "AS"]
        v.table = [{ a: "7S", by: [] }, { a: "8C", by: [] }, { a: "QS", by: ["KS"] }]
        v.playable = [0, 1, 2, 5]
        v.beats = [[0], [0, 1], [1], [], [], [0]]
        v.canTake = true
        v.others = [other("Left", 3, "attack", false)]
        v.others[0].last = "added the queen of spades"
        return v
    }
    function four() {
        const v = defend()
        v.places = 4; v.myTurn = false; v.role = "throw"; v.step = ""; v.canTake = false; v.playable = []; v.beats = []
        v.others = [other("Left", 4, "defend", true), other("Across", 6, "", false), other("Right", 2, "attack", false)]
        v.others[2].last = "attacked with two eights"
        v.others[1].fools = 2
        return v
    }
    function add() {
        const v = four()
        v.myTurn = true; v.step = "add"; v.room = 2; v.playable = [2]; v.canDone = true
        v.hand = ["9S", "TH", "QC", "6D", "QD", "AS"]
        v.others[0].turn = false
        return v
    }
    function over() {
        const v = four()
        v.phase = "over"; v.myTurn = false; v.result = "loss"; v.hand = ["9S", "QD"]; v.stockCount = 0; v.trumpCard = []
        v.table = []; v.goneCount = 30; v.role = "out"
        v.others[0].fool = true; v.others[0].count = 2; v.others[1].out = true; v.others[1].count = 0; v.others[2].out = true; v.others[2].count = 0
        v.why = "Tablet left is the fool."; v.fools = 1; v.games = 3; v.result = "win"
        return v
    }
    // A long hand of n cards, four places, six attack cards, three of them beaten. I defend: my first card beats the
    // first open attack, my last the second, the one before the last both. No card of the hand lies on the table.
    function longHand(n) {
        const v = four()
        v.myTurn = true; v.role = "defend"; v.step = "defend"; v.canTake = true; v.status = "Beat each card, or take them."
        v.hand = []
        for (const suit of "SHC") for (const rank of "23456789TJQKA") if (v.hand.length < n) v.hand.push(rank + suit)
        v.table = [{ a: "2D", by: [] }, { a: "3D", by: [] }, { a: "4D", by: [] }, { a: "5D", by: ["6D"] },
            { a: "7D", by: ["8D"] }, { a: "9D", by: ["TD"] }]
        v.playable = [0, n - 2, n - 1]
        v.beats = v.hand.map((f, i) => i === 0 ? [0] : i === n - 2 ? [0, 1] : i === n - 1 ? [1] : [])
        v.others[0].role = "attack"; v.others[0].turn = false; v.others[2].role = ""
        return v
    }
    readonly property var views: ({ lead: lead, defend: defend, four: four, add: add, over: over })

    TestCase {
        name: "DurakPage"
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
        function show(name) { fake.acts = []; fake.noticeText = ""; fake.view = lead(); wait(0); fake.view = views[name](); settle()
            if (name === "over") tryVerify(() => all(page, it => it.againWaits !== undefined && shown(it), []).length === 1, 5000, "the end card shows")
        }
        function button(text) { const b = all(page, it => it.text === text && it.clicked !== undefined && shown(it), []); compare(b.length, 1, "one button " + text); return b[0] }
        function noButton(text) { compare(all(page, it => it.text === text && it.clicked !== undefined && shown(it), []).length, 0, "no button " + text) }
        // A card by its face; of several, the one lowest on the page (the hand).
        function card(face) {
            const cs = all(page, it => it.face === face && it.selected !== undefined && it.width > 0 && shown(it), [])
            verify(cs.length > 0, "the card " + face + " shows")
            cs.sort((a, b) => a.mapToItem(root, 0, 0).y - b.mapToItem(root, 0, 0).y)
            return cs[cs.length - 1]
        }
        function tap(face) { const c = card(face); mouseClick(c, c.width * 0.2, c.height * 0.3); settle() }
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
                for (const name of ["lead", "defend", "four", "add", "over"]) {
                    show(name)
                    const tag = (side ? "side" : "upright") + "-" + name
                    let img = grabImage(root)
                    try { img.save("/shots/durak-" + tag + ".png") } catch (e) { }
                    if (name === "over") { // the end card (shell code) over the board; the check reads the board behind it
                        button("Look at the board").clicked(); settle()
                        img = grabImage(root)
                        try { img.save("/shots/durak-" + tag + "-board.png") } catch (e) { }
                    }
                    compare(Check.problems(root, img, Theme.ink, Theme.paper).join("; "), "", tag)
                    const b = widestBand(img)
                    console.log(tag + ": widest band of plain paper " + (100 * b).toFixed(1) + " %")
                    verify(b < 0.15, tag + ": the widest band of plain paper is " + (100 * b).toFixed(1) + " %")
                }
            }
            form(false)
        }

        // The least part of a hand card that no later card of its row covers, in pixels.
        function leastFree(faces) {
            const cs = faces.map(f => { const c = card(f), p = c.mapToItem(root, 0, 0); return { x: p.x, y: Math.round(p.y), w: c.width } })
            cs.sort((a, b) => a.y - b.y || a.x - b.x)
            return Math.min(...cs.map((c, i) => i + 1 < cs.length && cs[i + 1].y === c.y ? Math.min(c.w, cs[i + 1].x - c.x) : c.w))
        }

        // 9 mm (81 px at 229 px an inch) of each card of a long hand stay free, the table keeps its six attack
        // cards above the hand, and a tap on either end of the hand is that card.
        function test_long_hand() {
            const tight = []
            for (const side of [false, true]) {
                for (const n of [24, 30]) {
                    form(side)
                    const v = longHand(n), tag = (side ? "side" : "upright") + "-hand" + n
                    fake.acts = []; fake.view = lead(); wait(0); fake.view = v; settle()
                    const img = grabImage(root)
                    try { img.save("/shots/durak-" + tag + ".png") } catch (e) { }
                    const free = leastFree(v.hand)
                    console.log(tag + ": least free part of a card " + free.toFixed(1) + " px")
                    if (free < 81) tight.push(tag + " " + free.toFixed(1) + " px")
                    compare(Check.problems(root, img, Theme.ink, Theme.paper).join("; "), "", tag)
                    const low = Math.max(...v.table.map(p => { const c = card(p.a); return c.mapToItem(root, 0, c.height).y }))
                    const top = Math.min(...v.hand.map(f => card(f).mapToItem(root, 0, 0).y))
                    verify(low < top, tag + ": the table ends at " + low + ", the hand starts at " + top)
                    verify(card("2D").width >= 81, tag + ": a table card is " + card("2D").width + " px wide")
                    tap(v.hand[0]); compare(lastAct(), JSON.stringify({ beat: v.hand[0], on: 0 }), tag + ": the first card")
                    tap(v.hand[n - 1]); compare(lastAct(), JSON.stringify({ beat: v.hand[n - 1], on: 1 }), tag + ": the last card")
                    tap(v.hand[n - 2]); verify(card(v.hand[n - 2]).selected, tag + ": a card that beats two stands picked")
                    verify(!card(v.hand[n - 1]).dim && card(v.hand[n - 3]).dim, tag + ": the cards that beat nothing are washed out")
                }
            }
            compare(tight.join("; "), "", "hands with less than 81 px of a card free")
            form(false)
        }

        function test_attack() {
            form(false); show("lead")
            verify(texts().indexOf("You attack · at most 5 cards") >= 0, "the limit: " + texts())
            verify(texts().indexOf("Stock 23") >= 0 && texts().indexOf("hearts") >= 0, "the stock and the trump suit")
            button("Attack").clicked(); compare(fake.acts.length, 0, "nothing picked")
            tap("7S"); tap("7H")
            button("Attack").clicked()
            compare(lastAct(), JSON.stringify({ lead: ["7S", "7H"] }), "two sevens")
            show("lead"); tap("7S"); tap("QS")
            button("Attack").clicked()
            compare(lastAct(), JSON.stringify({ lead: ["QS"] }), "another rank starts again")
        }

        function test_defend() {
            for (const side of [false, true]) {
                form(side); show("defend")
                noButton("Attack"); button("Take")
                tap("9S")
                compare(lastAct(), JSON.stringify({ beat: "9S", on: 0 }), "it beats one card only")
                tap("6D"); compare(fake.noticeText, "This card beats no open card: beat with a higher card of the suit, or a trump.")
                // TH is a trump: it beats both open cards; pick it, then the eight of clubs on the table.
                tap("TH")
                const eight = all(page, it => it.face === "8C" && shown(it), [])
                compare(eight.length, 1, "the eight on the table")
                verify(eight[0].selected, "a card the pick may beat is framed")
                mouseClick(eight[0]); settle()
                compare(lastAct(), JSON.stringify({ beat: "TH", on: 1 }), "a picked trump on the eight")
                button("Take").clicked(); compare(lastAct(), JSON.stringify({ take: true }))
            }
            form(false)
        }

        function test_four() {
            form(true); show("four")
            const s = texts()
            verify(s.indexOf("Tablet left  ◀") >= 0 && s.indexOf("Tablet across") >= 0 && s.indexOf("Tablet right") >= 0, "three boxes: " + s)
            verify(s.indexOf("attacked with two eights") >= 0 && s.indexOf("Fool 2 times") >= 0, "the last action and the count")
            tap("9S"); compare(fake.acts.length, 0); compare(fake.noticeText, "Wait: Tablet left plays.")
            form(false)
        }

        function test_add() {
            form(false); show("add")
            verify(texts().indexOf("You may add · room for 2") >= 0, "the room: " + texts())
            tap("9S"); compare(fake.acts.length, 0); compare(fake.noticeText, "Add only a rank that lies on the table.")
            tap("QC"); compare(lastAct(), JSON.stringify({ add: "QC" }))
            button("Done").clicked(); compare(lastAct(), JSON.stringify({ done: true }))
        }

        function test_over() {
            form(false); show("over")
            const s = texts().join(" | ")
            verify(s.indexOf("Tablet left is the fool. Fool so far: you 1 of 3 games.") >= 0, s)
            verify(s.indexOf("the fool") >= 0, "the fool's box")
            noButton("Take"); noButton("Done"); noButton("Attack")
        }
    }
}
