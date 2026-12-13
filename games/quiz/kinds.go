package quiz

// The kinds of question, as a table: a new kind is a row here, its facts in source/ (a query and its check in
// stage 1) and its maker in bank/ (stage 2). The order of the rows is the order of the samples and the report.

// The categories of a round, in order. The draw gives each category the same share of a round.
const (
	CatPlaces   = "places"
	CatElements = "elements"
	CatNumbers  = "numbers"
	CatWorks    = "works"
	CatAnimals  = "animals"
	CatSky      = "sky"
)

// Categories lists the categories in their order.
var Categories = []string{CatPlaces, CatElements, CatNumbers, CatWorks, CatAnimals, CatSky}

// Langs are the two languages of the quiz text: the index into Kind.Prompt and the bank's text.
var Langs = []string{"en", "de"}

// Kind is one kind of question.
type Kind struct {
	ID       string
	Category string
	// Prompt per language (Langs): a fixed sentence; the subject stands apart, so it needs no grammar.
	Prompt [2]string
	// Child says which rows of the kind are the children's: the questions' level 1 (For children) draws only rows
	// with the child mark (bank/ follows it). "": the kind has no questions for children.
	Child string
	// Wrong says how the maker draws the three wrong answers (bank/ follows it; the test holds each kind to a
	// maker).
	Wrong string
}

