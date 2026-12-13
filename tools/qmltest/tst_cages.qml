import QtQuick
import QtTest
import "../../shell"
import "../../games/cages" as Game
import "views_cages.js" as Views

// The Cages page: the shared number-square page test (SquareCase.qml) over the views of views_cages.js.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_cages.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "cages" }
    Game.Page { id: page; app: fake; anchors.fill: parent }
    SquareCase { name: "CagesPage"; root: root; page: page; fake: fake; views: Views.views; game: "cages"; endText: "Every cage makes its result." }
}
