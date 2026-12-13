package logicgrid

// The worlds: each has four groups of five words. The first group holds the things the sentences talk about (the
// owl, the kite); the other three say what each of them has. One group of each world is an order (ages, prices,
// times), so sentences can say "younger than", "exactly two years older" and "one year older or younger". Every
// word and every sentence pattern is the desk's own.

// word is one thing of a group: its label in the grid (at most 8 letters, so it fits its cell turned upright)
// and the phrase the sentences use for it.
type word struct{ Label, Phrase string }

// group: the patterns of one group; %s takes a word's phrase (Short takes its label).
type group struct {
	Noun   string // "hut": "no hut goes with both the owl and the animal that eats plums"
	Words  [5]word
	Is     string // "lives in the %s hut"
	Not    string // "does not live in the %s hut"
	Rel    string // "in the %s hut": "the animal in the red hut"
	Either string // "lives either in the %s hut or in the %s hut"
	Short  string // the answer's line: "%s hut"
	// An order: the words stand in their order, one unit apart.
	Order       bool
	Less, More  string // "is younger than %s"
	LessBy      string // "is %s younger than %s": "exactly two years", then the other
	MoreBy      string
	Unit, Units string // "year", "years"
	Next        string // "is one year older or younger than %s"
}

// world: its name, the noun of its first group ("animal") and its four groups; Groups[0] is the first group.
type world struct {
	Name   string
	Key    string
	Groups [4]group
}

// key makes the first group of a world from its five things; its Either reads "the animal in the red hut is
// either the owl or the fox".
func key(noun string, things ...string) group {
	g := group{Noun: noun, Short: "%s", Is: "is %s", Not: "is not %s", Either: "is either %s or %s"}
	for i, t := range things {
		g.Words[i] = word{t, "the " + t}
	}
	return g
}

// words: label and phrase pairs.
func words(pairs ...string) (w [5]word) {
	for i := range w {
		w[i] = word{pairs[2*i], pairs[2*i+1]}
	}
	return w
}

// same: words whose phrase is their label.
func same(labels ...string) (w [5]word) {
	for i := range w {
		w[i] = word{labels[i], labels[i]}
	}
	return w
}

// age is the order group of two worlds.
var age = group{Noun: "age", Words: words("1 year", "1 year old", "2 years", "2 years old", "3 years", "3 years old",
	"4 years", "4 years old", "5 years", "5 years old"),
	Is: "is %s", Not: "is not %s", Rel: "that is %s", Either: "is either %s or %s", Short: "%s",
	Order: true, Less: "is younger than %s", More: "is older than %s", LessBy: "is %s younger than %s",
	MoreBy: "is %s older than %s", Unit: "year", Units: "years", Next: "is one year older or younger than %s"}

