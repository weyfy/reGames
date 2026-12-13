import QtQuick
import QtTest
import "../../shell"
import "../../games/sprouts" as Game
import "views_sprouts.js" as Views

// The Sprouts page over the views of views_sprouts.js (written by TestQmlViews, games/sprouts/views_test.go):
// "fresh", "play", "drawing", "refused", "pend", "two", "end", "loss", "noroom" and "draw" (and, on two tablets,
// "caller", "called", "fits", "fitsOther", "show", "showCaller", "showRefused" and "askedRefused"). Each scene,
// upright and on its side: the pad is square and fills the page's short side; every dot sits on the pad where the
// grid has it, at one scale both ways (the drawing keeps its shape when the tablet turns), and shows its free ends;
// the bar says the view's line; the end card only at the end, with its words. Then the pen: a drawn line goes out in
// pieces and a lift, the first piece marked as the start, and stays on the pad until the judged line comes; a
// refused line goes with one repaint of the pen's layer and nothing else, and its sentence shows; the new dot slides
// to a tap on its line, and Done sends it. When the tablet finds no line, Call a draw shows; on two tablets the
// other player answers Agree or A line fits; a draw ends with the card "A draw". One call a turn: after A line fits
// the caller draws, or taps Show me a line, and the other player draws it for them or agrees.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_sprouts.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "sprouts" }
    Game.Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function named(n) { return find(page, o => o.objectName === n) }
    function dots() { return all(page, o => o.objectName === "dot", []) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function cutButtons() {
        return all(page, o => o.strong !== undefined && o.clicked !== undefined && o.width > 0, [])
            .filter(b => { const t = find(b, x => x.truncated !== undefined); return t !== null && t.truncated }).map(b => b.text)
    }
    function bar() { return find(page, o => o.title === "Sprouts" && o.status !== undefined) }
    function endCard() { return find(page, o => o.drawWord === "A draw") }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function acts(from) { return fake.acts.slice(from).map(a => JSON.parse(a)) }
    // The centre of an item in the pad's frame.
    function centre(o) { const p = o.mapToItem(named("pad"), o.width / 2, o.height / 2); return [p.x, p.y] }
    function paints() {
        return { ink: named("ink").paints, pend: named("pendLine").paints, live: named("live").paints,
                 dots: dots().reduce((n, d) => n + d.paints, 0) }
    }

    TestCase {
        name: "SproutsPage"
        when: windowShown

        function shoot(name) {
            wait(0); waitForPolish(root.Window.window, 20000)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
            wait(0); waitForPolish(root.Window.window, 20000)
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); fake.noticeText = ""; wait(0); waitForPolish(root.Window.window, 20000) }
        // A hand's line through grid points: pressed, moved in steps of 5 units, lifted.
        function drawLine(via) {
            const pad = named("pad"), s = pad.width / 1000
            mousePress(pad, via[0][0] * s, via[0][1] * s)
            for (let i = 0; i + 1 < via.length; i++) {
                const a = via[i], b = via[i + 1], n = Math.max(1, Math.round(Math.hypot(b[0] - a[0], b[1] - a[1]) / 5))
                for (let k = 1; k <= n; k++)
                    mouseMove(pad, (a[0] + (b[0] - a[0]) * k / n) * s, (a[1] + (b[1] - a[1]) * k / n) * s, -1, Qt.LeftButton)
            }
            const e = via[via.length - 1]
            mouseRelease(pad, e[0] * s, e[1] * s)
            wait(0); waitForPolish(root.Window.window, 20000)
        }

        function init() { turn(false); fake.togetherLive = false; fake.view = null; wait(0); waitForPolish(root.Window.window, 20000) }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["fresh", "play", "drawing", "refused", "pend", "two", "end", "loss", "noroom", "draw"]) {
                    show(name)
                    const v = fake.view, at = name + ", " + (land ? "on its side" : "upright")
                    const pad = named("pad")
                    compare(pad.width, pad.height, at + ": the pad is square")
                    verify(onPage(pad), at + ": the pad lies on the page")
                    const room = Math.min(root.width, root.height - bar().height)
                    verify(pad.width >= 0.85 * room, at + ": the pad fills the page's short side: " + pad.width + " of " + room)
                    const ds = dots()
                    compare(ds.length, v.pts.length / 3, at + ": one dot each")
                    const s = pad.width / v.grid
                    ds.forEach((d, i) => {
                        const c = centre(d)
                        verify(Math.abs(c[0] - v.pts[3 * i] * s) <= 1 && Math.abs(c[1] - v.pts[3 * i + 1] * s) <= 1,
                               at + ": dot " + i + " sits where the grid has it, at one scale both ways")
                        compare(d.free, v.pts[3 * i + 2], at + ": dot " + i + " shows its free ends")
                        verify(onPage(d), at + ": dot " + i + " lies on the page")
                    })
                    verify(ds.every(d => d.width >= 40), at + ": the dots are large: " + ds[0].width + " px")
                    compare(bar().status, v.note !== "" ? v.note : v.status, at + ": the bar says the view's line")
                    compare(cutButtons(), [], at + ": every button word whole")
                    for (const b of ["Undo", "New game"]) verify(button(b) !== null && onPage(button(b)) && button(b).height >= Theme.touch, at + ": " + b + " on the page")
                    compare(button("Done") !== null, v.pend.length > 0, at + ": Done only with a judged line")
                    const nd = named("newDot")
                    compare(nd !== null, v.pend.length > 0, at + ": the new dot only on a judged line")
                    if (nd !== null) {
                        const c = centre(nd)
                        verify(Math.abs(c[0] - v.pend[2 * v.k] * s) <= 1 && Math.abs(c[1] - v.pend[2 * v.k + 1] * s) <= 1, at + ": the new dot at the line's middle")
                    }
                    compare(named("note") !== null, v.note !== "", at + ": the refusal's sentence beside the pad")
                    compare(named("callDraw") !== null, name === "noroom", at + ": Call a draw only when the tablet finds no line")
                    if (named("callDraw") !== null) verify(onPage(named("callDraw")) && named("callDraw").height >= Theme.touch, at + ": Call a draw on the page")
                    compare(named("agree") !== null || named("fits") !== null, false, at + ": no answer without a call")
                    compare(named("showMe"), null, at + ": no Show me a line without the answer A line fits")
                    if (v.over) tryVerify(() => endCard() !== null, 20000, at + ": the end card comes")
                    const want = { two: "win", end: "win", loss: "loss", draw: "draw" }[name] || ""
                    compare(endCard() !== null ? endCard().result : "", want, at + ": the end card only at the end")
                    if (endCard() !== null) verify(onPage(endCard()), at + ": the end card lies on the page")
                    shoot("sprouts-" + name + (land ? "-side" : ""))
                    if (name === "pend") console.log(at + ": pad " + pad.width + " px (" + (pad.width / 229 * 25.4).toFixed(0) + " mm), "
                        + (s * 1000 / 1000).toFixed(2) + " px a unit, dot " + ds[0].width + " px (" + (ds[0].width / 229 * 25.4).toFixed(1) + " mm)")
                }
            }
        }

        // A drawn line goes out in pieces of at most 40 points and a lift; the pen's line stays while pieces come
        // in and goes when the judged line comes; the kept lines and the dots do not paint again.
        function test_drawnLine() {
            show("play")
            const n = fake.acts.length
            drawLine([[330, 500], [330, 700], [670, 700], [670, 500]])
            const sent = acts(n)
            verify(sent.length >= 3, "pieces and a lift: " + sent.length)
            compare(sent[0].start, true, "the first piece starts a new line, so no older draft stays")
            verify(sent.slice(1).every(a => a.start === undefined), "only the first piece is marked")
            compare(sent[sent.length - 1], { lift: true }, "the lift comes last")
            const pts = []
            for (const a of sent.slice(0, -1)) {
                verify(a.pen !== undefined && a.pen.length >= 2 && a.pen.length <= 80 && a.pen.length % 2 === 0, "a piece of at most 40 points")
                pts.push(...a.pen)
            }
            verify(Math.abs(pts[0] - 330) <= 1 && Math.abs(pts[1] - 500) <= 1, "the line starts where the pen touched")
            verify(Math.abs(pts[pts.length - 2] - 670) <= 1 && Math.abs(pts[pts.length - 1] - 500) <= 1, "the line ends where the pen lifted")
            const live = named("live")
            verify(live.dirty, "the pen's line shows")
            show("drawing")
            verify(live.dirty, "the pen's line stays while pieces come in")
            const before = paints()
            show("pend")
            verify(!live.dirty, "the pen's line goes when the judged line comes")
            wait(0); waitForPolish(root.Window.window, 20000)
            const after = paints()
            compare(after.ink, before.ink, "the kept lines do not paint again")
            compare(after.dots, before.dots, "the dots do not paint again")
            compare(after.pend, before.pend + 1, "the judged line paints once")
            compare(after.live, before.live + 1, "the pen's layer is wiped once")
        }

        // A refused line goes with one repaint of the pen's layer; its sentence shows in the bar and beside the pad.
        function test_refusedLine() {
            show("play")
            drawLine([[330, 500], [330, 700], [420, 440], [670, 700], [670, 500]])
            wait(0); waitForPolish(root.Window.window, 20000)
            const before = paints()
            show("refused")
            wait(0); waitForPolish(root.Window.window, 20000)
            const after = paints()
            compare(after.live, before.live + 1, "one repaint of the pen's layer")
            compare(after.ink, before.ink, "the kept lines stay as they are")
            compare(after.dots, before.dots, "the dots stay as they are")
            compare(after.pend, before.pend, "no judged line")
            compare(named("note").text, "The line crosses another line.", "the sentence beside the pad")
            compare(bar().status, "The line crosses another line.", "the sentence in the bar")
            verify(!named("live").dirty)
            shoot("sprouts-refused-after")
        }

        // The new dot: a tap on the pad puts it on the nearest place of the judged line; Done sends that place.
        function test_newDot() {
            show("pend")
            const v = fake.view, pad = named("pad"), s = pad.width / v.grid
            const k = v.spots[0]
            verify(k !== v.k)
            compare(named("newDot").free, 1, "the new dot shows one free end, the one it keeps when the line is drawn")
            mouseClick(pad, v.pend[2 * k] * s, v.pend[2 * k + 1] * s)
            compare(page.hk, k, "the tap moved the new dot")
            const c = centre(named("newDot"))
            verify(Math.abs(c[0] - v.pend[2 * k] * s) <= 1 && Math.abs(c[1] - v.pend[2 * k + 1] * s) <= 1, "the new dot shows where it was put")
            const n = fake.acts.length
            mouseClick(button("Done"))
            compare(acts(n), [{ done: [v.pend[2 * k], v.pend[2 * k + 1]] }], "Done sends the new dot's place")
            // Without a tap Done sends the middle.
            show("play"); show("pend")
            compare(page.hk, -1, "a new judged line starts at its middle")
            mouseClick(button("Done"))
            compare(acts(n + 1), [{ done: [v.pend[2 * v.k], v.pend[2 * v.k + 1]] }])
            mouseClick(button("Undo"))
            compare(acts(n + 2), [{ undo: true }], "Undo")
        }

        // The end cards and the bar's line; the pen rests at the end and while the tablet draws.
        function test_end() {
            for (const [name, result, word] of [["two", "win", "Player 2 wins"], ["end", "win", "You win"],
                                                 ["loss", "loss", "The tablet wins"], ["draw", "draw", "A draw"]]) {
                show(name)
                tryVerify(() => endCard() !== null, 20000, name + ": the end card comes")
                compare(endCard().result, result, name)
                compare(result === "win" ? endCard().winWord : result === "loss" ? endCard().lossWord : endCard().drawWord, word, name)
                compare(bar().status, fake.view.status, name + ": the bar's line")
                verify(!page.canDraw, name + ": no line after the end")
                if (result === "draw") compare(endCard().text, fake.view.status, "the draw's card says why")
                compare(named("callDraw"), null, name + ": no call after the end")
            }
            // The tablet finds no line on its own turn: the game ends as a draw, and the card says so.
            const t = JSON.parse(JSON.stringify(Views.views["draw"]))
            t.mode = "tablet"; t.human = 1; t.turn = 1
            t.status = "The tablet finds no line for its turn: a draw."
            fake.view = t
            tryVerify(() => endCard() !== null, 20000, "the tablet's draw: the end card comes")
            compare(endCard().result, "draw")
            compare(endCard().text, "The tablet finds no line for its turn: a draw.")
            show("fresh")
            compare(bar().status, "Your turn: draw a line from a dot to a dot.")
            verify(page.canDraw)
            const v = JSON.parse(JSON.stringify(Views.views["fresh"]))
            v.turn = 1
            fake.view = v
            verify(!page.canDraw, "no line while the tablet draws")
        }

        // No line found: the count says lines may come closer, the bar says what to do, Call a draw sends the call.
        // Against the tablet the bar speaks to you; while the tablet draws, no call.
        function test_callDraw() {
            show("noroom")
            const v = fake.view
            verify(String(named("count").text).indexOf("Lines may come closer now.") > 0, "the count: " + named("count").text)
            compare(bar().status, v.status, "the bar says the tablet finds no line")
            verify(page.canDraw, "a person may still draw a line")
            const n = fake.acts.length
            mouseClick(named("callDraw"))
            compare(acts(n), [{ draw: true }], "Call a draw sends the call")
            const t = JSON.parse(JSON.stringify(v))
            t.mode = "tablet"; t.human = t.turn + 1
            t.status = "The tablet finds no line: draw one if you see it, or call a draw."
            fake.view = t; wait(0); waitForPolish(root.Window.window, 20000)
            verify(named("callDraw") !== null, "against the tablet too")
            compare(bar().status, t.status)
            t.human = 2 - t.turn
            fake.view = JSON.parse(JSON.stringify(t)); wait(0); waitForPolish(root.Window.window, 20000)
            compare(named("callDraw"), null, "no call on the tablet's turn")
        }

        // On two tablets: the caller waits and draws nothing; the other player sees Agree and A line fits.
        function test_offer() {
            fake.togetherLive = true
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["caller", "called"]) {
                    const v = JSON.parse(JSON.stringify(Views.views[name])), at = name + (land ? ", on its side" : "")
                    v.link = { state: "play", together: true, with: "Ben", text: "", note: "", pending: false, trying: false }
                    fake.view = v; fake.noticeText = ""; wait(0); waitForPolish(root.Window.window, 20000)
                    verify(v.called, at + ": a call stands")
                    verify(!page.canDraw, at + ": no line while the call stands")
                    compare(named("callDraw"), null, at + ": no second call")
                    compare(button("Undo"), null, at + ": no Undo on two tablets")
                    compare(button("New game"), null, at + ": no New game while the two tablets play")
                    if (name === "caller") {
                        compare(bar().status, "You called a draw: wait for the answer.", at)
                        compare(named("agree"), null, at + ": the caller does not answer")
                        compare(named("fits"), null, at)
                    } else {
                        compare(bar().status, "The other player calls a draw: agree, or say a line fits.", at)
                        for (const b of ["agree", "fits"]) verify(named(b) !== null && onPage(named(b)) && named(b).height >= Theme.touch, at + ": " + b + " on the page")
                        compare(cutButtons(), [], at + ": every button word whole")
                        const n = fake.acts.length
                        mouseClick(named("agree"))
                        mouseClick(named("fits"))
                        compare(acts(n), [{ agree: true }, { fits: true }], at + ": the answers")
                        // After "A line fits" the note is shared: the answerer reads it as their own answer (review AM).
                        const w = JSON.parse(JSON.stringify(v))
                        w.called = false; w.note = "The other player says a line fits."; w.duo.mine = false
                        fake.view = w; wait(0); waitForPolish(root.Window.window, 20000)
                        compare(named("note").text, "You say a line fits.", at + ": the answerer's own note")
                        const c = JSON.parse(JSON.stringify(w)); c.duo.mine = true
                        fake.view = c; wait(0); waitForPolish(root.Window.window, 20000)
                        compare(named("note").text, "The other player says a line fits.", at + ": the caller's note")
                        fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
                    }
                    compare(endCard(), null, at + ": no end card yet")
                    shoot("sprouts-" + name + (land ? "-side" : ""))
                }
            }
            fake.togetherLive = false
            fake.view = null; wait(0); waitForPolish(root.Window.window, 20000)
        }

        // With a code (two tablets, no table): the seat that called a draw, or asked to see a line, reads one
        // sentence with one "wait", not the duo's "Their turn. Wait a moment." before its own wait (review T4). The
        // other seat reads its turn and what to do. Each bar line whole and on the page, upright and on its side.
        function test_oneWait() {
            const want = {
                caller: "You called a draw: wait for the answer.",
                called: "Your turn. The other player calls a draw: agree, or say a line fits.",
                showCaller: "You asked to see a line: wait for it.",
                askedRefused: "You asked to see a line: wait for it.",
                show: "Your turn. Draw a line for the other player, or agree to a draw."
            }
            for (const land of [false, true]) {
                turn(land)
                for (const name in want) {
                    const v = JSON.parse(JSON.stringify(Views.views[name])), at = name + (land ? ", on its side" : ", upright")
                    v.link = { state: "play", together: false, with: "", text: "", note: "", pending: false, trying: false,
                               code: "", address: "", hint: "" }
                    fake.view = v; fake.noticeText = ""; wait(0); waitForPolish(root.Window.window, 20000)
                    verify(v.called || v.show, at + ": a call or an ask stands")
                    const st = String(bar().status)
                    compare(st, want[name], at)
                    compare((st.match(/wait/gi) || []).length, v.duo.mine ? 0 : 1, at + ": one wait for the seat that waits")
                    const lb = find(bar(), o => o.text === st && o.truncated !== undefined)
                    verify(lb !== null && onPage(lb) && !lb.truncated && lb.contentWidth <= lb.width + 0.5, at + ": the bar's line whole on the page")
                    shoot("t4-sprouts-code-" + name + (land ? "-side" : ""))
                }
            }
            fake.view = null; wait(0); waitForPolish(root.Window.window, 20000)
        }

        // One call a turn (N5): after "A line fits" the caller has no second call; the bar names both ways, a line
        // or Show me a line, which asks the other player to draw it. Show me a line waits for an idle page and a lifted
        // pen. Then the other player draws or agrees, and the caller waits.
        function test_oneCall() {
            fake.togetherLive = true
            const live = v => {
                v = JSON.parse(JSON.stringify(v))
                v.link = { state: "play", together: true, with: "Ben", text: "", note: "", pending: false, trying: false }
                return v
            }
            for (const land of [false, true]) {
                turn(land)
                const f = live(Views.views["fits"]), at = land ? ", on its side" : ""
                fake.view = f; fake.noticeText = ""; wait(0); waitForPolish(root.Window.window, 20000)
                verify(f.fits && !f.canCall && f.duo.mine, "the caller's turn after A line fits")
                compare(named("callDraw"), null, "no second call" + at)
                compare(bar().status, "No second call: draw a line, or tap Show me a line.", "the bar" + at)
                compare(named("note").text, "The other player says a line fits.", "the note" + at)
                verify(page.canDraw, "the caller may draw" + at)
                for (const b of ["agree", "fits"]) compare(named(b), null, "no answer" + at)
                const sm = named("showMe")
                verify(sm !== null && onPage(sm) && sm.height >= Theme.touch, "Show me a line on the page" + at)
                compare(cutButtons(), [], "every button word whole" + at)
                verify(sm.enabled, "Show me a line works on an idle page" + at)
                const pad = named("pad"), s = pad.width / 1000
                mousePress(pad, 500 * s, 500 * s)
                verify(!sm.enabled, "not while the pen is down" + at)
                mouseMove(pad, 520 * s, 520 * s, -1, Qt.LeftButton)
                mouseRelease(pad, 520 * s, 520 * s)
                wait(0); waitForPolish(root.Window.window, 20000)
                verify(!sm.enabled, "not while the line is on its way" + at)
                // The room takes each piece and the lift in turn: a view with a new mark each time.
                for (let k = 1; k <= 12 && !sm.enabled; k++) {
                    const g = live(f); g.drawn = k
                    fake.view = g; wait(0); waitForPolish(root.Window.window, 20000)
                }
                fake.view = live(f); wait(0); waitForPolish(root.Window.window, 20000)
                verify(sm.enabled, "again once the room has the line" + at)
                let n = fake.acts.length
                mouseClick(sm)
                compare(acts(n), [{ show: true }], "Show me a line sends the ask" + at)
                shoot("g25-sprouts-fits-caller" + (land ? "-side" : ""))
                // The other player after their own answer: no button of the caller's.
                const o = live(Views.views["fitsOther"])
                fake.view = o; wait(0); waitForPolish(root.Window.window, 20000)
                verify(o.fits && !o.duo.mine, "the answerer's own view after A line fits")
                compare(bar().status, "", "the answerer's bar is quiet" + at)
                compare(named("note").text, "You say a line fits.", "the answerer's note" + at)
                compare(named("showMe"), null, "no Show me a line for the answerer" + at)
                verify(!page.canDraw, "the answerer waits" + at)
                shoot("g25-sprouts-fits-other" + (land ? "-side" : ""))

                // The ask: the other player draws the line, or agrees; the caller waits.
                const w = live(Views.views["show"])
                fake.view = w; wait(0); waitForPolish(root.Window.window, 20000)
                verify(w.show && w.duo.mine, "the answerer's turn after the ask")
                compare(bar().status, "Draw a line for the other player, or agree to a draw.", "the answerer's bar" + at)
                verify(page.canDraw, "the answerer may draw the line" + at)
                for (const b of ["callDraw", "fits", "showMe"]) compare(named(b), null, b + " gone" + at)
                const ag = named("agree")
                verify(ag !== null && onPage(ag) && ag.height >= Theme.touch && ag.enabled, "Agree on the page" + at)
                compare(cutButtons(), [], "every button word whole" + at)
                n = fake.acts.length
                mouseClick(ag)
                compare(acts(n), [{ agree: true }], "Agree sends the answer" + at)
                shoot("g25-sprouts-show-other" + (land ? "-side" : ""))
                const c = live(Views.views["showCaller"])
                fake.view = c; wait(0); waitForPolish(root.Window.window, 20000)
                verify(c.show && !c.duo.mine, "the caller's own view after the ask")
                compare(named("note"), null, "no note for the caller" + at)
                compare(bar().status, "You asked to see a line: wait for it.", "the caller's bar" + at)
                verify(!page.canDraw, "the caller waits for the line" + at)
                for (const b of ["callDraw", "agree", "fits", "showMe"]) compare(named(b), null, b + " gone for the caller" + at)
                shoot("g25-sprouts-show-caller" + (land ? "-side" : ""))
            }
            fake.togetherLive = false
            fake.view = null; wait(0); waitForPolish(root.Window.window, 20000)
        }

        // On two tablets the note is shared, but each sentence must be true for the one who reads it (review AN,
        // N1): only the seat to act draws, so a refused line's sentence is for that seat alone. Asked to show a
        // line, the other player's line is refused: they read why; the caller, who drew nothing, reads that they
        // wait. The caller's own refused line after A line fits, and a refused line on a plain turn: the other
        // seat reads no refusal. The answer A line fits: each reads it as their own.
        function test_notesForReader() {
            fake.togetherLive = true
            const live = (name, f) => {
                const v = JSON.parse(JSON.stringify(Views.views[name]))
                v.link = { state: "play", together: true, with: "Ben", text: "", note: "", pending: false, trying: false }
                if (f) f(v)
                fake.view = v; fake.noticeText = ""; wait(0); waitForPolish(root.Window.window, 20000)
                return v
            }
            const noRefusal = at => {
                compare(named("note"), null, at + ": no refusal beside the pad")
                verify(String(bar().status).indexOf("The line") < 0 && String(bar().status).indexOf("dot") < 0, at + ": no refusal in the bar: " + bar().status)
            }
            for (const land of [false, true]) {
                turn(land)
                const at = land ? ", on its side" : ", upright"
                // Show: the answerer drew the caller's line, and it was refused.
                let v = live("showRefused")
                verify(v.show && v.duo.mine && v.note !== "", "the answerer's view")
                compare(bar().status, v.note, "the answerer reads why the line went" + at)
                compare(named("note").text, v.note, "the answerer's note" + at)
                verify(page.canDraw, "the answerer draws again" + at)
                v = live("askedRefused")
                verify(v.show && !v.duo.mine && v.note !== "", "the caller's view")
                compare(bar().status, "You asked to see a line: wait for it.", "the caller waits" + at)
                noRefusal("the caller" + at)
                verify(!page.canDraw, "the caller draws nothing" + at)
                shoot("sprouts-asked-refused" + (land ? "-side" : ""))
                // After A line fits: the caller's own line was refused.
                const why = "The line crosses another line."
                live("fits", w => { w.note = why })
                compare(bar().status, why, "the caller reads why their line went" + at)
                compare(named("note").text, why, "the caller's note" + at)
                live("fits", w => { w.note = why; w.duo.mine = false })
                noRefusal("the answerer, while the caller draws" + at)
                // A plain turn: the player to draw reads the refusal, the other does not.
                live("fits", w => { w.note = why; w.fits = false })
                compare(bar().status, why, "the player to draw" + at)
                live("fits", w => { w.note = why; w.fits = false; w.duo.mine = false })
                noRefusal("the player who waits" + at)
                // The answer A line fits, on both tablets.
                live("fits")
                compare(named("note").text, "The other player says a line fits.", "the caller" + at)
                live("fits", w => { w.duo.mine = false })
                compare(named("note").text, "You say a line fits.", "the answerer" + at)
            }
            fake.togetherLive = false
            fake.view = null; wait(0); waitForPolish(root.Window.window, 20000)
        }

        // The count under the pad: one line is "1 line drawn".
        function test_count() {
            for (const [name, n, want] of [["fresh", 0, "0 lines drawn, at most 8 to go."], ["play", 1, "1 line drawn, at most 3 to go."],
                                           ["play", 2, "2 lines drawn, at most 3 to go."], ["two", 1, "1 line drawn."]]) {
                const v = JSON.parse(JSON.stringify(Views.views[name]))
                v.lines = v.lines.slice(0, n)
                fake.view = v
                wait(0); waitForPolish(root.Window.window, 20000)
                compare(named("count").text, want, name + " with " + n)
            }
        }
    }
}
