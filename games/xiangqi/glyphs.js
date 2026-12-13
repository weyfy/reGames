.pragma library

// The traditional signs of the pieces, drawn as our own strokes: no font file and no font lookup. Each sign is a list
// of strokes; a stroke is a list of points [x, y] in a box of 100 by 100, x to the right and y down. XqPiece.qml
// draws each stroke as a line with round ends. The sign files hold numbers only, no character
// (helper and game tests check that the game's files hold no such character).
//
// Red and Black use the signs the old sets give them: Red's general, advisor, elephant, cannon and soldier differ
// from Black's; both use the same sign for the horse and the chariot.

// sign names, by side (1 Red, 2 Black) and kind (1 general ... 7 soldier)
var names = [
    [],
    ["", "shuai", "shi-person", "xiang-tree", "ma", "che", "pao-fire", "bing"],
    ["", "jiang", "shi", "xiang-elephant", "ma", "che", "pao-stone", "zu"]
]

var bao = [ // the right part of both cannons: a wrapping hook around a coiled form
    [[60, 6], [50, 24]],
    [[56, 16], [90, 16], [88, 56], [80, 52]],
    [[60, 32], [78, 32], [78, 46], [60, 46], [60, 82], [92, 82], [92, 72]]
]

var strokes = {
    // the red general: a column of two boxes, and a cloth hanging from a pole
    "shuai": [
        [[30, 4], [20, 14]],
        [[16, 18], [16, 90]],
        [[16, 18], [38, 18], [38, 46], [16, 46]],
        [[16, 54], [40, 54], [40, 84], [16, 84]],
        [[52, 30], [52, 76]],
        [[52, 30], [88, 30], [88, 72], [82, 68]],
        [[70, 8], [70, 96]]
    ],
    // the black general: a split post on the left, an evening sign and a hand measure on the right
    "jiang": [
        [[24, 6], [24, 96]],
        [[8, 24], [16, 36]],
        [[6, 66], [24, 54]],
        [[54, 4], [40, 18]],
        [[46, 11], [76, 11], [58, 32]],
        [[52, 20], [62, 28]],
        [[36, 50], [92, 50]],
        [[74, 38], [74, 92], [64, 86]],
        [[50, 62], [58, 74]]
    ],
    // the red advisor: a person beside the scholar
    "shi-person": [
        [[32, 8], [10, 46]],
        [[22, 30], [22, 94]],
        [[40, 38], [94, 38]],
        [[67, 12], [67, 82]],
        [[46, 82], [90, 82]]
    ],
    // the black advisor: the scholar alone
    "shi": [
        [[12, 36], [88, 36]],
        [[50, 10], [50, 82]],
        [[26, 82], [74, 82]]
    ],
    // the red elephant: a tree beside an eye
    "xiang-tree": [
        [[8, 30], [44, 30]],
        [[26, 8], [26, 94]],
        [[26, 32], [8, 66]],
        [[28, 40], [42, 54]],
        [[54, 12], [54, 90]],
        [[54, 12], [88, 12], [88, 90]],
        [[54, 38], [88, 38]],
        [[54, 64], [88, 64]],
        [[54, 90], [88, 90]]
    ],
    // the black elephant: a head with a trunk, a body and legs
    "xiang-elephant": [
        [[42, 4], [28, 18]],
        [[36, 10], [64, 10], [56, 22]],
        [[24, 22], [24, 40]],
        [[24, 22], [76, 22], [76, 40]],
        [[24, 40], [76, 40]],
        [[14, 52], [86, 52]],
        [[54, 52], [34, 66], [56, 62]],
        [[56, 62], [30, 84]],
        [[44, 70], [42, 94], [32, 88]],
        [[58, 64], [68, 80], [90, 94]],
        [[72, 60], [84, 70]]
    ],
    // the horse, for both: a mane of three bars over four legs
    "ma": [
        [[24, 8], [24, 60]],
        [[24, 8], [74, 8]],
        [[48, 8], [48, 60]],
        [[24, 24], [70, 24]],
        [[24, 40], [70, 40]],
        [[24, 60], [84, 60], [80, 90], [70, 84]],
        [[30, 72], [26, 84]],
        [[43, 72], [41, 84]],
        [[56, 72], [56, 84]],
        [[68, 72], [70, 82]]
    ],
    // the chariot, for both: a cart seen from above, the axle through it
    "che": [
        [[18, 12], [82, 12]],
        [[24, 62], [24, 26], [76, 26], [76, 62]],
        [[24, 44], [76, 44]],
        [[24, 62], [76, 62]],
        [[10, 80], [90, 80]],
        [[50, 4], [50, 96]]
    ],
    // the red cannon: fire beside the wrapping
    "pao-fire": [
        [[12, 30], [18, 44]],
        [[40, 28], [34, 42]],
        [[26, 10], [26, 56], [10, 90]],
        [[26, 58], [42, 88]]
    ].concat(bao),
    // the black cannon: stone beside the wrapping
    "pao-stone": [
        [[6, 14], [44, 14]],
        [[26, 14], [8, 58]],
        [[16, 44], [16, 82]],
        [[16, 44], [42, 44], [42, 82]],
        [[16, 82], [42, 82]]
    ].concat(bao),
    // the red soldier: a hill over two legs
    "bing": [
        [[66, 8], [34, 18]],
        [[34, 18], [34, 64]],
        [[34, 40], [74, 40]],
        [[58, 40], [58, 64]],
        [[12, 64], [88, 64]],
        [[36, 76], [20, 92]],
        [[64, 76], [82, 92]]
    ],
    // the black soldier: a roof, two people, and a cross below
    "zu": [
        [[50, 4], [54, 14]],
        [[18, 22], [82, 22]],
        [[36, 28], [22, 48]],
        [[30, 38], [40, 48]],
        [[66, 28], [54, 48]],
        [[62, 38], [76, 48]],
        [[12, 62], [88, 62]],
        [[50, 50], [50, 96]]
    ]
}

function sign(side, kind) {
    const n = (names[side] || [])[kind]
    return n ? strokes[n] : []
}
