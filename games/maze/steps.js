.pragma library

// The line under the pen as steps from cell to cell (games/maze/Page.qml). Places are in cells of the maze as the
// game has it (column x, row y, upright; the page turns the pen's place first when the tablet lies on its side).
// The maze is the view: w, h, open (per cell: 1 north, 2 east, 4 south, 8 west), goal.
//
// The pen's line counts for the cell it is in, read every tenth of a cell. A cell beside the way's end with no
// wall between is a step; a cell of the way takes the way back to it. A child's hand cuts corners: while the line
// is within a quarter cell of a corner of cells (where walls end), no cell it touches there counts, and the line
// goes on in the cell it reaches after the corner when the way can enter that cell (beside the end, or across the
// corner through an open cell beside both). Anywhere else a cell the way can
// not enter (a wall, the edge of the maze) stops the line: the rest of it is not kept.

var corner = 0.25   // how near a corner of cells the line may pass through a cell the way can not enter
var sample = 0.1    // the line is read every tenth of a cell
var pieceMax = 16   // the steps of one piece: then it goes to the game (the game takes up to 64)
var reach = 0.3     // a pen that comes down this near the way's last cell (in cells) still starts a line

function inside(m, c, r) { return c >= 0 && r >= 0 && c < m.w && r < m.h }

// The side of cell i that j lies on (1 north, 2 east, 4 south, 8 west), or 0 when j is not beside i.
function side(m, i, j) {
    var ic = i % m.w, ir = Math.floor(i / m.w), jc = j % m.w, jr = Math.floor(j / m.w)
    if (jc === ic && jr === ir - 1) return 1
    if (jr === ir && jc === ic + 1) return 2
    if (jc === ic && jr === ir + 1) return 4
    if (jr === ir && jc === ic - 1) return 8
    return 0
}

function passes(m, i, j) {
    var s = side(m, i, j)
    return s !== 0 && (m.open[i] & s) !== 0
}

// How far the place x, y lies outside cell k (0 inside it), in cells.
function outside(m, k, x, y) {
    var c = k % m.w, r = Math.floor(k / m.w)
    return Math.max(c - x, x - (c + 1), r - y, y - (r + 1), 0)
}

// A new line. way: the way the game keeps (its cells); x, y: where the pen came down. The line follows only
// when it starts in the way's last cell or within `reach` of it (the dot at the way's end nearly fills its cell,
// and a child's pen lands on its rim or on the wall beside it); else the result is null (it does nothing).
// A line that starts beside the cell is `loose` until it enters the last cell or steps on: see spot().
function start(m, way, x, y) {
    var end = way[way.length - 1]
    var out = outside(m, end, x, y)
    if (out > reach) return null
    return { m: m, way: way.slice(), piece: [end], x: x, y: y, wall: false, done: end === m.goal,
             near: [x, y], sent: [], from: way.join(), loose: out > 0, mute: false, more: false }
}

// The cell the way steps to: the way goes back to it when it is on the way, else it grows by it.
function step(t, k) {
    var at = t.way.indexOf(k)
    if (at >= 0) t.way = t.way.slice(0, at + 1)
    else t.way.push(k)
    t.piece.push(k)
    if (k === t.m.goal) t.done = true
}

function nearCorner(x, y) {
    var dx = x - Math.round(x), dy = y - Math.round(y)
    return dx * dx + dy * dy < corner * corner
}

// One spot of the line: what it does to the way.
function spot(t, x, y) {
    var m = t.m, c = Math.floor(x), r = Math.floor(y)
    var end = t.way[t.way.length - 1], k = inside(m, c, r) ? r * m.w + c : -1
    if (k === end) { t.near = [x, y]; t.loose = false; return }
    // The pen came down beside the last cell: until the line leaves the reach it only steps where the way is
    // open (a wall there does not stop a line that has not begun).
    if (t.loose) {
        if (outside(m, end, x, y) <= reach) {
            if (k >= 0 && passes(m, end, k)) { step(t, k); t.near = [x, y]; t.loose = false }
            return
        }
        t.loose = false
    }
    // Near a corner of cells the cell under the pen is not sure yet: the line counts again where it leaves.
    if (nearCorner(x, y)) return
    if (k >= 0 && passes(m, end, k)) { step(t, k); t.near = [x, y]; return }
    // Across a corner: the cell diagonal to the end, through an open cell beside both.
    var ec = end % m.w, er = Math.floor(end / m.w)
    if (k >= 0 && Math.abs(c - ec) === 1 && Math.abs(r - er) === 1) {
        var a = er * m.w + c, b = r * m.w + ec
        var viaA = passes(m, end, a) && passes(m, a, k), viaB = passes(m, end, b) && passes(m, b, k)
        if (viaA && viaB) {
            // Both: the one the line came nearer to before the corner.
            var da = Math.abs(t.near[1] - (er + 0.5)), db = Math.abs(t.near[0] - (ec + 0.5))
            if (db > da) viaB = false; else viaA = false
        }
        if (viaA || viaB) { step(t, viaA ? a : b); if (!t.done) step(t, k); t.near = [x, y]; return }
    }
    // A wall or the edge of the maze: the line stops here. A cell beside the end goes to the game, so it can
    // say why the way stopped; the edge of the maze and a closed corner have no such cell, so the page says it
    // (`mute`: the game will not).
    t.wall = true
    if (k >= 0 && side(m, end, k) !== 0) t.piece.push(k)
    else t.mute = true
}

// The pen moved to x, y: every spot from the last one, a tenth of a cell apart. The pieces to send wait in
// t.sent (take them with take()). Returns whether the way changed.
function move(t, x, y) {
    if (!t || t.wall || t.done) return false
    var before = t.way.join()
    var n = Math.max(1, Math.ceil(Math.hypot(x - t.x, y - t.y) / sample))
    var x0 = t.x, y0 = t.y
    for (var i = 1; i <= n && !t.wall && !t.done; i++) {
        spot(t, x0 + (x - x0) * i / n, y0 + (y - y0) * i / n)
        if (t.piece.length > pieceMax) flush(t)
    }
    t.x = x; t.y = y
    if (t.wall || t.done) flush(t)
    return before !== t.way.join()
}

// The piece so far goes to the game: when it has a step and changed the way, or ran into a wall (the game
// says so). A piece that went a step back and forth again changed nothing and is dropped.
function flush(t) {
    var now = t.way.join()
    if (t.piece.length > 1 && (now !== t.from || t.wall)) t.sent.push(t.piece)
    t.piece = [t.way[t.way.length - 1]]
    t.from = now
}

// The pen is up: the rest of the line goes.
function lift(t) { if (t) flush(t) }

// The pieces to send now, in order.
function take(t) {
    if (!t) return []
    var p = t.sent
    t.sent = []
    return p
}
