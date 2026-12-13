import QtQuick
import QtTest
import "../../shell"
import "."

// The dungeon look of Settings (Prefs.dungeonLook): dark when nothing is kept, Light and Dark on the Settings sheet,
// any other kept value reads as dark. The New sheets of Deep halls and Torch and deck have the same row
// (games/deephalls/testdata/tst_page.qml, games/torchdeck/testdata/tst_page.qml).
Item {
    id: root
    width: 1620; height: 2160
    FakeApp { id: fake }
    SettingsSheet { id: sheet; app: fake }

    TestCase {
        name: "DungeonLook"
        when: windowShown

        function all(item, pred, out) {
            if (pred(item)) out.push(item)
            for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
            return out
        }
        function choice() { const c = all(sheet, it => it.title === "Dungeon look: Deep halls, Torch and deck" && it.options !== undefined, []); compare(c.length, 1, "one Dungeon look row"); return c[0] }
        function button(row, text) { const b = all(row, it => it.text === text && it.clicked !== undefined && it.visible, []); compare(b.length, 1, text); return b[0] }

        function test_settings() {
            compare(Prefs.dungeonLook, "dark", "nothing kept: dark")
            verify(Theme.dungeonDark)
            sheet.open()
            const row = choice()
            compare(row.value, "dark")
            compare(row.options.map(o => o[1]).join(","), "Dark,Light")
            button(row, "Light").clicked()
            compare(Prefs.dungeonLook, "dark", "nothing is kept before Done")
            button(sheet, "Done").clicked()
            compare(Prefs.dungeonLook, "light")
            verify(!Theme.dungeonDark)
            sheet.open()
            compare(choice().value, "light", "the sheet shows what is kept")
            button(choice(), "Dark").clicked()
            button(sheet, "Done").clicked()
            compare(Prefs.dungeonLook, "dark")
            for (const w of ["", "Light", "purple"]) { Prefs.dungeonLook = w; verify(Theme.dungeonDark, "'" + w + "' reads as dark") }
            Prefs.dungeonLook = "dark"
        }

        // The sheet with its new row fits both forms of the screen.
        function test_fits() {
            for (const side of [false, true]) {
                fake.landscape = side; root.width = side ? 2160 : 1620; root.height = side ? 1620 : 2160; wait(0); waitForPolish(root.Window.window, 20000)
                sheet.open(); wait(0); waitForPolish(root.Window.window, 20000)
                const panel = sheet.children.find(k => k.radius !== undefined && k.radius > 0)
                const p = panel.mapToItem(root, 0, 0)
                verify(p.y >= 0 && p.y + panel.height <= root.height, "the sheet fits: " + p.y + " + " + panel.height + " of " + root.height)
                const img = grabImage(root); try { img.save("/shots/settings-" + (side ? "side" : "upright") + ".png") } catch (e) { }
                sheet.visible = false
            }
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
