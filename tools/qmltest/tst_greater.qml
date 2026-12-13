import QtQuick
import QtTest
import "../../shell"
import "../../games/greater" as Game
import "views_greater.js" as Views

// The Greater than page: the shared number-square page test (SquareCase.qml) over the views of views_greater.js.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_greater.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "greater" }
    Game.Page { id: page; app: fake; anchors.fill: parent }
    SquareCase { name: "GreaterPage"; root: root; page: page; fake: fake; views: Views.views; game: "greater"; endText: "Every sign is met." }
}
