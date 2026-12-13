import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as V
import "../../../tools/qmltest/layout.js" as Check

// Torch and deck on both forms of the screen. The views are the helper's (pageview_test.go writes views.js).
// GAMESPAPER_QMLTEST_SHOTS=dir keeps the shots: torchdeck-<form>-<view>[-off][-light].png and the sheets.
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "torchdeck" }
    Page { id: page; app: fake; anchors.fill: parent }
    Timer { id: refTimer } // after(): a reference timer

    TestCase {
        name: "TorchDeckPage"
        when: windowShown

        // The page settles: its layout is done and no cleaning step (shell/Clean.qml, 300 ms of black) runs.
        // 20 s are a guard; alone this takes the 300 ms of one step.
        function settle() {
            const cleaning = it => {
                if (it.blackEnd !== undefined && it.look !== undefined && it.visible && !it.black) return true
                for (let k = 0; k < it.children.length; k++) if (cleaning(it.children[k])) return true
                return false
            }
            wait(0); waitForPolish(root.Window.window, 20000)
            tryVerify(() => !cleaning(root), 20000, "the cleaning steps end")
            waitForPolish(root.Window.window, 20000)
        }

        // after waits until a reference timer of ms, started now, has fired. Timers fire in the order of their ends,
        // also on a busy machine, so any request the page timed for less than ms after this moment came before it.
        // 500 ms are longer than any delay of the page and the shell (a cleaning step 300 ms, redrawLater 250 ms).
        function after(ms) {
            let fired = false
            const f = () => { fired = true }
            refTimer.interval = ms; refTimer.triggered.connect(f); refTimer.restart()
            tryVerify(() => fired, 20000, "the reference timer fires")
            refTimer.triggered.disconnect(f)
        }

        function all(item, pred, out) {
            if (pred(item)) out.push(item)
            for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
            return out
        }
        function shown(item) { for (let it = item; it; it = it.parent) if (!it.visible || it.opacity === 0) return false; return true }
        function button(text) { const b = all(page, it => it.text === text && it.clicked !== undefined && shown(it), []); compare(b.length, 1, "one button " + text); return b[0] }
        function save(name) { const img = grabImage(root); try { img.save("/shots/" + name + ".png") } catch (e) { } return img }
        function form(side) {
            fake.landscape = side
            root.width = side ? 2160 : 1620; root.height = side ? 1620 : 2160
            wait(0); waitForPolish(root.Window.window, 20000)
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(V[name])); settle() } // past the cleaning step of a new face

        function px(img, x, y) { return img.pixel(Math.round(x), Math.round(y)) }
        function rectOf(it) { const p = it.mapToItem(root, 0, 0); return { x: p.x, y: p.y, w: it.width, h: it.height } }
        function inside(r, x, y) { return x >= r.x && x < r.x + r.w && y >= r.y && y < r.y + r.h }
        // A canvas's own pixels, without what lies under or over it (grabImage shows the whole window).
        function canvasImage(c) {
            const d = c.getContext("2d").getImageData(0, 0, c.width, c.height)
            return { pixel: (x, y) => { const i = 4 * (y * d.width + x); return Qt.rgba(d.data[i] / 255, d.data[i + 1] / 255, d.data[i + 2] / 255, d.data[i + 3] / 255) } }
        }
        function tableRects() { return all(page, it => (it.objectName === "tableHand" || it.objectName === "tableRoom") && shown(it), []).map(rectOf) }
        // A text with no filled ground of its own between it and the page: it lies on the page or on the table.
        function bare(it) {
            for (let p = it.parent; p && p !== page; p = p.parent)
                if (p.color !== undefined && p.color.a > 0) return false
            return true
        }

        // Point 3 of G11: in Dark the cards lie on a black table; every text on it is white and at least the
        // smallest label; a picked card has a white ring at least Theme.outline wide; the ways stay on white.
        function test_darkTable() {
            Prefs.dungeonLook = "dark"
            for (const side of [false, true]) for (const colour of [true, false]) for (const name of ["open", "torch17", "torch13", "torch8", "torch3"]) {
                Prefs.colour = colour
                form(side); show(name)
                const tag = (side ? "side" : "upright") + "-" + name + (colour ? "" : "-off")
                const img = save("torchdeck-" + tag + "-dark")
                const tables = tableRects()
                compare(tables.length, side ? 2 : 1, tag + ": the table's parts")
                // The ground between the cards is black: left of the hand, between the room's places, below them.
                const hand = all(page, it => it.width === page.handW && it.height === page.handH && it.parent.spacing !== undefined && shown(it), []).map(rectOf)
                compare(hand.length, 3, tag + ": three hand places")
                const places = all(page, it => it.here !== undefined && it.width === page.cw && shown(it), []).map(rectOf)
                compare(places.length, 3, tag + ": three room places")
                const probes = [[hand[0].x - page.m / 2, hand[0].y + hand[0].h / 2],
                                [(hand[0].x + hand[0].w + hand[1].x) / 2, hand[0].y + hand[0].h / 2],
                                [(places[0].x + places[0].w + places[1].x) / 2, places[0].y + places[0].h / 2],
                                [places[2].x + places[2].w + page.m / 2, places[2].y + 10]]
                for (const [x, y] of probes) {
                    verify(tables.some(r => inside(r, x, y)), tag + ": " + x + "," + y + " lies on the table")
                    const c = px(img, x, y) // black, or the torch's light there (point 3a), or a card's shadow
                    verify(Qt.colorEqual(c, page.poolTone(x, y)) || Qt.colorEqual(c, Theme.dungeonCardShadow), tag + ": the table at " + x + "," + y + " is " + c)
                }
                // The torch row and the ways stay on white.
                const torchLabel = all(page, it => typeof it.text === "string" && it.text.indexOf("Torch: ") === 0 && shown(it), [])[0]
                const tl = rectOf(torchLabel)
                verify(!tables.some(r => inside(r, tl.x, tl.y + tl.h / 2)), tag + ": the torch row is off the table")
                verify(Qt.colorEqual(px(img, tl.x + tl.w + 8, tl.y + 2), Theme.paper), tag + ": white beside the torch label")
                for (const b of all(page, it => it.clicked !== undefined && it.text !== undefined && shown(it) && it.parent !== null, [])) {
                    const r = rectOf(b)
                    if (r.y < 200) continue // the bar
                    verify(!tables.some(t => inside(t, r.x + r.w / 2, r.y + r.h / 2)), tag + ": the button " + b.text + " is off the table")
                    verify(Qt.colorEqual(px(img, r.x - 4, r.y + r.h / 2), Theme.paper), tag + ": white beside the button " + b.text)
                }
                // Every text on the table: white, not smaller than the smallest label, and white pixels show.
                let onTable = 0
                for (const t of all(page, it => it.font !== undefined && it.text !== undefined && it.text !== "" && it.clicked === undefined && shown(it) && bare(it), [])) {
                    const r = rectOf(t)
                    if (!tables.some(q => inside(q, r.x + r.w / 2, r.y + r.h / 2))) continue
                    onTable++
                    verify(Qt.colorEqual(t.color, Theme.paper), tag + ": the text '" + t.text + "' on the table is white, not " + t.color)
                    verify(t.font.pixelSize >= Math.round(Theme.small * page.u), tag + ": the text '" + t.text + "' is not smaller than Theme.small")
                    let white = 0
                    for (let x = r.x; x < r.x + r.w; x += 2) if (Qt.colorEqual(px(img, x, r.y + r.h / 2), Theme.paper)) white++
                    verify(white > 0, tag + ": the text '" + t.text + "' shows white")
                }
                compare(onTable, 3, tag + ": the hand's three words lie on the table")
            }
            // A picked card: a white ring outside its frame, Theme.outline wide.
            for (const side of [false, true]) {
                form(side); show("torch13")
                page.sel = 0; wait(0); waitForPolish(root.Window.window, 20000)
                const img = save("torchdeck-" + (side ? "side" : "upright") + "-picked-dark")
                const r = all(page, it => it.here !== undefined && it.width === page.cw && shown(it), []).map(rectOf)[0]
                for (let d = 1; d <= Theme.outline; d++)
                    verify(Qt.colorEqual(px(img, r.x - d + 0.4, r.y + r.h / 4), Theme.dungeonOnDark), "the ring " + d + " px left of the picked card")
                verify(Qt.colorEqual(px(img, r.x - Theme.outline - 1 + 0.4, r.y + r.h / 4), Theme.dungeonTable), "a black line beyond the ring")
                page.sel = -1; wait(0); waitForPolish(root.Window.window, 20000)
            }
            Prefs.colour = true
            form(false)
        }

        // Point 3a of G11: the torch is the light. Its pool has four sizes by the marks (20-16, 15-11, 10-6, 5-1),
        // in three bands of clean grey round the torch; cards in it cast a black shadow away from the torch; the
        // torch's drawing has its flame in the same four sizes; the hand's words keep a black plate.
        function test_torchLight() {
            for (let t = 0; t <= 20; t++) compare(page.poolStep(t), t >= 16 ? 4 : t >= 11 ? 3 : t >= 6 ? 2 : t >= 1 ? 1 : 0, "the step at " + t + " marks")
            Prefs.dungeonLook = "dark"
            const pool = all(page, it => it.objectName === "pool", [])[0]
            const lamp = all(page, it => it.objectName === "lamp", [])[0]
            for (const side of [false, true]) for (const colour of [true, false]) {
                Prefs.colour = colour
                form(side)
                const form_ = (side ? "side" : "upright") + (colour ? "" : "-off")
                let lastLit = Infinity, lastR = Infinity, lastFlame = Infinity
                for (const marks of [20, 16, 15, 11, 10, 6, 5, 1, 0]) {
                    const v = JSON.parse(JSON.stringify(V.torch13)); v.torch = marks
                    fake.view = v; settle()
                    const tag = form_ + " " + marks + " marks"
                    const step = page.poolStep(marks)
                    compare(page.pool, step, tag + ": the pool's step")
                    if (marks === 15 || marks === 10 || marks === 5 || marks === 0) {
                        verify(page.poolR < lastR, tag + ": the pool is smaller than one step up: " + page.poolR + " < " + lastR)
                    } else if (marks !== 20) compare(page.poolR, lastR, tag + ": the same pool within a step")
                    lastR = page.poolR
                    if (marks === 20) verify(page.cardRects().every(r => Math.hypot(r[0] + r[2] / 2 - page.poolX, r[1] + r[3] / 2 - page.poolY) < page.poolR), tag + ": the full torch lights every card")
                    // The pool alone: every point of the table has the tone of its band, or a shadow.
                    const pimg = canvasImage(pool)
                    const shadows = page.cardRects().map(page.shadowOf).filter(q => q !== null)
                    const tables = tableRects()
                    let lit = 0
                    for (let y = 3; y < page.height; y += 23) for (let x = 3; x < page.width; x += 23) {
                        if (!tables.some(q => inside({ x: q.x + 3, y: q.y + 3, w: q.w - 6, h: q.h - 6 }, x, y))) {
                            if (!tables.some(q => inside({ x: q.x - 3, y: q.y - 3, w: q.w + 6, h: q.h + 6 }, x, y)))
                                verify(px(pimg, x, y).a === 0, tag + ": nothing drawn off the table at " + x + "," + y + ": " + px(pimg, x, y))
                            continue
                        }
                        const d = Math.hypot(x - page.poolX, y - page.poolY)
                        if ([1 / 3, 2 / 3, 1].some(k => Math.abs(d - page.poolR * k) < 3)) continue
                        const c = px(pimg, x, y)
                        const inShadow = shadows.filter(q => inside({ x: q[0], y: q[1], w: q[2], h: q[3] }, x, y))
                        if (inShadow.length > 0) { // a rounded rectangle: its corners aside, it is black
                            const q = inShadow[0], k = Math.round(q[2] * 0.07) + 2
                            if (inside({ x: q[0] + k, y: q[1], w: q[2] - 2 * k, h: q[3] }, x, y) || inside({ x: q[0], y: q[1] + k, w: q[2], h: q[3] - 2 * k }, x, y))
                                verify(Qt.colorEqual(c, Theme.dungeonCardShadow), tag + ": a shadow at " + x + "," + y + ": " + c)
                            continue
                        }
                        const want = page.poolTone(x, y)
                        if (Qt.colorEqual(want, Theme.dungeonTable)) verify(c.a === 0 || Qt.colorEqual(c, Theme.dungeonTable), tag + ": black beyond the pool at " + x + "," + y + ": " + c)
                        else { verify(Qt.colorEqual(c, want), tag + ": the light at " + x + "," + y + " is " + want + ", not " + c); lit++ }
                    }
                    verify(lit <= lastLit, tag + ": the light shrinks as the torch burns down: " + lit + " <= " + lastLit)
                    if (step === 0) compare(lit, 0, tag + ": no light when the torch is out")
                    else verify(lit > 0, tag + ": some light")
                    lastLit = lit
                    // Cards in the pool cast a black shadow away from the torch; on the page it shows beside the card.
                    const img = save("torchdeck-" + form_ + "-light" + marks + "-dark")
                    let cast = 0
                    for (const r of page.cardRects()) {
                        const q = page.shadowOf(r)
                        if (!q) continue
                        const dx = q[0] - r[0], dy = q[1] - r[1]
                        const sx = dx > 0 ? r[0] + r[2] + Math.min(3, dx / 2) : r[0] + Math.max(-3, dx / 2) - 1
                        const sy = dy > 0 ? r[1] + r[3] + Math.min(3, dy / 2) : r[1] + Math.max(-3, dy / 2) - 1
                        const [x, y] = Math.abs(dx) >= Math.abs(dy) ? [sx, r[1] + r[3] / 2] : [r[0] + r[2] / 2, sy]
                        if (Qt.colorEqual(page.poolTone(x, y), Theme.dungeonTable)) continue
                        verify(Qt.colorEqual(px(img, x, y), Theme.dungeonCardShadow), tag + ": the shadow beside the card at " + r + " (" + x + "," + y + "): " + px(img, x, y))
                        verify((dx * (r[0] + r[2] / 2 - page.poolX) + dy * (r[1] + r[3] / 2 - page.poolY)) > 0, tag + ": the shadow falls away from the torch")
                        cast++
                    }
                    if (step === 4) verify(cast >= 4, tag + ": the cards in the full light cast shadows: " + cast)
                    // The hand's words keep a black plate, so their white stays on black in the light.
                    for (const t of all(page, it => it.font !== undefined && it.text !== undefined && it.text !== "" && it.clicked === undefined && shown(it) && bare(it) && Qt.colorEqual(it.color, Theme.dungeonOnDark), [])) {
                        const r = rectOf(t)
                        verify(Qt.colorEqual(px(img, r.x - 2, r.y + r.h / 2), Theme.dungeonTable), tag + ": black left of '" + t.text + "'")
                        verify(Qt.colorEqual(px(img, r.x + r.w + 2, r.y + r.h / 2), Theme.dungeonTable), tag + ": black right of '" + t.text + "'")
                    }
                    // The torch's drawing: its flame in the same four sizes, none when out.
                    const limg = canvasImage(lamp)
                    let flame = 0
                    for (let y = 0; y < lamp.height; y++) for (let x = 0; x < lamp.width; x++) if (Qt.colorEqual(limg.pixel(x, y), Theme.dungeonFlame)) flame++
                    if (marks === 15 || marks === 10 || marks === 5 || marks === 0) verify(flame < lastFlame, tag + ": the flame is smaller than one step up: " + flame + " < " + lastFlame)
                    else if (marks !== 20) compare(flame, lastFlame, tag + ": the same flame within a step")
                    if (step === 0) compare(flame, 0, tag + ": no flame")
                    lastFlame = flame
                }
            }
            Prefs.colour = true
            form(false)
        }

        // Point 5 of G11: in Dark, on both forms, with Colour on and off, every line is whole and on the screen,
        // no button lies over another, every text on black ground is white (tools/qmltest/layout.js). The shots
        // torchdeck-<form>-<view>[-off]-dark of view torch13 are the ones in docs/screenshots.
        function test_darkLayout() {
            Prefs.dungeonLook = "dark"
            for (const side of [false, true]) for (const colour of [true, false]) for (const name of ["open", "torch17", "torch13", "torch8", "torch3", "end"]) {
                Prefs.colour = colour
                form(side); show(name)
                const tag = (side ? "side" : "upright") + "-" + name + (colour ? "" : "-off")
                const img = name === "torch13" ? save("torchdeck-" + tag + "-dark") : grabImage(root)
                compare(Check.problems(root, img, Theme.ink, Theme.paper).join("; "), "", tag + ": the page in the dark")
            }
            Prefs.colour = true
            form(false)
        }

        // Review U: in the Dark look the pool of light changing its size and a closing sheet ask for one full
        // refresh; a torch step inside one size and the Light look ask for none.
        function test_darkRefresh() {
            Prefs.dungeonLook = "dark"; form(false); show("torch17")
            const step = (t) => { const w = JSON.parse(JSON.stringify(V.torch17)); w.torch = t; fake.view = w; wait(0); waitForPolish(root.Window.window, 20000) }
            let n = fake.redraws; step(16)
            compare(fake.redraws, n, "17 to 16: the same pool")
            step(15)
            compare(fake.redraws, n + 1, "16 to 15: the pool shrinks")
            const hall = all(page, it => it.okText !== undefined && it.title === "Hall of the last runs", [])[0]
            n = fake.redraws; hall.open(); wait(0); waitForPolish(root.Window.window, 20000); after(500)
            compare(fake.redraws, n, "an opening sheet asks for none")
            hall.visible = false
            compare(fake.redraws, n + 1, "a closing sheet")
            Prefs.dungeonLook = "light"; show("torch17")
            n = fake.redraws; step(15); hall.open(); wait(0); waitForPolish(root.Window.window, 20000); hall.visible = false
            compare(fake.redraws, n, "the Light look asks for none")
            Prefs.dungeonLook = "dark"; show("torch17")
        }

        // Point 1 of G11: the New sheet has the Dungeon look row; Start keeps the choice; the sheet fits the screen.
        function test_newSheetLook() {
            for (const side of [false, true]) {
                form(side); show("torch13")
                Prefs.dungeonLook = "dark"
                button("New").clicked(); wait(0); waitForPolish(root.Window.window, 20000)
                const sheet = all(page, it => it.okText !== undefined && it.title === "New dungeon", [])[0]
                verify(sheet.visible)
                const rows = all(sheet, it => it.title === "Dungeon look" && it.options !== undefined, [])
                compare(rows.length, 1, "one Dungeon look row")
                compare(rows[0].value, "dark")
                compare(rows[0].options.map(o => o[1]).join(","), "Dark,Light")
                const panel = sheet.children.find(k => k.radius !== undefined && k.radius > 0)
                const p = panel.mapToItem(root, 0, 0)
                verify(p.y >= 0 && p.y + panel.height <= root.height, "the sheet fits: " + p.y + " + " + panel.height + " of " + root.height)
                save("torchdeck-" + (side ? "side" : "upright") + "-new")
                const acts = fake.acts.length
                all(sheet, it => it.text === "Light" && it.clicked !== undefined, [])[0].clicked()
                compare(Prefs.dungeonLook, "dark", "nothing is kept before Start")
                all(sheet, it => it.text === "A new dungeon" && it.clicked !== undefined, [])[0].clicked()
                compare(Prefs.dungeonLook, "light")
                compare(fake.acts.length, acts + 1, "Start still asks for the new dungeon")
                verify(!sheet.visible)
                button("New").clicked(); wait(0); waitForPolish(root.Window.window, 20000)
                compare(rows[0].value, "light", "the sheet shows what is kept")
                all(sheet, it => it.text === "Close" && it.clicked !== undefined, [])[0].clicked()
            }
            Prefs.dungeonLook = "dark"
            form(false)
        }

        // A number and its noun agree in the Hall: "1 turn", "2 turns", one mark, one card ahead.
        function test_numberWords() {
            const v = JSON.parse(JSON.stringify(V.torch13))
            const run = { seed: 4, won: false, torch: 0, rooms: 2, turns: 1, cause: "a test" }
            v.hall = [run, Object.assign({}, run, { turns: 2 }), Object.assign({}, run, { won: true, cause: "", torch: 1, turns: 1 }), Object.assign({}, run, { won: true, cause: "", torch: 2, turns: 3 })]
            v.deck = 1
            fake.view = v; settle()
            all(page, it => it.text === "Hall" && it.clicked !== undefined && shown(it), [])[0].clicked(); wait(0); waitForPolish(root.Window.window, 20000)
            const lines = all(page, it => typeof it.text === "string" && it.text.indexOf("Dungeon 4") === 0 && shown(it), []).map(it => it.text)
            for (const s of all(page, it => it.okText !== undefined && it.visible, [])) s.visible = false
            wait(0); waitForPolish(root.Window.window, 20000)
            compare(lines.join(" | "), ["Dungeon 4: out in room 3, a test, 1 turn", "Dungeon 4: out in room 3, a test, 2 turns", "Dungeon 4: through with 1 mark, 1 turn", "Dungeon 4: through with 2 marks, 3 turns"].join(" | "))
            const ahead = all(page, it => typeof it.text === "string" && /ahead$/.test(it.text) && shown(it), []).map(it => it.text)
            compare(ahead.join(" | "), "1 card ahead")
            v.deck = 2; fake.view = JSON.parse(JSON.stringify(v)); settle()
            compare(all(page, it => typeof it.text === "string" && /ahead$/.test(it.text) && shown(it), []).map(it => it.text).join(" | "), "2 cards ahead")
        }
    }
}
