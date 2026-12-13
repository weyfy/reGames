import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as Views

// Draughts (testdata/views.js, written by TestQmlViews): the four boards (German, English, 10 by 10, Turkish), a
// forced capture with a king of each side, the end and both seats on two tablets, upright and on its side: the
// board draws every piece where the view has it, kings with their inner ring, and the board, the lines and every
// button lie whole on the page. A move by two taps; a forced capture frames the one piece that must take, and a
// tap on another piece says so. The end card names the winner, and on its side stands over the board. After the
// room ended a table early the old turn line goes from the bar.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/draughts/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "draughts"; property bool calm: true; property bool thinking: false
        // As shell/main.qml: a game on two tablets brings the room's link, and the bar grows by the line of names.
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
    function onPage(o) {
        const p = o.mapToItem(root, Qt.rect(0, 0, o.width, o.height))
        return p.x >= -0.5 && p.y >= -0.5 && p.x + p.width <= root.width + 0.5 && p.y + p.height <= root.height + 0.5
    }
    function where(o) {
        const p = o.mapToItem(root, Qt.rect(0, 0, o.width, o.height))
        return "x " + Math.round(p.x) + " y " + Math.round(p.y) + " w " + Math.round(p.width) + " h " + Math.round(p.height)
    }
    // The squares of the board (each knows its square number sq and its piece c), and the board itself.
    function squares() { return all(page, o => o.isDark !== undefined && o.hinted !== undefined, []) }
    function square(n) { return squares().filter(s => s.sq === n)[0] }
    function board() { return square(0).parent }
    function bar() { return find(page, o => o.title === "Draughts" && o.status !== undefined) }
    // The disc of a piece on its square, and whether it carries a king's inner ring.
    function disc(s) { return s.children.filter(o => o.visible && o.radius > 0 && o.width === s.d)[0] }
    function crowned(s) { const d = disc(s); return !!d && d.children[0].visible }
    function lastAct() { return JSON.parse(fake.acts[fake.acts.length - 1]) }

    TestCase {
        name: "DraughtsPage"
        when: windowShown

        function shoot(name) {
            wait(fake.view && fake.view.over ? 900 : 450) // the end card waits up to 0.7 s for the helper's reading
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name, state) {
            const v = JSON.parse(JSON.stringify(Views.views[name]))
            if (v.duo) // the link the room's side adds: Anna (the first side) and Ben at a table of two tablets; each seat names the other
                v.link = { state: state || "play", text: "", note: "", pending: false, trying: false, together: true, over: false,
                    with: v.duo.side === 0 ? "Ben" : "Anna", code: "", address: "", hint: "", seat: v.duo.side, names: ["Anna", "Ben"], signs: [0, 1], wins: [0, 0] }
            fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
        }
        function tapSq(n) {
            const s = square(n)
            verify(s, "square " + n + " is on the board")
            mouseClick(s, s.width / 2, s.height / 2)
            wait(0); waitForPolish(root.Window.window, 20000)
        }

        function test_scenes() {
            const sizes = { german: 8, english: 8, international: 10, turkish: 8, must: 8, won: 8, duoWhite: 8, duoBlack: 8 }
            for (const land of [false, true]) {
                turn(land)
                for (const name of ["german", "english", "international", "turkish", "must", "won", "duoWhite", "duoBlack"]) {
                    show(name); wait(0); waitForPolish(root.Window.window, 20000)
                    const v = fake.view, at = name + (land ? ", on its side" : ", upright")
                    const n = sizes[name]
                    compare(page.n, n, at + ": the board's size")
                    const ss = squares()
                    compare(ss.length, n * n, at + ": every square")
                    let men = 0, kings = 0
                    for (const s of ss) {
                        compare(s.c, v.cells[s.sq], at + ": square " + s.sq)
                        compare(s.isDark, name === "turkish" || (Math.floor(s.sq / n) + s.sq % n) % 2 === 1, at + ": square " + s.sq + " is used")
                        if (s.c > 0) {
                            verify(disc(s), at + ": a piece on square " + s.sq)
                            compare(crowned(s), s.c > 2, at + ": square " + s.sq + (s.c > 2 ? " holds a king: its inner ring" : " holds a man: no ring"))
                            if (s.c > 2) kings++; else men++
                        }
                    }
                    const start = { german: 24, english: 24, international: 40, turkish: 32 }
                    if (start[name]) compare(men, start[name], at + ": the men at the start")
                    const bd = board()
                    verify(onPage(bd), at + ": the board lies on the page (" + where(bd) + ")")
                    verify(page.cell >= 110, at + ": a square is " + page.cell + " px")
                    // The second player's seat on two tablets sees the board turned: its own pieces below.
                    compare(page.flip, name === "duoBlack", at + ": the board turns for black's seat")
                    compare(ss[0].sq, page.flip ? n * n - 1 : 0, at + ": the square at the top left")
                    const lines = all(page, o => o.toMove !== undefined, [])
                    verify(lines.length >= 2, at + ": both player lines")
                    for (const l of lines) verify(onPage(l), at + ": a player line lies on the page (" + where(l) + ")")
                    const btns = all(page, o => o.strong !== undefined && o.clicked !== undefined && o.text !== undefined, [])
                    verify(btns.length >= 2, at + ": the buttons")
                    for (const b of btns) verify(onPage(b), at + ": button " + b.text + " lies on the page (" + where(b) + ")")
                    if (name === "must") {
                        compare(kings, 2, at + ": a king of each side")
                        compare(ss.filter(s => s.must).map(s => s.sq), [42], at + ": only the man that must take is framed")
                        verify(bar().status.indexOf("a capture is compulsory") >= 0, at + ": the bar says so: " + bar().status)
                    }
                    if (v.duo) {
                        const them = v.duo.side === 0 ? "Ben, " + page.colourName(2).toLowerCase() : "Anna, " + page.colourName(1).toLowerCase()
                        verify(find(page, o => o.text === them && o.font !== undefined), at + ": the other seat reads " + them)
                        const me = "You, " + page.colourName(v.duo.side + 1).toLowerCase()
                        verify(find(page, o => o.text === me && o.font !== undefined), at + ": this seat reads " + me)
                        compare(bar().status, page.named(v.status), at + ": this seat's bar reads its turn, with no space before it")
                    }
                    if (name === "won") {
                        const end = page.children.filter(o => o.winWord !== undefined && o.duo === undefined)[0]
                        // the card waits up to 0.7 s for the helper's reading (shell/EndCard.qml); 20 s is a guard
                        tryVerify(() => end.visible, 20000, at + ": the end card shows")
                        waitForPolish(root.Window.window, 20000) // and its box is laid out (no item waits for its layout)
                        compare(end.result, "win", at + ": the end card")
                        compare(end.winWord, page.colourName(1) + " wins", at + ": the end card names the winner")
                        compare(end.text, page.colourName(1) + " wins: " + page.colourName(2) + " has no pieces left.", at + ": and says why")
                        const box = end.children.filter(o => o.radius !== undefined && o.border !== undefined && o.border.width > 0)[0]
                        const b = box.mapToItem(root, Qt.rect(0, 0, box.width, box.height))
                        const r = bd.mapToItem(root, Qt.rect(0, 0, bd.width, bd.height))
                        verify(onPage(box), at + ": the card lies on the page (" + where(box) + ")")
                        if (land) verify(b.x >= r.x - 0.5 && b.x + b.width <= r.x + r.width + 0.5,
                            at + ": the card " + where(box) + " stays over the board " + where(bd))
                    }
                    console.log("DRAUGHTS " + at + ": square " + page.cell + " px, board " + where(bd) + ", " + men + " men, "
                        + kings + " kings, bar \"" + bar().status + "\"")
                    shoot("draughts-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        // A move by two taps: the man, then the square; the chosen man's targets show while it is chosen.
        function test_two_taps() {
            for (const land of [false, true]) {
                turn(land); show("german"); fake.acts = []
                const at = land ? "on its side" : "upright"
                tapSq(42)
                compare(page.pre, [42], at + ": the man on 42 is chosen")
                verify(square(42).chosen, at + ": its ring shows")
                compare(squares().filter(s => s.target).map(s => s.sq).sort((a, b) => a - b), [33, 35], at + ": its two squares are marked")
                compare(fake.acts.length, 0, at + ": nothing is sent yet")
                if (!land) shoot("draughts-chosen")
                tapSq(33)
                compare(fake.acts.length, 1, at + ": one move is sent")
                compare(lastAct(), { move: [42, 33] }, at + ": the move")
                compare(page.pre, [], at + ": the choice is cleared")
            }
            turn(false)
        }

        // A forced capture: another man can not start, the framed one takes.
        function test_forced_capture() {
            turn(false); show("must"); fake.acts = []; fake.noticeText = ""
            tapSq(46)
            compare(page.pre, [], "the man on 46 can not move while a capture is due")
            compare(fake.noticeText, "A capture is compulsory: take with a framed piece", "the tablet says why")
            tapSq(56)
            compare(page.pre, [], "nor the king")
            tapSq(42)
            compare(page.pre, [42], "the framed man is chosen")
            compare(squares().filter(s => s.target).map(s => s.sq), [28], "its one capture is marked")
            tapSq(28)
            compare(lastAct(), { move: [42, 28] }, "the capture is sent")
        }

        // The room ended the table early ("End it") while white's seat was to move (review T, L4): the bar no
        // longer reads the old turn line, and the board takes no tap.
        function test_ended_early() {
            turn(false); show("duoWhite"); wait(0); waitForPolish(root.Window.window, 20000)
            const own = page.named(fake.view.status)
            verify(bar().status.indexOf(own) >= 0, "while the table runs the bar reads " + own + ": " + bar().status)
            show("duoWhite", "ended"); wait(0); waitForPolish(root.Window.window, 20000)
            verify(bar().status.indexOf(own) < 0, "after the room ended the table the bar no longer reads " + own + ": \"" + bar().status + "\"")
            console.log("DRAUGHTS ended early: bar \"" + bar().status + "\"")
            shoot("draughts-endedEarly")
        }
    }
}
