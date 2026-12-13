import QtQuick
import QtTest
import "../../shell"
import "endcard.js" as EndCheck

// The end card with its slot (EndCard.extra) at its fullest: the rosette, "New best", the game's line, a slot of
// six rows and "Try level N?" all at once. No game fills the slot that much, so the emulator never shows this
// card; this test proves the fullest card still fits under the bar, upright and on its side.
// With GAMESPAPER_QMLTEST_SHOTS set (tools/qml-test.sh), the two cards are saved as pictures.
Item {
    id: root
    width: 1620; height: 2160

    QtObject {
        id: fake
        property real u: 1
        property string gameId: "words"
        property bool busy: false
        property string noticeText: ""
        property var hall: ({ name: "", asked: null, want: "" })
        property var records: ({ evenings: [], pair: ["", ""] })
        property var endInfo: null
        property int nextLevel: 0
        property var view: ({ counts: [1, 0, 2, 4, 3, 1, 0], won: true, rows: [0, 1, 2] })
        function ended(m) { }
        function lobby(m) { }
        function back() { }
        function tonight(m) { }
        function askPair() { }
    }

    EndCard {
        id: card
        app: fake
        winWord: "Found"
        text: "Found in three tries."
        extra: Component {
            Column { // six rows of 40, as tall as the fullest slot a game gave
                spacing: Math.round(10 * fake.u)
                Repeater { model: 6; Rectangle { width: Math.round(200 * fake.u); height: Math.round(40 * fake.u); border.width: Theme.line } }
            }
        }
    }
    EndCard { id: plain; app: fake; text: "Found in three tries." }

    // A card of the shape endcard.js reads (one framed box with texts), to hand the check broken cards.
    Component {
        id: toyCard
        Item {
            property var area: null
            property alias frame: toyBox
            property alias first: toyA
            property alias second: toyB
            x: 0; y: 0; width: 1000; height: 1000
            Rectangle {
                id: toyBox
                x: 100; y: 300; width: 500; height: 200; radius: 8; border.width: 2
                Text { id: toyA; x: 20; y: 20; width: 400; height: 50; font.pixelSize: 30; text: "You win" }
                Text { id: toyB; x: 20; y: 90; width: 400; height: 50; font.pixelSize: 30; text: "Anna resigned." }
            }
        }
    }
    Item { id: toyBoard; x: 0; y: 0; width: 400; height: 1000 }
    // A reference timer as long as the card's wait, started with it: how late a timer fires on this run.
    Timer { id: refTimer; interval: 700 }

    TestCase {
        name: "EndCard"
        when: windowShown

        function find(item, pred) {
            if (pred(item)) return item
            for (let i = 0; i < item.children.length; i++) {
                const f = find(item.children[i], pred)
                if (f) return f
            }
            return null
        }
        // The card's box: its framed rectangle (not a child by number: the card holds a KeyHold and a MouseArea too).
        function box(c) {
            for (let i = 0; i < c.children.length; i++) if (c.children[i] instanceof Rectangle) return c.children[i]
            return null
        }

        function show(w, h) {
            root.width = w; root.height = h
            fake.endInfo = null
            card.result = ""; plain.result = ""
            card.result = "win"
            fake.endInfo = { game: "words", result: "win", vs: true, stars: 2, level: 2, next: 3, newBest: true,
                best: 3, unit: "guesses", shared: false, noted: "" }
            tryCompare(card, "visible", true, 20000)
            waitForRendering(root)
        }

        function checkFits(w, h, name) {
            show(w, h)
            const cb = box(card)
            const top = Math.round((Theme.touch + 40) * fake.u)
            const rosette = find(cb, k => k.stars !== undefined && k.ring !== undefined)
            verify(rosette && rosette.visible, "the rosette shows")
            const loader = find(cb, k => k instanceof Loader)
            verify(loader && loader.item, "the slot holds its rows")
            verify(loader.item.height >= 6 * 40, "all six rows: " + loader.item.height)
            compare(loader.item.width, loader.width)
            const tryBtn = find(cb, k => k.text !== undefined && String(k.text).indexOf("Try level 3") === 0)
            verify(tryBtn && tryBtn.visible, "Try level 3 shows")
            verify(find(cb, k => k.text !== undefined && String(k.text).indexOf("New best") === 0), "New best shows")
            const p = cb.mapToItem(root, 0, 0)
            verify(p.y >= top, name + ": the card starts below the bar (" + p.y + " >= " + top + ")")
            verify(p.y + cb.height <= h, name + ": the card ends on the page (" + (p.y + cb.height) + " <= " + h + ")")
            const tp = tryBtn.mapToItem(root, 0, 0)
            verify(tp.y + tryBtn.height <= p.y + cb.height, name + ": Try level is inside the card")
            const lp = loader.mapToItem(root, 0, 0)
            verify(lp.y > cb.mapToItem(root, 0, 0).y + rosette.height, name + ": the rows stand under the text")
            // A picture only where tools/qml-test.sh gives the folder /shots (GAMESPAPER_QMLTEST_SHOTS).
            wait(400) // the rosette is a Canvas: it paints after the frame
            try { grabImage(root).save("/shots/endcard-full-" + name + ".png") } catch (e) { }
        }

        function test_aUpright() { checkFits(1620, 2160, "upright") }

        // The check the resign scenes share (endcard.js) finds each fault it names: handed a sound card it says
        // nothing, and handed the same card with one fault it names that fault and no other.
        function test_abSharedCheck() {
            root.width = 1620; root.height = 2160
            const faults = [
                ["sound", c => { }, false, 200, ""],
                ["hidden", c => { c.visible = false }, false, 200, "the card does not show"],
                ["no frame", c => { c.frame.border.width = 0 }, false, 200, "the card has no single box"],
                ["off the page", c => { c.frame.x = 1400 }, false, 200, "leaves the page"],
                ["over the bar", c => { }, false, 320, "covers the bar"],
                ["off the board", c => { c.area = toyBoard }, true, 200, "leaves the board"],
                ["a text outside", c => { c.second.x = 300 }, false, 200, "leaves the card"],
                ["a text cut", c => { c.first.elide = Text.ElideRight; c.first.width = 40 }, false, 200, "is cut short"],
                ["a text too wide", c => { c.first.width = 40 }, false, 200, "is wider than its box"],
                ["a text too tall", c => { c.first.height = 10 }, false, 200, "is taller than its box"],
                ["two texts on each other", c => { c.second.y = 40 }, false, 200, "overlap"],
            ]
            for (const f of faults) {
                const c = toyCard.createObject(root)
                verify(c, f[0] + ": the card is made")
                f[1](c)
                waitForRendering(root)
                const ps = EndCheck.problems(root, c, f[3], f[2])
                if (f[4] === "") {
                    compare(ps.join("; "), "", "a sound card has no problem")
                    compare(JSON.stringify(EndCheck.lines(c)), JSON.stringify(["You win", "Anna resigned."]), "the card's lines")
                } else {
                    compare(ps.length, 1, f[0] + ": one problem: " + JSON.stringify(ps))
                    verify(ps[0].indexOf(f[4]) >= 0, f[0] + ": the check says '" + f[4] + "': " + ps[0])
                }
                c.destroy()
            }
        }
        function test_bSide() { checkFits(2160, 1620, "side") }

        // One of a unit is singular: "New best: 1 mistake", "New best: 1 miss".
        function test_bbSingular() {
            compare(card.amount(1, "mistakes"), "1 mistake")
            compare(card.amount(1, "misses"), "1 miss")
            compare(card.amount(0, "mistakes"), "0 mistakes")
            compare(card.amount(3, "guesses"), "3 guesses")
            compare(card.amount(1, "laps"), "1 laps") // a unit the card does not know stays as it is
            show(1620, 2160)
            fake.endInfo = { game: "words", result: "win", vs: false, stars: 0, level: 0, next: 0, newBest: true,
                best: 1, unit: "mistakes", shared: false, noted: "" }
            tryVerify(function () { return !!find(box(card), k => k.text !== undefined && String(k.text) === "New best: 1 mistake") }, 20000)
            card.result = ""
        }

        // The kind line under a lost game: against the tablet, a game of one's own, and a run played together
        // against the game (coop).
        function test_bcLossLines() {
            const line = () => { const l = find(box(plain), k => k.text !== undefined && k.wrapMode !== undefined && String(k.text).indexOf("may be yours") >= 0); return l && l.visible ? String(l.text) : "" }
            const lose = (vs, coop) => {
                plain.result = ""; fake.endInfo = null; plain.coop = coop
                plain.result = "loss"
                fake.endInfo = { game: "words", result: "loss", vs: vs, stars: 0, level: 0, next: 0, newBest: false, shared: false, noted: "" }
                tryCompare(plain, "visible", true, 20000)
                waitForRendering(root)
            }
            lose(false, false); compare(line(), "Good game. The next one may be yours.")
            lose(true, false); compare(line(), "The tablet won this one. Good game: the next one may be yours.")
            lose(false, true); compare(line(), "Good try. The next run may be yours.")
            fake.endInfo = null; plain.result = ""; plain.coop = false
        }

        // Without the helper's reading the card waits a short time (0.7 s) for it: at the end event it is not there
        // yet, and it comes well before 2 s by the test's own clock from that event. On a busy machine the bound is
        // the reference timer's own time and a second, if that is later.
        function test_bdWaitedCard() {
            card.result = ""; plain.result = ""; plain.coop = false; fake.endInfo = null
            waitForRendering(root)
            verify(!plain.visible, "no card before the end")
            let refAt = 0, cardAt = 0
            const onRef = () => { refAt = Date.now() }
            const onVis = () => { if (plain.visible && cardAt === 0) cardAt = Date.now() }
            refTimer.triggered.connect(onRef)
            plain.visibleChanged.connect(onVis)
            const start = Date.now()
            refTimer.restart()
            plain.result = "win"
            const atEnd = plain.visible
            tryVerify(() => cardAt > 0 && refAt > 0, 20000, "the card and the reference timer came")
            refTimer.triggered.disconnect(onRef)
            plain.visibleChanged.disconnect(onVis)
            const took = cardAt - start, ref = refAt - start, most = Math.max(2000, ref + 1000)
            console.log("the card came after " + took + " ms; the reference timer of 700 ms after " + ref + " ms, so at most " + most + " ms")
            verify(!atEnd, "at the end event the card is not there yet")
            verify(took <= most, "the card came after " + took + " ms, more than " + most + " ms")
            plain.result = ""
        }

        // Without the slot the card has no Loader item and no bars: it looks as before.
        function test_cNoSlot() {
            show(1620, 2160)
            plain.result = "win"
            tryCompare(plain, "visible", true, 20000)
            const loader = find(box(plain), k => k instanceof Loader)
            verify(loader && !loader.visible && !loader.item, "no slot, nothing drawn")
            card.result = ""; plain.result = ""
        }
    }
}
