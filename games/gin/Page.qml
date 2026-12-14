import QtQuick
import "../../shell"
import "../../shell/cards"

// Gin: the other's strip at the top (their cards as backs, their last move); under it the stock, the open pile
// and the score box with the score sheet; at the bottom my hand in its best grouping: each meld apart, then the
// rest with its count. To lay a card: tap it, then the pile; or drag it onto the pile. A tap on the stock or the
// pile draws. Knock shows only when a card can go face down with a rest of 10 or less, and says Gin at 0.
// After a knock both hands lie open: the knocker's melds with the laid-off cards marked (a tab), each rest, and
// the sum as a line. In my lay-off step a tap on a card of my rest lays it off.
CardTable {
    id: t
    gameId: "gin"
    title: "Gin"
    levelNote: "Gentle lays any loose card. Fair lays its highest loose card. Strong weighs the cards still to come, remembers what you took and laid, keeps your melds unfed and may wait for gin."
    showHand: false
    readonly property var vv: v || ({})
    readonly property string step: vv.step || ""
    readonly property bool over: vv.phase === "over"
    readonly property var op: vv.open || null
    readonly property var after: vv.after || []
    readonly property var sheet: vv.sheet || []
    property string sel: ""       // the hand card picked to lay
    property string layFace: ""   // a card of my rest picked to lay off, when it fits more than one meld
    property string dragFace: ""  // the card under the finger

    onVChanged: {
        const h = (v && v.hand) || []
        if (h.indexOf(sel) < 0 || !v || v.step !== "discard") sel = ""
        layFace = ""
    }

    // Names in a line: "you" and the other by name, "the tablet" or "the other player".
    readonly property string they: named ? lk.with : tabletMode ? "the tablet" : "the other player"
    function cap(s) { return s.charAt(0).toUpperCase() + s.slice(1) }
    function who(w) { return w === "me" ? "you" : they }
    function gets(w) { return w === "me" ? "you get" : they + " gets" }
    function sumLine(x) {
        if (!x) return ""
        if (x.kind === "void") return "Two cards left in the stock: no score. The same dealer deals again."
        const k = x.knock, o = k === "me" ? "them" : "me"
        const rk = k === "me" ? x.rest[0] : x.rest[1], ro = k === "me" ? x.rest[1] : x.rest[0]
        const head = cap(who(k)) + " " + rk + (x.kind === "gin" ? " (gin)" : "") + ", " + who(o) + " " + ro + ": "
        if (x.kind === "gin") return head + gets(k) + " " + ro + " and 25, " + x.points + "."
        if (x.kind === "under") return head + "not higher, so " + gets(o) + " " + (rk - ro) + " and 25, " + x.points + "."
        return head + gets(k) + " " + x.points + "."
    }
    function rowWord(i, x) {
        return (i + 1) + ". " + (x.kind === "void" ? "no score" : x.kind === "gin" ? "gin" : x.kind === "under" ? "beat the knock" : "knock")
    }
    function rowPts(x, side) { return x.kind !== "void" && x.who === side ? "+" + x.points : "" }

    // My hand in groups: each meld of the view, then the rest.
    readonly property var groups: {
        const h = vv.hand || [], ms = vv.melds || [], g = [], used = {}
        for (const m of ms) {
            if (m.some(i => i < 0 || i >= h.length)) continue
            g.push({ meld: true, faces: m.map(i => h[i]) }); for (const i of m) used[i] = true
        }
        const r = []
        for (let i = 0; i < h.length; i++) if (!used[i]) r.push(h[i])
        if (r.length > 0) g.push({ meld: false, faces: r })
        return g
    }
    function afterOf(face) { const i = handCards.indexOf(face); return i >= 0 && i < after.length ? after[i] : -1 }
    // The card a knock lays face down: the picked one, else the one that leaves the lowest rest (the highest of equals).
    function knockCard() {
        if (sel !== "") return sel
        let best = "", r = 1000
        for (let i = 0; i < handCards.length; i++) {
            const a = after[i]
            if (a >= 0 && a <= r) { best = handCards[i]; r = a }
        }
        return best
    }
    readonly property bool ginNow: sel !== "" ? afterOf(sel) === 0 : !!vv.canGin

    function lay(face) {
        if (!canAct || step !== "discard") return
        if ((vv.taken || []).indexOf(face) >= 0) { app.notice("The card you just took from the pile may not go back now."); return }
        app.act({ discard: face })
    }
    function tapCard(face) {
        if (!canAct) { app.notice(over ? "" : "Wait for your turn."); return }
        if (step !== "discard") { app.notice(step === "first" ? "Take the open card, or pass." : "Draw first: tap the stock or the pile."); return }
        sel = sel === face ? "" : face
    }
    function tapPile() {
        if (!canAct) return
        if (step === "first" || step === "draw") {
            if (!vv.canTake) app.notice("Both passed: draw from the stock.")
            else app.act({ take: true })
        } else if (step === "discard") {
            if (sel === "") app.notice("Tap a card of your hand first, or drag it onto the pile.")
            else lay(sel)
        }
    }
    function tapStock() {
        if (!canAct) return
        if (step === "draw") app.act({ draw: true })
        else if (step === "first") app.notice("First take the open card, or pass.")
        else if (step === "discard") app.notice("You drew already: lay a card on the pile.")
    }
    function knock() {
        const c = knockCard(), a = afterOf(c)
        if (c === "" || a < 0) { app.notice("The card you just took may not go face down."); return }
        if (a > 10) { app.notice("Without that card your rest is " + a + ": a knock needs 10 or less."); return }
        app.act({ knock: c })
    }
    function layOff(face) {
        if (!canAct || step !== "layoff" || !op) return
        const i = op.dead[0].indexOf(face), f = i >= 0 ? (vv.fits || [])[i] || [] : []
        if (f.length === 0) { app.notice("This card fits none of the melds."); return }
        if (f.length === 1) { app.act({ layoff: face, onto: f[0] }); return }
        layFace = layFace === face ? "" : face
    }
    function layOnto(m) {
        if (layFace === "") return
        const i = op.dead[0].indexOf(layFace), f = i >= 0 ? (vv.fits || [])[i] || [] : []
        if (f.indexOf(m) < 0) { app.notice("That card does not fit this meld."); return }
        app.act({ layoff: layFace, onto: m })
    }

    myText: {
        if (!v || over) return ""
        if (op) return ""
        const r = "Rest " + (vv.rest || 0)
        if (sel !== "" && afterOf(sel) >= 0) return r + " · without it " + afterOf(sel)
        return r + (vv.dealer ? " · you dealt" : "")
    }
    theirText: vv.last ? cap(they) + " " + vv.last + "." : ""
    endText: {
        if (!over) return ""
        const p = vv.points || [0, 0], w = vv.won || [0, 0], tt = vv.totals || [0, 0]
        let s = "Points: you " + p[0] + ", " + they + " " + p[1] + ". With 100 for the game and 25 a hand won: you "
            + tt[0] + ", " + they + " " + tt[1] + "."
        const lw = vv.result === "win" ? w[1] : w[0]
        if (vv.result !== "draw" && lw === 0) s += " The loser won no hand: the total is doubled."
        return s
    }

    actions: [
        Btn { u: t.u; text: "Take"; visible: t.canAct && !!t.vv.canTake; onClicked: t.app.act({ take: true }) },
        Btn { u: t.u; text: "Pass"; visible: t.canAct && !!t.vv.canPass; onClicked: t.app.act({ pass: true }) },
        Btn { u: t.u; text: "Draw"; visible: t.canAct && !!t.vv.canDraw; onClicked: t.app.act({ draw: true }) },
        Btn { u: t.u; text: "Lay"; visible: t.canAct && t.step === "discard" && t.sel !== ""; onClicked: t.lay(t.sel) },
        Btn { u: t.u; text: t.ginNow ? "Gin" : "Knock"; strong: true; visible: t.canAct && !!t.vv.canKnock; onClicked: t.knock() },
        Btn { u: t.u; text: "Done"; strong: true; visible: t.canAct && t.step === "layoff"; onClicked: t.app.act({ done: true }) },
        Btn {
            u: t.u; text: "Next"; strong: true
            visible: t.step === "score" && !t.over && !t.vv.ready && t.linkedUp
            onClicked: t.app.act({ next: true })
        }
    ]

    // A row of card groups: each group overlapped, a gap between groups, a word under each.
    component Groups: Item {
        id: gs
        property var list: []          // [{faces: [...], word: "", marks: [...], dims: [...], picked: "", target: false}]
        property real maxCard: 200 * t.u
        property bool lifts: false     // room for a picked card to stand higher
        signal cardTapped(int g, string face)
        signal groupTapped(int g)
        readonly property int n: { let k = 0; for (const x of list) k += x.faces.length; return Math.max(1, k) }
        readonly property int gn: Math.max(1, list.length)
        readonly property real over: 0.42   // the share of a card in sight under the next
        readonly property real gapF: 0.28
        readonly property real labelH: Math.round(Theme.small * t.u * 1.5)
        readonly property real liftF: lifts ? 0.12 : 0
        readonly property int cw: Math.floor(Math.min(maxCard, width / (gn + (n - gn) * over + (gn - 1) * gapF),
            (height - labelH) / (1.42 * (1 + liftF))))
        readonly property int ch: Math.round(cw * 1.42)
        function startOf(g) {
            let x = 0
            for (let i = 0; i < g; i++) x += cw + (list[i].faces.length - 1) * cw * over + cw * gapF
            return Math.round(x)
        }
        Repeater {
            model: gs.list.length
            Item {
                id: grp
                readonly property var d: gs.list[index]
                x: gs.startOf(index); y: 0
                width: gs.cw + (d.faces.length - 1) * gs.cw * gs.over; height: gs.height
                Rectangle {
                    visible: !!grp.d.target
                    x: -Math.round(8 * t.u); y: -Math.round(8 * t.u)
                    width: parent.width + Math.round(16 * t.u); height: gs.ch * (1 + gs.liftF) + Math.round(16 * t.u)
                    radius: Math.round(14 * t.u); antialiasing: true
                    color: "transparent"; border.width: Theme.outline * 3; border.color: Theme.target
                }
                Repeater {
                    model: grp.d.faces.length
                    Card {
                        readonly property string f: grp.d.faces[index]
                        readonly property bool up: grp.d.picked === f
                        u: t.u; face: f; width: gs.cw; height: gs.ch
                        x: Math.round(index * gs.cw * gs.over)
                        y: Math.round(up ? 0 : gs.ch * gs.liftF)
                        z: index
                        selected: up
                        dim: (grp.d.dims || []).indexOf(f) >= 0
                        last: (grp.d.marks || []).indexOf(f) >= 0
                        opacity: t.dragFace === f ? 0 : 1 // hidden while dragged; still holds the finger
                        MouseArea {
                            id: ma
                            anchors.fill: parent
                            enabled: !!grp.d.tappable
                            property real sx: 0
                            property real sy: 0
                            property bool moved: false
                            onPressed: (m) => { sx = m.x; sy = m.y; moved = false }
                            onPositionChanged: (m) => {
                                if (!grp.d.drags) return
                                if (!moved && Math.abs(m.x - sx) + Math.abs(m.y - sy) > 24 * t.u) { moved = true; t.dragFace = parent.f }
                                if (moved) t.moveGhost(ma, m.x, m.y)
                            }
                            onReleased: (m) => {
                                if (moved) { t.drop(ma, m.x, m.y, parent.f); return }
                                gs.cardTapped(grp.index, parent.f)
                            }
                            onCanceled: t.dragFace = ""
                        }
                    }
                }
                Label {
                    x: 0; y: gs.ch * (1 + gs.liftF) + Math.round(4 * t.u); width: Math.max(parent.width, implicitWidth)
                    font.pixelSize: Math.round(Theme.small * t.u); font.bold: !grp.d.meld
                    text: grp.d.word || ""
                }
                MouseArea {
                    z: -1; anchors.fill: parent; enabled: !!grp.d.target
                    onClicked: gs.groupTapped(grp.index)
                }
            }
        }
    }

    Item {
        id: table
        anchors.fill: parent
        readonly property int pad: Math.round(20 * t.u)
        readonly property int body: Math.round(Theme.body * t.u)
        readonly property int small: Math.round(Theme.small * t.u)

        // Before a knock: the stock, the pile and the score box; my hand at the bottom.
        Item {
            id: before
            anchors.fill: parent
            visible: !t.op
            readonly property int handH: Math.round(Math.min(height * 0.5, (t.land ? 450 : 380) * t.u))
            readonly property int topH: height - handH - table.pad
            readonly property int cw: Math.round(Math.min((topH - 2 * table.body) / 1.42, width * 0.19, 300 * t.u))
            readonly property int ch: Math.round(cw * 1.42)

            Column {
                id: stockCol
                x: 0; y: 0; spacing: Math.round(8 * t.u)
                Card {
                    objectName: "stock"
                    u: t.u; width: before.cw; height: before.ch; face: ""
                    visible: (t.vv.stockCount || 0) > 0
                    pressed: stockTap.pressed
                    selected: t.canAct && t.step === "draw"
                    MouseArea { id: stockTap; anchors.fill: parent; enabled: t.canAct; onClicked: t.tapStock() }
                }
                Label { font.pixelSize: table.body; font.bold: true; text: "Stock " + (t.vv.stockCount || 0) }
            }
            Column {
                x: before.cw + 2 * table.pad; y: 0; spacing: Math.round(8 * t.u)
                Item {
                    id: pile
                    width: before.cw; height: before.ch
                    Card {
                        objectName: "pile"
                        anchors.fill: parent; u: t.u
                        visible: (t.vv.top || []).length === 1
                        face: (t.vv.top || [""])[0] || ""
                        pressed: pileTap.pressed
                        selected: t.canAct && (t.step === "first" || t.step === "draw" && !!t.vv.canTake || t.step === "discard" && t.sel !== "")
                    }
                    Rectangle {
                        anchors.fill: parent; visible: (t.vv.top || []).length === 0
                        radius: Math.round(width * 0.09); antialiasing: true
                        color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
                        Label { anchors.centerIn: parent; text: "Pile"; color: Theme.grey3; font.pixelSize: table.small }
                    }
                    MouseArea { id: pileTap; anchors.fill: parent; enabled: t.canAct; onClicked: t.tapPile() }
                }
                Label {
                    width: before.cw + table.pad; wrapMode: Text.Wrap; font.pixelSize: table.body; font.bold: true
                    text: t.canAct && t.step === "discard" ? "Lay here" : "Pile " + (t.vv.pileCount || 0)
                }
            }

            ScoreBox {
                x: 2 * before.cw + 4 * table.pad; y: 0
                width: before.width - x; height: before.topH
            }

            Groups {
                id: mine
                x: 0; y: before.height - before.handH
                width: before.width; height: before.handH
                maxCard: 300 * t.u; lifts: true
                list: {
                    const out = [], tk = t.vv.taken || []
                    for (const g of t.groups) {
                        const fs = g.faces // the rest's points stand once, in the line below the hand
                        out.push({ faces: fs, meld: g.meld, word: g.meld ? "meld" : "not in a meld", picked: t.sel, marks: tk,
                            dims: t.canAct && t.step === "discard" ? tk : [], tappable: true,
                            drags: t.canAct && t.step === "discard" })
                    }
                    return out
                }
                onCardTapped: (g, f) => t.tapCard(f)
            }
        }

        // After a knock: both hands open. The other's above, mine below; the knocker's melds hold the laid-off
        // cards, marked with a tab. The sum line between them once the hand is counted.
        Item {
            id: opened
            anchors.fill: parent
            visible: !!t.op
            readonly property int boxW: Math.round(width * (t.land ? 0.3 : 0.36))
            readonly property int handW: t.land ? width - boxW - table.pad : width
            readonly property int lineH: Math.round(Theme.body * t.u * 1.6)
            readonly property int sumH: t.step === "score" ? Math.round(Theme.body * t.u * 2.8) : 0
            readonly property int boxH: t.land ? height : Math.round(height * 0.3)
            readonly property int handsH: t.land ? height : height - boxH - table.pad
            readonly property int grpH: Math.max(0, Math.round((handsH - sumH - 2 * lineH - 2 * table.pad) / 2))

            function groupsOf(side) {
                // side 0: mine, 1: theirs; the view's melds and rest of each, mine first
                if (!t.op) return []
                const out = [], knocker = t.op.byMe ? 0 : 1, laid = t.op.laid || []
                const ms = t.op.melds[side] || []
                for (let i = 0; i < ms.length; i++) {
                    out.push({ faces: ms[i], meld: true, word: side === knocker ? "meld " + (i + 1) : "meld", marks: side === knocker ? laid : [],
                        target: side === knocker && t.layFace !== "" && t.fitsOf(t.layFace).indexOf(i) >= 0 })
                }
                const d = t.op.dead[side] || []
                const lay = side === 0 && t.canAct && t.step === "layoff"
                if (d.length > 0) out.push({ faces: d, meld: false, word: "rest " + t.op.rest[side], picked: side === 0 ? t.layFace : "",
                    tappable: lay, dims: lay ? d.filter(f => t.fitsOf(f).length === 0) : [] })
                return out
            }
            function title(side) {
                const knocker = t.op && (t.op.byMe ? 0 : 1) === side
                const name = side === 0 ? "You" : t.cap(t.they)
                const act = !knocker ? "" : t.op.gin ? (side === 0 ? " went gin" : " goes gin") : (side === 0 ? " knocked" : " knocked")
                return name + act + " · rest " + (t.op ? t.op.rest[side] : 0)
            }

            Label {
                id: theirTitle
                x: 0; y: 0; width: opened.handW; height: opened.lineH; elide: Text.ElideRight
                font.bold: true; font.pixelSize: table.body; text: opened.title(1)
            }
            Groups {
                x: 0; y: opened.lineH; width: opened.handW; height: opened.grpH
                maxCard: 300 * t.u
                list: opened.groupsOf(1)
                onGroupTapped: (g) => t.layOnto(g)
            }
            Label {
                x: 0; y: opened.lineH + opened.grpH + table.pad / 2; width: opened.handW
                visible: t.step === "score"; height: opened.sumH
                wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                font.bold: true; font.pixelSize: table.body
                text: t.sumLine(t.sheet.length > 0 ? t.sheet[t.sheet.length - 1] : null)
            }
            Label {
                x: 0; y: opened.lineH + opened.grpH + opened.sumH + table.pad; width: opened.handW; height: opened.lineH
                elide: Text.ElideRight; font.bold: true; font.pixelSize: table.body
                readonly property int laidN: (t.op && t.op.laid || []).length
                text: opened.title(0) + (laidN > 0 ? " · laid off " + laidN + (laidN === 1 ? " card, dotted" : " cards, dotted") : "")
            }
            Groups {
                x: 0; y: 2 * opened.lineH + opened.grpH + opened.sumH + table.pad
                width: opened.handW; height: opened.grpH
                maxCard: 300 * t.u
                list: opened.groupsOf(0)
                onCardTapped: (g, f) => t.layOff(f)
            }
            ScoreBox {
                x: t.land ? opened.handW + table.pad : 0
                y: t.land ? 0 : opened.handsH + table.pad
                width: opened.boxW + (t.land ? 0 : opened.width - opened.boxW); height: opened.boxH
            }
        }
    }
    // The drag: the ghost card follows the finger; let go over the pile (or near it), the card is laid.
    function moveGhost(it, x, y) {
        const p = it.mapToItem(ghost.parent, x, y)
        ghost.x = p.x - ghost.width / 2; ghost.y = p.y - ghost.height / 2
    }
    function drop(it, x, y, f) {
        const p = it.mapToItem(pile, x, y)
        dragFace = ""
        if (p.x > -pile.width * 0.3 && p.x < pile.width * 1.3 && p.y > -pile.height * 0.3 && p.y < pile.height * 1.3) lay(f)
    }
    function fitsOf(face) {
        if (!op) return []
        const i = op.dead[0].indexOf(face)
        return i >= 0 ? (vv.fits || [])[i] || [] : []
    }

    // The score box: the points, the goal, hands won, and the sheet's last rows (as many as fit).
    component ScoreBox: Rectangle {
        id: box
        radius: Math.round(14 * t.u); antialiasing: true
        color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
        readonly property int pad: Math.round(16 * t.u)
        readonly property int rowH: Math.round(Theme.small * t.u * 1.45)
        readonly property int fit: Math.max(0, Math.floor((height - head.height - 3 * pad) / rowH) - 1)
        Column {
            id: head
            x: box.pad; y: box.pad; width: box.width - 2 * box.pad
            spacing: Math.round(4 * t.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap; font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
                text: "You " + ((t.vv.points || [0])[0] || 0) + ", " + t.they + " " + ((t.vv.points || [0, 0])[1] || 0) + " · to " + (t.vv.goal || 100)
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * t.u)
                text: "Hands won: you " + ((t.vv.won || [0])[0] || 0) + ", " + t.they + " " + ((t.vv.won || [0, 0])[1] || 0)
                    + (t.sheet.length > box.fit && box.fit > 0 ? " · last " + box.fit + " of " + t.sheet.length : "")
            }
        }
        // The sheet: a row a hand, the hand's way and the points in the winner's column.
        Row {
            id: cols
            x: box.pad; y: head.y + head.height + box.pad; visible: t.sheet.length > 0
            readonly property real w: box.width - 2 * box.pad
            Repeater {
                model: [["Hand", 0.46, ""], ["You", 0.27, "me"], [t.cap(t.they), 0.27, "them"]]
                Item {
                    id: col
                    readonly property var c: modelData
                    width: Math.floor(cols.w * modelData[1]); height: box.rowH * (1 + Math.min(box.fit, t.sheet.length))
                    Label {
                        width: parent.width - Math.round(8 * t.u); elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.small * t.u); font.bold: true; text: modelData[0]
                    }
                    Rectangle { x: 0; y: box.rowH - Math.round(4 * t.u); width: parent.width; height: Theme.line; color: Theme.ink }
                    Repeater {
                        model: Math.min(box.fit, t.sheet.length)
                        Label {
                            readonly property int i: t.sheet.length - Math.min(box.fit, t.sheet.length) + index
                            y: box.rowH * (index + 1); width: parent.width - Math.round(8 * t.u); elide: Text.ElideRight
                            font.pixelSize: Math.round(Theme.small * t.u)
                            text: col.c[2] === "" ? t.rowWord(i, t.sheet[i]) : t.rowPts(t.sheet[i], col.c[2])
                        }
                    }
                }
            }
        }
    }

    // The card under the finger while it is dragged onto the pile.
    Card {
        id: ghost
        visible: t.dragFace !== ""
        z: 50; u: t.u; face: t.dragFace; selected: true
        width: Math.round(170 * t.u); height: Math.round(width * 1.42)
    }

    sheetExtra: [
        Choice {
            id: goal; width: parent ? parent.width : 0; u: t.u; title: "Goal"
            value: t.vv.goal || 100
            options: [[50, "50"], [100, "100"], [150, "150"]]
        }
    ]
    options: function () { return ({ goal: goal.value }) }
}
