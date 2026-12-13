.pragma library
// The end card of a game on two tablets (shell/DuoEnd.qml), as the resign scenes of the page tests read it (Go,
// Plakoto, Losing chess). problems() returns what is wrong, as sentences; an empty list when all is well: the card
// shows one box, whole on the page and below the bar; on its side the box stands over the board (the card's area),
// so the side panel stays whole; inside the box every text and button lies within it, no text is cut short, and no
// two of them overlap. lines() gives the texts the box shows, in order.
//   root: the window's item; card: the DuoEnd; top: the bar's lower edge on root (0 when the bar is hidden);
//   land: the page on its side.

function walk(item, out) {
    out.push(item)
    for (let i = 0; i < item.children.length; i++) walk(item.children[i], out)
    return out
}
function within(a, b) { for (let it = a; it; it = it.parent) if (it === b) return true; return false }
function rect(root, o) { return o.mapToItem(root, Qt.rect(0, 0, o.width, o.height)) }
function inside(a, b) {
    return a.x >= b.x - 0.5 && a.y >= b.y - 0.5 && a.x + a.width <= b.x + b.width + 0.5 && a.y + a.height <= b.y + b.height + 0.5
}
function apart(a, b) {
    return a.x + a.width <= b.x + 0.5 || b.x + b.width <= a.x + 0.5 || a.y + a.height <= b.y + 0.5 || b.y + b.height <= a.y + 0.5
}
function at(p) { return "x " + Math.round(p.x) + " y " + Math.round(p.y) + " w " + Math.round(p.width) + " h " + Math.round(p.height) }
function name(o) { return "'" + String(o.text).slice(0, 40) + "'" }

// box: the card's framed box, or null.
function box(card) {
    const bs = card.children.filter(o => o.radius !== undefined && o.border !== undefined && o.border.width > 0)
    return bs.length === 1 ? bs[0] : null
}
function isText(o) { return o.font !== undefined && typeof o.text === "string" && o.text !== "" && o.contentWidth !== undefined }
function isButton(o) { return o.clicked !== undefined && typeof o.text === "string" && o.text !== "" && o.font === undefined }
// shownIn: the texts and buttons the box shows.
function shownIn(b) {
    return walk(b, []).filter(o => o !== b && o.visible && o.opacity > 0 && o.width > 0 && o.height > 0 && (isText(o) || isButton(o)))
}

function lines(card) {
    const b = box(card)
    return b ? shownIn(b).filter(isText).map(o => o.text) : []
}

function problems(root, card, top, land) {
    if (!card.visible) return ["the card does not show"]
    const b = box(card)
    if (!b) return ["the card has no single box"]
    const out = [], r = rect(root, b)
    if (!inside(r, Qt.rect(0, 0, root.width, root.height))) out.push("the card (" + at(r) + ") leaves the page")
    if (r.y < top - 0.5) out.push("the card (" + at(r) + ") covers the bar, which ends at y " + Math.round(top))
    if (land && card.area) {
        const a = rect(root, card.area)
        if (r.x < a.x - 0.5 || r.x + r.width > a.x + a.width + 0.5)
            out.push("on its side the card (" + at(r) + ") leaves the board (" + at(a) + ")")
    }
    const items = shownIn(b)
    for (const o of items) {
        const p = rect(root, o)
        if (!inside(p, r)) out.push(name(o) + " (" + at(p) + ") leaves the card (" + at(r) + ")")
        if (!isText(o)) continue
        if (o.truncated) out.push(name(o) + " is cut short")
        if (o.contentWidth > o.width + 1 && o.wrapMode === 0) out.push(name(o) + " is wider than its box")
        if (o.contentHeight > o.height + 1) out.push(name(o) + " is taller than its box")
    }
    for (let i = 0; i < items.length; i++)
        for (let j = i + 1; j < items.length; j++) {
            if (within(items[i], items[j]) || within(items[j], items[i])) continue
            const p = rect(root, items[i]), q = rect(root, items[j])
            if (!apart(p, q)) out.push(name(items[i]) + " (" + at(p) + ") and " + name(items[j]) + " (" + at(q) + ") overlap")
        }
    return out
}
