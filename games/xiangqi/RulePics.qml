import QtQuick
import "../../shell"

// The picture pages of the Xiangqi rules (shell/RulesPage.qml shows them after the text): one small drawing per
// piece with the points it may reach, and a line under it. As many drawings as fit on a page; no scrolling.
// A ring with a dot is a point the piece may reach, a thick ring a piece it may take; a piece in the way stays
// unmarked behind it.
Item {
    id: pics
    property real u: 1
    property int at: 0 // the picture page on screen, from 0
    readonly property int cols: width >= Math.round(1100 * u) ? 2 : 1
    readonly property int rows: Math.max(1, Math.floor(height / Math.round(560 * u)))
    readonly property int per: cols * rows
    readonly property int count: Math.ceil(kinds.length / per)
    readonly property real cw: width / cols
    readonly property real ch: height / rows

    // Each drawing: a window of the board, cols by rows points; palace: [col, row] of a palace's middle point;
    // river: the row above which the river runs; pieces [col, row, kind, side]; to: points it may reach;
    // take: pieces it may take.
    readonly property var kinds: [
        { c: 5, r: 4, palace: [2, 1], river: -1, pieces: [[2, 1, 1, 1]], to: [[2, 0], [1, 1], [3, 1], [2, 2]], take: [],
          text: "General: one point along a line, never out of the palace. The two generals may never face each other on an open line." },
        { c: 5, r: 4, palace: [2, 1], river: -1, pieces: [[2, 1, 2, 1]], to: [[1, 0], [3, 0], [1, 2], [3, 2]], take: [],
          text: "Advisor: one point slanted, never out of the palace." },
        { c: 5, r: 5, palace: [], river: 1, pieces: [[2, 2, 3, 1], [3, 3, 7, 1]], to: [[0, 4]], take: [], no: [[0, 0], [4, 0], [4, 4]],
          text: "Elephant: two points slanted. It never crosses the river, and a piece on the point between blocks it (a cross: not there)." },
        { c: 5, r: 5, palace: [], river: -1, pieces: [[2, 2, 4, 1], [2, 1, 7, 1], [4, 1, 7, 2]],
          to: [[0, 1], [0, 3], [1, 4], [3, 4], [4, 3]], take: [[4, 1]], no: [[1, 0], [3, 0]],
          text: "Horse: one point along a line, then one slanted outward. A piece next to it blocks that way (a cross: not there)." },
        { c: 5, r: 5, palace: [], river: -1, pieces: [[1, 2, 5, 1], [4, 2, 7, 2]],
          to: [[0, 2], [2, 2], [3, 2], [1, 0], [1, 1], [1, 3], [1, 4]], take: [[4, 2]],
          text: "Chariot: any number of points along a line, up to the first piece. It takes that piece if it is the other side's." },
        { c: 5, r: 5, palace: [], river: -1, pieces: [[0, 2, 6, 1], [2, 2, 7, 1], [4, 2, 4, 2], [0, 0, 7, 2]],
          to: [[1, 2], [0, 1], [0, 3], [0, 4]], take: [[4, 2]],
          text: "Cannon: moves like the chariot, but takes only by jumping over exactly one piece, of either side." },
        { c: 5, r: 5, palace: [], river: 3, pieces: [[1, 4, 7, 1], [3, 1, 7, 1]],
          to: [[1, 3], [3, 0], [2, 1], [4, 1]], take: [],
          text: "Soldier: one point forward. Over the river it may also step sideways. It never steps back." }
    ]

    function on(list, c, r) {
        for (const p of list) if (p[0] === c && p[1] === r) return true
        return false
    }

    Repeater {
        model: pics.per
        Item {
            id: cell
            readonly property int k: pics.at * pics.per + index
            readonly property var d: k < pics.kinds.length ? pics.kinds[k] : null
            visible: !!d
            x: (index % pics.cols) * pics.cw; y: Math.floor(index / pics.cols) * pics.ch
            width: pics.cw; height: pics.ch
            readonly property int capH: Math.round(150 * pics.u)
            readonly property int s: !d ? 1 : Math.floor(Math.min((width - Math.round(60 * pics.u)) / d.c, (height - capH - Math.round(40 * pics.u)) / d.r))
            Item {
                id: win
                width: cell.d ? cell.d.c * cell.s : 0; height: cell.d ? cell.d.r * cell.s : 0
                x: Math.round((cell.width - width) / 2)
                Rectangle { anchors.fill: parent; color: Theme.board; border.width: Theme.line; border.color: Theme.grey2 }
                Canvas {
                    anchors.fill: parent
                    readonly property string look: [cell.k, width, height, Theme.on].join(",")
                    onLookChanged: requestPaint()
                    onPaint: {
                        const g = getContext("2d")
                        g.reset()
                        const d = cell.d, s = cell.s
                        if (!d) return
                        g.strokeStyle = Theme.ink
                        g.lineWidth = Math.max(2, Math.round(3 * pics.u))
                        g.beginPath()
                        for (let r = 0; r < d.r; r++) { g.moveTo(0, (r + 0.5) * s); g.lineTo(d.c * s, (r + 0.5) * s) }
                        for (let c = 0; c < d.c; c++) {
                            if (d.river >= 0) {
                                g.moveTo((c + 0.5) * s, 0); g.lineTo((c + 0.5) * s, (d.river - 0.5) * s)
                                g.moveTo((c + 0.5) * s, (d.river + 0.5) * s); g.lineTo((c + 0.5) * s, d.r * s)
                            } else { g.moveTo((c + 0.5) * s, 0); g.lineTo((c + 0.5) * s, d.r * s) }
                        }
                        if (d.palace.length === 2) {
                            const px = (d.palace[0] + 0.5) * s, py = (d.palace[1] + 0.5) * s
                            g.moveTo(px - s, py - s); g.lineTo(px + s, py + s)
                            g.moveTo(px + s, py - s); g.lineTo(px - s, py + s)
                        }
                        g.stroke()
                        if (d.palace.length === 2) {
                            // The palace: its square drawn thick.
                            const px = (d.palace[0] + 0.5) * s, py = (d.palace[1] + 0.5) * s
                            g.lineWidth = Math.max(4, Math.round(6 * pics.u))
                            g.strokeRect(px - s, py - s, 2 * s, 2 * s)
                        }
                    }
                }
                Label {
                    visible: !!cell.d && cell.d.river >= 0
                    x: 0; width: parent.width; y: cell.d ? (cell.d.river - 0.5) * cell.s : 0; height: cell.s
                    horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                    font.pixelSize: Math.round(Theme.small * pics.u); font.italic: true; color: Theme.grey3
                    text: "River"
                }
                Repeater {
                    model: cell.d ? cell.d.to.length : 0
                    Rectangle {
                        readonly property var pt: cell.d && cell.d.to[index] ? cell.d.to[index] : [0, 0, 0, 0]
                        width: Math.round(cell.s * 0.4); height: width; radius: width / 2; antialiasing: true
                        x: (pt[0] + 0.5) * cell.s - width / 2; y: (pt[1] + 0.5) * cell.s - height / 2
                        color: Theme.paper; border.width: Math.max(5, Math.round(9 * pics.u)); border.color: Theme.target
                        Rectangle { anchors.centerIn: parent; width: Math.round(parent.width * 0.3); height: width; radius: width / 2; color: Theme.target }
                    }
                }
                Repeater {
                    model: cell.d ? cell.d.pieces.length : 0
                    XqPiece {
                        readonly property var pt: cell.d && cell.d.pieces[index] ? cell.d.pieces[index] : [0, 0, 0, 0]
                        kind: pt[2]; side: pt[3]
                        width: Math.round(cell.s * 0.84); height: width
                        x: (pt[0] + 0.5) * cell.s - width / 2; y: (pt[1] + 0.5) * cell.s - height / 2
                    }
                }
                // A point it may not reach: a cross.
                Repeater {
                    model: cell.d && cell.d.no ? cell.d.no.length : 0
                    Item {
                        readonly property var pt: cell.d && cell.d.no[index] ? cell.d.no[index] : [0, 0, 0, 0]
                        width: Math.round(cell.s * 0.36); height: width
                        x: (pt[0] + 0.5) * cell.s - width / 2; y: (pt[1] + 0.5) * cell.s - height / 2
                        Repeater {
                            model: 2
                            Rectangle {
                                anchors.centerIn: parent; antialiasing: true
                                width: Math.round(parent.width * 1.3); height: Math.max(5, Math.round(9 * pics.u))
                                rotation: index === 0 ? 45 : -45; color: Theme.bad
                            }
                        }
                    }
                }
                Repeater {
                    model: cell.d ? cell.d.take.length : 0
                    Rectangle {
                        readonly property var pt: cell.d && cell.d.take[index] ? cell.d.take[index] : [0, 0, 0, 0]
                        width: Math.round(cell.s * 0.98); height: width; radius: width / 2; antialiasing: true
                        x: (pt[0] + 0.5) * cell.s - width / 2; y: (pt[1] + 0.5) * cell.s - height / 2
                        color: "transparent"; border.width: Math.max(6, Math.round(10 * pics.u)); border.color: Theme.target
                    }
                }
                // The pieces that move (each piece of the drawn kind and side): a thick ring, as when chosen in play.
                Repeater {
                    model: cell.d ? cell.d.pieces.length : 0
                    Rectangle {
                        readonly property var pt: cell.d && cell.d.pieces[index] ? cell.d.pieces[index] : [0, 0, 0, 0]
                        readonly property var lead: cell.d ? cell.d.pieces[0] : [0, 0, 0, 0]
                        visible: pt[2] === lead[2] && pt[3] === lead[3]
                        width: Math.round(cell.s * 1.0); height: width; radius: width / 2; antialiasing: true
                        x: (pt[0] + 0.5) * cell.s - width / 2; y: (pt[1] + 0.5) * cell.s - height / 2
                        color: "transparent"; border.width: Math.max(7, Math.round(12 * pics.u)); border.color: Theme.select
                    }
                }
            }
            Label {
                x: Math.round(20 * pics.u); width: cell.width - 2 * x
                y: win.height + Math.round(16 * pics.u)
                wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * pics.u)
                text: cell.d ? cell.d.text : ""
            }
        }
    }
}
