# Quiz facts, stage 1

Stage 1 makes the folder `games/quiz/source/` (the snapshot). Stage 2 (`games/quiz/bank/`, run by
`tools/quiz-bank.sh`) makes the bank from it and needs no network. No build and no test fetches: a person
runs stage 1 by hand when the facts should be fetched again (its offline test: the end of this file).

## Run it again

```
python3 -I fetch.py RAW          # the network; RAW is a folder outside the repository
python3 -I make.py RAW .. ../../../../../bin/games-paper-export
../../../../tools/quiz-bank.sh write
```

Run both from this folder. `make.py` needs the repository root's export check: it reads the words that
check refuses and drops every fact that holds one, without writing the word down. Then read `review.txt`
and the diff of `verdicts.tsv` before the new bank ships.

A run that stops (a service asks to slow down, an answer breaks off) can go on: start it again with the
same RAW folder; what is already there is not asked again.

## What it asks whom

All requests are anonymous: the client name `curl-research` and the query, nothing else. One request at a
time, 8 seconds apart; the first request that is refused or asked to wait stops the run.

- The public Wikidata query service (`https://query.wikidata.org/sparql`): the UN members, the member
  countries with their capitals, borders and continents, the chemical elements, the literary works with
  30 or more sitelinks and their authors, forms and languages; the second pack: taxa with 60 or more
  sitelinks and the classes and orders above them, the organisms known by a common name with 60 or more
  sitelinks (the dog: an item of its own, linked to its taxa by "taxon known by this common name", else by
  "parent taxon") and the taxa that share a scientific name with a taxon whose chain names no kingdom, the planets with their distance from the Sun, their
  moons, the stars with a catalogue code, the constellations with their short forms, paintings with their
  makers, the paintings whose genre is nude or that depict one, and the painters who may be wrong answers
  with their German descriptions and the classes of the works they wrote. The texts are in
  `queries.py`; the texts sent are kept in `../queries/`.
- GeoNames, `countryInfo.txt`: capital, continent and neighbours of each country (a check only).
- PubChem, the periodic table as CSV: number and symbol of each element (a check only).
- Gutenberg, the catalogue as CSV: the authors of old works (a check only).
- GBIF's species match, one request per taxon asked (species and subspecies: at most 80 per group, the
  most sitelinks first; beyond that cap a genus or family with a common name in both languages and each
  animal of the desk's children's list): its class, order and family (a check only; an exact, accepted
  match counts, of the rank asked). An organism known by a common name has each of its taxa asked and takes
  the first that GBIF accepts: the dog is Canis lupus familiaris, as GBIF holds Canis familiaris a synonym.
- JPL's page of the moons' discoveries: the planet of each moon (a check only).
- The Bright Star Catalogue (`bsc5.dat.gz`): the constellation of each star by its HD or HR number, and
  the declinations that put a constellation in the northern or southern half of the sky (a check only).
- The Art Institute of Chicago, the Metropolitan Museum and the Cleveland Museum of Art, one request per
  painting that carries the museum's number; the National Gallery of Art's open data, three tables
  (`objects.csv`, `objects_constituents.csv`, `constituents.csv`): the painter (a check only; only the
  rows of the role "artist" count, and a name with a qualifier, "follower of", "workshop of", is no
  painter's own work).

A source asked per item that refuses or asks to wait stops (its `.stopped` file says why; a later run does
not ask it again until the file is gone).

The composer kind is out: its check source refused after 6 answers in the first snapshot, and a fetch into a
fresh folder must not ask it again (the history keeps its fetch, queries and maker code).

`../SOURCES` holds each answer's date, size and sha256 (for a source asked per item: the number of
answers, the dates of the first and the last, and the sha256 of the file of all answers, sorted), and the credit of GeoNames (CC BY 4.0) for what of
its file the folder holds. The raw answers and the check files stay out of the repository.

## What it writes

- One reduced TSV per kind of fact, with only the columns stage 2 reads: `countries.tsv`, `capitals.tsv`,
  `borders.tsv`, `continents.tsv`, `elements.tsv`, `works.tsv`, `authors.tsv`, `work-props.tsv`,
  `animals.tsv` (with the group an animal is often taken for), `planets.tsv`, `moons.tsv`, `stars.tsv`,
  `constellations.tsv` (the half of the sky), `paintings.tsv`, `people.tsv` (the painters
  who may be a choice, with their year of birth), and `items.tsv` (sitelinks and labels of every
  item named in the folder; an animal's English name in one form, the first letter a capital and the other
  words small but the place and people words of `NAME_WORDS` in `make.py`: "Nile crocodile").
