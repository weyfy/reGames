import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as Views

// Chess on two tablets (testdata/views.js, written by TestQmlViews): with the room's line of names in the bar,
// upright and on its side, for both seats, the board, both player lines and every button lie whole on the page.
// After a resign the end card and the bar say why on both seats, and on its side the card stays over the board.
// After the room ended the table early the game's old turn line goes from the bar.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/chess/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "chess"; property string inkMethod: ""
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

    TestCase {
        name: "ChessPage"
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

        function test_duo_on_page() {
            for (const name of ["duoWhite", "duoBlack"]) {
                for (const land of [false, true]) {
                    const tag = name + (land ? ", on its side" : ", upright")
                    turn(land); show(name); wait(0); waitForPolish(root.Window.window, 20000)
                    const bd = find(page, o => o.nameAt !== undefined)
                    verify(bd, tag + ": a board")
                    verify(onPage(bd), tag + ": the board lies on the page (" + where(bd) + ")")
                    const lines = all(page, o => o.toMove !== undefined, [])
                    verify(lines.length >= 2, tag + ": both player lines")
                    for (const l of lines) verify(onPage(l), tag + ": a player line lies on the page (" + where(l) + ")")
                    const buttons = all(page, o => o.strong !== undefined && o.clicked !== undefined && o.text !== undefined, [])
                    verify(buttons.length >= 3, tag + ": the buttons")
                    for (const b of buttons) verify(onPage(b), tag + ": button " + b.text + " lies on the page (" + where(b) + ")")
                    if (!land) {
                        const anna = find(page, o => o.text === "Anna" && o.font !== undefined)
                        verify(anna && onPage(anna), tag + ": the room's line of names shows in the bar")
                    }
                    // Each seat's line names the other person (review AB, N9: black's seat read "Ben, white").
                    const them = name === "duoWhite" ? "Ben, black" : "Anna, white"
                    verify(find(page, o => o.text === them && o.font !== undefined), tag + ": the other seat reads " + them)
                    console.log("CHESS " + tag + ": square " + bd.sq + ", board " + where(bd) + ", "
                        + buttons.length + " buttons, lowest edge "
                        + Math.round(Math.max.apply(null, buttons.map(b => b.mapToItem(root, 0, b.height).y))))
                    shoot("chess-" + name + (land ? "-side" : ""))
                }
            }
        }

        // Ben (black) resigned on his turn (review AB, L3). The card says why on both tablets, from shell/DuoEnd.qml:
        // "Ben resigned." on Anna's, "You resigned." on Ben's; the bar too. On its side the card stands over the
        // board: its box ends left of the board's right edge, so the side panel stays whole.
        function test_resign_card() {
            const want = { resignWon: ["You win", "Ben resigned.", "You win. Ben resigned."],
                           resignLost: ["Anna wins", "You resigned.", "Anna wins. You resigned."] }
            for (const name of ["resignWon", "resignLost"]) {
                for (const land of [false, true]) {
                    const tag = name + (land ? ", on its side" : ", upright")
                    turn(land); show(name)
                    const de = page.children.filter(o => o.resigned !== undefined)[0]
                    // the card waits 0.7 s for the helper's reading of the end (shell/EndCard.qml); 20 s is a guard
                    tryVerify(() => de.visible, 20000, tag + ": the card comes")
                    waitForPolish(root.Window.window, 20000) // and its box is laid out (no item waits for its layout)
                    verify(de && de.resigned, tag + ": the page tells the card that a player resigned")
                    verify(de.visible, tag + ": the card shows")
                    compare(de.shown === "win" ? de.winWord : de.lossWord, want[name][0], tag + ": the result word")
                    compare(de.text, want[name][1], tag + ": the card says why")
                    compare(page.statusText, want[name][2], tag + ": the bar says why")
                    const boxes = de.children.filter(o => o.radius !== undefined && o.border !== undefined && o.border.width > 0)
                    verify(boxes.length === 1, tag + ": the card's box")
                    const b = boxes[0].mapToItem(root, Qt.rect(0, 0, boxes[0].width, boxes[0].height))
                    verify(onPage(boxes[0]), tag + ": the card lies on the page (" + where(boxes[0]) + ")")
                    if (land) {
                        const board = find(page, o => o.nameAt !== undefined)
                        const r = board.mapToItem(root, Qt.rect(0, 0, board.width, board.height))
                        verify(b.x >= r.x - 0.5 && b.x + b.width <= r.x + r.width + 0.5,
                            tag + ": the card " + where(boxes[0]) + " stays over the board " + where(board))
                    }
                    console.log("CHESS " + tag + ": card " + where(boxes[0]) + ", line \"" + de.text + "\", bar \"" + page.statusText + "\"")
                    shoot("chess-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        // The room ended the table early ("End it": link state "ended") while it was this seat's turn (review T, L4):
        // the game's old turn line ("White to move.") goes from the bar, from shell/DuoEnd.qml's bar().
        function test_ended_early() {
            turn(false); show("duoWhite"); wait(0); waitForPolish(root.Window.window, 20000)
            const own = fake.view.status
            verify(fake.view.duo.mine && own !== "", "white's seat may move: " + own)
            verify(page.statusText.indexOf(own) >= 0, "while the table runs the bar reads " + own + ": " + page.statusText)
            const v = JSON.parse(JSON.stringify(fake.view))
            v.link.state = "ended"
            fake.view = v; wait(0); waitForPolish(root.Window.window, 20000)
            verify(page.statusText.indexOf(own) < 0, "after the room ended the table the bar no longer reads " + own
                + ": \"" + page.statusText + "\"")
            console.log("CHESS ended early: bar \"" + page.statusText + "\"")
            shoot("chess-endedEarly")
            // With a code (no table): the bar read "Your turn. White to move."; after the other tablet ended the game
            // the turn sentence goes as well (review AH, low 1).
            const c = JSON.parse(JSON.stringify(v))
            c.link.state = "play"; c.link.together = false; c.link.with = ""; c.link.code = "1234"
            fake.view = c; wait(0); waitForPolish(root.Window.window, 20000)
            const turnLine = c.duo.status
            verify(turnLine !== "" && page.statusText === turnLine + " " + own, "with a code the bar reads the turn and "
                + own + ": \"" + page.statusText + "\"")
            const e = JSON.parse(JSON.stringify(c))
            e.link.state = "ended"
            fake.view = e; wait(0); waitForPolish(root.Window.window, 20000)
            compare(page.statusText, "", "with a code, after the other tablet ended the game, the bar is empty")
            console.log("CHESS ended early with a code: bar \"" + page.statusText + "\"")
        }
    }
}
