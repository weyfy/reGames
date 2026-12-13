package deephalls

// The parts of Deep halls that Deep halls together (games/hallstogether) shares: the level maker, the tiles, the
// heroes, the foes, the things, the dice and the sight. They are the game alone's own code; the golden test
// (golden_test.go) holds that sharing them changed nothing in it.

import "math/rand/v2"

// Pos is a tile: column X, row Y.
type Pos = pos

// In: the tile lies on the map.
func (p pos) In() bool { return p.in() }

// Index is the tile's place in a map string, row by row.
func (p pos) Index() int { return p.i() }

// At is the tile at a place in a map string.
func At(i int) Pos { return at(i) }

// Dist counts king steps from a to b.
func Dist(a, b Pos) int { return dist(a, b) }

// Near: a and b touch, straight or diagonal.
func Near(a, b Pos) bool { return near(a, b) }

// Around lists the eight tiles round p (some may lie off the map).
func Around(p Pos) []Pos { return around(p) }

// The tile letters of a map.
const (
	TileWall      = tWall
	TileFloor     = tFloor
	TileDoor      = tDoor
	TileOpen      = tOpen
	TileStairs    = tStairs
	TileWater     = tWater
	TileTrap      = tTrap
	TileFoundTrap = tFoundTrap
)

// Tiles is every letter a map may hold.
const Tiles = "#.+'>~T^"

// Walkable: a hero or a foe can stand on the tile (a closed door opens first).
func Walkable(t byte) bool { return walkable(t) }

// Clear: sight passes the tile.
func Clear(t byte) bool { return clear(t) }

// Plural says n things: "1 foe", "0 foes", "3 foes".
func Plural(n int, one, more string) string { return plural(n, one, more) }

// CanStep: a step from a to the neighbour b on the map t; a diagonal cuts no corner and no doorway.
func CanStep(t []byte, a, b Pos) bool { return canStep(t, a, b) }

// Steps counts the steps from p to every tile (-1: no way); with doors true, closed doors count as a way.
func Steps(t []byte, p Pos, doors bool) []int { return steps(t, p, doors) }

// Numbers of the game alone that the game of two keeps.
const (
	MaxSeed   = maxSeed
	MaxHall   = maxHall
	PackMax   = packMax
	MaxFoes   = maxFoes
	MaxItems  = maxItems
	MaxLog    = maxLog
	WanderMax = wanderMax
	DownHP    = downHP
	Notice    = notice
	PotionHP  = potionHP
	SparkHarm = sparkHarm
	Keeper    = keeper
)

// DiffName is the name of a danger: easy, normal or hard.
func DiffName(diff int) string { return diffNames[diff] }

// TrapHarm is what a spike trap takes at a depth.
func TrapHarm(depth int) int { return 1 + (depth+1)/2 }

// HeroKind is one kind of hero: soldier, scout or healer.
type HeroKind = heroKind

// Heroes lists the three heroes (a copy).
func Heroes() []HeroKind {
	out := make([]HeroKind, len(heroes))
	for k, h := range heroes {
		h.Pack = append([]string{}, h.Pack...)
		out[k] = h
	}
	return out
}

// HeroOf is the hero of an id.
func HeroOf(id string) (HeroKind, bool) {
	h, ok := heroOf(id)
	h.Pack = append([]string{}, h.Pack...)
	return h, ok
}

// FoeKind is one kind of foe.
type FoeKind = foeKind

// FoeKinds lists the foes by their number (a copy); the keeper is number Keeper.
func FoeKinds() []FoeKind { return append([]FoeKind{}, foeKinds...) }

// FoeMax is a foe's full health at a danger.
func FoeMax(kind, diff int) int { return foeMax(kind, diff) }

// FoeHarm is a foe's blow at a danger.
func FoeHarm(kind, diff int) int { return foeHarm(kind, diff) }

// PickFoe draws a foe that lives on the depth, never the keeper.
func PickFoe(rnd *rand.Rand, depth int) int { return pickFoe(rnd, depth) }

// NewFoe is a foe at full health on p.
func NewFoe(kind int, p Pos, diff int, awake bool) Foe { return newFoe(kind, p, diff, awake) }

// ItemName is the name of a thing: "healing draught"; "" for no thing.
func ItemName(kind string) string { return itemNames[kind] }

// ItemCode is the letter of a thing in a view's cell: '!' a draught; 0 for no thing.
func ItemCode(kind string) byte { return itemCode[kind] }

// PackKind: the thing goes in the pack (a draught, a spark scroll, a light scroll).
func PackKind(kind string) bool { return packKind(kind) }

// LightStep is the step of a hero's light on a tile seen now at (dx, dy), in a sight of radius r.
func LightStep(dx, dy, r int) byte { return lightStep(dx, dy, r) }

// AName puts "a" or "an" before a name.
func AName(n string) string { return aName(n) }

// Upper starts a sentence with a capital letter.
func Upper(s string) string { return upper(s) }

// Level is a new level of the game alone, made only from the dungeon number, the depth and the danger.
type Level struct {
	Tiles  []byte // W*H, row by row
	Start  Pos
	Stairs Pos // the stairs down; on the last depth the place of the heart stone
	Items  []Item
	Foes   []Foe
}

// MakeLevel makes the level of the game alone (a copy the caller may change).
func MakeLevel(seed, depth, diff int) Level {
	lv := makeLevel(seed, depth, diff)
	return Level{Tiles: append([]byte{}, lv.tiles...), Start: lv.start, Stairs: lv.stairs,
		Items: append([]Item{}, lv.items...), Foes: append([]Foe{}, lv.foes...)}
}