- `verdicts.tsv`: per fact `kept` or the rule that dropped it, and the ids that may never be a wrong
  answer for it (every value of every statement of the subject, any rank, and the check source's).
- `marks.tsv`: per fact a mark for stage 2 with its reason: `child`, an everyday element (the only
  elements of the children's questions, from the desk's `child` lines); `surprising`, a fact that is never
  a question for children, only for Middle and Hard (the kept borders between continents, the animals
  GBIF puts in a family or order that is often taken for another group, and the desk's `surprising`
  lines).
- `review.txt`: what each rule cost and what a person must read.

People write `../accepted.tsv` (a near miss that is the same fact), `../labels.tsv` (a shorter or plainer
label; it wins over the snapshot) and `desk.tsv` (a fact the desk keeps out, surprising facts, an item
that is never a choice of a fact (`never`, the id `fact/item`: it joins the fact's never list), a person who
is a painter in spite of the German description (`painter`, the id the person; review.txt names him), a person
kept out of every painting's wrong answers (`nowrong`, the id the person: a painter of a tradition no painting of
the bank shows, struck out at a glance; review.txt names him), and the
everyday elements and the children's animals, at most 8 of them classics of the kind "the dolphin is a
mammal"). Each line gives its reason. The children's questions about animals ask exactly the animals of the
desk's `child` lines. A genus or family is kept only with a German name of one animal in `labels.tsv`:
its German label often names the group ("Pinguine"). The desk's `r8` and `r9` come before the sources' rules;
`make.py` stops at a desk line that does nothing: an `r8` or `r9` no fact takes (a mistyped item, a border
id that is not smaller first), a `surprising` line on a fact of another kind, a `never` item that is no
choice of its fact or that the sources keep out already, a `child` line that is no kept element or animal,
a `child` and a `surprising` line on one animal, a `painter` line on a person not in the people query, on one
the rule keeps already (a painter by the description or the painter of a kept painting) or on one another rule
drops, a `nowrong` line on a person not in the people query or one who is no wrong answer of any painting anyway;
it stops too at a `nowrong` line on a kept painting's painter or on a person a `painter` line keeps in, and at a
line twice. An `r9` line takes a border, a star
(`star:STAR:CONSTELLATION`) or an animal (`animal:TAXON:GROUP`).

## The rules

r0 not a current member; r1 no statement (for works: also no form); r3 only ended or deprecated
statements; r4 a statement is disputed; r5 several current values; r6 a label missing in English or
German, also after the "mul" label; r7 the second source differs or does not know the fact; r8 touchy for
a child (the desk's list, a religious text, a title that names a killing, a painting whose genre is nude or that depicts
one); r9 outside the kind (not one of
the six continents, a placeholder element, a work compiled or without a known author, a border only at a
far part of a country, a taxon above the species without a common name in both languages, a moon or star without a name of its own, a generic
title, an anthem); r10 an author who died in 1926 or later, or without a death date; r11 the subject
gives the answer away (also a group word in an animal's name, a painter's surname in a title); r12 a word
the export check refuses; r13 a painter who died after 1955, or without a death date; r14 a
name or title that is not one thing's (another animal's of another group, another star's, another work's
title); r15 beyond the most known (the animals asked of GBIF per group,
the 40 moons kept, a star of fewer than 26 sitelinks, a fifth star of one cluster (stars of a constellation
within 2 degrees of each other in the star catalogue: the 4 most known stay), a painting beyond the 3 most
known of its painter (by sitelinks, a tie by the smaller id; counted before the fame bar), a painting under the
fame bar: 20 sitelinks, else 15, 12 or 10, the first step at which 40 paintings pass; a painter of fewer than 5
paintings, or with more literary works than paintings (a manuscript, codex or edition does not count), or whose
German description names no painter or artist before its first comma ("Maler", "Malerin", "Künstler",
"Künstlerin", also as the end of a word such as "Hofmaler", ending a word: "Malerei" does not count), is no wrong
answer; the painter of a kept painting is a choice there all the same, and so is a person the desk's
`painter` line names; a person the desk's `nowrong` line names is a wrong answer of no painting). The planets have two readers: the fixed order and the order by distance; when they
disagree, `make.py` stops and writes nothing.

`test_make.py` runs `make.py` offline over a tiny snapshot it writes itself (one fact that each of r3 to r12
drops, one kept; for each kind of the second pack a fact each of its rules drops and one kept, and a run
where the two readers of the planets disagree), with a stand-in export check that refuses one made-up word. `tools/quiz-bank.sh check`
runs it.
