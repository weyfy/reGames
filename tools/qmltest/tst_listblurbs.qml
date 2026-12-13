import QtQuick
import QtTest
import "../../shell"
import "gameslist.js" as GL

// Every tile of every tab of the list shows its whole blurb, upright and on its side: no blurb is cut or left out
// (a long title takes two lines, as "Ship, captain and crew" on the Dice tab). Every game has the Saved pill and two
// tablets are here; first without record lines, then with one on every card (two points still open, see below). The
// games are those of this build (gameslist.js, kept in step by helper/gameslist_test.go). With GAMESPAPER_QMLTEST_SHOTS set, each tab is saved as a picture.
Item {
    id: root
    width: 1620; height: 2160

    FakeApp {
        id: fake
        games: GL.games
        records: ({ evenings: [], pair: ["", ""], lines: root.withRecords ? root.recordLines() : {} })
        hall: ({ name: "Anna", state: "on", asked: null, want: "", asks: [], people: [], late: null,
            games: GL.games.filter(g => g.ways.indexOf("tablets") >= 0).map(g => g.id) })
        property int togetherCount: 1
        function openSettings() { }
        function connect() { }
        function open(id) { }
        function openWay(id, w) { }
        function openShell(p) { }
        function closeApp() { }
    }
    property bool withRecords: true
    function recordLines() {
        const o = {}
        for (const g of GL.games) o[g.id] = "Best 41 moves"
        return o
    }

    ListPage { id: page; anchors.fill: parent; app: fake }

    TestCase {
        name: "ListBlurbs"
        when: windowShown

        function texts(item, out) {
            if (item.visible === false) return out
            if (item.truncated !== undefined && item.text !== undefined) out.push(item)
            for (let i = 0; i < item.children.length; i++) texts(item.children[i], out)
            return out
        }

        // Each game of the open tab: its blurb shows whole on one of the tab's pages.
        function checkTab(tab, side) {
            Prefs.listTab = tab
            tryCompare(page, "tab", tab, 20000)
            const want = page.shown.map(g => g.blurb)
            verify(want.length > 0, tab + ": the tab holds games")
            const whole = {}, cut = {}
            for (let p = 0; p < 10; p++) {
                page.pageNo = p
                waitForRendering(root)
                for (const t of texts(page, [])) {
                    if (want.indexOf(t.text) < 0) continue
                    if (t.truncated) cut[t.text] = t.lineCount
                    else whole[t.text] = t.lineCount
                }
                try { grabImage(root).save("/shots/list-" + tab + "-" + side + "-" + (p + 1) + ".png") } catch (e) { }
                if (Object.keys(whole).length + Object.keys(cut).length >= want.length) break
            }
            page.pageNo = 0
            const bad = []
            for (const g of page.shown) {
                if (g.blurb in cut) bad.push({ title: g.title, cut: true, text: side + ", " + tab + ": " + g.title + " (cut after " + cut[g.blurb] + " lines)" })
                else if (!(g.blurb in whole)) bad.push({ title: g.title, cut: false, text: side + ", " + tab + ": " + g.title + " (no blurb)" })
            }
            return bad
        }

        function cutAll(w, h, side) {
            root.width = w; root.height = h
            fake.landscape = w > h
            let bad = []
            for (const t of page.tabs) bad = bad.concat(checkTab(t.id, side))
            return bad
        }

        function names(list) { return list.map(b => b.text).join("; ") }

        function test_aUpright() { root.withRecords = false; const bad = cutAll(1620, 2160, "upright"); verify(bad.length === 0, "blurbs not whole: " + names(bad)) }
        function test_bSide() { root.withRecords = false; const bad = cutAll(2160, 1620, "side"); verify(bad.length === 0, "blurbs not whole: " + names(bad)) }

        // With a record line on every card, three checks on each side, each in its own function (one expected
        // failure a function: after a first one, this Qt reports no second):
        // - a card that shows no blurb line at all fails, except the titles of noRoom;
        // - noRoom (open, a design decision): a two-line title and the record line leave less than one blurb line of
        //   room (26 of 36 px upright); a smaller title, a taller card or another place for the record changes the
        //   look of the list. When these show a line, remove that expectFail and empty noRoom;
        // - open (pack P2, item 11): a blurb of three lines is cut after two; the card has no room for a third line
        //   at its size (seven rows upright, five on its side). When this passes, remove that expectFail.
        readonly property var noRoom: ["Ship, captain and crew", "Deep halls together"]
        property var seen: ({})
        function recordsOn(side) {
            if (!(side in seen)) {
                root.withRecords = true
                const bad = side === "upright" ? cutAll(1620, 2160, "upright, records") : cutAll(2160, 1620, "side, records")
                const titles = noRoom
                seen[side] = { none: bad.filter(b => !b.cut && titles.indexOf(b.title) < 0),
                    known: bad.filter(b => !b.cut && titles.indexOf(b.title) >= 0), cut: bad.filter(b => b.cut) }
                console.log(side + ", records: no blurb " + seen[side].none.length + ", no room under a two-line title "
                    + seen[side].known.length + ", cut " + seen[side].cut.length)
            }
            return seen[side]
        }
        function noBlurb(side) { const r = recordsOn(side)
            verify(r.none.length === 0, "cards that show no blurb line with a record line: " + names(r.none)) }
        function twoLineTitle(side) { const r = recordsOn(side)
            expectFail("", "open, a design decision: a two-line title and a record line leave no blurb line (" + r.known.length + " cards)", TestCase.Continue)
            verify(r.known.length === 0, "no blurb line under a two-line title: " + names(r.known)) }
        function cutBlurbs(side) { const r = recordsOn(side)
            expectFail("", "open: a record line leaves two blurb lines (" + r.cut.length + " cards)", TestCase.Continue)
            verify(r.cut.length === 0, "blurbs cut: " + names(r.cut)) }
        function test_cUprightRecordsNoBlurb() { noBlurb("upright") }
        function test_dUprightRecordsTwoLineTitle() { twoLineTitle("upright") }
        function test_eUprightRecordsCut() { cutBlurbs("upright") }
        function test_fSideRecordsNoBlurb() { noBlurb("side") }
        function test_gSideRecordsTwoLineTitle() { twoLineTitle("side") }
        function test_hSideRecordsCut() { cutBlurbs("side") }

        // The pages of every tab, upright and on its side. A tab without the Together cards holds 14 tiles upright
        // and 15 on its side on one page, and 12 a page once it has a pager (the numbers of
        // helper/listpage_test.go). The pages share the tiles in full rows, and the last page holds at least half
        // as many as the others, so no tile stands alone.
        function field(item) {
            if (item.objectName === "listField") return item
            for (let i = 0; i < item.children.length; i++) { const f = field(item.children[i]); if (f) return f }
            return null
        }
        function pagesOf(w, h, side, one) {
            root.withRecords = false
            root.width = w; root.height = h
            fake.landscape = w > h
            const f = field(page)
            verify(f !== null, "the list has its field of tiles")
            const said = []
            for (const t of page.tabs) {
                Prefs.listTab = t.id
                tryCompare(page, "tab", t.id, 20000)
                waitForRendering(root)
                const n = page.shown.length, on = []
                for (let k = 0; k < f.pages; k++) on.push(f.firstOf(k + 1) - f.firstOf(k))
                said.push(t.id + " " + n + ": " + on.join("+") + " (a page holds " + f.fit + ")")
                compare(on.reduce((a, b) => a + b, 0), n, side + ", " + t.id + ": every tile is on a page")
                for (const k of on) verify(k > 0 && k <= f.fit, side + ", " + t.id + ": pages of " + on.join(", ") + ", at most " + f.fit)
                verify(on.length === 1 || 2 * on[on.length - 1] >= on[0], side + ", " + t.id + ": the last page of " + on.join(", "))
            }
            console.log(side + ": " + said.join("; "))
        }
        function test_iPagesUpright() { pagesOf(1620, 2160, "upright", 14) }
        function test_jPagesSide() { pagesOf(2160, 1620, "side", 15) }

        // The pager's rule at every count of games from 1 to 120, on the Together tab with its two cards at rest
        // and while a code is typed (the tab with the least room), upright and on its side: every tile is on one
        // page, no page is empty or over full, and the last page holds at least half the first.
        function typer(item) {
            if (item.typing !== undefined) return item
            for (let i = 0; i < item.children.length; i++) { const f = typer(item.children[i]); if (f) return f }
            return null
        }
        function test_kPagesEveryCount() {
            root.withRecords = false
            const games = fake.games, hall = fake.hall, f = field(page), near = typer(page)
            verify(near !== null, "the Play nearby card")
            const said = {}
            for (const [w, h, side] of [[1620, 2160, "upright"], [2160, 1620, "side"]]) for (const typing of [false, true]) {
                root.width = w; root.height = h; fake.landscape = w > h
                Prefs.listTab = "together"
                tryCompare(page, "tab", "together", 20000)
                for (let n = 1; n <= 120; n++) {
                    const gs = []
                    for (let i = 0; i < n; i++) { const g = GL.games[i % GL.games.length]
                        gs.push({ id: "g" + i, title: g.title, blurb: g.blurb, saved: true, ways: ["two", "tablets"] }) }
                    fake.games = gs
                    fake.hall = { name: "Anna", state: "on", asked: null, want: "", asks: [], people: [], late: null, games: gs.map(g => g.id) }
                    near.typing = typing
                    wait(0) // the cards and the field take their sizes; no frame is needed for the pager's numbers
                    const tag = side + (typing ? ", typing" : "") + ", " + n + " games"
                    compare(page.shown.length, n, tag)
                    const on = []
                    for (let k = 0; k < f.pages; k++) on.push(f.firstOf(k + 1) - f.firstOf(k))
                    compare(f.firstOf(0), 0, tag)
                    compare(on.reduce((a, b) => a + b, 0), n, tag + ": every tile is on a page")
                    for (const k of on) verify(k > 0 && k <= f.fit, tag + ": pages of " + on.join(", ") + ", at most " + f.fit)
                    verify(on.length === 1 || 2 * on[on.length - 1] >= on[0], tag + ": the last page of " + on.join(", "))
                    if (n === 55) said[side + (typing ? " typing" : "")] = on.join(" ")
                }
            }
            near.typing = false
            fake.games = games; fake.hall = hall
            console.log("55 games: " + JSON.stringify(said))
            // Today's count on the side, as the page shows it.
            compare(said["side"], "9 9 9 9 6 6 7")
            compare(said["side typing"], "6 6 6 6 6 6 6 6 3 4")
        }
    }
}
