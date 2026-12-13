.pragma library
// The Dark look of Deep halls' map (Settings, Dungeon look: Dark): which role of shell/Theme.qml the ground of a
// square takes. A pure function of the square's four-letter code (View in deephalls.go), colour and the step of
// the hero's light on it (the view's `lit`: 1 next to the hero, 2 the middle, 3 the edge of the sight; 0 or none:
// not lit, or the Dark look without distance tones); Tile.qml fills with Theme[role]. testdata/tst_look.qml holds
// the whole table; docs/colour.md shows it.
//   unknown            dungeonUnknown (black)
//   wall seen now      dungeonWallTop (mid grey) with an ink outline where it meets a non-wall; its face
//                      (dungeonWallFace, dark grey) where the square below is not a wall
//   wall remembered    dungeonWallKept (black) with dungeonJoint joints (dark grey): dark stone
//   floor seen now     by the light's step: dungeonFloorNear (white), dungeonFloorMid (light grey),
//                      dungeonFloorFar (mid grey); doors, stairs and traps lie on the same floor
//   floor remembered   dungeonFloorKept (dark grey) with an ink frame
//   water seen now     sky with colour; without colour the floor's tone; remembered: the remembered floor
//   a foe stood here   lastFill, as in the Light look

// ground(code, colour, step): the role of the ground's fill.
function ground(code, colour, step) {
    const g = code.charAt(0), now = code.charAt(1) !== "r", mark = code.charAt(3)
    if (g === " ") return "dungeonUnknown"
    if (mark === "x") return "lastFill"
    if (g === "#") return now ? "dungeonWallTop" : "dungeonWallKept"
    if (g === "~" && now && colour) return "sky"
    if (!now) return "dungeonFloorKept"
    return step === 3 ? "dungeonFloorFar" : step === 2 ? "dungeonFloorMid" : "dungeonFloorNear"
}

// onDark(role): a line drawn straight on this ground, and the ring round a thing on it, take dungeonOnDark (white).
function onDark(role) {
    return role === "dungeonUnknown" || role === "dungeonWallKept" || role === "dungeonFloorKept"
}
