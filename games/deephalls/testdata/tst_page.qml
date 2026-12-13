import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as V
import "../../../tools/qmltest/layout.js" as Check

// Deep halls on both forms of the screen. The views are the helper's (pageview_test.go writes views.js).
// GAMESPAPER_QMLTEST_SHOTS=dir keeps the shots: deephalls-<form>-<view>[-off][-light].png and the sheets.
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "deephalls" }
    Page { id: page; app: fake; anchors.fill: parent }
    Timer { id: refTimer } // after(): a reference timer

    TestCase {
        name: "DeepHallsPage"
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
        function show(name) { fake.view = JSON.parse(JSON.stringify(V[name])); settle() }

        // The pixel at (fx, fy) of a tile, in parts of the tile, as #rrggbb.
        function at(img, tile, fx, fy) {
            const p = tile.mapToItem(root, Math.floor(tile.width * fx), Math.floor(tile.height * fy))
            return String(img.pixel(Math.round(p.x), Math.round(p.y)))
        }
        function mapTiles() { return all(page, it => typeof it.around === "string" && it.dark === true && it.parent.children.length > 300, []) }

        // Point 2 of G11: the map in the dark. Unknown is black; a wall seen now mid grey, a remembered wall black
        // with dark grey joints; floor seen now white, remembered floor dark grey; the frame of the map white inside
        // and black outside. The hero's line and the buttons stay black on white.
        function test_darkMap() {
            Prefs.dungeonLook = "dark"
            for (const side of [false, true]) for (const colour of [true, false]) {
                form(side); Prefs.colour = colour
                for (const n of ["open", "play", "fight", "lit"]) {
                    show(n)
                    const img = save("deephalls-" + (side ? "side" : "upright") + "-" + n + (colour ? "" : "-off") + "-dark")
                    const tiles = mapTiles()
                    compare(tiles.length, 18 * 20, n)
                    const seen = {}
                    for (const t of tiles) {
                        const c = t.code, gr = c.charAt(0), now = c.charAt(1) !== "r", bare = c.charAt(2) === " " && c.charAt(3) === " "
                        if (!bare) continue
                        let want = "", fx = 0.5, fy = 0.5
                        if (gr === " ") want = Theme.dungeonUnknown
                        else if (gr === "#" && now) { want = Theme.dungeonWallTop; fx = 0.25; fy = 0.3 }
                        else if (gr === "#") { want = Theme.dungeonWallKept; fx = 0.25; fy = 0.25 }
                        else if (gr === "." && now) want = Theme[["dungeonFloorNear", "dungeonFloorNear", "dungeonFloorMid", "dungeonFloorFar"][t.step]]
                        else if (gr === ".") want = Theme.dungeonFloorKept
                        else continue
                        const key = gr + (now ? "v" : "r")
                        seen[key] = (seen[key] || 0) + 1
                        compare(at(img, t, fx, fy), String(want), n + " " + key + " at " + t.x / t.width + "," + t.y / t.height)
                    }
                    if (n === "play") for (const k of [" v", "#v", "#r", ".v", ".r"]) verify(seen[k] > 0, n + " shows " + k)
                    // the frame: white just inside the map, black just outside
                    const m = tiles[0].parent.mapToItem(root, 0, 0)
                    compare(String(img.pixel(Math.round(m.x) + 1, Math.round(m.y) + 40)), String(Theme.dungeonOnDark), n + ": the frame inside")
                    compare(String(img.pixel(Math.round(m.x) - 1, Math.round(m.y) + 40)), String(Theme.ink), n + ": the frame outside")
                }
            }
            Prefs.colour = true; form(false)
        }

        // Point 3a of G11: light and shadow. Each map tile takes the view's light step; a bare floor seen now shows
        // the tone of its step, and no tile the hero does not see now shows a light tone (the light scroll's level
        // too); a seen wall shows a lighter top and a darker face; the floor below a wall a dark strip; the hero, a
        // foe and a thing stand on a ground shadow.
        function test_lightAndShadow() {
            Prefs.dungeonLook = "dark"
            const light = [Theme.dungeonFloorNear, Theme.dungeonFloorMid, Theme.dungeonFloorFar].map(String)
            for (const side of [false, true]) for (const colour of [true, false]) {
                form(side); Prefs.colour = colour
                for (const n of ["open", "play", "fight", "lit"]) {
                    show(n)
                    const img = grabImage(root)
                    const tiles = mapTiles()
                    const tag = (side ? "side " : "upright ") + n + (colour ? "" : " off")
                    const count = { steps: [0, 0, 0, 0], face: 0, strip: 0, shadow: 0, dark: 0 }
                    for (let i = 0; i < tiles.length; i++) {
                        const t = tiles[i], c = t.code, gr = c.charAt(0), now = c.charAt(1) === "v"
                        const bare = c.charAt(2) === " " && c.charAt(3) === " "
                        const where = tag + " [" + c + "] at " + t.x / t.width + "," + t.y / t.height
                        compare(t.step, fake.view.lit.charCodeAt(i) - 48, where + ": the view's step")
                        compare(t.step > 0, now, where + ": a step only where seen now")
                        count.steps[t.step]++
                        if (bare && gr === ".") {
                            const want = now ? light[t.step - 1] : String(Theme.dungeonFloorKept)
                            compare(at(img, t, 0.5, 0.5), want, where + ": the floor's tone")
                        }
                        if (bare && !now && ".# ".indexOf(gr) >= 0) { // doors, stairs, water and traps keep their drawings
                            for (const [fx, fy] of [[0.5, 0.5], [0.25, 0.7]]) verify(light.indexOf(at(img, t, fx, fy)) < 0,
                                where + ": no light tone out of sight, " + at(img, t, fx, fy))
                            count.dark++
                        }
                        if (gr === "#" && now) {
                            compare(at(img, t, 0.25, 0.3), String(Theme.dungeonWallTop), where + ": the wall's top")
                            if (t.around.charAt(2) !== "#") { compare(at(img, t, 0.5, 0.85), String(Theme.dungeonWallFace), where + ": the wall's face"); count.face++ }
                        }
                        if (bare && gr === "." && t.around.charAt(0) === "#") {
                            const fill = now ? Theme[["", "dungeonFloorNear", "dungeonFloorMid", "dungeonFloorFar"][t.step]] : Theme.dungeonFloorKept
                            compare(at(img, t, 0.5, 0.06), String(Theme.dungeonShade(fill)), where + ": the strip below a wall")
                            count.strip++
                        }
                        if (c.charAt(2) !== " ") { // the ground shadow: shade pixels along the row at its middle
                            const fill = gr === "~" && now && colour ? Theme.sky : now ? Theme[["", "dungeonFloorNear", "dungeonFloorMid", "dungeonFloorFar"][t.step]] : Theme.dungeonFloorKept
                            const shade = String(Theme.dungeonShade(fill))
                            let k = 0
                            for (let fx = 0.04; fx < 0.97; fx += 0.02) if (at(img, t, fx, 0.91) === shade) k++
                            verify(k >= 3, where + ": a ground shadow (" + k + " pixels of " + shade + ")")
                            count.shadow++
                        }
                    }
                    verify(count.steps[1] > 0 && count.steps[2] > 0 && count.steps[3] > 0, tag + ": all three steps show " + count.steps)
                    verify(count.face > 0 && count.strip > 0 && count.shadow > 0, tag + ": faces " + count.face + ", strips " + count.strip + ", shadows " + count.shadow)
                    if (n === "lit") verify(count.dark > 100, tag + ": the light scroll's level stays out of the light: " + count.dark)
                }
            }
            // The scout's wider sight gives a wider light: more tiles in the light than the soldier's.
            show("lit"); const scout = mapTiles().filter(t => t.step > 0 && t.step < 3).length
            show("open"); const soldier = mapTiles().filter(t => t.step > 0 && t.step < 3).length
            verify(scout > soldier, "the scout's light " + scout + " tiles, the soldier's " + soldier)
            Prefs.colour = true; form(false)
        }

        // Point 5 of G11: in Dark, on both forms, with Colour on and off, every line is whole and on the screen,
        // no button lies over another, every text on black ground is white (tools/qmltest/layout.js). The shots
        // deephalls-<form>-<view>[-off]-dark of view play are the ones in docs/screenshots.
        function test_darkLayout() {
            Prefs.dungeonLook = "dark"
            for (const side of [false, true]) for (const colour of [true, false]) for (const name of ["open", "play", "fight", "lit", "end"]) {
                Prefs.colour = colour
                form(side); show(name)
                const tag = (side ? "side" : "upright") + "-" + name + (colour ? "" : "-off")
                const img = name === "play" ? save("deephalls-" + tag + "-dark") : grabImage(root)
                compare(Check.problems(root, img, Theme.ink, Theme.paper).join("; "), "", tag + ": the page in the dark")
            }
            Prefs.colour = true
            form(false)
        }

        // Point 4 of G11: the screen's cost. A tile is drawn again only when its look string changes; in Dark that
        // string holds exactly what screencost_test.go counts: the code, the neighbours' grounds and the light step.
        // On an ordinary step and on the step down a stair: how much of the page turns between black and light.
        function test_screenCost() {
            Prefs.colour = true
            for (const look of ["light", "dark"]) {
                Prefs.dungeonLook = look
                show("play")
                const tiles = all(page, it => typeof it.around === "string" && it.parent.children.length > 300, [])
                compare(tiles.length, fake.view.w * fake.view.h, look + ": a tile per square")
                for (let i = 0; i < tiles.length; i++) {
                    const t = tiles[i]
                    let want = "[" + fake.view.cells[i] + "] " + fake.view.hero + " colour " + t.width + "x" + t.height
                    if (look === "dark") want += " dark [" + page.around(i) + "] " + fake.view.lit.charAt(i)
                    compare(t.look, want, look + ": the look of square " + i)
                }
            }
            for (const side of [false, true]) {
                form(side)
                for (const look of ["light", "dark"]) {
                    Prefs.dungeonLook = look
                    for (const pair of [["stepA", "stepB"], ["stairA", "stairB"]]) {
                        show(pair[0]); const a = grabImage(root)
                        show(pair[1]); const b = grabImage(root)
                        const dark = c => c.r * 0.299 + c.g * 0.587 + c.b * 0.114 < 0.5
                        let n = 0, flips = 0
                        for (let y = 1; y < root.height; y += 6) for (let x = 1; x < root.width; x += 6) {
                            n++
                            if (dark(a.pixel(x, y)) !== dark(b.pixel(x, y))) flips++
                        }
                        const share = flips / n
                        console.log("G11 point 4: " + (side ? "side" : "upright") + " " + look + " " + (pair[0] === "stepA" ? "ordinary step" : "step down a stair")
                                    + ": " + (100 * share).toFixed(1) + " % of the page turns between black and light")
                        if (pair[0] === "stepA") verify(share < 0.05, look + ": an ordinary step turns less than 5 % of the page: " + share)
                    }
                }
            }
            Prefs.dungeonLook = "dark"
            form(false)
        }

        // The Signs sheet in the dark: the grounds as on the map, the remembered wall too; it fits both forms.
        function test_darkSigns() {
            Prefs.dungeonLook = "dark"
            for (const side of [false, true]) {
                form(side); show("play")
                button("Signs").clicked(); wait(0); waitForPolish(root.Window.window, 20000)
                const sheet = all(page, it => it.okText !== undefined && it.title === "Signs", [])[0]
                verify(sheet.visible)
                const panel = sheet.children.find(k => k.radius !== undefined && k.radius > 0)
                const p = panel.mapToItem(root, 0, 0)
                verify(p.y >= 0 && p.y + panel.height <= root.height, "the sheet fits: " + p.y + " + " + panel.height + " of " + root.height)
                const tiles = all(sheet, it => typeof it.around === "string", [])
                compare(tiles.length, 25)
                compare(tiles.filter(t => t.dark).map(t => t.code).join("|"), "#v  |+v  |'v  |>v  |~v  |^v  |.r  |#r  |.v x")
                save("deephalls-" + (side ? "side" : "upright") + "-signs-dark")
                all(sheet, it => it.text === "Close" && it.clicked !== undefined, [])[0].clicked()
            }
            form(false)
        }

        // Review U: in the Dark look a closing sheet, a stair and the end of a run ask for one full refresh (the
        // panel keeps traces when black and white change places); a step and the Light look ask for none.
        function test_darkRefresh() {
            Prefs.dungeonLook = "dark"; form(false); show("play")
            const signs = all(page, it => it.okText !== undefined && it.title === "Signs", [])[0]
            const close = () => all(signs, it => it.text === "Close" && it.clicked !== undefined, [])[0].clicked()
            let n = fake.redraws
            button("Signs").clicked(); wait(0); waitForPolish(root.Window.window, 20000); after(500)
            compare(fake.redraws, n, "an opening sheet asks for none")
            close()
            compare(fake.redraws, n + 1, "a closing sheet")
            const deeper = JSON.parse(JSON.stringify(V.play)); deeper.depth++
            n = fake.redraws; fake.view = deeper; wait(0); waitForPolish(root.Window.window, 20000)
            compare(fake.redraws, n + 1, "a stair")
            n = fake.redraws; fake.view = JSON.parse(JSON.stringify(deeper)); wait(0); waitForPolish(root.Window.window, 20000)
            compare(fake.redraws, n, "a step")
            const over = JSON.parse(JSON.stringify(deeper)); over.over = "loss"
            n = fake.redraws; fake.view = over; wait(0); waitForPolish(root.Window.window, 20000)
            verify(fake.redraws > n, "the end of a run")
            Prefs.dungeonLook = "light"; show("play")
            n = fake.redraws
            button("Signs").clicked(); wait(0); waitForPolish(root.Window.window, 20000); close()
            fake.view = deeper; wait(0); waitForPolish(root.Window.window, 20000)
            compare(fake.redraws, n, "the Light look asks for none")
            Prefs.dungeonLook = "dark"; show("play")
        }

        // Review U: a thing on dark ground has a white ring round it; the mark where a foe stood shows on a
        // square that is black.
        Component { id: oneTile; Tile { width: 120; height: 120; dark: true; z: 99 } }
        function test_ringOnDark() {
            Prefs.dungeonLook = "dark"; form(false); show("play")
            const white = String(Theme.dungeonOnDark)
            const t = oneTile.createObject(root, { code: ".r* ", around: "....", x: 300, y: 300 })
            const ring = () => {
                const img = grabImage(root)
                let n = 0
                for (let i = 0; i < 8; i++) { // just outside the gold disc's outline (Tile.qml: halo, disc)
                    const a = i * Math.PI / 4, r = (0.44 + 0.035) * 120
                    if (String(img.pixel(Math.round(360 + r * Math.cos(a)), Math.round(360 + r * Math.sin(a)))) === white) n++
                }
                return n
            }
            const dash = () => {
                const img = grabImage(root)
                let n = 0
                for (let y = 300; y < 420; y++) for (let x = 300; x < 420; x++) if (String(img.pixel(x, y)) === white) n++
                return n
            }
            // A new canvas paints a frame after it is ready: the check waits for its picture, 20 s are a guard.
            tryVerify(() => ring() === 8, 20000, "the white ring round the heart stone on remembered floor")
            let paints = 0
            const painted = () => paints++
            t.painted.connect(painted)
            t.code = "   x"
            tryVerify(() => paints > 0, 20000, "the tile paints its new code")
            t.painted.disconnect(painted)
            tryVerify(() => dash() > 100, 20000, "the dashed ring on an unknown square is white")
            t.destroy()
        }

        // Point 1 of G11: the New sheet has the Dungeon look row; Start keeps the choice; the sheet fits the screen.
        function test_newSheetLook() {
            for (const side of [false, true]) {
                form(side); show("play")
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
                save("deephalls-" + (side ? "side" : "upright") + "-new")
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

        // A number and its noun agree in the Hall: "1 turn", "2 turns".
        function test_numberWords() {
            const v = JSON.parse(JSON.stringify(V.play))
            const run = { seed: 4, won: false, hero: "healer", diff: 1, depth: 2, turns: 1, gold: 0, cause: "a gloom owl" }
            v.hall = [run, Object.assign({}, run, { turns: 2 }), Object.assign({}, run, { won: true, cause: "", depth: 8, turns: 1 })]
            fake.view = v; settle()
            all(page, it => it.text === "Hall" && it.clicked !== undefined && shown(it), [])[0].clicked(); wait(0); waitForPolish(root.Window.window, 20000)
            const lines = all(page, it => typeof it.text === "string" && it.text.indexOf("Dungeon 4") === 0 && shown(it), []).map(it => it.text)
            for (const s of all(page, it => it.okText !== undefined && it.visible, [])) s.visible = false
            wait(0); waitForPolish(root.Window.window, 20000)
            compare(lines.join(" | "), ["Dungeon 4, healer, normal: fell on depth 2 to a gloom owl, 1 turn", "Dungeon 4, healer, normal: fell on depth 2 to a gloom owl, 2 turns", "Dungeon 4, healer, normal: won, 1 turn"].join(" | "))
        }
    }
}
