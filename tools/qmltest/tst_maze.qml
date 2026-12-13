import QtQuick
import QtTest
import "../../shell"
import "../../games/maze" as Game
import "views_maze.js" as Views

// The Maze page over the views of views_maze.js (written by TestQmlViews, games/maze/views_test.go): for each level
// "fresh", "play" (half a shortest way and Show me's rings), "dead" (a way into a dead end and Show me's frame) and
// "end". Each scene, upright and on its side: the way drawn once per cell, the walls one canvas, the start and the
// goal with their words on the page, the rings and the frame of Show me, the buttons a finger high, the end card
// only at the end, and the widest band of bare paper under 15 % of the height. On Strong the corridor between two
// walls is at least 6 mm (55 px at 229 dpi), and one more column or row would make it narrower on one side
// (the largest size); each level's sizes are logged in mm.
// Then the pen: a line from the way's end becomes steps (one act a piece, sent when the pen lifts or at 16 steps),
// drawn at once; a line through a wall stops there; shaky lines (a quarter cell of shake, corners cut within a
// quarter cell of a wall's end) give exactly the cells of the way they follow; a line drawn back takes the way
// back; a tap on a cell of the way cuts back to it; a line or tap elsewhere does nothing; a cut keeps the cells'
// items; Undo, Show me, Start again (after its question); the end card and Again.
// After review AJ: a line of several pieces says "more" from its second piece on (one Undo for the line) and stays
// drawn until the game has answered its last piece; a step there and back sends nothing; a pen that comes down just
// beside the way's end, also behind a wall, starts the line; a pen that comes down elsewhere, a tap that turns
// into a line and a line off the maze get the page's own sentence.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_maze.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; property string inkMethod: ""; gameId: "maze" }
    Game.Page { id: page; app: fake; anchors.fill: parent }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function pen() { return find(page, o => o.tapAt !== undefined) }
    function board() { return pen().parent }
    function wayItems() { return all(board(), o => o.arms !== undefined && o.last !== undefined, []) }
    function walls() { return find(board(), o => o.look !== undefined && o.half !== undefined) }
    function rings() { return all(board(), o => o.radius !== undefined && o.children.length === 1 && o.children[0].text !== undefined
        && /^[1-5]$/.test(String(o.children[0].text)), []) }
    function word(t) { return find(page, o => o.font !== undefined && o.text === t) }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function acts() { return fake.acts.map(a => JSON.parse(a)) }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }
    function mm(px) { return (px / 229 * 25.4).toFixed(1) }
    // The widest band across the page, under the bar, where no wall, word or button lies.
    function band() {
        const inked = [walls()].concat(all(page, o => o.strong !== undefined && o.clicked !== undefined
            || o.font !== undefined && o.text !== undefined && String(o.text).length > 0 && o.contentHeight !== undefined, []))
        const spans = inked.map(o => { const p = o.mapToItem(root, 0, 0); return [p.y, p.y + o.height] })
        spans.sort((a, b) => a[0] - b[0])
        let top = 0, widest = 0
        for (const b of all(page, o => o.title === "Maze" && o.status !== undefined, []))
            top = b.mapToItem(root, 0, 0).y + b.height
        for (const s of spans) {
            if (s[1] <= top) continue
            widest = Math.max(widest, s[0] - top)
            top = Math.max(top, s[1])
        }
        return Math.max(widest, root.height - top)
    }
    // The cell size the page gives a maze of w by h (upright) on this page; the corridor is the cell less a wall.
    function corridorFor(w, h, land) {
        const width = land ? 2160 : 1620, height = land ? 1620 : 2160
        const cols = land ? h : w, rows = land ? w : h
        const wordW = land ? 150 : 0, wordH = land ? 0 : 64, toolsH = Theme.touch + 120, bar = page.children[0].height
        const cell = Math.min(200, Math.floor((width - 2 * wordW - 60) / cols), Math.floor((height - bar - 2 * wordH - toolsH - 60) / rows))
        return cell - Math.max(4, Math.round(cell / 12))
    }

    // The maze's own reckoning, for the test: a shortest way from cell a to cell b over the view's open sides.
    function passes(v, i, j) {
        const w = v.w, ic = i % w, ir = Math.floor(i / w), jc = j % w, jr = Math.floor(j / w)
        const s = jc === ic && jr === ir - 1 ? 1 : jr === ir && jc === ic + 1 ? 2 : jc === ic && jr === ir + 1 ? 4 : jr === ir && jc === ic - 1 ? 8 : 0
        return s !== 0 && (v.open[i] & s) !== 0
    }
    function wayFrom(v, a, b) {
        const n = v.w * v.h, prev = new Array(n).fill(-2)
        prev[a] = -1
        const q = [a]
        while (q.length) {
            const i = q.shift()
            for (const j of [i - v.w, i + 1, i + v.w, i - 1])
                if (j >= 0 && j < n && prev[j] === -2 && passes(v, i, j)) { prev[j] = i; q.push(j) }
        }
        const out = []
        for (let k = b; k !== -1; k = prev[k]) out.unshift(k)
        return out
    }

    TestCase {
        name: "MazePage"
        when: windowShown

        function shoot(name) {
            wait(0); waitForPolish(root.Window.window, 20000)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        // A new scene. The fake app answers nothing, so first the page gets the answers it still waits for (the
        // game sends one view for each piece of line).
        function show(name) {
            for (let n = 0; page.inFlight > 0 && n < 100; n++) fake.view = JSON.parse(JSON.stringify(fake.view))
            compare(page.inFlight, 0, "every piece answered")
            fake.view = JSON.parse(JSON.stringify(Views.views[name])); wait(0); waitForPolish(root.Window.window, 20000)
        }
        function sentence(t) { return find(page, o => o.font !== undefined && o.maximumLineCount === 2 && o.text === t) }
        // A cell of the way path (not its last two) with a wall towards a cell of the maze that is not on the way
        // beside it: [the place in the path, the cell behind the wall].
        function wallBeside(v, path) {
            for (let i = 3; i < path.length - 2; i++) {
                const c = path[i]
                for (const j of [c - v.w, c + 1, c + v.w, c - 1]) {
                    const same = j >= 0 && j < v.w * v.h && (Math.abs(j - c) === v.w || Math.floor(j / v.w) === Math.floor(c / v.w))
                    if (same && !passes(v, c, j) && j !== path[i + 1] && j !== path[i - 1]) return [i, j]
                }
            }
            return null
        }
        function showView(v) { fake.view = JSON.parse(JSON.stringify(v)); wait(0); waitForPolish(root.Window.window, 20000) }
        // A place in cells of the maze (upright: column x, row y) in the board's pixels; on its side turned.
        function px(x, y) {
            const c = page.cell
            return page.land ? [y * c, (page.mw - x) * c] : [x * c, y * c]
        }
        function mid(i) { const w = page.mw; return [i % w + 0.5, Math.floor(i / w) + 0.5] }
        // A line through the places (in cells), the pen moved every tenth of a cell.
        function draw(spots) {
            const b = pen()
            let p = px(spots[0][0], spots[0][1])
            mousePress(b, p[0], p[1])
            for (let i = 1; i < spots.length; i++) {
                const a = spots[i - 1], z = spots[i], n = Math.max(1, Math.ceil(Math.hypot(z[0] - a[0], z[1] - a[1]) * 10))
                for (let k = 1; k <= n; k++) { p = px(a[0] + (z[0] - a[0]) * k / n, a[1] + (z[1] - a[1]) * k / n); mouseMove(b, p[0], p[1]) }
            }
            mouseRelease(b, p[0], p[1])
        }
        function tap(i) { const p = px(mid(i)[0], mid(i)[1]); mouseClick(pen(), p[0], p[1]) }
        // The cells the acts since act k sent, as one way (each piece starts at the last one's end).
        function sentSince(k) {
            const out = []
            for (const a of acts().slice(k)) {
                verify(a.line !== undefined, "only lines were sent: " + JSON.stringify(a))
                if (out.length) compare(a.line[0], out[out.length - 1], "a piece starts at the end of the one before")
                else out.push(a.line[0])
                for (const c of a.line.slice(1)) out.push(c)
            }
            return out
        }
        // The view with the way set (the game's answer to the pieces).
        function withWay(v, way) {
            const w = JSON.parse(JSON.stringify(v))
            w.way = way; w.steps = way.length - 1; w.canUndo = true; w.hint = []; w.back = -1; w.say = ""
            return w
        }
        // A small sure random: the same shake on every run.
        property int seed: 1
        function rnd() { seed = (seed * 1103515245 + 12345) % 2147483648; return seed / 2147483648 }

        // What the player sees of the walls: for each cell and side, the middle of that side is ink when the
        // maze has a wall there, and paper when it is open, upright and turned (on its side the maze's north is
        // the page's west, its east the page's north). The way's middle line is the way's colour, every cell.
        function checkPixels(v, at) {
            const img = grabImage(root), n = page.cell, half = Math.floor(page.wall / 2), mid = Math.floor(page.wall / 2)
            const o0 = board().mapToItem(root, 0, 0)
            const turned = { 1: 8, 2: 1, 4: 2, 8: 4 }
            let bad = 0
            for (let i = 0; i < v.w * v.h; i++) {
                const dc = page.land ? Math.floor(i / v.w) : i % v.w, dr = page.land ? v.w - 1 - i % v.w : Math.floor(i / v.w)
                for (const ms of [1, 2, 4, 8]) {
                    const ds = page.land ? turned[ms] : ms, open = (v.open[i] & ms) !== 0
                    const x = ds === 8 ? dc * n - half + mid : ds === 2 ? (dc + 1) * n - half + mid : dc * n + Math.floor(n / 2)
                    const y = ds === 1 ? dr * n - half + mid : ds === 4 ? (dr + 1) * n - half + mid : dr * n + Math.floor(n / 2)
                    const ink = img.red(o0.x + x, o0.y + y) < 100 && img.blue(o0.x + x, o0.y + y) < 100
                    if (ink === open && v.way.indexOf(i) < 0 && bad++ < 5)
                        fail(at + ": cell " + i + " side " + ms + " shows " + (ink ? "a wall" : "no wall") + " where the maze is " + (open ? "open" : "closed"))
                }
            }
            for (let k = 0; k + 1 < v.way.length; k++) {
                const a = v.way[k], b = v.way[k + 1]
                const ax = (page.dcol(a) + 0.5) * n, ay = (page.drow(a) + 0.5) * n, bx = (page.dcol(b) + 0.5) * n, by = (page.drow(b) + 0.5) * n
                for (const f of [0.25, 0.5, 0.75]) {
                    const px = Math.floor(o0.x + ax + (bx - ax) * f), py = Math.floor(o0.y + ay + (by - ay) * f)
                    verify(Qt.colorEqual(img.pixel(px, py), Theme.select), at + ": the way's line between cells " + a + " and " + b)
                }
            }
        }

        function test_scenes() {
            for (const land of [false, true]) {
                turn(land)
                for (const lv of ["easy", "medium", "hard"]) for (const sc of ["fresh", "play", "dead", "end"]) {
                    const name = sc + "-" + lv
                    show(name)
                    const v = fake.view, at = "maze " + name + ", " + (land ? "on its side" : "upright")
                    const items = wayItems()
                    compare(items.length, v.way.length, at + ": an item for each cell of the way")
                    items.forEach((o, i) => compare(o.at, v.way[i], at + ": way item " + i + " on its cell"))
                    verify(walls().look !== "" && onPage(walls()), at + ": the walls on the page")
                    compare(page.cols * page.rows, v.w * v.h, at + ": every cell")
                    verify(land ? page.cols > page.rows : page.cols < page.rows, at + ": the maze has the page's shape")
                    for (const t of ["Start", "Goal"]) verify(word(t) !== null && onPage(word(t)), at + ": the word " + t)
                    // Start upright above the maze, on its side left of it; Goal below, or right.
                    const s = word("Start").mapToItem(board(), 0, 0), g = word("Goal").mapToItem(board(), 0, 0)
                    verify(land ? s.x < 0 && g.x > board().width - 1 : s.y < 0 && g.y > board().height - 1, at + ": the words beside the maze")
                    compare(rings().length, v.hint.length, at + ": a numbered ring for each cell Show me marks")
                    const fr = find(board(), o => o.at !== undefined && o.border !== undefined && o.width === page.cell - 2 * page.wall)
                    compare(fr !== null, v.back >= 0, at + ": the frame only on a cell to go back to")
                    for (const k of ["Undo", "Show me", "Start again"])
                        verify(button(k) !== null && onPage(button(k)) && button(k).height >= Theme.touch, at + ": " + k + " on the page, a finger high")
                    if (sc !== "end") checkPixels(v, at)
                    if (sc === "end") tryVerify(() => endCard() !== null, 20000, at + ": the end card comes")
                    compare(endCard() !== null && endCard().result === "win", sc === "end", at + ": the end card only at the end")
                    if (sc !== "end")
                        verify(band() < 0.15 * root.height, at + ": the widest bare band is " + band() + " px of " + root.height)
                    if (sc === "fresh") {
                        const corridor = page.cell - page.wall
                        console.log(at + ": " + v.w + " by " + v.h + ", cell " + page.cell + " px (" + mm(page.cell) + " mm), wall "
                            + page.wall + " px, corridor " + corridor + " px (" + mm(corridor) + " mm), way " + page.thick
                            + " px; widest bare band " + band() + " px of " + root.height + " (" + (100 * band() / root.height).toFixed(1) + " %)")
                        if (lv === "hard") {
                            verify(corridor >= 55, at + ": the corridor is " + corridor + " px, under 6 mm")
                            compare(corridorFor(v.w, v.h, land), corridor, at + ": the test reckons the page's sizes")
                            for (const [w, h] of [[v.w + 1, v.h], [v.w, v.h + 1]]) {
                                const c = Math.min(corridorFor(w, h, false), corridorFor(w, h, true))
                                verify(c < 55, "a maze of " + w + " by " + h + " would keep 6 mm (" + c + " px): Strong is not the largest")
                            }
                        }
                    }
                    if (sc !== "fresh" || lv !== "medium") shoot("maze-" + name + (land ? "-side" : ""))
                }
            }
            turn(false)
        }

        // The walls paint once per maze, size and turn: a new way leaves their look alone.
        function test_wallsPaintOnce() {
            turn(false)
            show("fresh-easy")
            const look = walls().look
            showView(Views.views["play-easy"])
            showView(withWay(Views.views["fresh-easy"], wayFrom(Views.views["fresh-easy"], Views.views["fresh-easy"].start, 9)))
            compare(walls().look, look, "the way changed, the walls did not")
            turn(true)
            verify(walls().look !== look, "the walls paint again on the turn")
            turn(false)
        }

        // A line from the way's end: steps drawn at once, one act when the pen lifts; the game's answer redraws
        // nothing; a line through a wall stops there; a line that starts elsewhere does nothing.
        function test_line() {
            for (const land of [false, true]) {
                turn(land)
                show("fresh-easy")
                const v = fake.view, side = land ? " (on its side)" : ""
                const path = wayFrom(v, v.start, v.goal)
                const b = pen()
                const n0 = fake.acts.length
                let p = px(mid(path[0])[0], mid(path[0])[1])
                mousePress(b, p[0], p[1])
                compare(fake.inkMethod, "Fast", "the fast ink mode while the pen is down" + side)
                for (let k = 1; k <= 6; k++) {
                    const a = mid(path[k - 1]), z = mid(path[k])
                    for (let s = 1; s <= 10; s++) { p = px(a[0] + (z[0] - a[0]) * s / 10, a[1] + (z[1] - a[1]) * s / 10); mouseMove(b, p[0], p[1]) }
                    compare(wayItems().length, k + 1, "step " + k + " draws at once" + side)
                }
                compare(fake.acts.length, n0, "nothing sent before 16 steps or the lift" + side)
                const kept = wayItems()
                mouseRelease(b, p[0], p[1])
                compare(fake.inkMethod, "", "the usual ink mode once the pen is up" + side)
                compare(acts().slice(n0), [{ line: path.slice(0, 7) }], "one piece of six steps" + side)
                showView(withWay(v, path.slice(0, 7)))
                const after = wayItems()
                compare(after.length, 7, "the game's answer: the same way" + side)
                for (let i = 0; i < 7; i++) verify(after[i] === kept[i], "the answer keeps way item " + i + side)
                compare(after[6].last, true, "the end has the large dot" + side)
                // A line that starts on another cell of the way, or off it, does nothing.
                const n1 = fake.acts.length
                draw([mid(path[2]), mid(path[3]), mid(path[4])])
                draw([mid(path[10]), mid(path[11])])
                compare(fake.acts.length, n1, "lines that start away from the end do nothing" + side)
                compare(wayItems().length, 7, "and draw nothing" + side)
                // A line through a wall: the piece ends there; the way keeps the cells before it.
                let e = -1, wcell = -1
                for (let i = 0; i < path.length - 1 && e < 0; i++) {
                    const c = path[i]
                    for (const j of [c - v.w, c + 1, c + v.w, c - 1]) {
                        const same = j >= 0 && j < v.w * v.h && (Math.abs(j - c) === v.w || Math.floor(j / v.w) === Math.floor(c / v.w))
                        if (same && !passes(v, c, j) && j !== path[i + 1] && (i === 0 || j !== path[i - 1])) { e = i; wcell = j; break }
                    }
                }
                verify(e >= 0, "a wall beside the way")
                showView(withWay(v, path.slice(0, e + 1)))
                const n2 = fake.acts.length
                const beyond = [2 * mid(wcell)[0] - mid(path[e])[0], 2 * mid(wcell)[1] - mid(path[e])[1]]
                draw([mid(path[e]), mid(wcell), beyond])
                compare(acts().slice(n2), [{ line: [path[e], wcell] }], "a line into a wall sends the step into it, and nothing beyond" + side)
                compare(wayItems().length, e + 1, "the way stays at the wall" + side)
            }
            turn(false)
        }

        // Shaky lines: each level's fresh maze drawn along its shortest way with a shake of up to a quarter cell
        // across the way and every corner cut within a quarter cell of its point: the steps are the way, exactly.
        function test_shaky() {
            let cuts = 0
            for (const land of [false, true]) {
                turn(land)
                for (const lv of ["easy", "medium", "hard"]) for (let round = 0; round < 3; round++) {
                    show("fresh-" + lv)
                    const v = fake.view, path = wayFrom(v, v.start, v.goal), at = lv + " round " + round + (land ? " on its side" : "")
                    seed = 7 + round + (land ? 100 : 0)
                    // The places the line runs through: the middle of each cell, but at a turn between two straight
                    // steps the corner of the turn (where the walls of its inner side end), cut: within 0.15 cell of
                    // it, on any side. Between two middles the line shakes across the way by up to 0.24 cell.
                    const turnAt = k => k >= 1 && k + 1 < path.length && path[k + 1] - path[k] !== path[k] - path[k - 1]
                    const anchors = [[mid(path[0]), false]]
                    for (let k = 1; k < path.length; k++) {
                        if (turnAt(k) && !turnAt(k - 1) && !turnAt(k + 1)) {
                            const a = mid(path[k - 1]), z = mid(path[k + 1]), r = rnd() * 0.15, t = rnd() * 2 * Math.PI
                            anchors.push([[(a[0] + z[0]) / 2 + r * Math.cos(t), (a[1] + z[1]) / 2 + r * Math.sin(t)], true])
                            cuts++
                        } else anchors.push([mid(path[k]), false])
                    }
                    const spots = [anchors[0][0]]
                    for (let k = 1; k < anchors.length; k++) {
                        const a = anchors[k - 1][0], z = anchors[k][0], dx = z[0] - a[0], dy = z[1] - a[1]
                        if (!anchors[k - 1][1] && !anchors[k][1])
                            for (let s = 1; s < 5; s++) {
                                const sh = (rnd() * 2 - 1) * 0.24
                                spots.push([a[0] + dx * s / 5 - dy * sh, a[1] + dy * s / 5 + dx * sh])
                            }
                        spots.push(z)
                    }
                    const n0 = fake.acts.length
                    draw(spots)
                    compare(sentSince(n0), path, at + ": the shaky line gives the way")
                    verify(acts().slice(n0).every(a => a.line.length <= 17), at + ": pieces of at most 16 steps")
                }
            }
            console.log("shaky lines: " + cuts + " corners cut, every line gave its way")
            verify(cuts > 50, "the lines cut corners")
            turn(false)
        }

        // A line that cuts a corner deeper than a quarter cell into a cell behind a wall stops at that wall.
        function test_deepCorner() {
            turn(false)
            show("fresh-medium")
            const v = fake.view, path = wayFrom(v, v.start, v.goal)
            let done = false
            for (let k = 1; k + 1 < path.length && !done; k++) {
                const a = path[k - 1], c = path[k + 1]
                if (path[k + 1] - path[k] === path[k] - path[k - 1]) continue
                const d = a + c - path[k] // the fourth cell of the corner
                if (passes(v, a, d) || passes(v, c, d)) continue
                showView(withWay(v, path.slice(0, k)))
                const n0 = fake.acts.length
                const ma = mid(a), md = mid(d), mc = mid(c)
                // Through d's middle half: 0.35 cell from the corner.
                const cx = (ma[0] + mc[0]) / 2, cy = (ma[1] + mc[1]) / 2
                const deep = [cx + (md[0] - cx) * 0.5, cy + (md[1] - cy) * 0.5]
                draw([ma, deep, mc])
                compare(JSON.stringify(acts().slice(n0)), JSON.stringify([{ line: [a, d] }]), "a deep cut stops at the wall")
                done = true
            }
            verify(done, "a turn with a closed fourth cell")
        }

        // Back along the way takes it back; a tap on the way cuts back to that cell and keeps the items before it;
        // a tap off the way or on its end does nothing.
        function test_back() {
            for (const land of [false, true]) {
                turn(land)
                show("fresh-medium")
                const v = fake.view, path = wayFrom(v, v.start, v.goal), side = land ? " (on its side)" : ""
                showView(withWay(v, path.slice(0, 10)))
                const n0 = fake.acts.length
                draw([mid(path[9]), mid(path[8]), mid(path[7]), mid(path[6])])
                compare(acts().slice(n0), [{ line: [path[9], path[8], path[7], path[6]] }], "a line back along the way" + side)
                compare(wayItems().length, 7, "the way drawn back at once" + side)
                showView(withWay(v, path.slice(0, 7)))
                const before = wayItems()
                tap(path[2])
                compare(lastAct(), { cut: path[2] }, "a tap on a cell of the way" + side)
                showView(withWay(v, path.slice(0, 3)))
                const after = wayItems()
                compare(after.length, 3, "the cut way" + side)
                for (let i = 0; i < 3; i++) verify(after[i] === before[i], "the cut keeps item " + i + side)
                compare(after[2].last, true, "the new end has the large dot" + side)
                const n1 = fake.acts.length
                tap(path[20])
                compare(fake.acts.length, n1, "a tap off the way does nothing" + side)
                tap(path[2])
                compare(fake.acts.length, n1, "a tap on the end draws nothing and sends nothing" + side)
            }
            turn(false)
        }

        // A line of forty steps goes in three pieces: the first as a line of its own, the next two with "more".
        // The whole line stays drawn while the answers to the first pieces come (they hold a shorter way), and
        // the page lets go of it with the last answer. The next line starts without "more". A refusal lets go at once.
        function test_longLine() {
            for (const land of [false, true]) {
                turn(land)
                show("fresh-hard")
                const v = fake.view, path = wayFrom(v, v.start, v.goal), side = land ? " (on its side)" : ""
                verify(path.length > 45, "a long way")
                const n0 = fake.acts.length
                draw(path.slice(0, 41).map(c => mid(c)))
                const sent = acts().slice(n0)
                compare(sent.map(a => a.line.length), [17, 17, 9], "pieces of 16, 16 and 8 steps" + side)
                compare(sent.map(a => a.more === true), [false, true, true], "the pieces after the first say more" + side)
                compare(sentSince(n0), path.slice(0, 41), "together the line" + side)
                compare(page.inFlight, 3, "three answers awaited" + side)
                const kept = wayItems()
                for (const n of [17, 33]) {
                    showView(withWay(v, path.slice(0, n)))
                    compare(wayItems().length, 41, "the answer with " + n + " cells leaves the line drawn" + side)
                }
                showView(withWay(v, path.slice(0, 41)))
                verify(page.draft === null && page.inFlight === 0, "the last answer: the game's way shows" + side)
                const after = wayItems()
                compare(after.length, 41)
                for (let i = 0; i < 41; i++) verify(after[i] === kept[i], "the answers keep way item " + i + side)
                const n1 = fake.acts.length
                draw([mid(path[40]), mid(path[41]), mid(path[42])])
                compare(acts().slice(n1), [{ line: [path[40], path[41], path[42]] }], "the next line starts without more" + side)
                compare(wayItems().length, 43, "drawn until the answer" + side)
                fake.noticeText = ""
                fake.notice("Draw on from the end of your way.")
                verify(page.draft === null && page.inFlight === 0, "a refusal lets go of the line" + side)
                compare(wayItems().length, 41, "and the game's way shows" + side)
            }
            turn(false)
        }

        // A line that goes two steps on and the same two back changes nothing: nothing is sent (the game would
        // answer "The way did not change."), and the way is as before.
        function test_thereAndBack() {
            turn(false)
            show("fresh-medium")
            const v = fake.view, path = wayFrom(v, v.start, v.goal)
            showView(withWay(v, path.slice(0, 6)))
            const n0 = fake.acts.length
            draw([5, 6, 7, 6, 5].map(k => mid(path[k])))
            compare(fake.acts.length, n0, "there and back sends nothing")
            verify(page.draft === null, "and keeps no line")
            compare(wayItems().length, 6, "the way as before")
            // On and back by one cell less: the one step is sent, as one piece.
            draw([5, 6, 7, 6].map(k => mid(path[k])))
            compare(acts().slice(n0), [{ line: [path[5], path[6], path[7], path[6]] }], "two on, one back: one piece")
        }

        // The pen comes down a fifth of a cell outside the end's cell, behind a wall: the line starts all the same
        // and the wall does not stop it. Farther away it starts nothing, and the page says where to draw from;
        // so it does when a tap on the way turns into a line. A line off the maze gets the wall's sentence.
        function test_besideTheEnd() {
            for (const land of [false, true]) {
                turn(land)
                show("fresh-medium")
                const v = fake.view, path = wayFrom(v, v.start, v.goal), side = land ? " (on its side)" : ""
                const wb = wallBeside(v, path)
                verify(wb !== null, "a wall beside the way")
                const e = wb[0], me = mid(path[e]), mw = mid(wb[1])
                showView(withWay(v, path.slice(0, e + 1)))
                const n0 = fake.acts.length
                const from = [me[0] + (mw[0] - me[0]) * 0.7, me[1] + (mw[1] - me[1]) * 0.7]
                draw([from, me, mid(path[e + 1]), mid(path[e + 2])])
                compare(acts().slice(n0), [{ line: [path[e], path[e + 1], path[e + 2]] }], "a line from just behind the wall" + side)
                showView(withWay(v, path.slice(0, e + 3)))
                // Just behind the wall and back up: nothing.
                const end = path[e + 2], n1 = fake.acts.length
                showView(withWay(v, path.slice(0, e + 1)))
                draw([from, from])
                compare(fake.acts.length, n1, "the pen down and up beside the end sends nothing" + side)
                compare(sentence(page.fromDot), null, "and gets no sentence" + side)
                // Half a cell behind the wall: out of reach.
                const b = pen(), far = px(mw[0], mw[1])
                mousePress(b, far[0], far[1])
                verify(sentence(page.fromDot) !== null, "a pen down away from the end: the page says where to draw from" + side)
                mouseRelease(b, far[0], far[1])
                compare(fake.acts.length, n1, "and sends nothing" + side)
                if (!land) shoot("maze-fromdot")
                draw([me, me])
                compare(sentence(page.fromDot), null, "the sentence goes with the next pen on the end" + side)
                // A tap on the way that turns into a line.
                let p = px(mid(path[0])[0], mid(path[0])[1])
                mousePress(b, p[0], p[1])
                compare(sentence(page.fromDot), null, "a pen down on the way: no sentence yet" + side)
                p = px(mid(path[1])[0], mid(path[1])[1])
                mouseMove(b, p[0], p[1])
                verify(sentence(page.fromDot) !== null, "the tap turned into a line: the sentence" + side)
                mouseRelease(b, p[0], p[1])
                compare(fake.acts.length, n1, "and no cut" + side)
                // The game's next answer to a button takes the sentence away.
                showView(withWay(v, path.slice(0, e + 1)))
                compare(sentence(page.fromDot), null, "the next answer takes the sentence away" + side)
                // Off the maze: from the start's cell over the edge beside it.
                show("fresh-medium")
                const s = mid(v.start), sc = v.start % v.w, sr = Math.floor(v.start / v.w)
                const out = sr === 0 ? [s[0], -0.4] : sr === v.h - 1 ? [s[0], v.h + 0.4] : sc === 0 ? [-0.4, s[1]] : [v.w + 0.4, s[1]]
                verify(sr === 0 || sr === v.h - 1 || sc === 0 || sc === v.w - 1, "the start lies at the edge")
                draw([s, out])
                compare(fake.acts.length, n1, "a line off the maze sends nothing" + side)
                verify(sentence("A wall stops the line here.") !== null, "and the page says a wall stops it" + side)
            }
            turn(false)
        }

        function test_buttons() {
            turn(false)
            show("play-easy")
            button("Undo").clicked()
            compare(lastAct(), { undo: true })
            button("Show me").clicked()
            compare(lastAct(), { hint: true })
            const n = fake.acts.length
            button("Start again").clicked()
            compare(fake.acts.length, n, "Start again asks first")
            const sheet = find(page, o => o.title === "Start again?" && o.okText !== undefined)
            verify(sheet !== null && sheet.visible, "the question")
            shoot("maze-startagain")
            sheet.ok()
            sheet.visible = false
            compare(lastAct(), { clear: true })
            show("fresh-easy")
            verify(!button("Undo").enabled && !button("Start again").enabled, "Undo and Start again grey on a fresh maze")
            show("dead-hard")
            verify(String(fake.view.say).indexOf("dead end") >= 0, "the dead end scene says so")
            verify(find(page, o => o.text === fake.view.say && o.font !== undefined) !== null, "Show me's sentence under the maze")
        }

        function test_end() {
            for (const land of [false, true]) {
                turn(land)
                show("end-hard")
                tryVerify(() => endCard() !== null, 20000, "the end card comes")
                const v = fake.view, card = endCard()
                compare(card.result, "win")
                compare(card.text, "Your way: " + v.steps + " steps. The shortest way: " + v.shortest + " steps.")
                verify(v.steps > v.shortest, "the end of Strong went round a loop")
                verify(!button("Show me").enabled && !button("Undo").enabled, "no tools once solved")
                const n = fake.acts.length
                draw([mid(v.goal), mid(v.way[v.way.length - 2])])
                tap(v.way[3])
                compare(fake.acts.length, n, "a solved maze takes no line and no tap")
                card.again()
                compare(fake.lastNew, { level: "hard" }, "Again: a new maze of the level")
                // Gentle and Fair have one way: the card does not set a "shortest way" beside it.
                for (const lv of ["easy", "medium"]) {
                    show("end-" + lv)
                    tryVerify(() => endCard() !== null && endCard().text === "Your way: " + fake.view.steps + " steps.", 20000,
                        "the end of " + lv + " names the way's steps only")
                }
            }
            turn(false)
        }
    }
}
