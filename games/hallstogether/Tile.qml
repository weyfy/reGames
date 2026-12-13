import QtQuick
import "../../shell"
import "../deephalls" as Solo

// One tile of Deep halls together: the tile of the game alone (games/deephalls/Tile.qml) with one more thing,
// '&', the partner's hero. It is the same hero figure, of the partner's kind, with a ring round it and the
// partner's first letter in a small round badge, so the two heroes differ with colour off and when both are of
// one kind. The solo tile paints again only when its look changes; the ring and the badge are plain items that
// show with the code, so a partner's step repaints the two tiles it leaves and enters, nothing else.
Item {
    id: t
    property string code: "    "
    property string hero: "soldier"     // the kind of this tablet's hero ('@')
    property string partner: "soldier"  // the kind of the partner's hero ('&')
    property string letter: ""          // the partner's first letter
    property bool dark: false
    property string around: "    "
    property int step: 0
    readonly property bool other: code.charAt(2) === "&"
    readonly property alias look: solo.look
    Solo.Tile {
        id: solo
        anchors.fill: parent
        code: t.other ? t.code.charAt(0) + t.code.charAt(1) + "@" + t.code.charAt(3) : t.code
        hero: t.other ? t.partner : t.hero
        dark: t.dark; around: t.around; step: t.step
    }
    Rectangle { // the ring round the partner's hero
        visible: t.other
        anchors.fill: parent; anchors.margins: Math.max(1, Math.round(t.width * 0.02))
        radius: width / 2; antialiasing: true
        color: "transparent"
        border.width: Math.max(2, Math.round(t.width * 0.07)); border.color: Theme.select
    }
    Rectangle { // the partner's first letter, top right
        visible: t.other && t.letter !== ""
        width: Math.max(14, Math.round(t.width * 0.44)); height: width; radius: width / 2; antialiasing: true
        x: t.width - width; y: 0
        color: Theme.paper; border.width: Math.max(1, Math.round(t.width * 0.03)); border.color: Theme.ink
        Label { anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(parent.height * 0.7); text: t.letter }
    }
}
