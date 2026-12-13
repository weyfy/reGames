import QtQuick
import QtTest
import "../../../shell"

// The picture pages of the Xiangqi rules (RulePics.qml after the text of shell/RulesPage.qml): they come after the
// text pages, each draws at least one board window, and every drawing of the seven pieces is on one of them.
Item {
    id: root
    width: 1620; height: 2160

    QtObject {
        id: fake
        property real u: 1
        property var games: [{ id: "xiangqi", title: "Xiangqi" }]
        function closeRules() { }
        function redraw() { }
    }

    RulesPage { id: rules; app: fake; anchors.fill: parent }

    TestCase {
        name: "RulePics"
        when: windowShown

        // The share of the board colour in the middle of the page, from 0 to 1.
        function boardShare(img) {
            let n = 0, hit = 0
            for (let y = 300; y < 1900; y += 20)
                for (let x = 200; x < 1420; x += 20) {
                    n++
                    if (Qt.colorEqual(img.pixel(x, y), Theme.board)) hit++
                }
            return hit / n
        }

        function test_pages() {
            rules.gameId = "xiangqi"
            tryVerify(() => rules.pics !== null, 20000, "no picture pages made")
            verify(rules.picCount >= 1, "no picture page counted")
            const text = rules.pages.length
            compare(rules.total, text + rules.picCount)
            const pics = rules.pics
            verify(pics.per * rules.picCount >= pics.kinds.length, "a drawing has no page")
            compare(pics.kinds.length, 7)
            for (let p = 0; p < rules.picCount; p++) {
                rules.at = text + p
                waitForRendering(root)
                verify(rules.showPics, "page " + rules.at + " of " + rules.total + ", text pages " + rules.pages.length)
                verify(pics.visible, "picture page " + p + " hidden")
                verify(pics.width > 0 && pics.height > 0, "picture page " + p + " has no size: " + pics.width + "x" + pics.height)
                const img = grabImage(root)
                const share = boardShare(img)
                verify(share > 0.02, "picture page " + p + " shows no board: " + share)
            }
            rules.at = 0
            waitForRendering(root)
            verify(!rules.pics.visible, "the pictures show over the text")
        }
    }
}
