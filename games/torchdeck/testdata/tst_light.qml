import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as V

// The Light look of the dungeon (Settings, Dungeon look: Light) is the look of 0.7.9, pixel for pixel: each shot of
// the page equals the shot of 0.7.9 in testdata/light/, upright and on its side, colour on and off.
// The shots of 0.7.9 were taken by this test at the release head of 0.7.9, written to the folder of
// GAMESPAPER_QMLTEST_SHOTS: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/torchdeck/testdata/tst_light.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "torchdeck" }
    Page { id: page; app: fake; anchors.fill: parent }
    Image { id: ref; visible: false; cache: false; smooth: false }

    TestCase {
        name: "TorchDeckLight"
        when: windowShown
        property var missing: []

        function same(name) {
            ref.source = "light/" + name + ".png"
            tryVerify(() => ref.status !== Image.Loading, 20000)
            if (ref.status !== Image.Ready) {
                missing.push(name)
                try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
                return
            }
            ref.width = ref.sourceSize.width; ref.height = ref.sourceSize.height
            ref.visible = true; wait(0); waitForPolish(root.Window.window, 20000)
            const want = grabImage(ref)
            ref.visible = false; ref.source = ""; wait(0); waitForPolish(root.Window.window, 20000)
            // The page draws the view in its own time (Canvas): grab again until the picture is 0.7.9's, at most
            // 20 s (a guard: alone the first grab is the one); what still differs then is told below.
            let got = grabImage(root)
            for (const end = Date.now() + 20000; !got.equals(want) && Date.now() < end; ) { wait(100); got = grabImage(root) }
            try { got.save("/shots/" + name + ".png") } catch (e) { }
            compare(got.width + "x" + got.height, want.width + "x" + want.height, name + ": size")
            let differ = 0, first = ""
            if (!got.equals(want))
                for (let y = 0; y < got.height; y += 3)
                    for (let x = 0; x < got.width; x += 3)
                        if (String(got.pixel(x, y)) !== String(want.pixel(x, y))) { if (differ === 0) first = x + "," + y; differ++ }
            verify(differ === 0, name + ": " + differ + " of the pixels on a grid of 3 differ from 0.7.9, the first at " + first)
            verify(got.equals(want), name + ": a pixel off the grid of 3 differs from 0.7.9")
        }
        function shoot(side) {
            missing = []
            Prefs.dungeonLook = "light"
            for (const colour of [true, false]) {
                Prefs.colour = colour
                for (const n of ["open", "torch17", "torch13", "torch8", "torch3"]) {
                    if (!colour && n !== "open" && n !== "torch8") continue
                    fake.view = JSON.parse(JSON.stringify(V[n])); wait(400)
                    same("torchdeck-" + side + "-" + n + (colour ? "" : "-off"))
                }
            }
            Prefs.colour = true
            compare(missing.join(" "), "", "the shots of 0.7.9 that are missing")
        }
        function test_upright() {
            fake.landscape = false; root.width = 1620; root.height = 2160; wait(0); waitForPolish(root.Window.window, 20000)
            shoot("upright")
        }
        function test_side() {
            fake.landscape = true; root.width = 2160; root.height = 1620; wait(0); waitForPolish(root.Window.window, 20000)
            shoot("side")
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
