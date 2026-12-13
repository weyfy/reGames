import QtQuick
import QtTest
import "../../shell"

// The Play nearby card (shell/NearbyCard.qml, docs/nearby.md section 7) in each of its states, upright and on
// its side: the buttons of the state show and the others do not, the code shows in two groups of three, the key
// pad takes six digits and sends them, every sentence the helper can send shows whole, and no button lies over
// another or over the line. The sentences here are the card's rows of the table in docs/nearby.md (section 7);
// helper/nearby_words_test.go fails until each is here.
// With GAMESPAPER_QMLTEST_SHOTS set (tools/qml-test.sh), each state is saved as a picture.
Item {
    id: root
    width: 1620; height: 2160

    readonly property var texts: [
        "On the other tablet: Together, Play nearby, Type a code. Keep the two tablets close.",
        "The other tablet is here.",
        "Looking for the other tablet…",
        "Getting ready …",
        "Bluetooth is off. Switch it on in the tablet's dropdown menu, then tap again.",
        "This tablet has no Bluetooth.",
        "No tablet with a code found. Hold the tablets close, check that the other shows its code and that Bluetooth is on on both.",
        "The other tablet did not answer. Bring the two tablets closer and try again.",
        "The code is not right. Look at the other tablet and type it again.",
        "That tablet plays with another tablet already.",
        "The other tablet has another version of Games. Update Games on both tablets to play nearby.",
        "Too many tries to get in failed. Play nearby stopped: tap Show a code for a new code.",
        "Play nearby did not start. Tap again.",
        "A code is six digits.",
        "Give this tablet a name first, in Settings.",
        "Nobody typed the code. Show a code again.",
        "The other tablet left.",
        "The other tablet stopped play nearby.",
        "The other tablet is gone. Show a code to play again.",
        "Two tablets nearby show a code. Move away from the other one, or try again in a minute.",
        "A tablet nearby tried to get in and did not."
    ]
    // The states that run, with their line: the button there is Stop (Cancel while the search runs).
    readonly property var running: [["starting", texts[3]], ["showing", texts[0]], ["looking", texts[2]],
        ["here", texts[1]], ["joined", texts[1]], ["away", texts[2]]]

    FakeApp { id: fake }
    Rectangle { anchors.fill: parent; color: Theme.paper }
    NearbyCard { id: card; app: fake; x: 40; y: 40; width: root.width - 80 }

    TestCase {
        name: "NearbyCard"
        when: windowShown

        function find(item, pred) {
            if (pred(item)) return item
            for (let i = 0; i < item.children.length; i++) {
                const r = find(item.children[i], pred)
                if (r) return r
            }
            return null
        }
        function named(n) { return find(card, k => k.objectName === n) }
        function shown(item) {
            for (let k = item; k; k = k.parent) if (!k.visible) return false
            return true
        }
        function button(text) { return find(card, k => k.clicked !== undefined && String(k.text) === text) }
        function only(names) {
            for (const n of ["nearbyShow", "nearbyType", "nearbyStart", "nearbyCancel", "nearbyStop"])
                compare(shown(named(n)), names.indexOf(n) >= 0, n + " shows: " + names)
        }
        function setView(st, code, text, err) {
            fake.nearbyView = { state: st, code: code, text: text, error: err }
            waitForRendering(root)
        }
        function whole(text, what) {
            const line = named("nearbyLine")
            compare(line.text, text, what)
            verify(shown(line), what + ": the line shows")
            verify(!line.truncated, what + ": the line is whole: " + text)
            verify(card.y + card.height <= root.height, what + ": the card fits the screen")
            apart(what)
        }
        // No shown button lies over another, over the line or over the code, and each is inside the card.
        function apart(what) {
            const parts = []
            for (const n of ["nearbyShow", "nearbyType", "nearbyStart", "nearbyCancel", "nearbyStop", "nearbyLine", "nearbyCode"]) {
                const k = named(n)
                if (!shown(k)) continue
                const p = k.mapToItem(card, 0, 0)
                const w = n === "nearbyLine" ? Math.min(k.width, k.contentWidth) : k.width
                parts.push({ n: n, x: p.x, y: p.y, w: w, h: k.height })
                verify(p.x >= 0 && p.y >= 0 && p.x + w <= card.width + 0.5 && p.y + k.height <= card.height + 0.5,
                    what + ": " + n + " is inside the card")
            }
            for (let i = 0; i < parts.length; i++)
                for (let j = i + 1; j < parts.length; j++) {
                    const a = parts[i], b = parts[j]
                    const over = a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h
                    verify(!over, what + ": " + a.n + " lies over " + b.n)
                }
        }
        function shot(name) {
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }

        function init() {
            fake.nearbySent = []
            card.typing = false
            setView("off", "", "", false)
        }

        function test_offShowsBothWays() {
            only(["nearbyShow", "nearbyType"])
            whole("Two tablets, no network needed.", "off")
            verify(!shown(named("nearbyCode")), "no code shows")
            button("Show a code").clicked()
            compare(fake.nearbySent, [JSON.stringify({ do: "show" })])
        }

        function test_typeSixDigits() {
            button("Type a code").clicked()
            only(["nearbyStart", "nearbyCancel"])
            whole("Type the six digits the other tablet shows.", "typing")
            const start = named("nearbyStart")
            for (const d of ["4", "8", "2", "9", "1"]) button(d).clicked()
            verify(!start.enabled, "five digits do not start")
            button("3").clicked()
            verify(!button("7").enabled, "a seventh digit is refused")
            verify(start.enabled, "six digits start")
            start.clicked()
            compare(fake.nearbySent, [JSON.stringify({ do: "type", code: "482913" })])
            verify(!card.typing, "the pad closes")
        }

        function test_cancelTyping() {
            button("Type a code").clicked()
            button("5").clicked()
            button("Cancel").clicked()
            only(["nearbyShow", "nearbyType"])
            compare(fake.nearbySent, [])
            button("Type a code").clicked()
            verify(!named("nearbyStart").enabled, "the pad starts empty again")
        }

        function test_showingTheCode() {
            setView("showing", "482913", root.texts[0], false)
            only(["nearbyStop"])
            const code = named("nearbyCode")
            verify(shown(code), "the code shows")
            compare(code.text, "4 8 2  9 1 3")
            verify(!code.truncated)
            whole(root.texts[0], "showing")
            shot("nearby-showing")
            button("Stop").clicked()
            compare(fake.nearbySent, [JSON.stringify({ do: "stop" })])
        }

        function test_runningStates() {
            for (const s of root.running) {
                setView(s[0], s[0] === "showing" ? "482913" : "", s[1], false)
                only(["nearbyStop"])
                compare(shown(named("nearbyCode")), s[0] === "showing", s[0] + ": the code shows only while it waits")
                compare(named("nearbyStop").text, s[0] === "looking" ? "Cancel" : "Stop", s[0])
                whole(s[1], s[0])
            }
        }

        // Away: the other tablet came and is not reached now. The card says so and keeps Stop; no code.
        function test_away() {
            setView("away", "", root.texts[2], false)
            only(["nearbyStop"])
            verify(!shown(named("nearbyCode")), "no code shows")
            whole(root.texts[2], "away")
            shot("nearby-away")
            named("nearbyStop").clicked()
            compare(fake.nearbySent, [JSON.stringify({ do: "stop" })])
        }

        // While the search runs the button is Cancel: it sends stop at once, the helper ends the search.
        function test_cancelWhileLooking() {
            setView("looking", "", root.texts[2], false)
            only(["nearbyStop"])
            compare(named("nearbyStop").text, "Cancel")
            named("nearbyStop").clicked()
            compare(fake.nearbySent, [JSON.stringify({ do: "stop" })])
            setView("joined", "", root.texts[1], false)
            compare(named("nearbyStop").text, "Stop")
        }

        // A view that comes while the pad is open (a session started elsewhere) closes the pad.
        function test_viewClosesThePad() {
            button("Type a code").clicked()
            setView("looking", "", root.texts[2], false)
            verify(!card.typing)
            only(["nearbyStop"])
        }

        function test_everySentenceWhole() {
            const sides = [[1620, 2160, "upright"], [2160, 1620, "side"]]
            for (const sd of sides) {
                root.width = sd[0]; root.height = sd[1]
                card.width = root.width - 80
                for (const t of root.texts) {
                    setView("off", "", t, true)
                    only(["nearbyShow", "nearbyType"])
                    whole(t, sd[2])
                }
                for (const s of root.running) {
                    setView(s[0], s[0] === "showing" ? "482913" : "", s[1], false)
                    only(["nearbyStop"])
                    whole(s[1], sd[2] + " " + s[0])
                }
                card.typing = true
                waitForRendering(root)
                whole("Type the six digits the other tablet shows.", sd[2] + " typing")
                card.typing = false
                setView("showing", "482913", root.texts[0], false)
                whole(root.texts[0], sd[2] + " showing")
                verify(!named("nearbyCode").truncated)
                shot("nearby-" + sd[2])
            }
            root.width = 1620; root.height = 2160; card.width = root.width - 80
        }
    }
}
