import QtQuick
import QtTest
import "../../shell"
import "gameslist.js" as GL

// The Together tab has room for its tiles (pack G9e): the lobby card and the Play nearby card take little height
// while they rest, so the games for two need few page turns on e-ink.
// - Upright, while both cards rest (the lobby off, without a room or connected with nobody else; play nearby off,
//   no code, nothing typed): at least five rows of tiles. At ced209e3 the lobby connected and alone left four
//   rows (49 games on seven pages); now five (five pages; 51 games on six since G17; 53 on six, pinned in
//   pagesAtRest).
// - On its side, in each state measured here, no fewer tiles a page than at ced209e3 (`before`).
// - When a card grows (a code, the number pad, a long sentence, others in the lobby): no tile is cut, the tiles
//   start under the cards, the pager stays on the screen and no tile lies under it.
// - In every state every text of both cards shows whole, and every button there keeps the touch size; also while
//   the lobby connects or its room does not answer, with the longest label of a room (MaxLabel, 30 runes, wide
//   letters): the head sentence wraps and the card grows (check review X; at 4d952f4d the head kept 3 lines, and
//   on its side "… does not answer." with this label was cut).
// - On its side, at rest, 9 tiles a page.
// - At rest, the pages upright and on its side are the numbers in pagesAtRest.
// With GAMESPAPER_QMLTEST_SHOTS set, the tab is saved as a picture in each state (together-<side>-<state>.png).
Item {
    id: root
    width: 1620; height: 2160

    readonly property var twoTabletGames: GL.games.filter(g => g.ways.indexOf("tablets") >= 0).map(g => g.id)
    // The pages of the tab at rest, [upright, on its side], as numbers (review AB, N7: the limit was computed from the
    // list it checks, so it grew with the list). 60 games for two tablets: 6 pages upright (5 rows, 10 tiles a page)
    // and 7 on its side (3 rows, 9 a page). History: 49 games on five pages at 4d952f4d, 51 on six since Losing chess
    // and Plakoto (G17), 54 since Sprouts (G25), 55 since Deep halls together (G26), 56 since the quiz (G27), 58 since Star jumps and Goose race (G29), 60 since Durak and Gin (G30). These numbers change when a game for two tablets comes or goes (gameslist.js, made by helper/gameslist_test.go) or
    // a page holds more or fewer tiles; then read the pages in this test's lines and write them here, with the count.
    readonly property int pinnedGames: 60
    readonly property var pagesAtRest: [6, 7]
    FakeApp {
        id: fake
        games: GL.games
        hall: root.hallIn("off")
        property int togetherCount: 1
        function openSettings() { }
        function connect() { }
        function open(id) { }
        function openWay(id, w) { }
        function openShell(p) { }
        function closeApp() { }
    }
    function hallIn(st, label, text) {
        return { name: "Anna", state: st, label: label || "the game room", text: text || "", asked: null, want: "", asks: [],
            people: [], late: null, near: "", trying: false, games: root.twoTabletGames }
    }

    ListPage { id: page; anchors.fill: parent; app: fake }

    readonly property string showText: "On the other tablet: Together, Play nearby, Type a code. Keep the two tablets close."
    readonly property string longText: "No tablet with a code found. Hold the tablets close, check that the other shows its code and that Bluetooth is on on both."
    // The longest label of a room (link.MaxLabel: 30 runes) in wide letters, and the hall's sentences with it
    // (link/together.go, HallView: "Connecting to <label> …", "<Label> does not answer.").
    readonly property string longLabel: "WMWMWMWMWM WMWMWMWMWM WMWMWMWM"
    // The states: the lobby's state and others, play nearby's view and whether the pad is open.
    // rest: both cards rest. before: tiles a page at ced209e3 [upright, on its side] (measured there with this test's
    // states; null where it was not measured).
    readonly property var states: [
        { n: "rest-off", lobby: "off", others: [], near: ["off", "", ""], typing: false, rest: true, before: [10, 9] },
        { n: "rest-alone", lobby: "on", others: [], near: ["off", "", ""], typing: false, rest: true, before: [8, 9] },
        { n: "rest-noroom", lobby: "noroom", others: [], near: ["off", "", ""], typing: false, rest: true, before: [null, null] },
        { n: "showing", lobby: "on", others: [], near: ["showing", "482913", showText], typing: false, rest: false, before: [8, 9] },
        { n: "typing", lobby: "on", others: [], near: ["off", "", ""], typing: true, rest: false, before: [6, 6] },
        { n: "error", lobby: "off", others: [], near: ["off", "", longText], typing: false, rest: false, before: [null, null] },
        { n: "connecting", lobby: "connecting", label: longLabel, text: "Connecting to " + longLabel + " …", others: [],
            near: ["off", "", ""], typing: false, rest: false, before: [null, null] },
        { n: "offline", lobby: "offline", label: longLabel, text: longLabel + " does not answer.", others: [],
            near: ["off", "", ""], typing: false, rest: false, before: [null, null] },
        { n: "others", lobby: "on", near: ["joined", "", "The other tablet is here."], typing: false, rest: false, before: [null, null],
            others: [{ name: "Ben", sign: 1, state: "away", old: "", games: twoTabletGames },
                { name: "Cleo", sign: 2, state: "playing", old: "", games: twoTabletGames }] }
    ]

    TestCase {
        name: "TogetherRoom"
        when: windowShown

        function find(item, pred) {
            if (pred(item)) return item
            for (let i = 0; i < item.children.length; i++) { const r = find(item.children[i], pred); if (r) return r }
            return null
        }
        function all(item, pred, out) {
            if (item.visible === false) return out
            if (pred(item)) out.push(item)
            for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
            return out
        }
        function field() { return find(page, k => k.objectName === "listField") }
        function lobby() { return find(page, k => k.waiting !== undefined) }
        function near() { return find(page, k => k.typing !== undefined) }
        function lowEdge(k) { return k.mapToItem(page, 0, 0).y + k.height }

        function setState(s) {
            near().typing = false
            fake.others = s.others
            fake.hall = root.hallIn(s.lobby, s.label, s.text)
            fake.nearbyView = { state: s.near[0], code: s.near[1], text: s.near[2], error: s.near[0] === "off" && s.near[2] !== "" }
            near().typing = s.typing
            page.pageNo = 0
            waitForRendering(root)
        }

        // Every text of both cards whole, every button of the touch size, no tile cut or under the pager.
        function checkLayout(what) {
            const f = field(), l = lobby(), n = near()
            for (const card of [l, n]) {
                for (const t of all(card, k => k.truncated !== undefined && k.text !== undefined, []))
                    verify(!t.truncated, what + ": a text is cut: " + t.text)
                for (const b of all(card, k => k.clicked !== undefined && k.implicitHeight !== undefined, []))
                    verify(b.height >= Math.round(Theme.touch * fake.u), what + ": the button " + b.text + " is " + b.height + " px high")
            }
            verify(f.y >= Math.max(lowEdge(l), lowEdge(n)), what + ": the tiles start under the cards")
            verify(f.y + f.height <= page.height, what + ": the field ends on the screen")
            const tiles = all(f, k => k.kind !== undefined, [])
            verify(tiles.length > 0, what + ": tiles show")
            const next = find(f, k => k.clicked !== undefined && k.text === "Next")
            const pagerTop = f.paged ? next.mapToItem(f, 0, 0).y : f.height
            if (f.paged) {
                verify(next.visible && next.mapToItem(page, 0, 0).y + next.height <= page.height, what + ": the pager shows")
                verify(next.height >= Math.round(Theme.touch * fake.u), what + ": the pager keeps the touch size")
            }
            for (const t of tiles)
                verify(t.y >= 0 && t.y + t.height <= pagerTop, what + ": the tile " + t.y + "+" + t.height + " is cut or under the pager at " + pagerTop)
            return { perPage: f.fit, rows: f.fit / f.cols, pages: f.pages, lobby: l.height, near: n.height, fieldY: f.y }
        }

        function shot(name) {
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }

        function run(w, h, side) {
            root.width = w; root.height = h; fake.landscape = w > h
            Prefs.listTab = "together"
            tryCompare(page, "tab", "together", 20000)
            const got = {}
            for (const s of root.states) {
                setState(s)
                const r = checkLayout(side + " " + s.n)
                console.log(side + " " + s.n + ": lobby " + r.lobby + " px, nearby " + r.near + " px, tiles from y " + r.fieldY
                    + ", " + r.rows + " rows, " + r.perPage + " tiles a page, " + r.pages + " pages of " + page.shown.length)
                shot("together-" + side + "-" + s.n)
                got[s.n] = r
            }
            setState(root.states[0])
            return got
        }

        function test_games() {
            compare(root.twoTabletGames.length, root.pinnedGames, "games for two tablets: the pages below are counted for " + root.pinnedGames)
        }

        function test_upright() {
            const got = run(1620, 2160, "upright")
            for (const s of root.states) {
                if (s.rest) verify(got[s.n].rows >= 5, "upright, " + s.n + ": " + got[s.n].rows + " rows of tiles, want 5 or more")
                if (s.rest) compare(got[s.n].pages, root.pagesAtRest[0], "upright, " + s.n + ": pages of " + root.twoTabletGames.length + " games")
                if (s.before[0] !== null) verify(got[s.n].perPage >= s.before[0], "upright, " + s.n + ": " + got[s.n].perPage + " tiles a page, at ced209e3 " + s.before[0])
            }
        }

        function test_side() {
            const got = run(2160, 1620, "side")
            for (const s of root.states) {
                if (s.before[1] !== null) verify(got[s.n].perPage >= s.before[1], "side, " + s.n + ": " + got[s.n].perPage + " tiles a page, at ced209e3 " + s.before[1])
                if (s.rest) verify(got[s.n].perPage >= 9, "side, " + s.n + ": " + got[s.n].perPage + " tiles a page at rest, want 9 or more")
                if (s.rest) compare(got[s.n].pages, root.pagesAtRest[1], "side, " + s.n + ": pages of " + root.twoTabletGames.length + " games")
            }
            root.width = 1620; root.height = 2160; fake.landscape = false
        }
    }
}
