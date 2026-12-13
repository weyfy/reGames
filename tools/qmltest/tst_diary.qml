import QtQuick
import QtTest
import "../../shell"

// The play diary's pages (docs/diary.md): the Settings line shows only in a build with the diary (the helper's
// message 107 says built); On and Off reach the helper; Delete asks once; Settings and the diary's own sheet fit
// upright and on the side; the game bar's Redraw is told to the helper only with the diary on.
Item {
    id: root
    width: 2160; height: 1620
    FakeApp { id: fake; gameId: "fourrow"; landscape: true }
    Item {
        id: stage
        anchors.fill: parent
        SettingsSheet { id: settings; app: fake }
    }
    Bar { id: bar; app: fake; width: root.width; title: "Four in a row"; visible: false }

    TestCase {
        name: "Diary"
        when: windowShown

        function init() {
            root.width = 2160; root.height = 1620; fake.landscape = true
            fake.diary = { built: true, on: false, bytes: 0 }
            fake.diarySent = []
            settings.visible = false
            diarySheet().visible = false
            diarySheet().asking = false
        }

        function find(item, name) {
            if (!item) return null
            if (item.objectName === name) return item
            const kids = (item.children || []).concat(item.data || [])
            for (let i = 0; i < kids.length; i++) {
                const f = find(kids[i], name)
                if (f) return f
            }
            return null
        }
        // A shown button by its text.
        function button(item, text) {
            if (!item || item.visible === false) return null
            if (item.text === text && item.clicked !== undefined) return item
            for (let i = 0; i < (item.children || []).length; i++) {
                const f = button(item.children[i], text)
                if (f) return f
            }
            return null
        }
        function tap(item, text) {
            const b = button(item, text)
            verify(b !== null, "no button " + text)
            mouseClick(b)
        }
        function diarySheet() { return find(stage, "diarySheet") }
        function line() { return find(settings, "diaryLine") }

        function test_aPlainBuildShowsNoLine() {
            fake.diary = { built: false, on: false, bytes: 0 }
            settings.open()
            verify(line() !== null)
            verify(!line().visible, "the released build's Settings show a diary line")
            fake.diaryDo("on")
            fake.diaryNote({ do: "redraw" })
            compare(fake.diarySent.length, 0, "a plain build sends the helper nothing of a diary")
        }

        function test_aDiaryBuildShowsTheLineOff() {
            settings.open()
            verify(line().visible)
            compare(line().title, "Play diary")
            compare(line().value, "Off")
            fake.diary = { built: true, on: true, bytes: 2048 }
            compare(line().value, "On")
        }

        function test_onAndOffReachTheHelper() {
            settings.open()
            tap(line(), "Change")
            verify(!settings.visible)
            verify(diarySheet().visible)
            tap(diarySheet(), "On")
            tap(diarySheet(), "Done")
            compare(fake.diarySent, [JSON.stringify({ do: "on" })])
            fake.diary = { built: true, on: true, bytes: 0 }
            settings.open()
            tap(line(), "Change")
            tap(diarySheet(), "Done") // no change: nothing sent
            settings.open()
            tap(line(), "Change")
            tap(diarySheet(), "Off")
            tap(diarySheet(), "Done")
            compare(fake.diarySent, [JSON.stringify({ do: "on" }), JSON.stringify({ do: "off" })])
            settings.open()
            tap(line(), "Change")
            tap(diarySheet(), "On")
            tap(diarySheet(), "Close") // Close keeps it as it was
            compare(fake.diarySent.length, 2)
        }

        function test_deleteAsksOnce() {
            fake.diary = { built: true, on: true, bytes: 40000 }
            settings.open()
            tap(line(), "Change")
            tap(diarySheet(), "Delete diary")
            compare(fake.diarySent.length, 0, "Delete diary only asks")
            verify(button(diarySheet(), "Delete diary") === null)
            tap(diarySheet(), "Keep")
            compare(fake.diarySent.length, 0)
            tap(diarySheet(), "Delete diary")
            tap(diarySheet(), "Delete")
            compare(fake.diarySent, [JSON.stringify({ do: "delete" })])
            verify(button(diarySheet(), "Delete diary") !== null, "after Delete the sheet asks no more")
            verify(diarySheet().visible, "Delete leaves the sheet open")
        }

        // Settings with the diary's line, and the diary's own sheet, stand whole on the screen: no scrolling.
        function test_itFitsUprightAndOnTheSide() {
            for (const side of [true, false]) {
                root.width = side ? 2160 : 1620; root.height = side ? 1620 : 2160; fake.landscape = side
                fake.diary = { built: true, on: true, bytes: 40000 }
                settings.open()
                wait(0)
                let p = find(settings, "panel")
                verify(p.height <= root.height, (side ? "on the side" : "upright") + ": Settings are " + p.height + " high")
                verify(p.y >= 0)
                settings.visible = false
                diarySheet().open()
                diarySheet().asking = true
                wait(0)
                diarySheet().grow()
                p = find(diarySheet(), "panel")
                verify(p.height <= root.height, "the diary's sheet is " + p.height + " high")
                diarySheet().visible = false
            }
        }

        // The app's own gate (shell/Diary.qml, the file main.qml uses): message 107 sets the state; switched on,
        // the helper hears once how the tablet lies; a changed setting goes as "on", "off" or its word; a build
        // without the diary says nothing.
        function test_theGateTheAppUses() {
            const g = fake.diaryGate
            g.heard({ built: true, on: false, bytes: 0 })
            compare(fake.diary.on, false)
            g.setting("colour", true)
            g.note({ do: "turn", side: true })
            compare(fake.diarySent.length, 0, "off: nothing is told")
            g.heard({ built: true, on: true, bytes: 12 })
            compare(fake.diary.bytes, 12)
            compare(fake.diarySent, [JSON.stringify({ do: "hello", side: true })])
            g.heard({ built: true, on: true, bytes: 40 })
            compare(fake.diarySent.length, 1, "hello goes once, when the diary is switched on")
            g.setting("colour", false); g.setting("cardBack", "stripes"); g.setting("refreshEvery", 8)
            compare(fake.diarySent.slice(1), [JSON.stringify({ do: "setting", key: "colour", value: "off" }),
                JSON.stringify({ do: "setting", key: "cardBack", value: "stripes" }),
                JSON.stringify({ do: "setting", key: "refreshEvery", value: "8" })])
            fake.diarySent = []
            g.heard({ built: false, on: true, bytes: 0 }) // not a diary build: on means nothing
            g.heard({ on: true })
            g.note({ do: "redraw" }); g.ask("on"); g.setting("colour", true)
            compare(fake.diarySent.length, 0, "a build without the diary tells the helper nothing")
        }

        // The sentence under the switch says what the times show.
        function test_theSentenceNamesTheTimes() {
            diarySheet().open()
            let found = false
            const walk = it => { if (!it) return; if (typeof it.text === "string" && it.text.indexOf("when each game was played") >= 0 && it.text.indexOf("when the other tablet played along") >= 0) found = true; for (const c of (it.children || [])) walk(c) }
            walk(diarySheet())
            verify(found, "the diary's sheet does not say that it keeps the times")
            diarySheet().visible = false
        }

        // The game bar's Redraw is told only with the diary on; the screen redraws either way.
        function test_redrawIsToldWithTheDiaryOn() {
            bar.visible = true
            tap(bar, "Redraw")
            compare(fake.diarySent.length, 0, "the diary is off")
            fake.diary = { built: true, on: true, bytes: 0 }
            tap(bar, "Redraw")
            compare(fake.diarySent, [JSON.stringify({ do: "redraw" })])
            bar.visible = false
        }
    }
}
