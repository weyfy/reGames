import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as Views

// Star jumps lies whole on the page in every scene (testdata/views.js, written by TestQmlViews), upright and on its
// side: every peg on its hole and on the page; the distance of two holes at least 88 px (9.8 mm; the app's
// smallest tapped cell is the nonogram's 15 by 15 at about 80 px, and the square's 16 holes cannot get more than
// 90 on a side of 1620 px); the seat bands whole on the page and off every hole (upright, the star's stand in its
// corners); the widest band of bare paper under 15 % of the height in play; the buttons on the page and a finger
// high. Then the taps: a peg, its rings, a ring sends the move; a tap on a hole without a ring moves nothing; on two
// tablets the seat that waits sends nothing. The New sheet: board, sides, who, the end; Start gives the options.
// Last, no warning from any scene to any other.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/starjumps/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "starjumps"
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
    function board() { return find(page, o => o.holeAt !== undefined) }
    function holes() { return all(board(), o => o.peg !== undefined && o.aim !== undefined, []) }
    function pegs() { return all(board(), o => o.seat !== undefined && o.marked !== undefined && o.calm !== undefined, []) }
    function rings() { return holes().filter(h => h.aim) }
    function bands() { return all(page, o => o.showUndo !== undefined && o.place !== undefined, []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function rect(o) { return o.mapToItem(root, Qt.rect(0, 0, o.width, o.height)) }
    function onPage(o) {
        const p = rect(o)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + p.width <= root.width + 0.5 && p.y + p.height <= root.height + 0.5
    }
    function meets(a, b) { return a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The widest band across the page, under the bar, where no hole, band, word or button lies.
    function band() {
        const inked = all(page, o => o.peg !== undefined && o.aim !== undefined
            || o.showUndo !== undefined && o.place !== undefined
            || o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, [])
        const spans = inked.map(o => { const p = rect(o); return [p.y, p.y + p.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Star jumps" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }

    TestCase {
        name: "StarJumpsPage"
        when: windowShown

        // A tap on hole h of the board.
        function tapHole(h) { const bd = board(); mouseClick(bd, bd.cx(h), bd.cy(h)) }
        function shoot(name) {
            wait(fake.view && fake.view.over ? 900 : 450) // the end card waits up to 0.7 s for the helper's reading
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) {
            const v = JSON.parse(JSON.stringify(Views.views[name]))
            if (v.duo) // the link the room's side adds: Anna (the first side) and Ben at a table of two tablets
                v.link = { state: "play", text: "", note: "", pending: false, trying: false, together: true, over: false,
                    with: v.duo.side === 0 ? "Ben" : "Anna", code: "", address: "", hint: "", seat: v.duo.side, names: ["Anna", "Ben"], signs: [0, 1], wins: [0, 0] }
            fake.view = v; page.pick = -1; wait(0); waitForPolish(root.Window.window, 20000)
        }
        readonly property var names: ["start", "mid", "six", "square", "square2", "over", "sixOver", "duo", "duoMine"]

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of names) {
                    show(name)
                    const v = fake.view, side = land ? "on its side" : "upright", at = name + ", " + side
                    const bd = board()
                    verify(bd !== null && onPage(bd), at + ": the board lies on the page")
                    verify(bd.p >= 88, at + ": two holes are " + bd.p.toFixed(1) + " px apart")
                    const hs = holes()
                    compare(hs.length, v.places.length, at + ": every hole")
                    for (const h of hs) verify(onPage(h), at + ": each hole lies on the page")
                    const ps = pegs()
                    compare(ps.length, v.pegs.filter(x => x >= 0).length, at + ": a peg on each full hole")
                    compare(ps.length, v.players.length * (v.shape === "star" ? 10 : v.players.length === 2 ? 19 : 13), at + ": every side's pegs")
                    // The pegs that may move carry a ring when a person on this tablet moves.
                    const mine = !v.over && (v.duo ? v.duo.mine : v.mine)
                    compare(ps.filter(p => p.marked).length, mine ? Object.keys(v.reach).length : 0, at + ": a ring on each peg that may move")
                    // The seat bands: one per side, whole on the page, on no hole.
                    const bs = bands()
                    compare(bs.length, v.players.length, at + ": a band per side")
                    for (const b of bs) {
                        verify(onPage(b), at + ": the band " + b.name + " lies on the page")
                        const r = rect(b)
                        for (const h of hs) verify(!meets(r, rect(h)), at + ": the band " + b.name + " covers no hole")
                        for (const o of bs) verify(o === b || !meets(r, rect(o)), at + ": the bands do not overlap")
                    }
                    const btns = all(page, o => o.strong !== undefined && o.clicked !== undefined, [])
                    verify(btns.length >= 2, at + ": the buttons are found")
                    for (const b of btns) verify(onPage(b) && b.height >= Theme.touch * fake.u - 0.5, at + ": " + b.text + " lies on the page, a finger high")
                    compare(button("Undo") !== null, !v.duo, at + ": Undo at one tablet only")
                    const bare = band()
                    console.log("starjumps " + at + ": holes " + bd.p.toFixed(1) + " px apart (" + (bd.p / 229 * 25.4).toFixed(1)
                        + " mm), peg " + Math.round(bd.p * 0.84) + " px; widest bare band " + bare + " px of " + root.height
                        + " (" + (100 * bare / root.height).toFixed(1) + " %)")
                    if (!v.over) verify(bare < 0.15 * root.height, at + ": the widest bare band is " + bare + " px of " + root.height)
                    if (v.over && !v.duo) {
                        const end = page.children.filter(o => o.winWord !== undefined)[0]
                        tryVerify(() => end.visible, 20000, at + ": the end card comes")
                        compare(end.result, v.rank[0] === 0 ? "win" : "loss", at + ": the person's win or loss")
                        verify(end.text.split("\n").length === v.players.length, at + ": a line per side: " + end.text)
                    }
                    shoot("starjumps-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        function test_taps() {
            for (const land of [false, true]) {
                turn(land)
                show("start")
                const v = fake.view
                const from = +Object.keys(v.reach)[0]
                tapHole(from)
                compare(page.chosen, from, "a tap on a ringed peg chooses it")
                compare(rings().length, v.reach[from].length, "a ring on each hole the peg may reach")
                tapHole(from)
                compare(page.chosen, -1, "a second tap puts it back")
                tapHole(from)
                const empty = v.pegs.findIndex((x, h) => x < 0 && v.reach[from].indexOf(h) < 0)
                const before = fake.acts.length
                tapHole(empty)
                compare(fake.acts.length, before, "a hole without a ring sends nothing")
                compare(page.chosen, from, "and the peg stays chosen")
                const to = v.reach[from][v.reach[from].length - 1]
                tapHole(to)
                compare(lastAct(), { move: [from, to] })
                compare(page.chosen, -1)
                // The tablet's peg: no choice.
                const theirs = v.pegs.indexOf(1)
                tapHole(theirs)
                compare(page.chosen, -1, "a peg of the other side is not chosen")
                show("duo")
                const n = fake.acts.length, w = fake.view
                const p = w.pegs.indexOf(w.duo.side)
                tapHole(p)
                compare(fake.acts.length, n, "the seat that waits: no tap moves")
                compare(page.chosen, -1)
                show("duoMine")
                const m = fake.view, f = +Object.keys(m.reach)[0]
                tapHole(f)
                tapHole(m.reach[f][0])
                compare(lastAct(), { move: [f, m.reach[f][0]] }, "the seat that moves sends its move")
                show("start")
                button("Undo").clicked()
                compare(lastAct(), { undo: true })
            }
            turn(false)
        }

        // The New sheet: the board, the number of sides, who sits where, how the game ends.
        function test_newSheet() {
            turn(false)
            show("start")
            button("New").clicked()
            wait(0); waitForPolish(root.Window.window, 20000)
            const shape = find(page, o => o.title === "Board" && o.options !== undefined)
            const sides = find(page, o => o.title === "Sides" && o.options !== undefined)
            verify(shape !== null && sides !== null, "the rows Board and Sides")
            compare(sides.options.map(o => o[0]), [2, 3, 4, 6], "the star: 2, 3, 4 or 6 sides")
            find(sides, o => o.text === "6" && o.clicked !== undefined).clicked()
            wait(0)
            const ends = find(page, o => o.title === "The game ends" && o.options !== undefined)
            verify(ends !== null, "with more than two sides: how the game ends")
            find(ends, o => o.text === "When the places are clear" && o.clicked !== undefined).clicked()
            button("Start").clicked()
            compare(fake.lastNew.players.length, 6)
            compare(fake.lastNew.players.map(p => p.side), ["near", "left", "far", "right", "near", "left"])
            compare(fake.lastNew.board, "star")
            compare(fake.lastNew.finish, "places")
            compare(new Set(fake.lastNew.players.map(p => p.colour)).size, 6, "six colours")
            compare(fake.lastNew.players[0].tablet, false, "the first seat: the person who was")
            compare(fake.lastNew.players[1].tablet && fake.lastNew.players[1].level, 2, "the tablet who was")
            // The square takes 2 or 4: from 6 the count falls to 4; the end row goes with two.
            button("New").clicked()
            wait(0); waitForPolish(root.Window.window, 20000)
            const shape2 = find(page, o => o.title === "Board" && o.options !== undefined)
            find(shape2, o => o.text === "Square, 19 or 13 pegs a side" && o.clicked !== undefined).clicked()
            wait(0)
            compare(find(page, o => o.title === "Sides" && o.options !== undefined).options.map(o => o[0]), [2, 4], "the square: 2 or 4 sides")
            find(find(page, o => o.title === "Sides" && o.options !== undefined), o => o.text === "2" && o.clicked !== undefined).clicked()
            wait(0)
            // The second seat's who: the tablet at level 1, 2, 3, then the other tablet.
            const who = () => all(page, o => o.objectName === "who", [])
            compare(who().map(b => b.text)[0], "A person")
            who()[1].clicked() // level 3
            who()[1].clicked() // the other tablet
            compare(who().map(b => b.text), ["This tablet", "The other tablet"], "two tablets")
            who()[1].clicked() // a person again
            who()[1].clicked() // the tablet, level 1
            button("Start").clicked()
            compare(fake.lastNew.board, "square")
            compare(fake.lastNew.finish, "first")
            compare(fake.lastNew.players.length, 2)
            compare(fake.lastNew.players[1].tablet, true)
            compare(fake.lastNew.players[1].level, 1)
        }

        // Six sides upright at the end: every band's name stands whole, in colour and with colour off.
        function test_bandNames() {
            turn(false)
            for (const colour of [true, false]) {
                Prefs.colour = colour
                show("sixOver")
                const bs = bands()
                compare(bs.length, 6, "six bands")
                for (const b of bs) {
                    const name = find(b, o => o.truncated !== undefined && o.text === b.name)
                    verify(name !== null, "the name " + b.name + " is found")
                    verify(!name.truncated, "the name " + b.name + " is cut, colour " + colour)
                }
                shoot("starjumps-sixOver-names" + (colour ? "" : "-off"))
            }
            Prefs.colour = true
        }

        // From each scene straight to each other, and to no view: the page warns of nothing.
        function test_no_warning() {
            failOnWarning(/Page\.qml|TypeError|ReferenceError/)
            for (const land of [false, true]) {
                turn(land)
                for (const from of names) {
                    for (const to of names.concat([""])) {
                        show(from)
                        if (to === "") { fake.view = null; wait(0); waitForPolish(root.Window.window, 20000) } else show(to)
                    }
                }
            }
            show("start")
            turn(false)
        }
    }
}
