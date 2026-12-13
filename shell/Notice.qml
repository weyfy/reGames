import QtQuick

// The short message at the bottom of the screen (main.qml draws it): its words, whether it is an error, and when
// it goes. A tap on it or six seconds end it. The player's next action (a move, New) ends a plain notice at once,
// such as a game's words for an old save ("A new one starts."); an error stays its six seconds.
// The app (main.qml) uses this one file; the quiz's page test (tools/qmltest/tst_quiz.qml) checks it.
QtObject {
    id: line
    property string text: ""
    property bool error: false
    property Timer timer: Timer { interval: 6000; onTriggered: line.text = "" }

    // Rule errors come from Go in lower case without a stop; they show as a sentence.
    function say(words, isError) {
        let t = String(words || "")
        if (t !== "") t = t.charAt(0).toUpperCase() + t.slice(1)
        if (t !== "" && !/[.!?:]$/.test(t)) t += "."
        text = t; error = !!isError; timer.restart()
    }
    function acted() { if (!error) text = "" }
}