// Kinds is the table of the kinds: the 13 of the first bank, then the 6 of the second pack.
var Kinds = []Kind{
	{ID: "capital", Category: CatPlaces,
		Prompt: [2]string{"Which city is the capital of this country?", "Welche Stadt ist die Hauptstadt dieses Landes?"},
		Child:  "the most known third of the facts but the surprising ones of source/marks.tsv, each a row of its own whose wrong answers are answers of other such rows from another part of the world, the least used first",
		Wrong:  "capitals of other countries on the same continent, nearest in fame; never a capital the country has or had"},
	{ID: "capitalof", Category: CatPlaces,
		Prompt: [2]string{"This city is the capital of which country?", "Von welchem Land ist diese Stadt die Hauptstadt?"},
		Child:  "the most known third of the facts but the surprising ones of source/marks.tsv, each a row of its own whose wrong answers are answers of other such rows from another part of the world, the least used first",
		Wrong:  "other countries on the same continent, nearest in fame; never a country the city is or was the capital of"},
	{ID: "neighbour", Category: CatPlaces,
		Prompt: [2]string{"Which country shares a land border with this country?", "Welches Land grenzt an dieses Land?"},
		Child:  "the most known third of the facts but the surprising ones of source/marks.tsv, each a row of its own whose wrong answers are answers of other such rows: one of the same continent that borders neither country, two from another part of the world, the least used first",
		Wrong:  "countries on the same continent, nearest in fame to the right one; never a neighbour in either source"},
	{ID: "continent", Category: CatPlaces,
		Prompt: [2]string{"On which continent does this country lie?", "Auf welchem Kontinent liegt dieses Land?"},
		Child:  "every fact but the surprising ones of source/marks.tsv, the same rows as Middle and Hard",
		Wrong:  "the two continents nearest to the right one, and one of the three others"},
	{ID: "elname", Category: CatElements,
		Prompt: [2]string{"Which element has this symbol?", "Welches Element hat dieses Zeichen?"},
		Child:  "the everyday elements of source/marks.tsv, each a row of its own whose wrong answers are everyday elements too",
		Wrong:  "elements whose name starts with the symbol's first letter, then the nearest atomic numbers"},
	{ID: "elnumber", Category: CatElements,
		Prompt: [2]string{"Which element has this atomic number?", "Welches Element hat diese Ordnungszahl?"},
		Wrong:  "the elements of the three nearest atomic numbers"},
	{ID: "elsymbol", Category: CatElements,
		Prompt: [2]string{"Which symbol stands for this element?", "Welches Zeichen steht für dieses Element?"},
		Child:  "the everyday elements of source/marks.tsv, each a row of its own whose wrong answers are everyday elements too",
		Wrong:  "symbols that start with the same letter, then those of the nearest atomic numbers"},
	{ID: "sum", Category: CatNumbers,
		Prompt: [2]string{"How much is this?", "Wie viel ist das?"},
		Child:  "the rows of bank level 1",
		Wrong:  "one off, ten off, or one factor off by one"},
	{ID: "numeral", Category: CatNumbers,
		Prompt: [2]string{"Which number is this?", "Welche Zahl ist das?"},
		Child:  "the rows of bank level 1",
		Wrong:  "the numeral read with two neighbouring signs swapped, or one step of a sign off"},
	{ID: "fraction", Category: CatNumbers,
		Prompt: [2]string{"Which fraction is the largest?", "Welcher Bruch ist der größte?"},
		Child:  "the rows of bank level 1",
		Wrong:  "smaller fractions of the level, near the largest"},
	{ID: "prime", Category: CatNumbers,
		Prompt: [2]string{"Which number is a prime?", "Welche Zahl ist eine Primzahl?"},
		Wrong:  "numbers near the prime that are not primes"},
	{ID: "row", Category: CatNumbers,
		Prompt: [2]string{"Which number comes next?", "Welche Zahl kommt als Nächstes?"},
		Child:  "the rows of bank level 1",
		Wrong:  "the next number by a wrong rule, or the right one a little off; never one a rule that fits gives"},
	{ID: "author", Category: CatWorks,
		Prompt: [2]string{"Who wrote this work?", "Wer hat dieses Werk geschrieben?"},
		Wrong:  "authors of the same form of work, of the same language while at least three remain, nearest in death year"},
	{ID: "painter", Category: CatWorks,
		Prompt: [2]string{"Who painted this picture?", "Wer hat dieses Bild gemalt?"},
		Wrong:  "three drawn by a hash from the 12 painters nearest in fame born within 60 years of the right one; never a person the painting's item names; a painter by the German description; a painter right in two rows or more shows wrong in one"},
	{ID: "animal", Category: CatAnimals,
		Prompt: [2]string{"Which group does this animal belong to?", "Zu welcher Gruppe gehört dieses Tier?"},
		Child:  "the animals of the desk's children's list (source/marks.tsv, child), drawn by that mark; Mammal and Bird always among the choices",
		Wrong:  "three other groups drawn by a hash; for an animal often put in another group, that group is one of them; on a game level, a group right in fewer than 5 rows is none but that one, and a group shows wrong at most 10 times as often as it is right"},
	{ID: "planet", Category: CatSky,
		Prompt: [2]string{"Which planet has this place, counted from the Sun?", "Welcher Planet hat diesen Platz, von der Sonne aus gezählt?"},
		Child:  "every planet, the same rows as Middle and Hard",
		Wrong:  "the planets of the nearest places"},
	{ID: "planetplace", Category: CatSky,
		Prompt: [2]string{"Which place, counted from the Sun, has this planet?", "Welchen Platz hat dieser Planet, von der Sonne aus gezählt?"},
		Child:  "every planet, the same rows as Middle and Hard",
		Wrong:  "the nearest places"},
	{ID: "moon", Category: CatSky,
		Prompt: [2]string{"Which planet does this moon orbit?", "Um welchen Planeten kreist dieser Mond?"},
		Wrong:  "three drawn by a hash from the planets with a kept moon on the same level"},
	{ID: "star", Category: CatSky,
		Prompt: [2]string{"Which constellation is this star in?", "In welchem Sternbild steht dieser Stern?"},
		Wrong:  "three drawn by a hash from the constellations of the same half of the sky that are right in a kept row, filled up to 12 with the best known"},
}

// KindOf returns the row of a kind id.
func KindOf(id string) (Kind, bool) {
	for _, k := range Kinds {
		if k.ID == id {
			return k, true
		}
	}
	return Kind{}, false
}
