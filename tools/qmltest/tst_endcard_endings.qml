import QtQuick
import QtTest
import "../../shell"

// The gamebook's best is counted in endings (pack G28): one of it reads "1 ending" on the end card, more read
// "2 endings". The end card is English only, so these are its two forms.
Item {
    id: root
    width: 1620; height: 2160

    QtObject {
        id: fake
        property real u: 1
        property string gameId: "gamebook"
        property bool busy: false
        property string noticeText: ""
        property var hall: ({ name: "", asked: null, want: "" })
        property var records: ({ evenings: [], pair: ["", ""] })
        property var endInfo: null
        property int nextLevel: 0
        property var view: ({})
        function ended(m) { }
        function lobby(m) { }
        function back() { }
        function tonight(m) { }
        function askPair() { }
    }

    EndCard { id: card; app: fake; text: "The story ends here." }

    TestCase {
        name: "EndCardEndings"
        when: windowShown

        function test_amount() {
            compare(card.amount(1, "endings"), "1 ending")
            compare(card.amount(2, "endings"), "2 endings")
            compare(card.amount(0, "endings"), "0 endings")
        }
    }
}
