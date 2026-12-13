import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "../../deephalls" as Solo
import "views.js" as V
import "../../deephalls/testdata/views.js" as SV
import "../../../tools/qmltest/layout.js" as Check

// Deep halls together on both forms of the screen, in Light and Dark, colour on and off. The views are the rules'
// (pageview_test.go writes views.js); a view on two tablets gets the link part the helper adds: a table of two
// named tablets, Anna on seat 0 and Ben on seat 1. One tablet: tonight's names Anna and Ben.
// GAMESPAPER_QMLTEST_SHOTS=dir keeps the shots: hallstogether-<form>-<view>[-off]-<look>.png.
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "hallstogether"; records: ({ evenings: [], pair: ["Anna", "Ben"] }) }
    Page { id: page; app: fake; anchors.fill: parent }
    Timer { id: refTimer; interval: 600 } // longPress(): a reference as long as the board's hold
    // The game alone, for the size of its buttons.
    FakeApp { id: soloApp; gameId: "deephalls" }
    Solo.Page { id: solo; app: soloApp; width: root.width; height: root.height; visible: false }

    readonly property var names: ["twoOpen", "twoPlay", "pickWait", "pick", "mine", "waiting", "fight", "fallen", "partnerFell", "follower", "leader", "won", "lost"]
    function viewOf(name, state) {
        const v = JSON.parse(JSON.stringify(V[name]))
        if (v.mode === "linked") {
            v.link = { state: state || "play", pending: false, trying: false, note: "", together: true, with: v.seat === 0 ? "Ben" : "Anna",
                seat: v.seat, wins: [0, 0], text: state === "away" ? (v.seat === 0 ? "Ben" : "Anna") + " is away for now." : "", hint: "", code: "", address: "" }
            fake.hall = { name: v.seat === 0 ? "Anna" : "Ben", state: "on", asked: null, want: "", asks: [], people: [], late: null }
        }
        return v
    }

    TestCase {
        name: "HallsTogetherPage"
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

        function all(item, pred, out) {
            if (pred(item)) out.push(item)
            for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
            return out
        }
        function shown(item) { for (let it = item; it; it = it.parent) if (!it.visible || it.opacity === 0) return false; return true }
        function buttons(of) { return all(of, it => it.clicked !== undefined && typeof it.text === "string" && it.text !== "" && it.quiet !== undefined && shown(it), []) }
        function button(text) { const b = buttons(page).filter(it => it.text === text); compare(b.length, 1, "one button " + text); return b[0] }
        function noButton(text) { compare(buttons(page).filter(it => it.text === text).length, 0, "no button " + text) }
        function texts() { return all(page, it => it.font !== undefined && typeof it.text === "string" && it.text !== "" && shown(it), []).map(it => it.text) }
        function hasText(s) { return texts().indexOf(s) >= 0 }
        // A long press at p: the board's MouseArea says held after its 600 ms (Page.qml). Held comes within a second
        // of the press by the test's own clock; on a busy machine the bound is a reference timer of the same 600 ms,
        // started with the press, and a second, if that is later. 20 s is a guard.
        function longPress(p) {
            const ma = all(page, o => o.pressAndHoldInterval !== undefined && o.held !== undefined, [])[0]
            let refAt = 0, heldAt = 0
            const onRef = () => { refAt = Date.now() }
            const onHeld = () => { if (ma.held && heldAt === 0) heldAt = Date.now() }
            refTimer.triggered.connect(onRef)
            ma.heldChanged.connect(onHeld)
            const start = Date.now()
            refTimer.restart()
            mousePress(root, p.x, p.y)
            tryVerify(() => heldAt > 0 && refAt > 0, 20000, "the press is held")
            refTimer.triggered.disconnect(onRef)
            ma.heldChanged.disconnect(onHeld)
            const took = heldAt - start, ref = refAt - start, most = Math.max(1000, ref + 1000)
            verify(took <= most, "held after " + took + " ms, more than " + most + " ms (the reference timer: " + ref + " ms)")
            mouseRelease(root, p.x, p.y); wait(0); waitForPolish(root.Window.window, 20000)
        }
        function save(name) { const img = grabImage(root); try { img.save("/shots/" + name + ".png") } catch (e) { } return img }
        function form(side) {
            fake.landscape = side; soloApp.landscape = side
            root.width = side ? 2160 : 1620; root.height = side ? 1620 : 2160
            wait(0); waitForPolish(root.Window.window, 20000)
        }
        function show(name, state) { fake.view = root.viewOf(name, state); settle() }
        function mapTiles() { return all(page, it => typeof it.around === "string" && it.partner !== undefined && it.parent.children.length > 300, []) }
        function tileAt(x, y) { return mapTiles()[y * fake.view.w + x] }
        function tap(tile) { const p = tile.mapToItem(root, tile.width / 2, tile.height / 2); mouseClick(root, p.x, p.y) }
        function closeSheets() {
            for (const s of all(page, it => it.okText !== undefined && it.visible, [])) {
                const ok = all(s, it => it.text === s.okText && it.clicked !== undefined && shown(it), [])
                if (ok.length > 0) ok[0].clicked(); else s.visible = false
            }
            wait(0); waitForPolish(root.Window.window, 20000)
        }
        function cleanup() { closeSheets(); Prefs.colour = true; Prefs.dungeonLook = "light"; form(false) }

        // Both forms, both looks, colour on and off, every view: every line whole and on the screen, no button
        // over another, text on black white (tools/qmltest/layout.js); every button on the screen and off the map.
        function test_layout() {
            for (const look of ["light", "dark"]) for (const side of [false, true]) for (const colour of [true, false]) for (const n of root.names) {
                Prefs.dungeonLook = look; Prefs.colour = colour; form(side); show(n)
                const card = all(page, it => it.coop !== undefined && it.againWaits !== undefined, [])[0]
                if (n === "won" || n === "lost") tryVerify(() => card.visible, 20000, n + ": the end card comes") // 700 ms after the end
                const tag = (side ? "side" : "upright") + "-" + n + (colour ? "" : "-off") + "-" + look
                const img = save("hallstogether-" + tag)
                compare(Check.problems(root, img, Theme.ink, Theme.paper).join("; "), "", tag)
                const map = mapTiles()[0].parent, m = map.mapToItem(root, 0, 0)
                for (const b of buttons(page)) {
                    if (all(map, it => it === b, []).length > 0) continue // the pick card lies over the map
                    const p = b.mapToItem(root, 0, 0)
                    verify(p.x >= 0 && p.y >= 0 && p.x + b.width <= root.width + 0.5 && p.y + b.height <= root.height + 0.5, tag + ": " + b.text + " on the screen")
                    if (all(card, it => it === b, []).length > 0) continue // the end card lies over the map, as in the game alone
                    verify(p.x >= m.x + map.width || p.x + b.width <= m.x || p.y >= m.y + map.height || p.y + b.height <= m.y, tag + ": " + b.text + " off the map")
                }
            }
        }

        // Every button of the page is at least as large as the buttons of the game alone, on both forms.
        function test_buttonSizes() {
            for (const side of [false, true]) {
                form(side)
                soloApp.view = JSON.parse(JSON.stringify(SV.play)); wait(0); waitForPolish(root.Window.window, 20000)
                const ref = all(solo, it => it.clicked !== undefined && it.quiet !== undefined && it.text === "Look", [])[0]
                verify(ref.height > 0)
                let low = 1e9, narrow = 1e9
                for (const n of ["twoPlay", "mine", "waiting", "follower", "fallen", "partnerFell"]) {
                    show(n, n === "waiting" ? "away" : "play")
                    for (const b of buttons(page)) {
                        low = Math.min(low, b.height); narrow = Math.min(narrow, b.width)
                        verify(b.height >= ref.height, n + ": " + b.text + " is " + b.height + " high, the game alone's " + ref.height)
                        verify(b.width >= ref.height, n + ": " + b.text + " is " + b.width + " wide")
                    }
                }
                console.log("G26 buttons: " + (side ? "side" : "upright") + ": lowest " + low + " px, narrowest " + narrow + " px; the game alone's " + ref.height + " px")
            }
        }

        // The side column: a health bar per hero with its name, the turn line, "Fallen" on a fallen hero.
        function test_turnLines() {
            const want = { mine: "Your turn", waiting: "Anna's turn", follower: "Following Anna", pick: "Pick your hero",
                pickWait: "Ben picks a hero", twoPlay: "Anna's turn", leader: "Your turn" }
            for (const n in want) {
                show(n)
                compare(page.turnLine, want[n], n)
                verify(hasText(want[n]), n + " shows " + want[n])
            }
            show("mine")
            verify(hasText("Anna") && hasText("Ben"), "both names by their bars")
            verify(hasText(V.mine.heroes[1].hp + " of " + V.mine.heroes[1].max), "Ben's health")
            show("fallen")
            verify(hasText("Fallen"), "a fallen hero's bar says Fallen")
            verify(!hasText("0 of " + V.fallen.heroes[1].max), "and not 0 of max")
            show("partnerFell")
            verify(hasText("Fallen"), "seat 1's tablet: the partner's bar says Fallen")
            // One tablet: the name of the person whose turn it is, from tonight's sheet.
            show("twoOpen")
            compare(page.turnLine, "Anna's turn")
            // No screen says they or the other player.
            for (const n of root.names) {
                show(n)
                for (const s of texts()) verify(!/\b(they|the other player)\b/i.test(s), n + ": " + s)
            }
        }

        // Look names a hero. Nobody helps themself up: a tablet's own fallen hero names the partner who can.
        function test_heroLines() {
            // The line as the page shows it: a long press on the hero's tile puts it in the status line.
            const status = all(page, it => it.status !== undefined && it.bandText !== undefined, [])[0]
            const pressed = h => {
                const t = tileAt(h.x, h.y), p = t.mapToItem(root, t.width / 2, t.height / 2)
                longPress(p)
                return status.status
            }
            show("fallen")
            const acts = fake.acts.length
            const f = fake.view.heroes[1]
            compare(page.heroLine(f, 1), "Ben, the " + f.name.toLowerCase() + ", fallen. Tap Ben from a tile next to Ben to help up.")
            compare(pressed(f).indexOf(page.heroLine(f, 1)), 0, "Anna's tablet shows the fallen partner's line: " + status.status)
            const m = fake.view.heroes[0]
            compare(page.heroLine(m, 0), "You, the " + m.name.toLowerCase() + ". Health " + m.hp + " of " + m.max + ", blow " + m.harm + ".")
            const v = root.viewOf("fallen"); v.seat = 1; v.link.seat = 1; v.link.with = "Anna"
            fake.hall = { name: "Ben", state: "on", asked: null, want: "", asks: [], people: [], late: null }
            fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
            compare(page.heroLine(v.heroes[1], 1), "You, the " + f.name.toLowerCase() + ", fallen. Anna can help you up from a tile next to you.")
            compare(pressed(v.heroes[1]).indexOf("You, the " + f.name.toLowerCase() + ", fallen. Anna can help you up from a tile next to you."), 0, "Ben's tablet shows its own fallen hero's line: " + status.status)
            compare(fake.acts.length, acts, "a long press sends nothing")
            // One tablet: both heroes by their names.
            const two = root.viewOf("twoPlay"); two.heroes[1].hp = 0; two.heroes[1].fallen = true
            fake.view = two; wait(0); waitForPolish(root.Window.window, 20000)
            compare(page.heroLine(two.heroes[1], 1), "Ben, the " + two.heroes[1].name.toLowerCase() + ", fallen. Tap Ben from a tile next to Ben to help up.")
        }

        // The two rows by the bars. Two tablets: this tablet's hero first. One tablet: the first hero's row stays
        // first, whoever's turn it is, so that no row jumps when the tablet is passed on.
        function test_heroRows() {
            const list = () => all(page, it => it.s !== undefined && it.h !== undefined && shown(it), [])
            const rows = () => list().map(it => it.s).join(",")
            // Each row's figure is its hero's figure on the map: this tablet's hero plain, the partner with the ring.
            const figures = tag => {
                let out = ""
                for (const r of list()) {
                    const fig = Array.prototype.filter.call(r.children, k => k.code !== undefined && k.hero !== undefined)
                    compare(fig.length, 1, tag + ": one figure in a row")
                    compare(fig[0].code.charAt(2), tileAt(r.h.x, r.h.y).code.charAt(2), tag + ": the figure of row " + r.s + " is the one on the map")
                    compare(fig[0].hero, r.h.kind, tag + ": the kind of row " + r.s)
                    out += fig[0].code.charAt(2)
                }
                return out
            }
            show("mine"); compare(rows(), "0,1", "Anna's tablet"); compare(figures("Anna's tablet"), "@&")
            show("waiting"); compare(rows(), "1,0", "Ben's tablet"); compare(figures("Ben's tablet"), "@&")
            show("twoPlay"); compare(rows(), "0,1", "one tablet, Anna's turn"); compare(figures("one tablet, Anna's turn"), "@&")
            // One tablet, Ben's turn: the helper's view marks Ben's hero as the one that acts.
            const two = root.viewOf("twoPlay"); two.seat = 1; two.turn = 1
            const a = two.heroes[0].y * two.w + two.heroes[0].x, b = two.heroes[1].y * two.w + two.heroes[1].x
            two.cells[a] = two.cells[a].substring(0, 2) + "&" + two.cells[a].substring(3)
            two.cells[b] = two.cells[b].substring(0, 2) + "@" + two.cells[b].substring(3)
            fake.view = two; wait(0); waitForPolish(root.Window.window, 20000)
            compare(page.turnLine, "Ben's turn")
            compare(rows(), "0,1", "one tablet, Ben's turn")
            compare(figures("one tablet, Ben's turn"), "&@")
        }

        // A tap on the map when it is not this tablet's turn sends nothing and says nothing new; a long press still
        // names a tile. On its turn a tap sends one step.
        function test_offTurnTap() {
            show("waiting")
            const status = all(page, it => it.status !== undefined && it.bandText !== undefined, [])[0]
            const before = status.status, acts = fake.acts.length
            const me = fake.view.heroes[fake.view.seat]
            tap(tileAt(me.x + 1, me.y)); wait(0); waitForPolish(root.Window.window, 20000)
            tap(tileAt(me.x, me.y)); wait(0); waitForPolish(root.Window.window, 20000)
            compare(fake.acts.length, acts, "an off-turn tap sends nothing")
            compare(status.status, before, "and says nothing new")
            compare(page.down, -1, "and shows no press")
            const t = tileAt(me.x, me.y), p = t.mapToItem(root, t.width / 2, t.height / 2)
            longPress(p)
            compare(fake.acts.length, acts, "a long press sends nothing")
            verify(status.status.indexOf("You, the scout") === 0, "a long press names the tile: " + status.status)
            show("mine")
            const m = fake.view.heroes[0]
            tap(tileAt(m.x, m.y)); wait(0); waitForPolish(root.Window.window, 20000)
            compare(fake.acts.length, acts + 1, "on its turn a tap sends")
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ go: [m.x, m.y] }))
        }

        // The partner: the hero figure of the partner's kind with a ring, and the partner's first letter, also with
        // colour off; this tablet's hero has neither.
        function test_ringAndLetter() {
            for (const colour of [true, false]) for (const look of ["light", "dark"]) {
                Prefs.colour = colour; Prefs.dungeonLook = look
                for (const n of ["mine", "waiting"]) {
                    show(n)
                    const v = fake.view, o = v.heroes[1 - v.seat], me = v.heroes[v.seat]
                    const t = tileAt(o.x, o.y), mt = tileAt(me.x, me.y)
                    compare(t.code.charAt(2), "&", n + ": the partner's tile")
                    compare(mt.code.charAt(2), "@", n + ": this tablet's tile")
                    const letter = v.seat === 0 ? "B" : "A"
                    compare(all(t, it => it.text === letter && shown(it), []).length, 1, n + ": the letter " + letter)
                    compare(all(mt, it => it.text === letter && shown(it), []).length, 0, n + ": no letter on this tablet's hero")
                    const ring = all(t, it => it.border !== undefined && it.radius === it.width / 2 && it.width > t.width * 0.8 && shown(it), [])
                    compare(ring.length, 1, n + ": the ring")
                    const img = grabImage(root)
                    const p = t.mapToItem(root, t.width / 2, Math.round(ring[0].anchors.margins + ring[0].border.width / 2))
                    compare(String(img.pixel(Math.round(p.x), Math.round(p.y))), String(Theme.select), n + (colour ? "" : " off") + " " + look + ": the ring's colour")
                }
            }
        }

        // Follow me, Lead Anna's hero, Take over: each sends its one action, where the rules allow it.
        function test_followButtons() {
            show("mine")
            button("Follow me").clicked()
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ follow: true }))
            noButton("Take over"); noButton("Lead Ben's hero")
            show("follower")
            compare(buttons(page).map(b => b.text).filter(t => ["Take over", "Go down", "Look", "Rest", "Wait", "Follow me"].indexOf(t) >= 0).join(","),
                    "Take over", "the follower's tablet has Take over and no move of its own")
            button("Take over").clicked()
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ back: true }))
            show("leader")
            noButton("Follow me"); noButton("Take over")
            // Anna's tablet is away: Ben may lead Anna's hero.
            show("waiting", "away")
            button("Lead Anna's hero").clicked()
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ lead: true }))
            show("waiting")
            noButton("Lead Anna's hero")
            // Nobody follows a fallen hero's call and no fallen hero follows: the button is grey.
            show("mine")
            verify(button("Follow me").enabled, "Follow me on this tablet's turn")
            show("fallen")
            verify(!button("Follow me").enabled, "Follow me is grey while the partner is fallen")
            // One tablet: the following hero's person takes it back with Take over.
            const two = JSON.parse(JSON.stringify(V.twoPlay)); two.heroes[1].following = true
            fake.view = two; wait(0); waitForPolish(root.Window.window, 20000)
            compare(page.turnLine, "Anna's turn, Ben follows")
            button("Take over").clicked()
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ back: true }))
        }

        // The Pack sheet: one row per kind, Drink or Read, and Give to Ben when Ben stands next to this hero.
        function test_packGive() {
            // Two tablets (Anna's tablet, seat 0) and one tablet (Anna's turn), both forms.
            for (const name of ["mine", "twoPlay"]) for (const side of [false, true]) {
                form(side)
                const tag0 = name + (side ? " side" : " upright")
                const v = root.viewOf(name)
                v.heroes[1].x = v.heroes[0].x + 1; v.heroes[1].y = v.heroes[0].y; v.beside = true // only the page reads this view
                fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
                button("Pack " + v.heroes[0].pack.length).clicked(); wait(0); waitForPolish(root.Window.window, 20000)
                const sheet = all(page, it => it.okText !== undefined && it.title === "Your pack", [])[0]
                verify(sheet.visible)
                const panel = sheet.children.find(k => k.radius !== undefined && k.radius > 0)
                const p = panel.mapToItem(root, 0, 0)
                verify(p.y >= 0 && p.y + panel.height <= root.height, "the sheet fits")
                if (name === "mine") save("hallstogether-" + (side ? "side" : "upright") + "-pack")
                compare(Check.problems(root, grabImage(root), Theme.ink, Theme.paper).join("; "), "", "the pack sheet")
                const gives = all(sheet, it => it.text === "Give to Ben" && it.clicked !== undefined && shown(it), [])
                compare(gives.length, new Set(v.heroes[0].pack).size, "a Give per kind")
                verify(gives[0].enabled, "Ben stands next to Anna's hero")
                const whys = ["To give, stand next to Ben.", "Ben has fallen: help Ben up first.", "Ben's pack is full."]
                const said = () => whys.filter(w => all(sheet, it => typeof it.text === "string" && it.text.indexOf(w) >= 0 && shown(it), []).length > 0)
                compare(said().join(" | "), "", tag0 + ": Give works, no reason")
                gives[0].clicked()
                compare(fake.acts[fake.acts.length - 1], JSON.stringify({ give: 0 }))
                // Give rests, and the sheet says why in one sentence, from the view alone, in the order the rules
                // check a give (fallen, then the distance, then a full pack): Ben far away; Ben one tile away round
                // a corner (the game says: not next to each other, the page does not measure); Ben fallen right
                // beside Anna (and fallen far away: helping up comes first); Ben's pack full beside Anna (and full
                // far away: the distance first, as the rules say); a pack the rules call full at fewer than 8
                // things (the page takes the bound from the view, packMax).
                compare(v.packMax, 8, "the rules' bound of a pack")
                const cases = [[4, 0, true, false, false, 0, "far away"], [1, 1, false, false, false, 0, "round a corner"],
                    [1, 0, true, true, false, 1, "fallen beside"], [4, 0, false, true, false, 1, "fallen far away"],
                    [1, 0, true, false, true, 2, "full pack beside"], [4, 0, false, false, true, 0, "full pack far away"],
                    [1, 0, true, false, "small", 2, "a smaller bound beside"]]
                for (const [dx, dy, beside, fallen, full, why, what] of cases) {
                    const tag = tag0 + ", " + what
                    const c = root.viewOf(name)
                    c.heroes[1].x = c.heroes[0].x + dx; c.heroes[1].y = c.heroes[0].y + dy
                    c.beside = beside && dx + dy === 1 // the rules' word; one tile in a row is always beside
                    if (fallen) { c.heroes[1].hp = 0; c.heroes[1].fallen = true }
                    if (full === true) c.heroes[1].pack = ["potion", "potion", "potion", "potion", "light", "light", "spark", "spark"]
                    if (full === "small") { c.heroes[1].pack = ["potion", "light"]; c.packMax = 2 }
                    fake.view = c; wait(0); waitForPolish(root.Window.window, 20000)
                    button("Pack " + c.heroes[0].pack.length).clicked(); wait(0); waitForPolish(root.Window.window, 20000)
                    const rest = all(sheet, it => it.text === "Give to Ben" && it.clicked !== undefined && shown(it), [])
                    verify(rest.length > 0 && rest.every(b => !b.enabled), tag + ": Give rests")
                    compare(said().join(" | "), whys[why], tag + ": the sheet says why, once")
                    compare(Check.problems(root, grabImage(root), Theme.ink, Theme.paper).join("; "), "", tag)
                    closeSheets()
                }
            }
        }

        // Give rests on this tablet's own grounds too, and the sheet says which, once: Ben's turn (Anna's tablet
        // opens its pack while Ben moves), Anna's hero follows Ben (the sheet stays open while Ben says Follow me).
        // When the game is over the sheet says no reason: the end card says it. The line counts the pack against
        // the view's packMax, not a fixed 8.
        function test_giveWhyOwn() {
            const whys = ["You can give on your turn.", "Your hero follows Ben: take over to give.", "You have fallen: Ben can help you up."]
            const sheet = () => all(page, it => it.okText !== undefined && it.title === "Your pack", [])[0]
            const said = () => whys.filter(w => all(sheet(), it => typeof it.text === "string" && it.text.indexOf(w) >= 0 && shown(it), []).length > 0)
            const rests = tag => {
                const g = all(sheet(), it => it.text === "Give to Ben" && it.clicked !== undefined && shown(it), [])
                verify(g.length > 0 && g.every(b => !b.enabled), tag + ": Give rests")
            }
            // On seat 0 (Anna's tablet), Ben beside Anna, so no rule of the give holds it back.
            const besideView = (name, turn) => {
                const v = root.viewOf(name)
                if (v.seat !== 0) { v.seat = 0; v.heroes = [v.heroes[1], v.heroes[0]]; v.link.with = "Ben"; v.link.seat = 0; fake.hall.name = "Anna" }
                v.turn = turn; v.myTurn = turn === 0 && !v.won && !v.lost
                v.heroes[1].x = v.heroes[0].x + 1; v.heroes[1].y = v.heroes[0].y; v.beside = true
                v.heroes[1].fallen = false; v.heroes[1].hp = Math.max(1, v.heroes[1].hp); v.heroes[1].pack = []
                v.heroes[0].fallen = false; v.heroes[0].hp = Math.max(1, v.heroes[0].hp)
                if (v.heroes[0].pack.length === 0) v.heroes[0].pack = ["potion"]
                return v
            }
            for (const side of [false, true]) {
                form(side)
                const tag0 = side ? "side" : "upright"
                // Ben's turn.
                fake.view = besideView("mine", 1); settle()
                button("Pack " + fake.view.heroes[0].pack.length).clicked(); settle()
                verify(sheet().visible, tag0 + ": the sheet opens on Ben's turn")
                rests(tag0 + ", Ben's turn")
                compare(said().join(" | "), whys[0], tag0 + ", Ben's turn: the sheet says why, once")
                compare(Check.problems(root, grabImage(root), Theme.ink, Theme.paper).join("; "), "", tag0 + ", Ben's turn")
                // Anna's hero follows Ben: the sheet stays open from Anna's turn.
                fake.view = besideView("mine", 0); settle()
                compare(said().join(" | "), "", tag0 + ", Anna's turn: no reason")
                const f = besideView("mine", 1); f.heroes[0].following = true; f.myTurn = false
                fake.view = f; settle()
                verify(sheet().visible, tag0 + ": the sheet stays open")
                rests(tag0 + ", following")
                compare(said().join(" | "), whys[1], tag0 + ", following: the sheet says why, once")
                compare(Check.problems(root, grabImage(root), Theme.ink, Theme.paper).join("; "), "", tag0 + ", following")
                closeSheets()
                // Anna's hero has fallen: the turn never comes back to it (the rules pass it by) until Ben helps
                // it up, so the sheet says that, not "on your turn" (fix round 1, review BD finding 7).
                const d = besideView("mine", 1); d.heroes[0].fallen = true; d.heroes[0].hp = 0; d.myTurn = false
                fake.view = d; settle()
                button("Pack " + fake.view.heroes[0].pack.length).clicked(); settle()
                verify(sheet().visible, tag0 + ": the sheet opens while Anna's hero has fallen")
                rests(tag0 + ", fallen")
                compare(said().join(" | "), whys[2], tag0 + ", fallen: the sheet says why, once")
                compare(Check.problems(root, grabImage(root), Theme.ink, Theme.paper).join("; "), "", tag0 + ", fallen")
                closeSheets()
                // Over, won or lost, also on Ben's turn and while Anna's hero follows: no reason.
                for (const name of ["won", "lost"]) for (const follows of [false, true]) {
                    const tag = tag0 + ", " + name + (follows ? ", following" : "")
                    const o = besideView(name, 1); o.heroes[0].following = follows
                    fake.view = o; settle()
                    button("Pack " + fake.view.heroes[0].pack.length).clicked(); settle()
                    fake.view = o; settle()
                    verify(sheet().visible, tag + ": the sheet is open")
                    compare(said().join(" | "), "", tag + ": no reason, the end card says it")
                    closeSheets()
                }
                // The line counts against the view's bound.
                const small = besideView("mine", 0); small.packMax = 2; small.heroes[0].pack = ["potion"]
                fake.view = small; settle()
                button("Pack 1").clicked(); settle()
                verify(all(sheet(), it => it.text === "You carry 1 of 2 things." && shown(it), []).length === 1, tag0 + ": 1 of 2 things")
                closeSheets()
            }
        }

        // Go down on the stairs while the partner is not next to them: the notice names who must come.
        function test_goDownNames() {
            const v = root.viewOf("mine")
            const me = v.heroes[0], i = me.y * v.w + me.x
            v.cells[i] = ">" + v.cells[i].substring(1)
            v.onStairs = true; v.canDown = false
            fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
            const acts = fake.acts.length
            button("Go down").clicked()
            compare(fake.acts.length, acts, "nothing is sent")
            compare(fake.noticeText, "Ben must stand next to the stairs.")
            // A fallen partner can not come: the notice says what helps.
            v.heroes[1].hp = 0; v.heroes[1].fallen = true
            fake.view = JSON.parse(JSON.stringify(v)); wait(0); waitForPolish(root.Window.window, 20000)
            button("Go down").clicked()
            compare(fake.acts.length, acts, "nothing is sent")
            compare(fake.noticeText, "Help Ben up first.")
            v.heroes[1].hp = 5; v.heroes[1].fallen = false
            v.canDown = true; fake.view = JSON.parse(JSON.stringify(v)); wait(0); waitForPolish(root.Window.window, 20000)
            button("Go down").clicked()
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ down: true }))
        }

        // The pick step: Ben's tablet shows the three heroes with Pick; Anna's tablet says Ben picks a hero.
        function test_pick() {
            for (const side of [false, true]) {
                form(side); show("pick")
                const picks = buttons(page).filter(b => b.text === "Pick")
                compare(picks.length, fake.view.kinds.length, "a Pick per hero")
                verify(hasText("Pick your hero"))
                for (const t of ["Look", "Rest", "Wait", "Pack 0"]) noButton(t) // nothing to move before the pick
                picks[1].clicked()
                compare(fake.acts[fake.acts.length - 1], JSON.stringify({ hero: fake.view.kinds[1].id }))
                show("pickWait")
                compare(buttons(page).filter(b => b.text === "Pick").length, 0, "Anna's tablet picks nothing")
                verify(hasText("Ben picks a hero"))
            }
        }

        // The end: the same words on both tablets, no rosette, no tally of the evening, no "who won?".
        function test_endCard() {
            // Tonight's sheet holds a round of another game: its tally is not said under a run of two on one side.
            const sheet = fake.records
            fake.records = { evenings: [{ rounds: [{ game: "seventeen", won: 0 }], tally: [{ name: "Anna", wins: 1 }, { name: "Ben", wins: 0 }], draws: 0 }], pair: ["Anna", "Ben"] }
            const noTally = tag => { for (const s of texts()) verify(s.indexOf("Tonight:") < 0, tag + ": " + s) }
            for (const side of [false, true]) {
                form(side)
                for (const [n, word] of [["won", "You both won"], ["lost", "The halls won"]]) {
                    for (const seat of [0, 1]) {
                        const v = root.viewOf(n); v.seat = seat
                        v.link.with = seat === 0 ? "Ben" : "Anna"
                        fake.view = v
                        const tag = (side ? "side " : "upright ") + n + " seat " + seat
                        // the card comes 700 ms after the end (shell/EndCard.qml); 20 s is a guard
                        tryVerify(() => hasText(word), 20000, tag + ": " + word)
                        waitForPolish(root.Window.window, 20000) // and its box is laid out (no item waits for its layout)
                        compare(all(page, it => it.stars !== undefined && shown(it), []).length, 0, tag + ": no rosette")
                        verify(!hasText("For tonight's sheet: who won?"), tag)
                        noTally(tag)
                        if (n === "lost") verify(hasText("Good try. The next run may be yours."), tag + ": the line under a lost run")
                        compare(Check.problems(root, grabImage(root), Theme.ink, Theme.paper).join("; "), "", tag)
                    }
                    // One tablet: the helper's end info of a shared game; still no "who won?" and no tally.
                    const two = root.viewOf(n); two.mode = "two"; delete two.link
                    fake.endInfo = { game: "hallstogether", result: n === "won" ? "win" : "loss", shared: true, noted: "", next: 0, newBest: false }
                    fake.view = two
                    tryVerify(() => hasText(word), 20000, "one tablet: " + word) // the card comes after 700 ms; 20 s is a guard
                    waitForPolish(root.Window.window, 20000) // and its box is laid out (no item waits for its layout)
                    if (n === "lost") verify(hasText("Good try. The next run may be yours."), "one tablet: the line under a lost run")
                    verify(!hasText("For tonight's sheet: who won?"), "one tablet: no who won?")
                    compare(all(page, it => it.stars !== undefined && shown(it), []).length, 0, "one tablet: no rosette")
                    noTally("one tablet")
                    fake.endInfo = { game: "hallstogether", result: n === "won" ? "win" : "loss", shared: true, noted: "Anna", next: 0, newBest: false }
                    wait(0); waitForPolish(root.Window.window, 20000)
                    noTally("one tablet, a noted round")
                    fake.endInfo = null
                }
            }
            fake.records = sheet
        }

        // The waiting tablet watches the partner step: only the tiles whose code changed draw again, the page asks
        // for no full refresh, and in Dark the black and light of the page change little.
        function test_partnerStep() {
            for (const look of ["light", "dark"]) for (const side of [false, true]) {
                Prefs.dungeonLook = look; form(side)
                show("stepA")
                const looks = mapTiles().map(t => t.look), a = grabImage(root)
                const n = fake.redraws
                show("stepB")
                const tiles = mapTiles(), b = grabImage(root)
                let changed = 0, codes = 0
                for (let i = 0; i < tiles.length; i++) {
                    if (tiles[i].look !== looks[i]) changed++
                    if (V.stepA.cells[i] !== V.stepB.cells[i]) codes++
                }
                const dark = c => c.r * 0.299 + c.g * 0.587 + c.b * 0.114 < 0.5
                let px = 0, flips = 0
                for (let y = 1; y < root.height; y += 6) for (let x = 1; x < root.width; x += 6) { px++; if (dark(a.pixel(x, y)) !== dark(b.pixel(x, y))) flips++ }
                console.log("G26 partner step: " + look + " " + (side ? "side" : "upright") + ": " + changed + " tiles drew again (" + codes
                            + " codes changed), " + (100 * flips / px).toFixed(1) + " % of the page turns between black and light")
                compare(fake.redraws, n, look + ": a partner step asks for no full refresh")
                verify(changed <= codes + (look === "dark" ? 4 * codes + 8 : 0), look + ": " + changed + " tiles drew again for " + codes + " changed codes")
                verify(changed < 40, look + ": a partner step redraws few tiles: " + changed)
                verify(flips / px < 0.05, look + ": less than 5 % of the page turns")
            }
        }

        // New on one tablet: a hero row per person, the danger and the dungeon number; Start sends both heroes.
        function test_newTwo() {
            for (const side of [false, true]) {
                form(side); show("twoPlay")
                const ws = all(page, it => it.linkOpts !== undefined, [])[0]
                ws.ways = ["two", "tablets"] // the game's ways (hallstogether.go); FakeApp knows other ones
                ws.open("two"); wait(0); waitForPolish(root.Window.window, 20000)
                const rows = all(page, it => it.options !== undefined && it.title !== undefined && shown(it), []).map(r => r.title)
                verify(rows.indexOf("Hero of Anna") >= 0 && rows.indexOf("Hero of Ben") >= 0, rows.join(","))
                verify(rows.indexOf("Danger") >= 0)
                save("hallstogether-" + (side ? "side" : "upright") + "-new")
                let fits = 0
                for (const sh of all(page, it => it.okText !== undefined && shown(it), [])) {
                    const panel = sh.children.find(k => k.radius !== undefined && k.radius > 0)
                    if (!panel) continue
                    fits++
                    const p = panel.mapToItem(root, 0, 0)
                    verify(p.y >= 0 && p.y + panel.height <= root.height, "the New sheet fits: " + p.y + " + " + panel.height + " of " + root.height)
                }
                verify(fits > 0, "the New sheet shows")
                ws.start("two"); wait(0); waitForPolish(root.Window.window, 20000)
                compare(JSON.stringify(fake.lastNew), JSON.stringify({ mode: "two", heroes: ["soldier", "scout"], diff: 0 }))
                closeSheets()
            }
        }

        // A number and its noun agree in the Hall: "1 tick", "2 ticks".
        function test_numberWords() {
            const v = JSON.parse(JSON.stringify(V.mine))
            const run = { seed: 4, won: false, heroes: ["soldier", "scout"], diff: 1, depth: 2, turns: 1, gold: 0, cause: "the long dark" }
            v.hall = [run, Object.assign({}, run, { turns: 2 }), Object.assign({}, run, { won: true, cause: "", depth: 8, turns: 1, gold: 5 })]
            fake.view = v; settle()
            all(page, it => it.text === "Hall" && it.clicked !== undefined && shown(it), [])[0].clicked(); wait(0); waitForPolish(root.Window.window, 20000)
            const lines = all(page, it => typeof it.text === "string" && it.text.indexOf("Dungeon 4") === 0 && shown(it), []).map(it => it.text)
            for (const s of all(page, it => it.okText !== undefined && it.visible, [])) s.visible = false
            wait(0); waitForPolish(root.Window.window, 20000)
            compare(lines.join(" | "), ["Dungeon 4, soldier and scout, normal: lost on depth 2 to the long dark, 1 tick, 0 gold", "Dungeon 4, soldier and scout, normal: lost on depth 2 to the long dark, 2 ticks, 0 gold", "Dungeon 4, soldier and scout, normal: won, 1 tick, 5 gold"].join(" | "))
        }
    }
}
