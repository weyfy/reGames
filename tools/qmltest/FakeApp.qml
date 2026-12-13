import QtQuick
import "../../shell"

// The app as a game page and the cards over it see it (shell/main.qml), for page tests: it counts what the page
// sends and sends nothing. Each game's testdata/tst_cardkeys.qml uses it (import "../../../tools/qmltest").
QtObject {
    property real u: 1
    property bool landscape: false
    property string gameId: ""
    property string rulesId: ""
    property bool busy: false
    property bool touching: false
    property string noticeText: ""
    property var hall: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })
    property var records: ({ evenings: [], pair: ["", ""] })
    property var room: ({ address: "", start: false })
    property var nearbyView: ({ state: "off", code: "", text: "", error: false })
    property var nearbySent: [] // each message of play nearby the page sent
    property string startWay: ""
    property bool togetherLive: false
    property var endInfo: null
    property int nextLevel: 0
    property var view: null
    property var others: []
    property var games: [{ id: gameId, title: gameId }]
    property var acts: []       // each act the page sent
    property int news: 0        // new games asked for
    property var lastNew: null  // the options of the last new game asked for
    // The play diary: the app's own gate (shell/Diary.qml); what it would send the helper is kept here.
    property Diary diaryGate: Diary { id: gate; side: landscape; onSay: o => diarySent = diarySent.concat([JSON.stringify(o)]) }
    property alias diary: gate.state // as message 107 says it
    property var diarySent: [] // each diary message the pages sent (JSON), in order
    function diaryNote(o) { gate.note(o) }
    function diaryDo(what) { gate.ask(what) }
    function diarySetting(key, value) { gate.setting(key, value) }
    function titleOf(id) { return id }
    function waysOf(g) { return ["tablet", "tablets"] }
    function partnersFor(g) { return [] }
    function act(m) { acts = acts.concat([JSON.stringify(m)]) }
    function notice(t, ok) { noticeText = t }
    function newGame(m) { news++; lastNew = m }
    function play(a, b, c) { }
    property var endeds: []     // each end the end card told the helper (JSON)
    function ended(m) { endeds = endeds.concat([JSON.stringify(m)]) }
    function lobby(m) { }
    function nearby(m) { nearbySent = nearbySent.concat([JSON.stringify(m)]) }
    function back() { }
    function tonight(m) { }
    function askPair() { }
    property int redraws: 0     // full refreshes the page asked for
    function redraw() { redraws++ }
    function redrawLater() { redraws++ }
    function rotate() { }
    function showRules(id) { }
    function closeRules() { }
}
