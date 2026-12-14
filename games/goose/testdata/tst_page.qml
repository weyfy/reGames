import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as Views

// Goose race lies whole on the page in every scene (testdata/views.js, written by TestQmlViews), upright and on its
// side: all 64 cells of the spiral on the page with their numbers, each cell at least 88 px a side (the app's
// smallest tapped cell, the nonogram's 15 by 15, is about 80 px); every goose inside its field, no two geese on
// top of each other; the seat bands whole on the page and off the board; the dice pad when a person throws here;
// the widest band of bare paper under 15 % of the height in play; the buttons on the page and a finger high. Then
// the taps: the Roll button, two typed dice and Enter, a field's rule, the seat that waits on two tablets sends
// nothing. The New sheet: geese, who, dice, the end; Start gives the options. Last, no warning from any scene to
// any other.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/goose/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "goose"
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
    function board() { return find(page, o => o.fx !== undefined && o.fy !== undefined) }
    function fields() { return all(board(), o => o.reached !== undefined && o.kind !== undefined, []) }
    function geese() { return all(board(), o => o.mates !== undefined, []) }
    function bands() { return all(page, o => o.showUndo !== undefined && o.place !== undefined, []) }
    function pad() { return find(page, o => o.entered !== undefined && o.rolled !== undefined) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function rect(o) { return o.mapToItem(root, Qt.rect(0, 0, o.width, o.height)) }
    function onPage(o) {
        const p = rect(o)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + p.width <= root.width + 0.5 && p.y + p.height <= root.height + 0.5
    }
    function meets(a, b) { return a.x < b.x + b.width - 0.5 && b.x < a.x + a.width - 0.5 && a.y < b.y + b.height - 0.5 && b.y < a.y + a.height - 0.5 }
    function inside(a, b) { return a.x >= b.x - 0.5 && a.y >= b.y - 0.5 && a.x + a.width <= b.x + b.width + 0.5 && a.y + a.height <= b.y + b.height + 0.5 }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    // The widest band across the page, under the bar, where no cell, band, word, pad or button lies.
    function band() {
        const inked = all(page, o => o.reached !== undefined && o.kind !== undefined
            || o.showUndo !== undefined && o.place !== undefined
            || o.entered !== undefined && o.rolled !== undefined
            || o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, [])
        const spans = inked.map(o => { const p = rect(o); return [p.y, p.y + p.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Goose race" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }

    TestCase {
        name: "GooseRacePage"
        when: windowShown

        // A tap on the middle of field f.
        function tapField(f) {
            const bd = board(), c = page.cells[f]
            mouseClick(bd, (c[1] + 0.5) * page.cellW, (c[0] + 0.5) * page.cellH)
        }
        function shoot(name) {
            wait(fake.view && fake.view.over ? 900 : 450) // the end card waits up to 0.7 s for the helper's reading
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) {
            const v = JSON.parse(JSON.stringify(Views.views[name]))
            if (v.duo) // the link the room's side adds: Anna (the first seat) and Ben at a table of two tablets
                v.link = { state: "play", text: "", note: "", pending: false, trying: false, together: true, over: false,
                    with: v.duo.side === 0 ? "Ben" : "Anna", code: "", address: "", hint: "", seat: v.duo.side, names: ["Anna", "Ben"], signs: [0, 1], wins: [0, 0] }
            fake.view = v; page.info = -1; wait(0); waitForPolish(root.Window.window, 20000)
        }
        readonly property var names: ["start", "real", "mid", "crowd", "over", "duo", "duoMine"]

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of names) {
                    show(name)
                    const v = fake.view, side = land ? "on its side" : "upright", at = name + ", " + side
                    const bd = board()
                    verify(bd !== null && onPage(bd), at + ": the board lies on the page")
                    verify(page.cellW >= 88 && page.cellH >= 88, at + ": a cell is " + page.cellW + " by " + page.cellH + " px")
                    const fs = fields()
                    compare(fs.length, 64, at + ": the start and 63 fields")
                    for (const f of fs) verify(onPage(f), at + ": each field lies on the page")
                    // Each field shows its number (the start its word), and the special ones their word.
                    for (let f = 1; f <= 63; f++) {
                        const lab = find(fs[f], o => o.font !== undefined && o.text !== undefined && o.contentHeight !== undefined)
                        verify(lab && String(lab.text).split(" ")[0] === String(f), at + ": field " + f + " shows its number")
                        verify(lab.contentWidth <= lab.width + 0.5, at + ": the number and word of field " + f + " fit: " + lab.text)
                    }
                    for (const [f, w] of [[6, "bridge"], [19, "inn"], [31, "well"], [42, "maze"], [52, "prison"], [58, "death"], [63, "end"]])
                        verify(find(fs[f], o => o.text === f + " " + w) !== null, at + ": field " + f + " says " + w)
                    // The spiral: field f + 1 is a neighbour of field f.
                    for (let f = 0; f < 63; f++) {
                        const a = page.cells[f], b = page.cells[f + 1]
                        compare(Math.abs(a[0] - b[0]) + Math.abs(a[1] - b[1]), 1, at + ": field " + (f + 1) + " follows " + f)
                    }
                    // The geese: one per player, inside its field, none on top of another.
                    const gs = geese()
                    compare(gs.length, v.players.length, at + ": a goose per player")
                    for (const g of gs) {
                        const r = rect(g)
                        verify(inside(r, rect(fs[g.p.at])), at + ": the goose " + g.seat + " stands inside field " + g.p.at)
                        verify(g.size >= 40, at + ": a goose of " + g.size + " px")
                        for (const o of gs) verify(o === g || !meets(r, rect(o)), at + ": geese on one field stand apart")
                    }
                    // The seat bands: one per player, whole on the page, off the board, apart.
                    const bs = bands(), br = rect(bd)
                    compare(bs.length, v.players.length, at + ": a band per player")
                    for (const b of bs) {
                        const r = rect(b)
                        verify(onPage(b), at + ": the band " + b.name + " lies on the page")
                        verify(!meets(r, br), at + ": the band " + b.name + " is off the board")
                        for (const o of bs) verify(o === b || !meets(r, rect(o)), at + ": the bands do not overlap")
                    }
                    // The dice pad: when a person throws on this tablet, on the page, off the board and the bands.
                    const p = pad(), want = !v.over && v.roll && (v.duo ? v.duo.mine : true)
                    compare(p !== null, want, at + ": the dice pad")
                    if (p) {
                        verify(onPage(p) && !meets(rect(p), br), at + ": the pad lies on the page, off the board")
                        for (const b of bs) verify(!meets(rect(p), rect(b)), at + ": the pad is off the band " + b.name)
                    }
                    const btns = all(page, o => o.strong !== undefined && o.clicked !== undefined, [])
                    verify(btns.length >= 2, at + ": the buttons are found")
                    for (const b of btns) verify(onPage(b) && b.height >= Theme.touch * fake.u - 0.5, at + ": " + b.text + " lies on the page, a finger high")
                    compare(button("Undo") !== null, !v.duo, at + ": Undo at one tablet only")
                    const bare = band()
                    console.log("goose " + at + ": cells " + page.cellW + " x " + page.cellH + " px (" + (page.cellW / 229 * 25.4).toFixed(1)
                        + " x " + (page.cellH / 229 * 25.4).toFixed(1) + " mm), geese " + gs.map(g => g.size).join("/") + " px; widest bare band "
                        + bare + " px of " + root.height + " (" + (100 * bare / root.height).toFixed(1) + " %)")
                    if (!v.over) verify(bare < 0.15 * root.height, at + ": the widest bare band is " + bare + " px of " + root.height)
                    if (v.over && !v.duo) {
                        const end = page.children.filter(o => o.winWord !== undefined)[0]
                        tryVerify(() => end.visible, 20000, at + ": the end card comes")
                        compare(end.result, v.won === 0 ? "win" : "loss", at + ": the person's win or loss")
                        verify(end.text.split("\n").length === v.players.length, at + ": a line per goose: " + end.text)
                        // A band says Home only for a goose on field 63; the last racer says where it stands.
                        for (const b of bs) {
                            const p = v.players[b.seat === undefined ? -1 : v.players.findIndex(q => q.colour === b.seat)]
                            verify(!!p, at + ": a band for each goose")
                            if (p.place > 0) verify((b.line.indexOf("Home") >= 0) === (p.at === 63), at + ": " + b.name + " at " + p.at + " says " + b.line)
                        }
                    }
                    shoot("goose-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        function test_taps() {
            for (const land of [false, true]) {
                turn(land)
                // The tablet throws: one Roll button.
                show("start")
                verify(button("Roll the dice") !== null, "the tablet throws: a Roll button")
                button("Roll the dice").clicked()
                compare(lastAct(), { roll: [] })
                // Real dice: tap 3, then 5, then Enter.
                show("real")
                const p = pad()
                for (const n of [3, 5]) {
                    const face = find(p, o => o.value === n && o.held !== undefined && o.children.some(c => c.clicked !== undefined))
                    verify(face !== null, "the die face " + n)
                    mouseClick(face)
                }
                compare(p.picked, [3, 5])
                button("Enter").clicked()
                compare(lastAct(), { roll: [3, 5] })
                // A field's rule: a tap shows it under the board and sends nothing; a second tap takes it away.
                const n = fake.acts.length
                tapField(31)
                compare(page.info, 31, "a tap on a field chooses it")
                verify(find(page, o => String(o.text).indexOf("Field 31, the well") === 0) !== null, "the rule of the well shows")
                tapField(31)
                compare(page.info, -1)
                tapField(0)
                verify(find(page, o => String(o.text).indexOf("The start") === 0) !== null, "the rule of the start shows")
                tapField(63)
                verify(find(page, o => String(o.text).indexOf("Field 63, the end") === 0) !== null, "the rule of the end shows")
                compare(fake.acts.length, n, "a field's rule sends nothing")
                button("Undo").clicked()
                compare(lastAct(), { undo: true })
                // Two tablets: the seat that waits has no pad; the one that throws taps Roll.
                show("duo")
                compare(pad(), null, "the seat that waits: no pad")
                show("duoMine")
                button("Roll the dice").clicked()
                compare(lastAct(), { roll: [] }, "the seat that throws sends its throw")
            }
            turn(false)
        }

        // The New sheet: the count of geese, who sits where, the dice, how the game ends.
        function test_newSheet() {
            turn(false)
            show("start")
            button("New").clicked()
            wait(0); waitForPolish(root.Window.window, 20000)
            const count = find(page, o => o.title === "Geese" && o.options !== undefined)
            const dice = find(page, o => o.title === "Dice" && o.options !== undefined)
            verify(count !== null && dice !== null, "the rows Geese and Dice")
            compare(count.options.map(o => o[0]), [2, 3, 4, 5, 6])
            compare(dice.value, "tablet", "the dice of the game on screen")
            find(count, o => o.text === "6" && o.clicked !== undefined).clicked()
            wait(0)
            const ends = find(page, o => o.title === "The game ends" && o.options !== undefined)
            verify(ends !== null, "with more than two geese: how the game ends")
            find(ends, o => o.text === "When the places are clear" && o.clicked !== undefined).clicked()
            find(dice, o => o.text === "Real dice: tap the numbers" && o.clicked !== undefined).clicked()
            button("Start").clicked()
            compare(fake.lastNew.players.length, 6)
            compare(fake.lastNew.players.map(p => p.side), ["near", "left", "far", "right", "near", "left"])
            compare(fake.lastNew.finish, "places")
            compare(fake.lastNew.dice, "real")
            compare(new Set(fake.lastNew.players.map(p => p.colour)).size, 6, "six colours")
            compare(fake.lastNew.players[0].tablet, false, "the first seat: the person who was")
            compare(fake.lastNew.players[1].tablet && fake.lastNew.players[1].level, 1, "the tablet who was, at the one level")
            // Two geese: the second seat's who runs the tablet, the other tablet, a person.
            button("New").clicked()
            wait(0); waitForPolish(root.Window.window, 20000)
            find(find(page, o => o.title === "Geese" && o.options !== undefined), o => o.text === "2" && o.clicked !== undefined).clicked()
            wait(0)
            const who = () => all(page, o => o.objectName === "who", [])
            compare(who().map(b => b.text), ["A person", "The tablet"])
            who()[1].clicked()
            compare(who().map(b => b.text), ["This tablet", "The other tablet"], "two tablets")
            who()[1].clicked()
            compare(who().map(b => b.text), ["A person", "A person"])
            button("Start").clicked()
            compare(fake.lastNew.finish, "first")
            compare(fake.lastNew.players.length, 2)
            compare(fake.lastNew.players.map(p => p.tablet), [false, false])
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
