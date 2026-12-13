.pragma library
// Checks of a drawn page (G11 point 5): every line whole and on the screen, no button over another, every text
// on black ground white. problems() returns what is wrong, as sentences; an empty list when all is well.
//   root: the window's item; img: grabImage(root); ink, paper: Theme.ink, Theme.paper.

function walk(item, out) {
    out.push(item)
    for (let i = 0; i < item.children.length; i++) walk(item.children[i], out)
    return out
}
function shown(item) {
    for (let it = item; it; it = it.parent) if (!it.visible || it.opacity === 0) return false
    return true
}
function within(a, b) { for (let it = a; it; it = it.parent) if (it === b) return true; return false }

function problems(root, img, ink, paper) {
    const out = []
    const items = walk(root, []).filter(shown)
    const px = (x, y) => img.pixel(Math.max(0, Math.min(root.width - 1, Math.round(x))), Math.max(0, Math.min(root.height - 1, Math.round(y))))
    // Texts: whole (not cut short, not wider or taller than their box), inside the screen, white on black ground.
    for (const t of items) {
        if (t.font === undefined || typeof t.text !== "string" || t.text === "" || t.contentWidth === undefined) continue
        const p = t.mapToItem(root, 0, 0), w = t.width, h = t.height, name = "'" + t.text.slice(0, 40) + "'"
        if (t.truncated) out.push(name + " is cut short")
        if (t.contentWidth > w + 1 && t.wrapMode === 0) out.push(name + " is wider than its box: " + t.contentWidth + " > " + w)
        if (t.contentHeight > h + 1 && t.lineCount > 1) out.push(name + " is taller than its box: " + t.contentHeight + " > " + h)
        if (p.x < -0.5 || p.y < -0.5 || p.x + w > root.width + 0.5 || p.y + h > root.height + 0.5)
            out.push(name + " leaves the screen at " + Math.round(p.x) + "," + Math.round(p.y) + " " + w + "x" + h)
        const left = px(p.x - 3, p.y + h / 2), right = px(p.x + w + 3, p.y + h / 2)
        if (Qt.colorEqual(left, ink) && Qt.colorEqual(right, ink) && !Qt.colorEqual(t.color, paper))
            out.push(name + " lies on black and is " + t.color + ", not white")
    }
    // Buttons: none over another.
    const bs = items.filter(it => it.clicked !== undefined && typeof it.text === "string" && it.text !== "" && it.width > 0)
    for (let i = 0; i < bs.length; i++) {
        const p = bs[i].mapToItem(root, 0, 0)
        for (let j = i + 1; j < bs.length; j++) {
            if (within(bs[i], bs[j]) || within(bs[j], bs[i])) continue
            const q = bs[j].mapToItem(root, 0, 0)
            if (p.x + bs[i].width > q.x + 0.5 && q.x + bs[j].width > p.x + 0.5 && p.y + bs[i].height > q.y + 0.5 && q.y + bs[j].height > p.y + 0.5)
                out.push("the buttons '" + bs[i].text + "' and '" + bs[j].text + "' overlap")
        }
    }
    return out
}
