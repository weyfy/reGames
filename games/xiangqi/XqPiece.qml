import QtQuick
import "../../shell"
import "glyphs.js" as Glyphs

// One Xiangqi piece: a disc with the piece's sign. Red: a grey or rose disc with a double rim, the sign in red (ink
// with colour off). Black: a white disc with one thick rim, the sign in ink. So the sides differ by colour and by
// the rim. Two sets of signs (Prefs.xiangqiPieces): "pictures", our own small drawings that tell the kind at a glance
// (crown, shield, elephant, horse, wheel, cannon, spear); "characters", the traditional signs as our own strokes
// (glyphs.js). Neither uses a font: the canvas draws lines and shapes only.
Canvas {
    id: pc
    property int kind: 0  // 1 general, 2 advisor, 3 elephant, 4 horse, 5 chariot, 6 cannon, 7 soldier
    property int side: 1  // 1 Red, 2 Black
    property string pieces: Prefs.xiangqiPieces // "pictures" or "characters"
    readonly property string look: [kind, side, pieces, width, Theme.on].join(",")
    antialiasing: true
    onLookChanged: requestPaint()

    onPaint: {
        const g = getContext("2d")
        g.reset()
        const s = width
        if (kind <= 0 || s <= 0) return
        const fg = side === 1 ? Theme.player1 : Theme.ink
        const rimW = Math.max(3, Math.round(s * 0.05))
        // The disc and its rim.
        g.beginPath(); g.arc(s / 2, s / 2, s / 2 - rimW / 2, 0, 2 * Math.PI)
        g.fillStyle = side === 1 ? Theme.player1Fill : Theme.paper; g.fill()
        g.lineWidth = rimW; g.strokeStyle = fg; g.stroke()
        if (side === 1) {
            g.beginPath(); g.arc(s / 2, s / 2, s / 2 - rimW * 2.6, 0, 2 * Math.PI)
            g.lineWidth = Math.max(2, Math.round(rimW * 0.6)); g.stroke()
        } else {
            g.beginPath(); g.arc(s / 2, s / 2, s / 2 - rimW * 1.4, 0, 2 * Math.PI)
            g.lineWidth = rimW; g.stroke()
        }
        // The sign in the inner box.
        const box = s * 0.56, o = (s - box) / 2
        const P = (x, y) => [o + x * box / 100, o + y * box / 100]
        g.lineCap = "round"; g.lineJoin = "round"
        g.strokeStyle = fg; g.fillStyle = fg
        if (pieces === "characters") {
            g.lineWidth = Math.max(3, box * 0.075)
            for (const st of Glyphs.sign(side, kind)) {
                g.beginPath()
                st.forEach((q, i) => { const p = P(q[0], q[1]); if (i === 0) g.moveTo(p[0], p[1]); else g.lineTo(p[0], p[1]) })
                g.stroke()
            }
            return
        }
        const lw = Math.max(3, box * 0.08)
        g.lineWidth = lw
        const poly = (pts, close) => { g.beginPath(); pts.forEach((q, i) => { const p = P(q[0], q[1]); if (i === 0) g.moveTo(p[0], p[1]); else g.lineTo(p[0], p[1]) }); if (close) g.closePath() }
        const disc = (x, y, r) => { const p = P(x, y); g.beginPath(); g.arc(p[0], p[1], r * box / 100, 0, 2 * Math.PI) }
        switch (kind) {
        case 1: // the general: a crown with three points and a band
            poly([[8, 80], [4, 22], [30, 50], [50, 10], [70, 50], [96, 22], [92, 80]], true); g.fill()
            g.fillStyle = side === 1 ? Theme.player1Fill : Theme.paper
            for (const x of [30, 50, 70]) { disc(x, 68, 6); g.fill() }
            g.fillStyle = fg
            poly([[8, 88], [92, 88]]); g.stroke()
            break
        case 2: // the advisor: a shield with a cross
            poly([[10, 8], [90, 8], [90, 46], [50, 96], [10, 46]], true); g.stroke()
            poly([[50, 18], [50, 76]]); g.stroke()
            poly([[24, 38], [76, 38]]); g.stroke()
            break
        case 3: // the elephant from the front: a head, two big ears, a trunk curled up
            g.beginPath(); { const a = P(16, 40); g.ellipse(a[0] - 16 * box / 100, a[1] - 26 * box / 100, 32 * box / 100, 52 * box / 100) } g.fill()
            g.beginPath(); { const a = P(84, 40); g.ellipse(a[0] - 16 * box / 100, a[1] - 26 * box / 100, 32 * box / 100, 52 * box / 100) } g.fill()
            disc(50, 36, 26); g.fill()
            g.lineWidth = box * 0.16
            poly([[50, 50], [50, 80], [58, 94], [70, 90]]); g.stroke()
            g.fillStyle = side === 1 ? Theme.player1Fill : Theme.paper
            disc(40, 30, 5); g.fill(); disc(60, 30, 5); g.fill()
            break
        case 4: // the horse: a head and neck seen from the side, the mane behind, an eye
            poly([[30, 98], [34, 50], [24, 40], [40, 10], [48, 2], [52, 14], [70, 24], [96, 54], [90, 66], [72, 60], [60, 54], [74, 98]], true); g.fill()
            g.fillStyle = side === 1 ? Theme.player1Fill : Theme.paper
            disc(56, 30, 6); g.fill()
            g.lineWidth = lw * 0.7; g.strokeStyle = side === 1 ? Theme.player1Fill : Theme.paper
            poly([[30, 52], [38, 44]]); g.stroke(); poly([[34, 66], [42, 58]]); g.stroke(); poly([[36, 80], [44, 72]]); g.stroke()
            break
        case 5: // the chariot: a wheel with eight spokes
            disc(50, 50, 44); g.stroke()
            disc(50, 50, 10); g.fill()
            for (let a = 0; a < 8; a++) {
                const c = Math.cos(a * Math.PI / 4), sn = Math.sin(a * Math.PI / 4)
                poly([[50 + 10 * c, 50 + 10 * sn], [50 + 44 * c, 50 + 44 * sn]]); g.stroke()
            }
            break
        case 6: // the cannon: a barrel raised on a wheel, a ball before its mouth
            g.lineWidth = box * 0.2
            poly([[14, 74], [74, 30]]); g.stroke()
            g.lineWidth = lw
            g.fillStyle = side === 1 ? Theme.player1Fill : Theme.paper
            disc(38, 70, 17); g.fill(); g.stroke()
            g.fillStyle = fg
            disc(38, 70, 5); g.fill()
            disc(88, 14, 9); g.fill()
            poly([[6, 92], [72, 92]]); g.stroke()
            break
        case 7: // the soldier: a spear, a leaf blade on a shaft with a cross guard
            poly([[50, 2], [64, 22], [50, 40], [36, 22]], true); g.fill()
            poly([[50, 36], [50, 98]]); g.stroke()
            poly([[34, 46], [66, 46]]); g.stroke()
            break
        }
    }
}
