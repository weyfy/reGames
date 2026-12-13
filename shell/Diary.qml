import QtQuick

// The play diary's gate on the screen (docs/diary.md). Only a build with the diary sends message 107, so built
// stays false in the released build: Settings show no line and nothing is said. With the diary on, the screen
// tells the helper what only it knows: Redraw taps, rotations, changed settings. Nothing here counts or waits.
// The app (main.qml) and the page tests' stand-in (tools/qmltest/FakeApp.qml) both use this one file.
QtObject {
    property var state: ({ built: false, on: false, bytes: 0 }) // as the helper's message 107 says it
    property bool side: false // the tablet lies on its side
    signal say(var o) // a message for the helper (message 9)

    function note(o) { if (state.built && state.on) say(o) }
    function ask(what) { if (state.built) say({ do: what }) } // "on", "off", "delete"
    function setting(key, value) { note({ do: "setting", key: key, value: String(value === true ? "on" : value === false ? "off" : value) }) }
    // heard takes message 107. Switched on: the helper is told how the tablet lies.
    function heard(m) {
        const was = state.on
        state = { built: !!(m && m.built), on: !!(m && m.on), bytes: Number(m && m.bytes) || 0 }
        if (state.built && state.on && !was) say({ do: "hello", side: side })
    }
}
