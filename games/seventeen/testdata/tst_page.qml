import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as Views

// Seventeen and four lies whole on the page in every scene (testdata/views.js, written by TestQmlViews), upright
// and on its side: every card of the view is drawn once, on the page, and the cards of one row lie apart, each
// with at least 36 % of its width in sight; the four buttons are black exactly where the view allows them; the
// widest band of bare paper is under 15 % of the height while a round runs or shows its result; the card size is
// logged in px and in mm at 229 dpi. Then the taps: Card, a stake and Deal, New stack.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/seventeen/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "seventeen" }
    Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function cards() { return all(page, o => o.face !== undefined && o.twoTone !== undefined, []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The widest band across the page, under the bar, where no card, word or button lies.
    function band() {
        const inked = all(page, o => o.face !== undefined && o.twoTone !== undefined
            || o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, [])
        const spans = inked.map(o => { const p = o.mapToItem(root, 0, 0); return [p.y, p.y + o.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Seventeen and four" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }

    TestCase {
        name: "SeventeenPage"
        when: windowShown

        function shoot(name) {
            wait(450) // after the 300 ms of black a changed card shows (Clean)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000) }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["stake", "pair", "split", "round", "many", "broke"]) {
                    show(name)
                    const v = fake.view, side = land ? "on its side" : "upright", at = name + ", " + side
                    const want = v.dealer.length + v.hands.reduce((n, h) => n + h.cards.length, 0)
                    const cs = cards()
                    if (name !== "broke") {
                        compare(cs.length, want, at + ": every card drawn once")
                        const faces = cs.map(c => c.face).sort().join(" ")
                        compare(faces, v.dealer.concat(...v.hands.map(h => h.cards)).sort().join(" "), at + ": the faces of the view")
                    }
                    const rows = new Map()
                    for (const c of cs) {
                        verify(onPage(c), at + ": card " + c.face + " lies on the page")
                        if (!rows.has(c.parent)) rows.set(c.parent, [])
                        rows.get(c.parent).push(c.mapToItem(root, 0, 0).x)
                    }
                    for (const xs of rows.values()) {
                        xs.sort((a, b) => a - b)
                        for (let i = 1; i < xs.length; i++)
                            verify(xs[i] - xs[i - 1] >= 0.36 * cs[0].width - 1, at + ": a card shows " + (xs[i] - xs[i - 1]) + " px of " + cs[0].width)
                    }
                    if (cs.length > 0 && name !== "broke")
                        console.log("seventeen " + at + ": card " + cs[0].width + " x " + cs[0].height + " px, "
                            + (cs[0].width / 229 * 25.4).toFixed(1) + " x " + (cs[0].height / 229 * 25.4).toFixed(1) + " mm; widest bare band "
                            + band() + " px of " + root.height + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                    if (v.phase === "play" || name === "round")
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                    if (v.phase === "play") {
                        for (const k of [["Card", v.card], ["Stand", v.stand], ["Double", v.double], ["Split", v.split]]) {
                            const b = button(k[0])
                            verify(b !== null, at + ": " + k[0] + " is there")
                            compare(b.enabled, k[1], at + ": " + k[0] + " is black only when it is allowed")
                            verify(onPage(b) && b.height >= Theme.touch, at + ": " + k[0] + " lies on the page, a finger high")
                        }
                    } else {
                        verify(button("Card") === null, at + ": no round buttons between rounds")
                    }
                    if (v.phase === "stake")
                        for (const s of [1, 5, 10, 25]) verify(button(s) !== null && onPage(button(s)), at + ": stake " + s)
                    shoot("seventeen-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        function test_taps() {
            turn(false)
            show("pair")
            button("Split").clicked()
            compare(lastAct(), { split: true })
            button("Card").clicked()
            compare(lastAct(), { card: true })
            show("stake")
            button(25).clicked()
            verify(button(25).on, "the chosen stake is drawn filled")
            button("Deal").clicked()
            compare(lastAct(), { deal: 25 })
            show("broke")
            const ends = page.children.filter(o => o.lossWord !== undefined)
            compare(ends.length, 1)
            compare(ends[0].text.split(".")[0], "Highest stack 100 chips, 1 round", "the end card says 1 round, not 1 rounds")
            button("New stack").clicked()
            compare(lastAct(), { again: true })
        }
    }
}
