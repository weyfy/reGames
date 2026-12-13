import QtQuick

// Play nearby on the Together tab, under the lobby card (docs/nearby.md, section 7): two tablets play over the
// radio for nearby devices, no network needed. One tablet shows a six-digit code, the other types it. The helper
// sends the card's view (message 163: state, code, text, error); the card sends {do: show|type|stop, code} (63).
// States: off, starting, showing (the code is on screen), here (the other tablet came), looking, joined, away
// (the other tablet came and is not reached now: "Looking for the other tablet…", the game stays). The key
// pad is the card's own state between [Type a code] and [Start].
// At rest (off, nothing typed) the card is one row: the title and its sentence beside the two buttons, no taller
// than a button. Upright the list draws it in the lobby's frame, under a line (`framed` false, a smaller `padY`).
Rectangle {
    id: nc
    property var app
    property bool framed: true
    property int padY: Math.round(36 * u)
    readonly property real u: app.u
    readonly property var view: app.nearbyView || ({ state: "off", code: "", text: "", error: false })
    readonly property string st: view.state || "off"
    property bool typing: false
    readonly property bool running: st !== "off"
    // "482913" shows as "4 8 2  9 1 3": two groups of three are easier to read across a table.
    function spaced(c) {
        const s = String(c || "")
        return s.slice(0, 3).split("").join(" ") + "  " + s.slice(3).split("").join(" ")
    }
    readonly property string line: typing ? "Type the six digits the other tablet shows."
        : st === "off" ? (view.text !== "" ? view.text : "Two tablets, no network needed.")
        : view.text
    onStChanged: if (st !== "off") typing = false
    height: Math.round(col.implicitHeight + 2 * padY)
    radius: Math.round(20 * u); antialiasing: true
    color: framed ? Theme.paper : "transparent"; border.width: framed ? Theme.outline : 0; border.color: Theme.ink

    Column {
        id: col
        x: Math.round(40 * nc.u); y: nc.padY; width: parent.width - 2 * x
        spacing: Math.round(24 * nc.u)
        Item {
            width: parent.width; height: Math.max(headText.implicitHeight, buttons.height)
            Column {
                id: headText
                anchors.left: parent.left
                anchors.right: buttons.left; anchors.rightMargin: Math.round(20 * nc.u)
                anchors.verticalCenter: parent.verticalCenter
                Label {
                    width: parent.width; elide: Text.ElideRight
                    font.bold: true; font.pixelSize: Math.round(Theme.big * nc.u)
                    text: "Play nearby"
                }
                Label {
                    objectName: "nearbyLine"
                    width: parent.width; wrapMode: Text.Wrap // whole: a long sentence makes the card taller
                    visible: text !== ""
                    font.pixelSize: Math.round(Theme.small * nc.u)
                    font.bold: nc.view.error === true && !nc.typing
                    text: nc.line
                }
            }
            Row {
                id: buttons
                anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
                spacing: Math.round(16 * nc.u)
                Btn {
                    objectName: "nearbyShow"
                    u: nc.u; strong: true; text: "Show a code"; visible: !nc.running && !nc.typing
                    onClicked: nc.app.nearby({ do: "show" })
                }
                Btn {
                    objectName: "nearbyType"
                    u: nc.u; text: "Type a code"; visible: !nc.running && !nc.typing
                    onClicked: { pad.value = ""; nc.typing = true }
                }
                Btn {
                    objectName: "nearbyStart"
                    u: nc.u; strong: true; text: "Start"; visible: nc.typing; enabled: pad.value.length === 6
                    onClicked: { nc.typing = false; nc.app.nearby({ do: "type", code: pad.value }) }
                }
                Btn {
                    objectName: "nearbyCancel"
                    u: nc.u; text: "Cancel"; visible: nc.typing
                    onClicked: nc.typing = false
                }
                Btn {
                    objectName: "nearbyStop"
                    // While the search runs it is a Cancel: it ends the search at once.
                    u: nc.u; text: nc.st === "looking" ? "Cancel" : "Stop"; visible: nc.running
                    onClicked: nc.app.nearby({ do: "stop" })
                }
            }
        }
        // The code, big, while it waits for the other tablet.
        Label {
            objectName: "nearbyCode"
            visible: nc.st === "showing" && String(nc.view.code || "") !== ""
            width: parent.width; horizontalAlignment: Text.AlignHCenter
            font.bold: true; font.pixelSize: Math.round(Theme.title * 1.6 * nc.u)
            text: nc.spaced(nc.view.code)
        }
        NumberPad {
            id: pad
            visible: nc.typing
            width: parent.width
            u: nc.u; maxDigits: 6
        }
    }
}
