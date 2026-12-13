import QtQuick
import QtTest
import "../../shell"
import "../../games/skyline" as Game
import "views_skyline.js" as Views

// The Skyline page: the shared number-square page test (SquareCase.qml) over the views of views_skyline.js.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_skyline.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "skyline" }
    Game.Page { id: page; app: fake; anchors.fill: parent }
    SquareCase { name: "SkylinePage"; root: root; page: page; fake: fake; views: Views.views; game: "skyline"; endText: "Every edge sees its towers." }
}
