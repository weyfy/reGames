import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as Views

// Bridges: Hint and Clear all rest on a solved puzzle and work on an unsolved one, upright and on its side. The
// views are the rules' (testdata/views.js, written by TestQmlViews): a fresh puzzle, the same with one bridge,
// the same solved. A tap on a working button sends its act.
// Run: tools/qml-test.sh games/bridges/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "bridges" }
    Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function button(text) {
        const b = all(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined, [])
        return b.length === 1 ? b[0] : null
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }

    TestCase {
        name: "BridgesPage"
        when: windowShown

        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
            wait(0); waitForPolish(root.Window.window, 20000)
        }
        function show(name) { fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000) }

        function test_restWhenSolved() {
            compare(Views.views.solved.solved, true, "the solved view")
            compare(Views.views.oneBridge.solved, false, "the view with one bridge")
            verify(Views.views.oneBridge.links.length > 0, "the view has a bridge")
            for (const land of [false, true]) {
                turn(land)
                for (const [name, works] of [["oneBridge", true], ["fresh", true], ["solved", false]]) {
                    show(name)
                    const at = name + (land ? ", on its side" : ", upright")
                    for (const [text, act] of [["Hint", { hint: true }], ["Clear all", { reset: true }]]) {
                        const b = button(text)
                        verify(b !== null, at + ": one button " + text)
                        compare(b.enabled, works, at + ": " + text + (works ? " works" : " rests"))
                        if (works) {
                            const n = fake.acts.length
                            mouseClick(b)
                            compare(fake.acts.length, n + 1, at + ": a tap on " + text + " sends one act")
                            compare(JSON.stringify(lastAct()), JSON.stringify(act), at + ": " + text + " sends its act")
                        }
                    }
                }
            }
        }
    }
}
