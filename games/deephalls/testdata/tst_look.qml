import QtQuick
import QtTest
import "../../../shell"
import "../look.js" as Look

// The Dark look's table (look.js): the role of each ground, a pure function of the square's code and colour.
// Every role is one of the clean greys of shell/Theme.qml, or a colour the Light look uses for the same thing.
Item {
    TestCase {
        name: "DeepHallsLook"

        function test_groundTable() {
            const rows = [
                // code    colour  role
                ["    ", true,  "dungeonUnknown"],
                ["    ", false, "dungeonUnknown"],
                ["#v  ", true,  "dungeonWallTop"],
                ["#r  ", true,  "dungeonWallKept"],
                [".v  ", true,  "dungeonFloorNear"],
                [".r  ", true,  "dungeonFloorKept"],
                [".r! ", false, "dungeonFloorKept"],
                ["+v  ", true,  "dungeonFloorNear"],
                ["+r  ", true,  "dungeonFloorKept"],
                ["'r  ", false, "dungeonFloorKept"],
                [">v  ", true,  "dungeonFloorNear"],
                [">r  ", true,  "dungeonFloorKept"],
                ["^r  ", true,  "dungeonFloorKept"],
                ["~v  ", true,  "sky"],
                ["~v  ", false, "dungeonFloorNear"],
                ["~r  ", true,  "dungeonFloorKept"],
                [".v@ ", true,  "dungeonFloorNear"],
                [".vA ", true,  "dungeonFloorNear"],
                [".v x", true,  "lastFill"],
                [".r x", false, "lastFill"],
            ]
            for (const [code, colour, role] of rows) compare(Look.ground(code, colour), role, "[" + code + "] " + colour)
        }

        // G11 point 3a: the tone of a square is a pure function of its code, colour and the step of the light on it.
        function test_stepTable() {
            const rows = [
                // code    colour step  role
                [".v  ", true,  1, "dungeonFloorNear"],
                [".v  ", true,  2, "dungeonFloorMid"],
                [".v  ", true,  3, "dungeonFloorFar"],
                [".v  ", false, 2, "dungeonFloorMid"],
                [".v  ", true,  0, "dungeonFloorNear"], // no distance tones
                [".v@ ", true,  1, "dungeonFloorNear"],
                [".vA ", false, 3, "dungeonFloorFar"],
                ["+v  ", true,  2, "dungeonFloorMid"],
                ["'v  ", false, 3, "dungeonFloorFar"],
                [">v  ", true,  3, "dungeonFloorFar"],
                ["^v  ", true,  2, "dungeonFloorMid"],
                ["~v  ", true,  3, "sky"],
                ["~v  ", false, 3, "dungeonFloorFar"],
                ["#v  ", true,  1, "dungeonWallTop"],
                ["#v  ", false, 3, "dungeonWallTop"],
                [".v x", true,  3, "lastFill"],
                // out of sight a step never lights a square
                [".r  ", true,  1, "dungeonFloorKept"],
                [".r  ", false, 3, "dungeonFloorKept"],
                ["#r  ", true,  2, "dungeonWallKept"],
                ["    ", true,  1, "dungeonUnknown"],
            ]
            for (const [code, colour, step, role] of rows)
                for (let k = 0; k < 2; k++) // the same answer every time
                    compare(Look.ground(code, colour, step), role, "[" + code + "] " + colour + " step " + step)
            // The light's tones fall from white to a grey still lighter than remembered floor.
            const level = c => [Theme.paper, Theme.grey1, Theme.grey2, Theme.grey3, Theme.ink].findIndex(x => Qt.colorEqual(x, c))
            const near = level(Theme.dungeonFloorNear), mid = level(Theme.dungeonFloorMid), far = level(Theme.dungeonFloorFar)
            const kept = level(Theme.dungeonFloorKept)
            verify(near === 0 && near < mid && mid < far && far < kept, [near, mid, far, kept].join(" "))
            verify(level(Theme.dungeonWallTop) < level(Theme.dungeonWallFace), "a lighter top, a darker face")
            for (const c of [Theme.paper, Theme.grey1, Theme.grey2])
                verify(level(Theme.dungeonShade(c)) === level(c) + 2, "a shadow two greys darker than " + c)
        }

        function test_rolesAreCleanGreys() {
            const clean = [Theme.ink, Theme.grey3, Theme.grey2, Theme.grey1, Theme.paper].map(String)
            for (const r of ["dungeonUnknown", "dungeonWallTop", "dungeonWallFace", "dungeonWallKept", "dungeonJoint", "dungeonFloorNear",
                             "dungeonFloorMid", "dungeonFloorFar", "dungeonFloorKept", "dungeonOnDark", "dungeonTable",
                             "dungeonPoolNear", "dungeonPoolMid", "dungeonPoolFar", "dungeonCardShadow", "dungeonFlame"])
                verify(clean.indexOf(String(Theme[r])) >= 0, r + " is a clean grey: " + Theme[r])
        }

        // Each state differs from the others by tone or by shape, also with colour off.
        function test_statesDiffer() {
            const tone = r => String(Theme[r])
            verify(tone("dungeonFloorNear") !== tone("dungeonFloorKept"))
            verify(tone("dungeonFloorKept") !== tone("dungeonWallKept"))
            verify(tone("dungeonWallTop") !== tone("dungeonWallKept"))
            verify(tone("dungeonWallTop") !== tone("dungeonFloorKept"))
            // the remembered wall and the unknown share black; the joints tell them apart
            compare(tone("dungeonWallKept"), tone("dungeonUnknown"))
            verify(tone("dungeonJoint") !== tone("dungeonWallKept"))
            for (const r of ["dungeonUnknown", "dungeonWallKept", "dungeonFloorKept"]) verify(Look.onDark(r), r)
            for (const r of ["dungeonFloorNear", "dungeonWallTop", "sky", "lastFill"]) verify(!Look.onDark(r), r)
        }
    }
}
