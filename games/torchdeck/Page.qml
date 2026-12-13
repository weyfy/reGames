import QtQuick
import "../../shell"
import "../patience"

// Torch and deck: a dungeon in one deck of cards. The torch is a row of flames at the top (red with colour);
// below it the blade in hand, the flask and the deck; then the room's three cards, each with the drawing of its
// role. Tap a card: its ways show as buttons with what each costs the torch. Slip past while no card is taken.
// The place of the last card taken is marked (yellow with colour), as a chess board marks the last move.
// Dungeon look Dark (Prefs.dungeonLook): the cards lie on a black table; the torch row and the ways stay on white.
// The torch is the light: a pool of light lies round it on the table, in four sizes by its marks, and darkens as it
// burns down; cards in the pool cast a black shadow away from the torch; the torch's drawing shows its flame in the
// same four sizes. All still, drawn once per change, in clean greys.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    property int sel: -1 // the chosen room place
    property int down: -1 // the pressed room place
    onVChanged: { sel = -1; down = -1 }
    readonly property var chosen: v && sel >= 0 && sel < v.room.length && v.room[sel].card >= 0 ? v.room[sel] : null

    readonly property int m: Math.round(40 * u)
    // Upright: the torch, the hand and the room one under the other. On its side: torch and hand on the left.
    readonly property int sideW: land ? Math.round(760 * u) : 0
    readonly property int mainX: land ? sideW : 0
    readonly property int mainW: width - mainX
    readonly property int cw: Math.min(Math.round((land ? 380 : 420) * u), Math.floor((mainW - 4 * m) / 3))
    readonly property int ch: Math.round(cw * 1.4)
    readonly property int badgeH: Math.round(110 * u)
    readonly property int handW: Math.round(200 * u)
    readonly property int handH: Math.round(handW * 1.4)
    readonly property bool dark: Theme.dungeonDark
    // The black table: upright one band from the hand to the room's foot; on its side an L, the hand's column
    // below the torch and the room's area above the ways.
    readonly property int tableTop: hand.y - Math.round(m / 2)
    readonly property int tableFoot: room.y + room.height + Math.round(m / 2)

    // The torch's light (Dark): its step by the marks left, 20-16, 15-11, 10-6, 5-1; 0 when it is out.
    // plural says n things: "1 turn", "0 turns", "3 turns".
    function plural(n, one, more) { return n === 1 ? "1 " + one : n + " " + more }
    function poolStep(t) { return t >= 16 ? 4 : t >= 11 ? 3 : t >= 6 ? 2 : t >= 1 ? 1 : 0 }
    readonly property int pool: v ? poolStep(v.torch) : 0
    // The pool of light is drawn over the whole table: when it shrinks or grows (four times a torch), one full
    // refresh clears the traces. So does a closing sheet or end card over the black table (the handlers below).
    onPoolChanged: if (dark) app.redrawLater()
    // The torch's drawing: upright right of the hand, on its side below the hand. The pool's middle is its flame.
    readonly property int lampW: Math.round(120 * u)
    readonly property int lampH: Math.round(260 * u)
    readonly property int lampX: land ? Math.round((sideW - lampW) / 2) : Math.round((hand.x + hand.width + width - m - lampW) / 2)
    readonly property int lampY: land ? hand.y + hand.height + 2 * m : hand.y + Math.round((hand.height - lampH) / 2)
    readonly property real poolX: lampX + lampW / 2
    readonly property real poolY: lampY + Math.round(lampH * 0.3)
    // At step 4 the pool reaches past the farthest corner of the room's cards; each step less takes a quarter off.
    readonly property real poolMax: {
        let d = 0
        for (const x of [room.x, room.x + room.width]) for (const y of [room.y, room.y + ch])
            d = Math.max(d, Math.hypot(x - poolX, y - poolY))
        return d + m
    }
    readonly property real poolR: Math.round(poolMax * pool / 4)
    // The ground's tone at a point of the table, shadows aside: three bands of light, then the black table.
    function poolTone(x, y) {
        const d = Math.hypot(x - poolX, y - poolY)
        return d < poolR / 3 ? Theme.dungeonPoolNear : d < 2 * poolR / 3 ? Theme.dungeonPoolMid : d < poolR ? Theme.dungeonPoolFar : Theme.dungeonTable
    }
    // The cards on the table, [x, y, w, h]: the hand's three places when filled, then the room's cards.
    function cardRects() {
        const out = []
        if (!v) return out
        const handHere = [v.blade >= 0, v.flask >= 0, v.deck > 0]
        for (let j = 0; j < 3; j++) if (handHere[j]) out.push([hand.x + j * (handW + hand.spacing), hand.y, handW, handH])
        for (let i = 0; i < v.room.length; i++) if (v.room[i].card >= 0) out.push([room.x + i * (cw + room.spacing), room.y, cw, ch])
        return out
    }
    // A card's shadow, [x, y, w, h], when the card's middle lies in the pool: moved away from the torch by 7 % of its width.
    function shadowOf(r) {
        const cx = r[0] + r[2] / 2, cy = r[1] + r[3] / 2, d = Math.hypot(cx - poolX, cy - poolY)
        if (d >= poolR || d === 0) return null
        const s = Math.round(r[2] * 0.07)
        return [r[0] + Math.round((cx - poolX) / d * s), r[1] + Math.round((cy - poolY) / d * s), r[2], r[3]]
    }

    function roleName(r) { return ({ monster: "Monster", trap: "Trap", blade: "Blade", oil: "Oil" })[r] || "" }
    function roleFill(r) {
        if (!Theme.on) return Theme.paper
        return ({ monster: Theme.rose, trap: Theme.lilac, blade: Theme.sky, oil: Theme.yellow })[r] || Theme.grey1
    }
    function explain(p) {
        if (!p) return ""
        const k = p.val
        switch (p.role) {
        case "monster": return "A monster of strength " + k + ". A blade with an edge of " + k + " or more kills it unharmed."
        case "trap": return "A trap of " + k + ". Walking in burns a third of it, rounded up. Or break your blade."
        case "blade": return "A blade with an edge of " + k + ". You can hold one blade."
        case "oil": return "Oil of " + k + ". It gives half of that to the torch, rounded up."
        }
        return ""
    }

    Item {
        id: table
        objectName: "table"
        visible: page.dark
        anchors.fill: parent
        Rectangle {
            objectName: "tableHand"
            x: 0; y: page.tableTop
            width: page.land ? page.sideW : page.width
            height: (page.land ? page.height : page.tableFoot) - page.tableTop
            color: Theme.dungeonTable
        }
        Rectangle {
            objectName: "tableRoom"
            visible: page.land
            x: page.mainX; y: bar.height
            width: page.mainW; height: page.tableFoot - bar.height
            color: Theme.dungeonTable
        }
        Canvas {
            id: poolDrawing
            objectName: "pool"
            anchors.fill: parent
            readonly property var shadows: page.cardRects().map(page.shadowOf).filter(r => r !== null)
            readonly property string look: [page.dark, page.poolR, page.poolX, page.poolY, page.width, page.height, page.land,
                page.tableTop, page.tableFoot, page.mainX, bar.height].join(" ") + " " + JSON.stringify(shadows)
            onLookChanged: requestPaint()
            onPaint: {
                const g = getContext("2d")
                g.reset()
                g.beginPath()
                g.rect(0, page.tableTop, page.land ? page.sideW : page.width, (page.land ? page.height : page.tableFoot) - page.tableTop)
                if (page.land) g.rect(page.mainX, bar.height, page.mainW, page.tableFoot - bar.height)
                g.clip()
                const r = page.poolR
                if (r <= 0) return
                for (const [k, c] of [[1, Theme.dungeonPoolFar], [2 / 3, Theme.dungeonPoolMid], [1 / 3, Theme.dungeonPoolNear]]) {
                    g.beginPath(); g.arc(page.poolX, page.poolY, r * k, 0, 2 * Math.PI); g.fillStyle = c; g.fill()
                }
                g.fillStyle = Theme.dungeonCardShadow
                for (const q of shadows) {
                    g.beginPath(); g.roundedRect(q[0], q[1], q[2], q[3], Math.round(q[2] * 0.07), Math.round(q[2] * 0.07)); g.fill()
                }
            }
        }
        // The torch: a dark handle, a grey rim and its flame, as big as the pool's step.
        Canvas {
            id: lampDrawing
            objectName: "lamp"
            x: page.lampX; y: page.lampY; width: page.lampW; height: page.lampH
            readonly property int flame: page.pool
            readonly property string look: [flame, width, height].join(" ")
            onLookChanged: requestPaint()
            onPaint: {
                const g = getContext("2d"), w = width, h = height, edge = flame > 0 ? Theme.ink : Theme.dungeonPoolMid
                g.reset()
                g.lineWidth = Theme.line; g.lineJoin = "round"
                g.beginPath()
                g.moveTo(w * 0.36, h * 0.5); g.lineTo(w * 0.64, h * 0.5); g.lineTo(w * 0.56, h - Theme.line); g.lineTo(w * 0.44, h - Theme.line)
                g.closePath(); g.fillStyle = Theme.dungeonPoolFar; g.fill(); g.strokeStyle = edge; g.stroke()
                g.beginPath(); g.rect(w * 0.26, h * 0.46, w * 0.48, h * 0.06); g.fillStyle = Theme.dungeonPoolMid; g.fill(); g.stroke()
                if (flame <= 0) return
                // A drop: its round foot on the rim, its tip higher with each step.
                const tear = (fh, fw, foot) => {
                    const top = foot - fh, rr = fw / 2, cx = w / 2
                    g.beginPath(); g.moveTo(cx, top)
                    g.bezierCurveTo(cx + fw * 0.15, top + fh * 0.35, cx + rr, foot - rr * 2, cx + rr, foot - rr)
                    g.arc(cx, foot - rr, rr, 0, Math.PI, false)
                    g.bezierCurveTo(cx - rr, foot - rr * 2, cx - fw * 0.15, top + fh * 0.35, cx, top)
                    g.closePath()
                }
                const fh = h * 0.44 * flame / 4, fw = w * 0.5 * (0.5 + flame / 8), foot = h * 0.46
                tear(fh, fw, foot); g.fillStyle = Theme.dungeonFlame; g.fill(); g.lineWidth = Theme.outline; g.strokeStyle = Theme.ink; g.stroke()
                if (flame >= 2) { tear(fh * 0.5, fw * 0.5, foot - Theme.outline); g.fillStyle = Theme.dungeonPoolMid; g.fill() }
            }
        }
    }

    Bar {
        id: bar
        app: page.app; title: "Torch and deck"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "Hall"; onClicked: hall.open() }
        Btn { u: page.u; quiet: true; text: "New"; onClicked: { pad.value = ""; lookChoice.value = Theme.dungeonDark ? "dark" : "light"; newSheet.open() } }
    }

    // The torch: one flame per mark; a burnt mark is a stub.
    Item {
        id: torch
        x: page.m; y: bar.height + page.m
        width: (page.land ? page.sideW : page.width) - 2 * page.m
        readonly property int per: page.land ? 10 : 20
        readonly property int mark: Math.min(Math.round(72 * page.u), Math.floor(width / per))
        height: torchLabel.height + Math.round(10 * page.u) + Math.ceil((page.v ? page.v.max : 20) / per) * mark
        Label {
            id: torchLabel
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            text: page.v ? "Torch: " + page.v.torch + " of " + page.v.max + " marks" : ""
        }
        Repeater {
            model: page.v ? page.v.max : 0
            Role {
                kind: "flame"; lit: index < page.v.torch
                x: (index % torch.per) * torch.mark
                y: torchLabel.height + Math.round(10 * page.u) + Math.floor(index / torch.per) * torch.mark
                width: torch.mark; height: torch.mark
            }
        }
    }

    // The hand: the blade with its edge, the flask, the deck.
    Row {
        id: hand
        x: page.m; y: torch.y + torch.height + page.m
        spacing: Math.round(36 * page.u)
        Column {
            spacing: Math.round(8 * page.u)
            Item {
                width: page.handW; height: page.handH
                Card { visible: !!page.v && page.v.blade >= 0; anchors.fill: parent; u: page.u; c: page.v && page.v.blade >= 0 ? page.v.blade : 0 }
                Rectangle {
                    visible: !page.v || page.v.blade < 0
                    anchors.fill: parent; radius: Math.round(14 * page.u); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                    Role { anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width; kind: "blade"; opacity: 0.35 }
                }
            }
            Label { color: page.dark ? Theme.dungeonOnDark : Theme.ink; font.pixelSize: Math.round(Theme.small * page.u); font.bold: true; text: page.v && page.v.blade >= 0 ? "Blade, edge " + page.v.edge : "No blade"
                Rectangle { z: -1; visible: page.dark; anchors.fill: parent; anchors.margins: -Math.round(6 * page.u); color: Theme.dungeonTable } // a black plate under the word, when the pool reaches it
            }
        }
        Column {
            spacing: Math.round(8 * page.u)
            Item {
                width: page.handW; height: page.handH
                Card { visible: !!page.v && page.v.flask >= 0; anchors.fill: parent; u: page.u; c: page.v && page.v.flask >= 0 ? page.v.flask : 0 }
                Rectangle {
                    visible: !page.v || page.v.flask < 0
                    anchors.fill: parent; radius: Math.round(14 * page.u); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                    Role { anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width; kind: "oil"; opacity: 0.35 }
                }
            }
            Label { color: page.dark ? Theme.dungeonOnDark : Theme.ink; font.pixelSize: Math.round(Theme.small * page.u); font.bold: true; text: page.v && page.v.flask >= 0 ? "Flask: +" + page.v.flaskGain : "Flask empty"
                Rectangle { z: -1; visible: page.dark; anchors.fill: parent; anchors.margins: -Math.round(6 * page.u); color: Theme.dungeonTable } // a black plate under the word, when the pool reaches it
            }
        }
        Column {
            spacing: Math.round(8 * page.u)
            Item {
                width: page.handW; height: page.handH
                Card { visible: !!page.v && page.v.deck > 0; anchors.fill: parent; u: page.u; up: false }
            }
            Label { color: page.dark ? Theme.dungeonOnDark : Theme.ink; font.pixelSize: Math.round(Theme.small * page.u); font.bold: true; text: page.v ? page.plural(page.v.deck, "card", "cards") + " ahead" : ""
                Rectangle { z: -1; visible: page.dark; anchors.fill: parent; anchors.margins: -Math.round(6 * page.u); color: Theme.dungeonTable } // a black plate under the word, when the pool reaches it
            }
        }
    }

    // The room: three places. A taken card leaves an empty place; the last one taken is marked.
    Row {
        id: room
        x: page.mainX + Math.round((page.mainW - 3 * page.cw - 2 * spacing) / 2)
        y: page.land ? bar.height + page.m : hand.y + hand.height + Math.round(60 * page.u)
        spacing: page.m
        Repeater {
            id: rep1; readonly property var items: page.v ? page.v.room : []
            model: items.length
            Item {
                readonly property var modelData: rep1.items[index]
                id: placeItem
                readonly property bool here: modelData.card >= 0
                width: page.cw; height: page.ch + page.badgeH + Math.round(14 * page.u)
                Card {
                    visible: placeItem.here
                    width: page.cw; height: page.ch; u: page.u
                    c: placeItem.here ? modelData.card : 0
                    picked: page.down === index || page.sel === index
                    frame: page.down === index || !page.app.calm ? Theme.pressed : Theme.select
                }
                Rectangle { // Dark: a white ring round the picked card, so that its black frame reads on the table
                    visible: page.dark && placeItem.here && (page.down === index || page.sel === index)
                    x: -Theme.outline; y: -Theme.outline
                    width: page.cw + 2 * Theme.outline; height: page.ch + 2 * Theme.outline
                    radius: Math.round(page.cw * 0.07) + Theme.outline; antialiasing: true
                    color: "transparent"; border.width: Theme.outline; border.color: Theme.dungeonOnDark
                    Rectangle { // and a black line outside the ring, so that it reads on the pool's light greys too
                        x: -Theme.line; y: -Theme.line; width: parent.width + 2 * Theme.line; height: parent.height + 2 * Theme.line
                        radius: parent.radius + Theme.line; antialiasing: true
                        color: "transparent"; border.width: Theme.line; border.color: Theme.dungeonTable
                    }
                }
                Rectangle {
                    visible: !placeItem.here
                    width: page.cw; height: page.ch
                    radius: Math.round(page.cw * 0.07); antialiasing: true
                    color: page.v.prev === index ? Theme.lastFill : Theme.paper
                    border.width: page.v.prev === index ? Theme.outline : Theme.line; border.color: Theme.ink
                    Label {
                        anchors.centerIn: parent
                        font.pixelSize: Math.round(Theme.body * page.u); font.bold: page.v.prev === index
                        text: page.v.prev === index ? "Last taken" : "Taken"
                    }
                }
                // The role: its drawing, its word and its value, on the role's colour.
                Rectangle {
                    visible: placeItem.here
                    y: page.ch + Math.round(14 * page.u)
                    width: page.cw; height: page.badgeH
                    radius: Math.round(16 * page.u); antialiasing: true
                    color: page.roleFill(modelData.role)
                    border.width: Theme.outline; border.color: Theme.ink
                    Row {
                        anchors.centerIn: parent
                        spacing: Math.round(16 * page.u)
                        Role { width: Math.round(page.badgeH * 0.8); height: width; kind: modelData.role || "monster"; anchors.verticalCenter: parent.verticalCenter }
                        Label {
                            anchors.verticalCenter: parent.verticalCenter
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                            text: page.roleName(modelData.role) + " " + modelData.val
                        }
                    }
                }
                MouseArea {
                    anchors.fill: parent
                    enabled: placeItem.here && !!page.v && page.v.over === ""
                    onPressed: page.down = index
                    onCanceled: page.down = -1
                    onReleased: page.down = -1
                    onClicked: page.sel = page.sel === index ? -1 : index
                }
            }
        }
    }

    // What the chosen card can do, the slip past and the flask.
    Column {
        id: ways
        x: page.land ? page.mainX + page.m : page.m
        y: room.y + room.height + page.m
        width: (page.land ? page.mainW : page.width) - 2 * page.m
        spacing: Math.round(24 * page.u)
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v || page.v.over !== "" ? "" : page.chosen ? page.explain(page.chosen)
                : page.v.canSlip ? "Tap a card to see what you can do with it. Or slip past the whole room."
                : "Tap a card to see what you can do with it."
        }
        Flow {
            width: parent.width
            spacing: Math.round(20 * page.u)
            Repeater {
                id: rep2; readonly property var items: page.chosen ? page.chosen.ways : []
                model: items.length
                Btn {
                    readonly property var modelData: rep2.items[index]
                    u: page.u; text: modelData.label; strong: index === 0
                    onClicked: page.app.act({ card: page.sel, way: modelData.way })
                }
            }
        }
        Flow {
            width: parent.width
            spacing: Math.round(20 * page.u)
            Btn {
                u: page.u; visible: !!page.v && page.v.canSlip
                text: "Slip past the room: −" + page.plural(page.v ? page.v.slipCost : 0, "mark", "marks")
                onClicked: page.app.act({ slip: true })
            }
            Btn {
                u: page.u; visible: !!page.v && page.v.over === "" && page.v.flask >= 0 && page.v.torch < page.v.max
                text: "Drink the flask: +" + (page.v ? Math.min(page.v.flaskGain, page.v.max - page.v.torch) : 0)
                onClicked: page.app.act({ flask: true })
            }
        }
    }

    EndCard {
        app: page.app
        onVisibleChanged: if (!visible && page.dark) page.app.redrawLater() // black comes back where the white panel lay
        result: !page.v ? "" : page.v.over === "win" ? "win" : page.v.over === "loss" ? "loss" : ""
        winWord: "You came through"
        lossWord: "The torch went out"
        text: page.v ? page.v.story : ""
        onAgain: page.app.act({ again: {} })
    }

    Sheet {
        id: newSheet
        onVisibleChanged: if (!visible && page.dark) page.app.redrawLater() // black comes back where the white panel lay
        app: page.app; pic: page.app.gameId; title: "New dungeon"; okText: pad.value !== "" ? "Dungeon " + pad.value : "A new dungeon"
        onOk: { Prefs.dungeonLook = lookChoice.value; page.app.act({ again: pad.value !== "" ? { seed: Number(pad.value) } : {} }); page.app.redrawLater() }
        Choice { id: lookChoice; u: page.u; width: parent.width; title: "Dungeon look"; options: Theme.dungeonLooks }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "This is dungeon " + (page.v ? page.v.seed : "") + ". Type its number to play the same deck again, or another number from a friend. Leave it empty for a new one."
        }
        Btn { u: page.u; text: "Same dungeon again"; onClicked: pad.value = page.v ? String(page.v.seed) : "" }
        NumberPad { id: pad; u: page.u; width: parent.width; title: "Dungeon number" }
    }

    Sheet {
        id: hall
        onVisibleChanged: if (!visible && page.dark) page.app.redrawLater() // black comes back where the white panel lay
        app: page.app; title: "Hall of the last runs"; okText: "Close"
        Label {
            visible: !page.v || page.v.hall.length === 0
            font.pixelSize: Math.round(Theme.body * page.u); text: "No run has ended yet."
        }
        Repeater {
            id: rep3; readonly property var items: page.v ? page.v.hall : []
            model: items.length
            Row {
                readonly property var modelData: rep3.items[index]
                spacing: Math.round(20 * page.u)
                Rectangle {
                    width: Math.round(56 * page.u); height: width; radius: width / 2; antialiasing: true
                    color: modelData.won ? Theme.goodFill : Theme.badFill; border.width: Theme.outline; border.color: Theme.ink
                    Label { anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: modelData.won ? "✓" : "✗" }
                }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    width: parent.parent.width - Math.round(80 * page.u); wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: "Dungeon " + modelData.seed + ": " + (modelData.won ? "through with " + page.plural(modelData.torch, "mark", "marks")
                        : "out in room " + (modelData.rooms + 1) + ", " + modelData.cause) + ", " + page.plural(modelData.turns, "turn", "turns")
                }
            }
        }
    }
}
