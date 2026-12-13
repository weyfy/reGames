import QtQuick
import "../../shell"

// Deep halls together: two heroes in one dungeon, on one tablet (the tablet shows the hero whose turn it is) or
// on two tablets through the lobby (docs/play-together.md: WhoSheet, app.play, the name band, LinkCard, EndCard
// together), or with a code. The map, the tiles, the looks and the sheets are those of the game alone
// (games/deephalls/Page.qml); this tablet's hero is '@', the partner's hero '&' with a ring and its first letter
// (Tile.qml). The side holds a health bar per hero with its name, the turn line, depth and gold, and the buttons.
// A tap on the map when it is not this tablet's turn does nothing. Each tile repaints only when its code changes.
// Nothing runs between taps: no timer, no animation.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property bool dark: Theme.dungeonDark // Settings, Dungeon look (games/deephalls/look.js)
    readonly property int cols: v ? v.w : 18
    readonly property int rows: v ? v.h : 20
    readonly property int m: Math.round(24 * u)

    // Two tablets: the view's link part (shell/main.qml). Together: through the lobby, with the other's name.
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool together: !!lk && !!lk.together
    readonly property bool linked: !!v && v.mode === "linked"
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    readonly property bool over: !!v && (v.won || v.lost)
    readonly property bool picking: !!v && v.picking
    readonly property bool togetherLive: together && lk.state !== "ended" && !over
    readonly property int seat: v ? v.seat : 0
    // The hero of this tablet and the partner's; while the second tablet picks, it has none yet.
    readonly property var mine: v && seat < v.heroes.length ? v.heroes[seat] : null
    readonly property var theirs: v && 1 - seat < v.heroes.length ? v.heroes[1 - seat] : null
    readonly property bool myTurn: !!v && !over && !picking && v.turn === seat && !!mine && !mine.following
        && !mine.fallen && linkedUp && !(lk && lk.pending) && !app.busy
    PointHandler { onActiveChanged: if (active) linkCard.wake() } // a linked game with a code wakes its link itself

    // The names: two tablets, this tablet's name and the other's (lk.with); one tablet, the names of tonight's
    // sheet (Records, Names), else Player 1 and Player 2.
    // plural says n things: "1 turn", "0 turns", "3 turns".
    function plural(n, one, more) { return n === 1 ? "1 " + one : n + " " + more }
    function nameOf(s) {
        if (!v) return ""
        if (linked) {
            if (s === seat) return app.hall && app.hall.name ? String(app.hall.name) : "You"
            return together && lk.with ? lk.with : "Player " + (s + 1)
        }
        const p = app.records.pair
        return p && p[s] ? p[s] : "Player " + (s + 1)
    }
    // A line of the game names its heroes as {0} and {1}; this tablet's own lines say "you" already.
    function named(s) { return String(s || "").replace(/\{([01])\}/g, (a, n) => nameOf(Number(n))) }
    readonly property string partnerName: nameOf(1 - seat)
    readonly property string turnLine: {
        if (!v || over || (lk && lk.state === "ended")) return ""
        if (picking) return seat === 1 ? "Pick your hero" : nameOf(1) + " picks a hero"
        if (linked && mine && mine.following) return "Following " + nameOf(1 - seat)
        if (!linked) return nameOf(v.turn) + "'s turn" + (theirs && theirs.following ? ", " + nameOf(1 - v.turn) + " follows" : "")
        return v.turn === seat ? "Your turn" : nameOf(v.turn) + "'s turn"
    }
    function linkText() {
        if (!lk) return ""
        if (lk.pending) return "Sending your move …"
        if (lk.trying) return "The room does not answer. Trying again."
        return ""
    }

    // The tile size: whole pixels, as large as the screen allows beside (on its side) or above (upright) the panel.
    readonly property int panelMin: Math.round(350 * u)
    readonly property int t: land ? Math.min(Math.floor((height - bar.height - 2 * m) / rows), Math.floor(width * 0.6 / cols))
        : Math.min(Math.floor(width / cols), Math.floor((height - bar.height - panelMin) / rows))
    readonly property int mapX: land ? m : Math.floor((width - cols * t) / 2)
    readonly property int mapY: land ? bar.height + m : bar.height
    readonly property int sideX: land ? mapX + cols * t + 2 * m : m
    readonly property int sideW: land ? width - sideX - m : width - 2 * m

    property bool looking: false  // Look pressed: the next tap names a tile
    property int lookAt: -1       // the named tile
    property int down: -1         // the pressed tile
    // The Dark look and e-ink, as in the game alone: a stair, a large reveal or the end asks for one full refresh;
    // a step of either hero changes little and stays partial.
    property int wasDepth: -1
    property int wasKnown: -1
    property bool wasOver: false
    function known() { let n = 0; if (v && v.cells) for (const c of v.cells) if (c.charAt(0) !== " ") n++; return n }
    onVChanged: {
        lookAt = -1; down = -1
        const d = v ? v.depth : -1, k = known(), o = over
        if (dark && wasDepth >= 0 && d >= 0 && (d !== wasDepth || k - wasKnown > 120 || o !== wasOver)) app.redrawLater()
        wasDepth = d; wasKnown = k; wasOver = o
    }

    readonly property var thingNames: ({ "!": "A healing draught. Walk onto it to pick it up.",
        "?": "A spark scroll. Read it to strike the nearest foe in sight for 6.",
        "=": "A light scroll. Read it to see the whole level and its traps.",
        "/": "A blade. Walk onto it: your blow takes one more.",
        "]": "A shield. Walk onto it: you are harder to hit.",
        "$": "Gold. Walk onto it: gold goes to the one purse of both.",
        "*": "The heart stone. Walk onto it to win, both of you." })
    readonly property var groundNames: ({ "#": "A wall.", ".": "Floor.", "+": "A closed door. Walk into it to open it.",
        "'": "An open door. Step through it straight, not on a slant.",
        ">": "Stairs down. One hero on them, the other next to them: Go down.",
        "~": "Deep water. You can not swim; walk round it.", "^": "A spike trap you found. Walking on it hurts." })
    readonly property var packNames: ({ potion: "Healing draught", spark: "Spark scroll", light: "Light scroll" })

    function heroLine(h, s) {
        const me = linked && s === seat
        const who = (me ? "You" : nameOf(s)) + ", the " + h.name.toLowerCase()
        // Nobody helps themself up: on your own tablet the line names the one who can.
        if (h.fallen) return me ? who + ", fallen. " + nameOf(1 - s) + " can help you up from a tile next to you."
            : who + ", fallen. Tap " + nameOf(s) + " from a tile next to " + nameOf(s) + " to help up."
        return who + ". Health " + h.hp + " of " + h.max + ", blow " + h.harm + "."
    }
    function describe(i) {
        if (!v || i < 0) return ""
        const c = v.cells[i]
        if (c.charAt(0) === " ") return "Nobody has seen this place yet."
        const x = i % cols, y = Math.floor(i / cols)
        let s = ""
        const th = c.charAt(2)
        if (th === "@" || th === "&") {
            for (let k = 0; k < v.heroes.length; k++) if (v.heroes[k].x === x && v.heroes[k].y === y) s = heroLine(v.heroes[k], k)
        } else if (th !== " ") {
            for (const f of v.foes) {
                if (f.x === x && f.y === y)
                    s = ("aeiou".indexOf(f.name.charAt(0)) >= 0 ? "An " : "A ") + f.name + ", " + (f.awake ? "awake" : "asleep") + ". Health " + f.hp + " of " + f.max + ". Its blow takes " + f.harm + "."
            }
            if (s === "") s = thingNames[th] || ""
        }
        if (s === "" || th === "@" || th === "&") s += (s === "" ? "" : " ") + (groundNames[c.charAt(0)] || "")
        if (c.charAt(3) === "x") s += " A foe stood here before the last move."
        if (c.charAt(1) === "r") s += " This is remembered; no hero sees it now."
        return s
    }

    // The grounds of the four neighbours of square i (north, east, south, west), ' ' off the map: a wall's outline.
    function around(i) {
        if (!v) return "    "
        const x = i % cols, y = Math.floor(i / cols)
        const at = (cx, cy) => cx < 0 || cy < 0 || cx >= cols || cy >= rows ? " " : v.cells[cy * cols + cx].charAt(0)
        return at(x, y - 1) + at(x + 1, y) + at(x, y + 1) + at(x - 1, y)
    }
    function stepAt(i) { return v && v.lit ? v.lit.charCodeAt(i) - 48 : 0 }

    function tap(i) {
        if (!v || over || picking) return
        if (looking) { looking = false; lookAt = i; return }
        if (!myTurn) return // not this tablet's turn: nothing happens and nothing new is said
        app.act({ go: [i % cols, Math.floor(i / cols)] })
    }
    // Go down: both at the stairs, else the button says who must come.
    function goDown() {
        if (v.canDown) { app.act({ down: true }); return }
        if (theirs && theirs.fallen) { app.notice("Help " + partnerName + " up first.", false); return } // a fallen hero comes nowhere
        const s = !theirs ? -1 : v.cells[theirs.y * cols + theirs.x].charAt(0) === ">" ? seat : 1 - seat
        const who = s < 0 ? "" : linked && s === seat ? "You" : nameOf(s)
        app.notice(who === "You" ? "You must stand next to the stairs." : who + " must stand next to the stairs.", false)
    }
    // Next to is the game's word (view.beside): one step apart, not a diagonal round a corner or through a doorway.
    readonly property bool nextTo: !!mine && !!theirs && v.beside === true
    readonly property bool canGive: myTurn && !!theirs && !theirs.fallen && nextTo && theirs.pack.length < v.packMax
    // Why Give rests, from the view's words alone (the partner's fallen and pack, beside, and the rules' packMax),
    // in the order the rules check a give: a fallen partner first, then the distance, then a full pack. Before
    // those, three of this tablet's own: its hero follows (Take over gives the hero back), its hero has fallen
    // (the rules give it no turn until the partner helps it up), and the partner's turn.
    // None when the game is over: the end card says that.
    readonly property string giveWhy: !mine || !theirs || over ? ""
        : mine.following ? "Your hero follows " + partnerName + ": take over to give."
        : mine.fallen ? "You have fallen: " + partnerName + " can help you up."
        : v.turn !== seat ? "You can give on your turn."
        : theirs.fallen ? partnerName + " has fallen: help " + partnerName + " up first."
        : !nextTo ? "To give, stand next to " + partnerName + "."
        : theirs.pack.length >= v.packMax ? partnerName + "'s pack is full." : ""

    Bar {
        id: bar
        app: page.app; title: "Deep halls together"; width: parent.width
        status: page.linkText() !== "" ? page.linkText()
            : page.lookAt >= 0 ? page.describe(page.lookAt) : page.looking ? "Tap a tile to name it."
            : page.v && !(page.lk && page.lk.state === "ended") ? page.named(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && linkCard.hidden && page.lk.state === "waiting"; onClicked: linkCard.hidden = false }
        Btn { u: page.u; quiet: true; text: "Hall"; onClicked: hall.open() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.togetherLive; onClicked: newSheet.open() }
        // The name band at a table of two tablets: whose turn it is; picking and following in words.
        turn: !page.v || page.over || page.picking ? -1 : page.v.turn
        bandText: page.picking || (page.mine && page.mine.following) ? page.turnLine : ""
    }

    // The map: one tile drawing per place. A tile repaints only when its code changes.
    Item {
        id: map
        x: page.mapX; y: page.mapY
        width: page.cols * page.t; height: page.rows * page.t
        Repeater {
            model: page.cols * page.rows
            Tile {
                x: (index % page.cols) * page.t; y: Math.floor(index / page.cols) * page.t
                width: page.t; height: page.t
                code: page.v ? page.v.cells[index] : "    "
                hero: page.mine ? page.mine.kind : "soldier"
                partner: page.theirs ? page.theirs.kind : "soldier"
                letter: page.partnerName.charAt(0).toUpperCase()
                dark: page.dark
                around: page.dark ? page.around(index) : "    "
                step: page.dark ? page.stepAt(index) : 0
            }
        }
        Rectangle {
            visible: page.dark && (page.down >= 0 || page.lookAt >= 0)
            readonly property int at: page.down >= 0 ? page.down : page.lookAt
            x: (at % page.cols) * page.t - Theme.line; y: Math.floor(at / page.cols) * page.t - Theme.line
            width: page.t + 2 * Theme.line; height: page.t + 2 * Theme.line
            radius: Math.round(page.t * 0.12) + Theme.line; antialiasing: true
            color: "transparent"; border.width: Theme.outline + 2 + 2 * Theme.line
            border.color: Theme.dungeonOnDark
        }
        Rectangle {
            visible: page.down >= 0 || page.lookAt >= 0
            readonly property int at: page.down >= 0 ? page.down : page.lookAt
            x: (at % page.cols) * page.t; y: Math.floor(at / page.cols) * page.t
            width: page.t; height: page.t
            radius: Math.round(page.t * 0.12); antialiasing: true
            color: "transparent"; border.width: Theme.outline + 2
            border.color: page.down >= 0 ? Theme.pressed : Theme.select
        }
        Rectangle { anchors.fill: parent; color: "transparent"; border.width: Theme.line; border.color: page.dark ? Theme.dungeonOnDark : Theme.ink }
        Rectangle {
            visible: page.dark
            x: -Theme.line; y: -Theme.line; width: parent.width + 2 * Theme.line; height: parent.height + 2 * Theme.line
            color: "transparent"; border.width: Theme.line; border.color: Theme.ink
        }
        // A tap lands on the tile under the finger. Off turn a tap only shows the press; a long press names a tile.
        MouseArea {
            anchors.fill: parent
            enabled: !!page.v && !page.over && !page.picking
            pressAndHoldInterval: 600
            function cell(mx, my) {
                const cx = Math.max(0, Math.min(page.cols - 1, Math.floor(mx / page.t)))
                const cy = Math.max(0, Math.min(page.rows - 1, Math.floor(my / page.t)))
                return cy * page.cols + cx
            }
            property bool held: false
            onPressed: (e) => { held = false; if (page.myTurn || page.looking) page.down = cell(e.x, e.y) }
            onCanceled: page.down = -1
            onPressAndHold: (e) => { held = true; page.down = -1; page.looking = false; page.lookAt = cell(e.x, e.y) }
            onReleased: page.down = -1
            onClicked: (e) => { if (!held) page.tap(cell(e.x, e.y)) }
        }

        // Two tablets, the pick step: the second tablet picks its hero here.
        Rectangle {
            id: pickCard
            visible: page.picking && page.seat === 1 && page.linkedUp
            anchors.centerIn: parent
            width: Math.min(parent.width - 2 * page.m, Math.round(900 * page.u))
            height: pickCol.implicitHeight + 2 * page.m
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            radius: Math.round(18 * page.u); antialiasing: true
            MouseArea { anchors.fill: parent }
            Column {
                id: pickCol
                x: page.m; y: page.m; width: parent.width - 2 * page.m
                spacing: Math.round(20 * page.u)
                Label { font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: "Pick your hero" }
                Label {
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u)
                    text: page.nameOf(0) + " plays the " + (page.theirs ? page.theirs.name.toLowerCase() : "") + ". Two of one kind may go together."
                }
                Repeater {
                    id: pickRep; readonly property var items: page.v ? page.v.kinds : []
                    model: items.length
                    Row {
                        readonly property var modelData: pickRep.items[index]
                        spacing: Math.round(16 * page.u)
                        Tile { width: Math.round(80 * page.u); height: width; code: " v@ "; hero: modelData.id; anchors.verticalCenter: parent.verticalCenter }
                        Label {
                            anchors.verticalCenter: parent.verticalCenter
                            width: pickCol.width - Math.round(96 * page.u) - pickBtn.width - Math.round(16 * page.u); wrapMode: Text.Wrap
                            font.pixelSize: Math.round(Theme.small * page.u)
                            text: modelData.name + ": " + modelData.about
                        }
                        Btn { id: pickBtn; anchors.verticalCenter: parent.verticalCenter; u: page.u; text: "Pick"; onClicked: page.app.act({ hero: modelData.id }) }
                    }
                }
            }
        }
    }

    // The side: a health bar per hero with its name, the turn line, depth and gold; then the buttons.
    Column {
        id: side
        x: page.sideX
        y: page.land ? page.mapY : page.mapY + map.height + Math.round(14 * page.u)
        width: page.sideW
        spacing: Math.round((page.land ? 26 : 12) * page.u)
        readonly property int icon: Math.round(56 * page.u)
        Flow {
            width: parent.width
            spacing: Math.round(28 * page.u)
            Repeater {
                id: heroRep
                // This tablet's hero first. On one tablet the rows keep their places: the first hero's row first,
                // whoever's turn it is.
                readonly property var items: !page.v ? [] : page.v.heroes.length !== 2 ? [0] : page.linked ? [page.seat, 1 - page.seat] : [0, 1]
                model: items.length
                Row {
                    readonly property int s: heroRep.items[index]
                    readonly property var h: page.v && s < page.v.heroes.length ? page.v.heroes[s] : null
                    spacing: Math.round(10 * page.u)
                    Tile {
                        width: side.icon; height: side.icon
                        code: parent.s === page.seat ? " v@ " : " v& "
                        hero: parent.h ? parent.h.kind : "soldier"; partner: parent.h ? parent.h.kind : "soldier"
                        letter: page.partnerName.charAt(0).toUpperCase()
                    }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        width: Math.round(170 * page.u); elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.body * page.u); font.bold: page.v && page.v.turn === parent.s && !page.over
                        text: page.nameOf(parent.s)
                    }
                    Rectangle { // the health bar: red with colour, dark grey without
                        anchors.verticalCenter: parent.verticalCenter
                        width: Math.round(170 * page.u); height: Math.round(30 * page.u)
                        radius: Math.round(8 * page.u); antialiasing: true
                        color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                        Rectangle {
                            x: Theme.line; y: Theme.line; height: parent.height - 2 * Theme.line
                            width: parent.parent.h ? Math.round((parent.width - 2 * Theme.line) * parent.parent.h.hp / parent.parent.h.max) : 0
                            radius: Math.round(6 * page.u); antialiasing: true
                            color: Theme.on ? Theme.red : Theme.grey3
                        }
                    }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                        text: !parent.h ? "" : parent.h.fallen ? "Fallen" : parent.h.hp + " of " + parent.h.max
                    }
                }
            }
        }
        Flow {
            width: parent.width
            spacing: Math.round(28 * page.u)
            Label {
                height: side.icon; verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                text: page.turnLine
            }
            Row {
                spacing: Math.round(10 * page.u)
                Tile { width: side.icon; height: side.icon; code: ">v  " }
                Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.body * page.u); text: page.v ? "Depth " + page.v.depth + " of " + page.v.depths : "" }
            }
            Row {
                spacing: Math.round(10 * page.u)
                Tile { width: side.icon; height: side.icon; code: " v$ " }
                Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.body * page.u); text: page.v ? String(page.v.gold) : "" }
            }
        }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            readonly property bool follows: page.linked && !!page.mine && page.mine.following && !page.over
            readonly property bool moves: !follows && !page.picking // following or picking: no move of this tablet's own
            Btn { u: page.u; text: "Take over"; strong: true; visible: !page.over && !!page.v && ((parent.follows && page.linkedUp) || (!page.linked && !!page.theirs && page.theirs.following)); onClicked: page.app.act({ back: true }) }
            Btn { u: page.u; text: "Go down"; strong: true; visible: !parent.follows && !!page.v && page.v.onStairs && !page.over; enabled: page.myTurn; onClicked: page.goDown() }
            Btn { u: page.u; quiet: true; text: "Look"; visible: parent.moves; on: page.looking; onClicked: { page.lookAt = -1; page.looking = !page.looking } }
            Btn { u: page.u; quiet: true; text: "Pack " + (page.mine ? page.mine.pack.length : 0); visible: parent.moves; onClicked: pack.open() }
            Btn { u: page.u; quiet: true; text: "Rest"; visible: parent.moves; enabled: page.myTurn && page.v.canRest; onClicked: page.app.act({ rest: true }) }
            Btn { u: page.u; quiet: true; text: "Wait"; visible: parent.moves; enabled: page.myTurn; onClicked: page.app.act({ go: [page.mine.x, page.mine.y] }) }
            Btn { u: page.u; quiet: true; text: "Signs"; visible: !parent.follows; onClicked: signs.open() }
            Btn {
                u: page.u; quiet: true; text: "Follow me"
                visible: !parent.follows && !!page.theirs && !page.theirs.following && !page.over && !page.picking
                    && !(page.linked && page.v.turn !== page.seat && !!page.lk && page.lk.state === "away")
                enabled: page.myTurn && !!page.theirs && !page.theirs.fallen
                onClicked: page.app.act({ follow: true })
            }
            // Two tablets: while it is the other's turn and that tablet is away, this tablet may lead that hero.
            Btn {
                u: page.u; quiet: true; text: "Lead " + page.partnerName + "'s hero"
                visible: page.linked && !parent.follows && !!page.theirs && !page.theirs.following && !page.over && !page.picking
                    && page.v.turn !== page.seat && !!page.lk && page.lk.state === "away"
                enabled: !!page.theirs && !page.theirs.fallen && !!page.mine && !page.mine.fallen
                onClicked: page.app.act({ lead: true })
            }
        }
        // On its side: the foes in sight and the log.
        Label { visible: page.land; font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; text: page.v && page.v.foes.length > 0 ? "In sight" : "No foe in sight" }
        Repeater {
            id: rep1; readonly property var items: page.land && page.v ? page.v.foes : []
            model: items.length
            Row {
                readonly property var modelData: rep1.items[index]
                spacing: Math.round(14 * page.u)
                Tile { width: side.icon; height: side.icon; code: " v" + String.fromCharCode((modelData.awake ? 65 : 97) + ["mite", "moth", "lump", "hound", "beetle", "eel", "owl", "keeper"].indexOf(modelData.kind)) + " " }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    font.pixelSize: Math.round(Theme.small * page.u)
                    text: modelData.name + (modelData.awake ? "" : ", asleep") + ": health " + modelData.hp + " of " + modelData.max + ", blow " + modelData.harm
                }
            }
        }
        Rectangle { visible: page.land; width: parent.width; height: Theme.line; color: Theme.grey2 }
        Repeater {
            id: rep2; readonly property var items: page.land && page.v ? page.v.log.slice(-6).reverse() : []
            model: items.length
            Label {
                readonly property var modelData: rep2.items[index]
                width: side.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.small * page.u); font.bold: index === 0
                text: page.named(modelData)
            }
        }
    }

    // A linked game that is not playing yet, or no longer: a card over the map (shell/LinkCard.qml).
    LinkCard {
        id: linkCard
        app: page.app; lk: page.lk
        game: "Deep halls together"
        waitButton: page.lk && page.lk.state === "away" ? "Wait" : "Look at the map"
        joinHint: "On a second tablet: Deep halls together, New, With a code, Type a code. In a browser: open the address, then type the code."
        showAddress: true
        onNewGame: newSheet.afterEnd !== "" ? newSheet.openAfterEnd() : newSheet.open()
    }

    EndCard {
        app: page.app
        area: map
        coop: true
        onVisibleChanged: if (!visible && page.dark) page.app.redrawLater() // black comes back where the white panel lay
        result: !page.v || (page.lk && page.lk.state === "ended") ? "" : page.v.won ? "win" : page.v.lost ? "loss" : ""
        together: page.together
        otherName: page.together ? page.partnerName : ""
        winWord: "You both won"
        lossWord: "The halls won"
        text: page.v ? page.named(page.v.story) : ""
        extra: Component {
            Label {
                width: parent ? parent.width : 0; wrapMode: Text.Wrap
                visible: text !== ""
                font.pixelSize: Math.round(Theme.body * page.u)
                text: !page.v || page.together || !page.linked ? ""
                    : page.v.otherAgain && !page.v.again ? page.partnerName + " wants another run."
                    : page.v.again && !page.v.otherAgain ? "Waiting for " + page.partnerName + "." : ""
            }
        }
        againWaits: !page.together && !!page.v && !!page.v.again && !page.v.otherAgain
        // A list tap that chose a way (newSheet.afterEnd): the New sheet opens on it now; else another run.
        onAgain: newSheet.afterEnd !== "" ? newSheet.openAfterEnd() : page.app.act({ again: true })
    }

    // New: "Who plays?" (shell/WhoSheet.qml): two people on this tablet, or two tablets through the lobby, or a code.
    // Each person picks a hero; on two tablets the second tablet picks its own when the run begins.
    WhoSheet {
        id: newSheet
        app: page.app; game: "hallstogether"; lk: page.lk
        current: page.v && page.v.mode === "linked" ? "tablets" : "two"
        endFirst: true; over: page.over // a finished run shows its end card before this sheet
        linkOpts: ({ mode: "linked", heroes: [heroA.value], diff: diffChoice.value })
        onOpening: (way) => {
            heroA.value = page.mine ? page.mine.kind : "soldier"
            heroB.value = page.theirs ? page.theirs.kind : "scout"
            diffChoice.value = page.v ? page.v.diff : 0
            lookChoice.value = Theme.dungeonDark ? "dark" : "light"
            pad.value = ""
        }
        onStart: (way) => {
            Prefs.dungeonLook = lookChoice.value
            const o = { mode: "two", heroes: [heroA.value, heroB.value], diff: diffChoice.value }
            if (pad.value !== "") o.seed = Number(pad.value)
            page.app.newGame(o)
            page.app.redrawLater() // a new map, and maybe the other look
        }
        Choice {
            id: heroA
            u: page.u; width: parent.width
            title: newSheet.way === "two" ? "Hero of " + page.nameOf(0) : "Your hero"
            options: page.v ? page.v.kinds.map(h => [h.id, h.name]) : []
        }
        Choice {
            id: heroB
            visible: newSheet.way === "two"
            u: page.u; width: parent.width; title: "Hero of " + page.nameOf(1)
            options: page.v ? page.v.kinds.map(h => [h.id, h.name]) : []
        }
        Choice {
            id: diffChoice
            u: page.u; width: parent.width; title: "Danger"
            options: [[0, "Easy: for a first run"], [1, "Normal"], [2, "Hard"]]
        }
        Choice { id: lookChoice; u: page.u; width: parent.width; title: "Dungeon look"; options: Theme.dungeonLooks }
        NumberPad { id: pad; visible: newSheet.way === "two"; u: page.u; width: parent.width; title: "Dungeon number (empty: a new one)" }
    }

    Sheet {
        id: pack
        onVisibleChanged: if (!visible && page.dark) page.app.redrawLater()
        app: page.app; title: "Your pack"; okText: "Close"
        // The things by kind: the first slot of a kind is the one used or given.
        readonly property var kinds: {
            const out = []
            if (!page.mine) return out
            for (let i = 0; i < page.mine.pack.length; i++) {
                const k = page.mine.pack[i]
                const o = out.find(e => e.kind === k)
                if (o) o.n++; else out.push({ kind: k, n: 1, slot: i })
            }
            return out
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: page.mine ? "You carry " + page.mine.pack.length + " of " + page.v.packMax + " things." + (page.mine.pack.length === 0 ? " Walk onto a draught or a scroll to pick it up." : "")
                + (page.giveWhy !== "" ? " " + page.giveWhy : "") : ""
        }
        Repeater {
            id: rep3; readonly property var items: pack.kinds
            model: items.length
            Flow {
                readonly property var modelData: rep3.items[index]
                width: parent.width
                spacing: Math.round(20 * page.u)
                Tile { width: Math.round(96 * page.u); height: width; code: " v" + ({ potion: "!", spark: "?", light: "=" })[modelData.kind] + " " }
                Label {
                    height: Math.round(96 * page.u); verticalAlignment: Text.AlignVCenter
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: modelData.n + " × " + page.packNames[modelData.kind]
                }
                Btn {
                    u: page.u; text: modelData.kind === "potion" ? "Drink" : "Read"
                    enabled: page.myTurn && (modelData.kind !== "potion" || page.mine.hp < page.mine.max)
                        && (modelData.kind !== "spark" || page.v.foes.length > 0)
                    onClicked: { pack.visible = false; page.app.act({ use: modelData.slot }) }
                }
                Btn {
                    u: page.u; quiet: true; visible: !!page.theirs; text: "Give to " + page.partnerName
                    enabled: page.canGive
                    onClicked: { pack.visible = false; page.app.act({ give: modelData.slot }) }
                }
            }
        }
    }

    // Every sign of the map with its drawing and its name.
    Sheet {
        id: signs
        onVisibleChanged: if (!visible && page.dark) page.app.redrawLater()
        app: page.app; title: "Signs"; okText: "Close"
        Grid {
            columns: 2
            columnSpacing: Math.round(30 * page.u); rowSpacing: Math.round(10 * page.u)
            Repeater {
                model: [["  @ ", page.linked ? "You" : "The hero whose turn it is"], ["  & ", page.partnerName + "'s hero: a ring and a letter"],
                    ["#v  ", "Wall"], ["+v  ", "Closed door"], ["'v  ", "Open door"],
                    [">v  ", "Stairs down"], ["~v  ", "Deep water"], ["^v  ", "Spike trap"], [".r  ", "Remembered floor"]].concat(
                    page.dark ? [["#r  ", "Remembered wall"]] : []).concat([
                    [".v x", "A foe stood here"], [" va ", "Cellar mite, asleep"], [" vB ", "Ash moth"], [" vC ", "Mud lump"],
                    [" vD ", "Rib hound"], [" vE ", "Slate beetle"], [" vF ", "Pit eel"], [" vG ", "Gloom owl"],
                    [" vH ", "Deep keeper"], [" v! ", "Healing draught"], [" v? ", "Spark scroll"], [" v= ", "Light scroll"],
                    [" v/ ", "Blade"], [" v] ", "Shield"], [" v$ ", "Gold"], [" v* ", "Heart stone"]])
                Row {
                    spacing: Math.round(14 * page.u)
                    Rectangle {
                        width: Math.round(72 * page.u); height: width; color: "transparent"
                        border.width: Theme.line; border.color: Theme.grey2
                        Tile {
                            anchors.fill: parent; anchors.margins: Theme.line; code: modelData[0]
                            hero: page.mine ? page.mine.kind : "soldier"; partner: page.theirs ? page.theirs.kind : "soldier"
                            letter: page.partnerName.charAt(0).toUpperCase()
                            dark: page.dark && modelData[0].charAt(0) !== " "
                        }
                    }
                    Label { anchors.verticalCenter: parent.verticalCenter; width: Math.round(430 * page.u); wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u); text: modelData[1] }
                }
            }
        }
    }

    Sheet {
        id: hall
        onVisibleChanged: if (!visible && page.dark) page.app.redrawLater()
        app: page.app; title: "Hall of the last runs"; okText: "Close"
        Label {
            visible: !page.v || page.v.hall.length === 0
            font.pixelSize: Math.round(Theme.body * page.u); text: "No run has ended yet."
        }
        Repeater {
            id: rep4; readonly property var items: page.v ? page.v.hall : []
            model: items.length
            Row {
                readonly property var modelData: rep4.items[index]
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
                    text: "Dungeon " + modelData.seed + ", " + modelData.heroes.join(" and ") + ", " + ["easy", "normal", "hard"][modelData.diff] + ": "
                        + (modelData.won ? "won" : "lost on depth " + modelData.depth + " to " + modelData.cause) + ", " + page.plural(modelData.turns, "tick", "ticks") + ", " + modelData.gold + " gold"
                }
            }
        }
    }
}
