import QtQuick
import QtTest
import "../../../shell"
import ".."

// The river's name on the Xiangqi board (XqBoard.qml; review T, L5: one label across the river lay under the
// pieces on its banks): two small labels, between files 1 and 2 and between files 6 and 7, each in the gap of four
// points. With a piece on every point, at the steps of the page upright and on its side and at a small one, each
// label lies inside the river, clear of every piece's disc. The picture: the start, upright, at the page's step.
Item {
    id: root
    width: 1620; height: 2160

    // The start, row 0 (Black) to row 9 (Red), as board.go's startRows: 1 general, 2 advisor, 3 elephant, 4 horse,
    // 5 chariot, 6 cannon, 7 soldier; Black adds 8.
    readonly property var startRows: ["rheagaehr", ".........", ".c.....c.", "s.s.s.s.s", ".........",
        ".........", "S.S.S.S.S", ".C.....C.", ".........", "RHEAGAEHR"]
    function startCells() {
        const kinds = { g: 1, a: 2, e: 3, h: 4, r: 5, c: 6, s: 7 }, out = []
        for (const row of startRows)
            for (const ch of row)
                out.push(ch === "." ? 0 : kinds[ch.toLowerCase()] + (ch === ch.toLowerCase() ? 8 : 0))
        return out
    }
    function fullCells() {
        const out = []
        for (let i = 0; i < 90; i++) out.push(1 + i % 7 + (i < 45 ? 8 : 0))
        return out
    }

    Rectangle { anchors.fill: parent; color: Theme.paper }
    XqBoard { id: board; x: 40; y: 40; step: 156; cells: root.fullCells() }

    TestCase {
        name: "XqBoard"
        when: windowShown

        function labels() {
            const out = []
            for (let i = 0; i < board.children.length; i++)
                if (board.children[i].text === "River") out.push(board.children[i])
            return out
        }

        function test_river_names() {
            // 156: the largest step the page gives (1560 px / 10 points); 130: on its side; 60: a small board.
            for (const step of [156, 130, 60]) {
                board.step = step; board.cells = root.fullCells(); wait(0); waitForPolish(root.Window.window, 20000)
                const ls = labels(), d = board.ev(step * 0.86)
                const files = []
                for (const l of ls) {
                    compare(l.text, "River", step + ": the label's word")
                    verify(l.visible && l.width > 0 && l.height > 0, step + ": the label shows")
                    const cx = (l.x + l.width / 2) / step
                    files.push(Math.round(cx * 2) / 2)
                    const at = step + ", label at x " + l.x + " y " + l.y + " w " + Math.round(l.width) + " h " + Math.round(l.height)
                    // Inside the river: between the banks (rows 4 and 5), and on the board.
                    verify(l.y >= 4.5 * step && l.y + l.height <= 5.5 * step, at + ": inside the river")
                    verify(l.x >= 0 && l.x + l.width <= 9 * step, at + ": on the board")
                    // Clear of every disc: the nearest point of the label to each point's centre lies outside its disc.
                    let least = 1e9
                    for (let p = 0; p < 90; p++) {
                        const px = (p % 9 + 0.5) * step, py = (Math.floor(p / 9) + 0.5) * step
                        const nx = Math.max(l.x, Math.min(px, l.x + l.width)), ny = Math.max(l.y, Math.min(py, l.y + l.height))
                        const dist = Math.hypot(px - nx, py - ny)
                        least = Math.min(least, dist)
                        verify(dist >= d / 2, at + ": the disc of point " + p + " (radius " + d / 2 + ") reaches it, " + dist.toFixed(1) + " px away")
                    }
                    console.log("XQ " + at + ", font " + l.font.pixelSize + " px, nearest disc edge " + (least - d / 2).toFixed(1) + " px away")
                }
                compare(ls.length, 2, step + ": two labels")
                compare(files.sort(), [2, 7], step + ": between files 1 and 2 and between files 6 and 7")
            }
        }

        function test_picture() {
            board.step = 156; board.cells = root.startCells(); wait(300)
            try { grabImage(root).save("/shots/xiangqi-river.png") } catch (e) { }
            board.cells = root.fullCells(); wait(300)
            try { grabImage(root).save("/shots/xiangqi-river-full.png") } catch (e) { }
        }
    }
}
