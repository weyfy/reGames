import QtQuick
import QtTest
import "../../shell"
import "layout.js" as Check

// The page checks of layout.js find what they are for: black text on black, a text cut short, a line wider than
// its box, a text off the screen, a button over another. A clean scene has no problem.
Item {
    id: root
    width: 800; height: 600

    Rectangle { x: 0; y: 0; width: 400; height: 200; color: Theme.ink
        Label { id: onBlack; x: 40; y: 60; text: "On black"; color: Theme.paper; font.pixelSize: Theme.body }
    }
    Label { id: cut; x: 40; y: 260; width: 60; elide: Text.ElideRight; text: "A long line cut short"; visible: false }
    Label { id: wide; x: 40; y: 320; width: 60; text: "A long line wider than its box"; visible: false }
    Label { id: off; x: 760; y: 400; text: "Off the screen"; visible: false }
    Btn { id: one; x: 420; y: 40; text: "One" }
    Btn { id: two; x: 420; y: 140; text: "Two" }

    TestCase {
        name: "Layout"
        when: windowShown

        function problems() { return Check.problems(root, grabImage(root), Theme.ink, Theme.paper) }

        function test_cleanScene() { compare(problems().join("; "), "") }
        function test_blackOnBlack() {
            onBlack.color = Theme.ink
            const p = problems()
            onBlack.color = Theme.paper
            compare(p.length, 1); verify(p[0].indexOf("lies on black") >= 0, p[0])
        }
        function test_cutShort() {
            cut.visible = true; const p = problems(); cut.visible = false
            verify(p.some(s => s.indexOf("cut short") >= 0), p.join("; "))
        }
        function test_wider() {
            wide.visible = true; const p = problems(); wide.visible = false
            verify(p.some(s => s.indexOf("wider than its box") >= 0), p.join("; "))
        }
        function test_offScreen() {
            off.visible = true; const p = problems(); off.visible = false
            verify(p.some(s => s.indexOf("leaves the screen") >= 0), p.join("; "))
        }
        function test_overlap() {
            two.y = one.y + 10; const p = problems(); two.y = 140
            verify(p.some(s => s.indexOf("overlap") >= 0), p.join("; "))
        }
    }
}