var worlds = []world{
	{Name: "Meadow", Key: "animal", Groups: [4]group{
		key("animal", "owl", "fox", "hare", "mole", "frog"),
		{Noun: "hut", Words: same("red", "blue", "green", "yellow", "white"),
			Is: "lives in the %s hut", Not: "does not live in the %s hut", Rel: "in the %s hut",
			Either: "lives either in the %s hut or in the %s hut", Short: "%s hut"},
		{Noun: "food", Words: same("plums", "nuts", "seeds", "apples", "carrots"),
			Is: "eats %s", Not: "does not eat %s", Rel: "that eats %s", Either: "eats either %s or %s", Short: "%s"},
		age,
	}},
	{Name: "Toy shop", Key: "toy", Groups: [4]group{
		key("toy", "kite", "ball", "drum", "robot", "boat"),
		{Noun: "sticker", Words: words("star", "a star sticker", "heart", "a heart sticker", "moon", "a moon sticker",
			"apple", "an apple sticker", "bell", "a bell sticker"),
			Is: "has %s", Not: "does not have %s", Rel: "with %s", Either: "has either %s or %s",
			Short: "%s sticker"},
		{Noun: "paper", Words: same("pink", "purple", "orange", "brown", "silver"),
			Is: "is wrapped in %s paper", Not: "is not wrapped in %s paper", Rel: "in %s paper",
			Either: "is wrapped in either %s or %s paper", Short: "%s paper"},
		{Noun: "price", Words: words("1 coin", "1 coin", "2 coins", "2 coins", "3 coins", "3 coins", "4 coins",
			"4 coins", "5 coins", "5 coins"),
			Is: "costs %s", Not: "does not cost %s", Rel: "that costs %s", Either: "costs either %s or %s", Short: "%s",
			Order: true, Less: "costs less than %s", More: "costs more than %s", LessBy: "costs %s less than %s",
			MoreBy: "costs %s more than %s", Unit: "coin", Units: "coins", Next: "costs one coin more than %s, or one less"},
	}},
	{Name: "Harbour", Key: "boat", Groups: [4]group{
		key("boat", "raft", "canoe", "ferry", "rowboat", "sailboat"),
		{Noun: "flag", Words: words("star", "a star flag", "moon", "a moon flag", "sun", "a sun flag",
			"anchor", "an anchor flag", "wave", "a wave flag"),
			Is: "flies %s", Not: "does not fly %s", Rel: "with %s", Either: "flies either %s or %s",
			Short: "%s flag"},
		{Noun: "load", Words: same("fish", "logs", "sheep", "mail", "sand"),
			Is: "carries %s", Not: "does not carry %s", Rel: "that carries %s", Either: "carries either %s or %s",
			Short: "%s"},
		{Noun: "length", Words: words("2 metres", "2 metres long", "3 metres", "3 metres long", "4 metres",
			"4 metres long", "5 metres", "5 metres long", "6 metres", "6 metres long"),
			Is: "is %s", Not: "is not %s", Rel: "that is %s", Either: "is either %s or %s", Short: "%s",
			Order: true, Less: "is shorter than %s", More: "is longer than %s", LessBy: "is %s shorter than %s",
			MoreBy: "is %s longer than %s", Unit: "metre", Units: "metres", Next: "is one metre longer or shorter than %s"},
	}},
	{Name: "Farm", Key: "animal", Groups: [4]group{
		key("animal", "cow", "pig", "goat", "hen", "horse"),
		{Noun: "place", Words: words("barn", "the barn", "shed", "the shed", "field", "the field",
			"stable", "the stable", "yard", "the yard"),
			Is: "sleeps in %s", Not: "does not sleep in %s", Rel: "in %s", Either: "sleeps either in %s or in %s",
			Short: "%s"},
		{Noun: "treat", Words: same("hay", "oats", "corn", "turnips", "beans"),
			Is: "likes %s", Not: "does not like %s", Rel: "that likes %s", Either: "likes either %s or %s", Short: "%s"},
		{Noun: "hour", Words: same("5 am", "6 am", "7 am", "8 am", "9 am"),
			Is: "wakes at %s", Not: "does not wake at %s", Rel: "that wakes at %s", Either: "wakes either at %s or at %s",
			Short: "wakes at %s", Order: true, Less: "wakes earlier than %s", More: "wakes later than %s",
			LessBy: "wakes %s earlier than %s", MoreBy: "wakes %s later than %s", Unit: "hour", Units: "hours",
			Next: "wakes one hour earlier or later than %s"},
	}},
	{Name: "Bakery", Key: "treat", Groups: [4]group{
		key("treat", "cake", "pie", "bun", "tart", "muffin"),
		{Noun: "topping", Words: same("cream", "jam", "honey", "sugar", "cherries"),
			Is: "has %s on top", Not: "does not have %s on top", Rel: "with %s on top", Either: "has either %s or %s on top",
			Short: "%s"},
		{Noun: "plate", Words: same("red", "blue", "green", "orange", "white"),
			Is: "sits on the %s plate", Not: "does not sit on the %s plate", Rel: "on the %s plate",
			Either: "sits either on the %s plate or on the %s plate", Short: "%s plate"},
		{Noun: "slice count", Words: same("2 slices", "3 slices", "4 slices", "5 slices", "6 slices"),
			Is: "has %s", Not: "does not have %s", Rel: "with %s", Either: "has either %s or %s", Short: "%s",
			Order: true, Less: "has fewer slices than %s", More: "has more slices than %s", LessBy: "has %s fewer than %s",
			MoreBy: "has %s more than %s", Unit: "slice", Units: "slices", Next: "has one slice more than %s, or one fewer"},
	}},
	{Name: "Pond", Key: "bird", Groups: [4]group{
		key("bird", "duck", "swan", "goose", "heron", "gull"),
		{Noun: "nest", Words: words("reeds", "in the reeds", "log", "on a log", "rock", "on a rock",
			"island", "on the island", "bank", "on the bank"),
			Is: "nests %s", Not: "does not nest %s", Rel: "%s", Either: "nests either %s or %s",
			Short: "nest %s"},
		{Noun: "ring", Words: words("red", "a red ring", "blue", "a blue ring", "green", "a green ring",
			"orange", "an orange ring", "white", "a white ring"),
			Is: "wears %s", Not: "does not wear %s", Rel: "with %s", Either: "wears either %s or %s", Short: "%s ring"},
		{Noun: "egg count", Words: same("1 egg", "2 eggs", "3 eggs", "4 eggs", "5 eggs"),
			Is: "lays %s", Not: "does not lay %s", Rel: "that lays %s", Either: "lays either %s or %s", Short: "%s",
			Order: true, Less: "lays fewer eggs than %s", More: "lays more eggs than %s", LessBy: "lays %s fewer than %s",
			MoreBy: "lays %s more than %s", Unit: "egg", Units: "eggs", Next: "lays one egg more than %s, or one fewer"},
	}},
	{Name: "Bus stop", Key: "vehicle", Groups: [4]group{
		key("vehicle", "bus", "tram", "train", "taxi", "van"),
		{Noun: "colour", Words: same("red", "blue", "green", "yellow", "white"),
			Is: "is painted %s", Not: "is not painted %s", Rel: "painted %s", Either: "is painted either %s or %s", Short: "%s"},
		{Noun: "place", Words: words("beach", "the beach", "zoo", "the zoo", "park", "the park",
			"school", "the school", "farm", "the farm"),
			Is: "goes to %s", Not: "does not go to %s", Rel: "going to %s", Either: "goes either to %s or to %s",
			Short: "to the %s"},
		{Noun: "hour", Words: same("1 pm", "2 pm", "3 pm", "4 pm", "5 pm"),
			Is: "leaves at %s", Not: "does not leave at %s", Rel: "that leaves at %s", Either: "leaves either at %s or at %s",
			Short: "leaves at %s", Order: true, Less: "leaves earlier than %s", More: "leaves later than %s",
			LessBy: "leaves %s earlier than %s", MoreBy: "leaves %s later than %s", Unit: "hour", Units: "hours",
			Next: "leaves one hour earlier or later than %s"},
	}},
	{Name: "Zoo", Key: "animal", Groups: [4]group{
		key("animal", "lion", "bear", "zebra", "tiger", "panda"),
		{Noun: "food", Words: same("meat", "fish", "grass", "bamboo", "fruit"),
			Is: "eats %s", Not: "does not eat %s", Rel: "that eats %s", Either: "eats either %s or %s", Short: "%s"},
		{Noun: "toy", Words: words("ball", "a ball", "rope", "a rope", "swing", "a swing", "box", "a box",
			"umbrella", "an umbrella"),
			Is: "plays with %s", Not: "does not play with %s", Rel: "with %s",
			Either: "plays either with %s or with %s", Short: "%s"},
		age,
	}},
}

// counts: the number words of an order's gaps.
var counts = []string{"", "one", "two", "three", "four"}
