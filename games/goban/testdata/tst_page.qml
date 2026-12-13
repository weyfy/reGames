import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "../../../tools/qmltest/endcard.js" as EndCheck
import "views.js" as Views

// Go 9 by 9 on two tablets (testdata/views.js, written by TestQmlViews), upright and on its side: white's seat on its
// turn has the board, the bar with the room's line of names and every button whole on the page. Then a resigned
// game, seen from both seats: the end card's words and the bar's, the card whole and nothing in it overlapping.
// And two people at one tablet, each upright and on its side: a tap on the board sends its point, Pass a pass;
// in the count a tap marks a group and Done ends it; the end with the count on the game's own end card.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/goban/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "goban"; property string inkMethod: ""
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
    function bar() { return find(page, o => o.title === "Go" && o.status !== undefined) }
    function card() { return page.children.filter(o => o.resigned !== undefined)[0] }
    // the game's own end card (shell/EndCard.qml), not the one of two tablets
    function endCard() { return page.children.filter(o => o.winWord !== undefined && o.resigned === undefined)[0] }
    function button(text) { return find(page, o => o.strong !== undefined && o.clicked !== undefined && o.text === text) }
    function onPage(o) {
        const p = o.mapToItem(root, Qt.rect(0, 0, o.width, o.height))
        return p.x >= -0.5 && p.y >= -0.5 && p.x + p.width <= root.width + 0.5 && p.y + p.height <= root.height + 0.5
    }
    function where(o) {
        const p = o.mapToItem(root, Qt.rect(0, 0, o.width, o.height))
        return "x " + Math.round(p.x) + " y " + Math.round(p.y) + " w " + Math.round(p.width) + " h " + Math.round(p.height)
    }

    TestCase {
        name: "GoPage"
        when: windowShown

        function shoot(name) {
            wait(450)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function show(name) {
            const v = JSON.parse(JSON.stringify(Views.views[name]))
            // the link the room's side adds: Anna (the first side) and Ben at a table of two tablets; each seat names the other
            v.link = { state: "play", text: "", note: "", pending: false, trying: false, together: true, over: false,
                with: v.duo.side === 0 ? "Ben" : "Anna", code: "", address: "", hint: "", seat: v.duo.side, names: ["Anna", "Ben"], signs: [0, 1], wins: [0, 0] }
            fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
        }

        // Two people at one tablet: the view as the helper gives it, no link.
        function showLocal(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000) }
        // A finger on point p of the board, through the window: what lies over the board would take the tap.
        function tapPoint(p, tag) {
            const bd = card().area, c = page.cell
            const at = bd.mapToItem(root, (p % page.n + 0.5) * c, (Math.floor(p / page.n) + 0.5) * c)
            verify(at.x > 0 && at.y > 0 && at.x < root.width && at.y < root.height, tag + ": point " + p + " lies on the page")
            mouseClick(root, at.x, at.y); wait(0); waitForPolish(root.Window.window, 20000)
        }
        function tapButton(text, tag) {
            const b = button(text)
            verify(b && b.visible && b.enabled && onPage(b), tag + ": the button " + text + " shows and can be tapped")
            const at = b.mapToItem(root, b.width / 2, b.height / 2)
            mouseClick(root, at.x, at.y); wait(0); waitForPolish(root.Window.window, 20000)
        }
        function lastAct() { return fake.acts.length ? fake.acts[fake.acts.length - 1] : "" }

        // A game for two at one tablet (review AT): black to play. The bar reads the game's line, the players are
        // Black and White (no "You"), Undo is there; a tap on an empty point sends that point, Pass sends a pass.
        // Then the view after black's pass: the bar says so, and a tap places white's stone.
        function test_local_tap_and_pass() {
            for (const land of [false, true]) {
                const tag = "localPlay" + (land ? ", on its side" : ", upright")
                turn(land); showLocal("localPlay"); wait(0); waitForPolish(root.Window.window, 20000)
                verify(page.v && !page.duo && page.myTurn, tag + ": the page takes the view of one tablet, and the board takes taps")
                compare(bar().status, "Black to play.", tag + ": the bar reads the turn")
                verify(find(page, o => o.font !== undefined && o.text === "Black, captured 0"), tag + ": black has no \"You\"")
                verify(find(page, o => o.font !== undefined && o.text === "White, captured 0"), tag + ": white has no \"You\"")
                for (const b of ["Pass", "Undo", "Resign"]) verify(button(b) && onPage(button(b)), tag + ": the button " + b + " lies on the page")
                verify(!button("Done") && !button("Play on"), tag + ": no buttons of the count while the game goes on")
                verify(!endCard().visible && !card().visible, tag + ": no end card while the game goes on")
                fake.acts = []
                tapPoint(22, tag)
                compare(lastAct(), JSON.stringify({ play: 22 }), tag + ": a tap on an empty point places a stone there")
                tapPoint(80, tag)
                compare(lastAct(), JSON.stringify({ play: 80 }), tag + ": a tap in the far corner names that corner")
                tapButton("Pass", tag)
                compare(lastAct(), JSON.stringify({ pass: true }), tag + ": Pass sends a pass")
                compare(fake.acts.length, 3, tag + ": one act for each tap")
                shoot("goban-localPlay" + (land ? "-side" : ""))

                const ptag = "localPassed" + (land ? ", on its side" : ", upright")
                showLocal("localPassed"); wait(0); waitForPolish(root.Window.window, 20000)
                compare(bar().status, "Black passed. White to play.", ptag + ": the bar says black passed")
                fake.acts = []
                tapPoint(0, ptag)
                compare(lastAct(), JSON.stringify({ play: 0 }), ptag + ": white's tap places a stone")
            }
            turn(false)
        }

        // Both passed: the count. The bar asks for dead groups; a tap on a stone marks its group, Done ends the
        // count, Play on goes back; Pass and Resign rest hidden. Upright and on its side.
        function test_local_count() {
            for (const land of [false, true]) {
                const tag = "localCount" + (land ? ", on its side" : ", upright")
                turn(land); showLocal("localCount"); wait(0); waitForPolish(root.Window.window, 20000)
                compare(bar().status, "Tap dead groups, then Done. Black 1, White 7.5 (komi 6.5).", tag + ": the bar asks for dead groups")
                verify(!button("Pass") && !button("Resign"), tag + ": no Pass and no Resign in the count")
                verify(!endCard().visible, tag + ": no end card in the count")
                fake.acts = []
                tapPoint(31, tag)
                compare(lastAct(), JSON.stringify({ mark: 31 }), tag + ": a tap on a stone marks its group")
                tapButton("Play on", tag)
                compare(lastAct(), JSON.stringify({ resume: true }), tag + ": Play on goes back to the game")
                tapButton("Done", tag)
                compare(lastAct(), JSON.stringify({ done: true }), tag + ": Done ends the count")
                compare(fake.acts.length, 3, tag + ": one act for each tap")
                shoot("goban-localCount" + (land ? "-side" : ""))
            }
            turn(false)
        }

        // The end with the count, at one tablet: the card names the colour that won and the count word for word,
        // the bar the same line; the card whole on the page, below the bar, over the board on its side, nothing
        // in it overlapping (tools/qmltest/endcard.js). The board takes no tap at the end.
        function test_local_end_card() {
            const line = "White wins by 6.5: 7.5 to 1."
            for (const land of [false, true]) {
                const tag = "localOver" + (land ? ", on its side" : ", upright")
                turn(land); showLocal("localOver")
                const ec = endCard()
                // the card waits 0.7 s for the helper's reading of the end (shell/EndCard.qml); 20 s is a guard
                tryVerify(() => ec && ec.visible, 20000, tag + ": the end card shows")
                waitForPolish(root.Window.window, 20000) // and its box is laid out (no item waits for its layout)
                verify(!card().visible, tag + ": the card of two tablets stays hidden")
                compare(ec.shown, "win", tag + ": a colour won")
                compare(ec.winWord, "White wins", tag + ": the result word")
                compare(ec.text, line, tag + ": the card gives the count")
                const lines = EndCheck.lines(ec)
                verify(lines.indexOf("White wins") >= 0 && lines.indexOf(line) >= 0, tag + ": the card shows both: " + JSON.stringify(lines))
                compare(bar().status, line, tag + ": the bar gives the count")
                const top = bar().mapToItem(root, 0, bar().height).y
                verify(top > 0, tag + ": the bar has a lower edge")
                compare(EndCheck.problems(root, ec, top, land).join("; "), "", tag + ": the card lies whole, nothing overlapping")
                verify(!page.myTurn, tag + ": the board takes no tap at the end")
                console.log("goban " + tag + ": card " + JSON.stringify(lines) + ", bar \"" + bar().status + "\"")
                shoot("goban-" + "localOver" + (land ? "-side" : ""))
                fake.view = null; wait(0); waitForPolish(root.Window.window, 20000)
            }
            turn(false)
        }

        function test_duo_on_page() {
            for (const land of [false, true]) {
                const tag = "duoWhite" + (land ? ", on its side" : ", upright")
                turn(land); show("duoWhite"); wait(0); waitForPolish(root.Window.window, 20000)
                const bd = card().area
                verify(bd && bd.visible && onPage(bd), tag + ": the board lies on the page (" + where(bd) + ")")
                const buttons = all(page, o => o.strong !== undefined && o.clicked !== undefined && o.text !== undefined, [])
                verify(buttons.length >= 3, tag + ": the buttons")
                for (const b of buttons) verify(onPage(b), tag + ": button " + b.text + " lies on the page (" + where(b) + ")")
                verify(bar() && onPage(bar()), tag + ": the bar lies on the page")
                verify(find(page, o => o.text === "Anna" && o.font !== undefined), tag + ": the room's line of names shows in the bar")
                compare(bar().status, fake.view.status, tag + ": at a table the bar reads the game's own turn line")
                compare(bar().status, "White to play.", tag + ": white's seat reads its turn")
                verify(!card().visible, tag + ": no end card while the game goes on")
                console.log("goban " + tag + ": board " + where(bd) + ", " + buttons.length + " buttons, bar \"" + bar().status + "\"")
                shoot("goban-duoWhite" + (land ? "-side" : ""))
            }
            turn(false)
        }

        // A resigned game on two tablets (review of T2, note 5): Ben (white) resigned on his turn. Both seats, upright
        // and on its side: the result word and the card's sentence word for word, from shell/DuoEnd.qml ("Ben
        // resigned." on Anna's tablet, "You resigned." on Ben's), the same in the bar; the card whole on the
        // page, below the bar, over the board on its side, nothing in it overlapping (tools/qmltest/endcard.js).
        function test_resign_card() {
            const want = { resignWon: ["You win", "Ben resigned.", "You win. Ben resigned."],
                           resignLost: ["Anna wins", "You resigned.", "Anna wins. You resigned."] }
            for (const name of ["resignWon", "resignLost"]) {
                for (const land of [false, true]) {
                    const tag = name + (land ? ", on its side" : ", upright")
                    turn(land); show(name)
                    const de = card()
                    // the card waits 0.7 s for the helper's reading of the end (shell/EndCard.qml); 20 s is a guard
                    tryVerify(() => de.visible, 20000, tag + ": the card comes")
                    waitForPolish(root.Window.window, 20000) // and its box is laid out (no item waits for its layout)
                    verify(de && de.resigned, tag + ": the page tells the card that a player resigned")
                    compare(de.shown === "win" ? de.winWord : de.lossWord, want[name][0], tag + ": the result word")
                    compare(de.text, want[name][1], tag + ": the card says why")
                    const lines = EndCheck.lines(de)
                    verify(lines.indexOf(want[name][0]) >= 0 && lines.indexOf(want[name][1]) >= 0,
                        tag + ": the card shows both: " + JSON.stringify(lines))
                    verify(bar() && bar().visible && bar().height > 0, tag + ": the bar is found")
                    compare(bar().status, want[name][2], tag + ": the bar says why")
                    const top = bar().mapToItem(root, 0, bar().height).y
                    verify(top > 0, tag + ": the bar has a lower edge")
                    compare(EndCheck.problems(root, de, top, land).join("; "), "", tag + ": the card lies whole, nothing overlapping")
                    console.log("goban " + tag + ": card " + JSON.stringify(lines) + ", bar \"" + bar().status + "\"")
                    shoot("goban-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        // From each scene straight to each other, and to no view: the page warns of nothing (review AT, N7, the
        // same check as Losing chess). Any warning of the page or a read of something absent fails the test.
        function test_no_warning() {
            failOnWarning(/Page\.qml|TypeError|ReferenceError/)
            const scenes = ["duoWhite", "resignWon", "resignLost", "localPlay", "localPassed", "localCount", "localOver"]
            const put = name => Views.views[name].duo ? show(name) : showLocal(name)
            for (const land of [false, true]) {
                turn(land)
                for (const from of scenes) {
                    for (const to of scenes.concat([""])) {
                        put(from); wait(0); waitForPolish(root.Window.window, 20000)
                        if (to === "") { fake.view = null; wait(0); waitForPolish(root.Window.window, 20000) } else { put(to); wait(0); waitForPolish(root.Window.window, 20000) }
                    }
                }
            }
            fake.view = null
            turn(false)
        }
    }
}
