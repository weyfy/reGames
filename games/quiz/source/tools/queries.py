"""The queries of stage 1 (README.md) and the few steps fetch.py and make.py share. {VALUES} stands for a list of
items an earlier answer named."""
import re
from collections import defaultdict

# Every statement "member of" the United Nations (Q1065): rank, start, end; the item's ISO code, its English
# label, and whether it is typed sovereign state (Q3624078).
MEMBERS = '''# Every UN membership statement: rank, start, end; the ISO code, the English label, sovereign or not.
SELECT ?c ?cEn ?iso ?rank ?start ?end ?sov WHERE {
  ?c p:P463 ?st . ?st ps:P463 wd:Q1065 ; wikibase:rank ?rank .
  OPTIONAL { ?st pq:P580 ?start }
  OPTIONAL { ?st pq:P582 ?end }
  OPTIONAL { ?c wdt:P297 ?iso }
  OPTIONAL { ?c rdfs:label ?cEn FILTER(lang(?cEn) = "en") }
  BIND(EXISTS { ?c wdt:P31 wd:Q3624078 } AS ?sov)
}
'''

# A member item without an ISO code (the kingdom that holds Denmark's membership): its parts that have one, and
# the capitals of both, so the part that is the member's main land can be found (the same capital).
MEMBER_PARTS = '''# Parts with an ISO code of each current UN member item that has none, with the capitals of both.
SELECT ?c ?x ?iso ?how ?capC ?capX WHERE {
  ?c p:P463 ?st . ?st ps:P463 wd:Q1065 .
  FILTER NOT EXISTS { ?st pq:P582 ?end }
  FILTER NOT EXISTS { ?c wdt:P297 ?ciso }
  { ?x wdt:P361 ?c . BIND("P361" AS ?how) } UNION { ?c wdt:P527 ?x . BIND("P527" AS ?how) }
  UNION { ?c wdt:P150 ?x . BIND("P150" AS ?how) }
  ?x wdt:P297 ?iso .
  OPTIONAL { ?c wdt:P36 ?capC }
  OPTIONAL { ?x wdt:P36 ?capX }
}
'''

# The member countries: ISO code, labels, sitelinks, and every capital statement with its rank and qualifiers.
COUNTRIES = '''# The member countries: ISO code, labels (en, de, mul), sitelinks, every capital statement with rank and qualifiers.
SELECT ?c ?iso ?cEn ?cDe ?cMul ?csl ?cap ?capEn ?capDe ?capMul ?capsl ?rank ?end ?disp WHERE {
  VALUES ?c { {VALUES} }
  ?c wikibase:sitelinks ?csl .
  OPTIONAL { ?c wdt:P297 ?iso }
  OPTIONAL { ?c rdfs:label ?cEn FILTER(lang(?cEn) = "en") }
  OPTIONAL { ?c rdfs:label ?cDe FILTER(lang(?cDe) = "de") }
  OPTIONAL { ?c rdfs:label ?cMul FILTER(lang(?cMul) = "mul") }
  OPTIONAL {
    ?c p:P36 ?st . ?st ps:P36 ?cap ; wikibase:rank ?rank .
    OPTIONAL { ?st pq:P582 ?end }
    OPTIONAL { ?st pq:P1310 ?disp }
    ?cap wikibase:sitelinks ?capsl .
    OPTIONAL { ?cap rdfs:label ?capEn FILTER(lang(?capEn) = "en") }
    OPTIONAL { ?cap rdfs:label ?capDe FILTER(lang(?capDe) = "de") }
    OPTIONAL { ?cap rdfs:label ?capMul FILTER(lang(?capMul) = "mul") }
  }
}
'''

# Other English names of the capitals: the check source writes some of them another way (Astana, Nuku'alofa).
CAPITAL_NAMES = '''# The English other names (aliases) of every capital named in the countries answer.
SELECT ?x ?alt WHERE {
  VALUES ?x { {VALUES} }
  ?x skos:altLabel ?alt FILTER(lang(?alt) = "en")
}
'''

# Every "shares border with" statement of a member country, any rank, with its qualifiers.
BORDERS = '''# Every "shares border with" statement of the member countries, any rank, with end, dispute and the part it applies to.
SELECT ?a ?b ?rank ?end ?disp ?part WHERE {
  VALUES ?a { {VALUES} }
  ?a p:P47 ?st . ?st ps:P47 ?b ; wikibase:rank ?rank .
  OPTIONAL { ?st pq:P582 ?end }
  OPTIONAL { ?st pq:P1310 ?disp }
  OPTIONAL { ?st pq:P518 ?part }
}
'''

# Every continent statement of a member country, with the continent's labels and sitelinks.
CONTINENTS = '''# Every continent statement of the member countries, any rank, with the continent's labels and sitelinks.
SELECT ?c ?k ?kEn ?kDe ?kMul ?ksl ?rank ?end WHERE {
  VALUES ?c { {VALUES} }
  ?c p:P30 ?st . ?st ps:P30 ?k ; wikibase:rank ?rank .
  OPTIONAL { ?st pq:P582 ?end }
  OPTIONAL { ?k wikibase:sitelinks ?ksl }
  OPTIONAL { ?k rdfs:label ?kEn FILTER(lang(?kEn) = "en") }
  OPTIONAL { ?k rdfs:label ?kDe FILTER(lang(?kDe) = "de") }
  OPTIONAL { ?k rdfs:label ?kMul FILTER(lang(?kMul) = "mul") }
}
'''

ELEMENTS = '''# Chemical elements: every symbol and atomic number statement with its rank; labels (en, de, mul) and sitelinks.
SELECT ?e ?eEn ?eDe ?eMul ?sl ?sym ?symRank ?num ?numRank WHERE {
  ?e wdt:P31 wd:Q11344 ; wikibase:sitelinks ?sl .
  OPTIONAL { ?e p:P246 ?s1 . ?s1 ps:P246 ?sym ; wikibase:rank ?symRank . }
  OPTIONAL { ?e p:P1086 ?s2 . ?s2 ps:P1086 ?num ; wikibase:rank ?numRank . }
  OPTIONAL { ?e rdfs:label ?eEn FILTER(lang(?eEn) = "en") }
  OPTIONAL { ?e rdfs:label ?eDe FILTER(lang(?eDe) = "de") }
  OPTIONAL { ?e rdfs:label ?eMul FILTER(lang(?eMul) = "mul") }
}
'''

# Literary works (Q7725634) with 30 sitelinks or more and an author statement. A query that starts from the type
# ran into the time limit twice (the answer stopped after 60 seconds); this one starts from the sitelinks, which
# the service can look up by range, and checks the type of the few hundred thousand items found.
WORKS = '''# Literary works with 30 or more sitelinks that have an author statement.
SELECT ?w ?wsl WHERE {
  hint:Query hint:optimizer "None" .
  ?w wikibase:sitelinks ?wsl . hint:Prior hint:rangeSafe true .
  FILTER(?wsl >= 30)
  ?w wdt:P31 wd:Q7725634 .
  FILTER EXISTS { ?w p:P50 ?st }
}
'''

# Per work: every author statement with its rank, the author's sitelinks and death date, and the Gutenberg ids.
WORK_AUTHORS = '''# Every author statement of a batch of works, any rank, the author's sitelinks and death date, the Gutenberg ids.
SELECT ?w ?a ?asl ?rank ?death ?pg WHERE {
  VALUES ?w { {VALUES} }
  ?w p:P50 ?st . ?st ps:P50 ?a ; wikibase:rank ?rank .
  OPTIONAL { ?a wikibase:sitelinks ?asl }
  OPTIONAL { ?a wdt:P570 ?death }
  OPTIONAL { ?w wdt:P2034 ?pg }
}
'''

# Per work: its form (P7937), its language (P407), what it is (P31), and the role of an author statement (P3831),
# each with the value's English label (to find a work that was compiled).
WORK_FACTS = '''# Form, language of work, type, and the role on an author statement, of a batch of works, with English labels.
SELECT ?w ?p ?v ?vEn WHERE {
  VALUES ?w { {VALUES} }
  { ?w wdt:P7937 ?v . BIND("form" AS ?p) } UNION { ?w wdt:P407 ?v . BIND("lang" AS ?p) }
  UNION { ?w wdt:P31 ?v . BIND("type" AS ?p) } UNION { ?w p:P50 ?st . ?st pq:P3831 ?v . BIND("role" AS ?p) }
  OPTIONAL { ?v rdfs:label ?vEn FILTER(lang(?vEn) = "en") }
}
'''

LABELS = '''# Labels (en, de, mul) and sitelinks of a batch of works and authors.
SELECT ?x ?sl ?en ?de ?mul WHERE {
  VALUES ?x { {VALUES} }
  OPTIONAL { ?x wikibase:sitelinks ?sl }
  OPTIONAL { ?x rdfs:label ?en FILTER(lang(?en) = "en") }
  OPTIONAL { ?x rdfs:label ?de FILTER(lang(?de) = "de") }
  OPTIONAL { ?x rdfs:label ?mul FILTER(lang(?mul) = "mul") }
}
'''


# The second pack. Each query starts from the sitelinks, the way WORKS does, where a type alone names too many items.

# Taxa (Q16521) with 60 sitelinks or more: the candidates of the animal kind.
TAXA = """# Taxa with 60 or more sitelinks.
SELECT ?t ?sl WHERE {
  hint:Query hint:optimizer "None" .
  ?t wikibase:sitelinks ?sl . hint:Prior hint:rangeSafe true .
  FILTER(?sl >= 60)
  ?t wdt:P31 wd:Q16521 .
}
"""

# Organisms known by a common name (Q55983715) with 60 sitelinks or more, and the taxa each is linked to: the dog,
# the cat, cattle and sheep are not typed taxa. The link is "taxon known by this common name" (P13176, "known"),
# else the parent taxon (P171, "parent": the pig, the zebra); not "homonymous taxon" (P13177), a name clash.
COMMON = """# Organisms known by a common name, 60 sitelinks or more, and the taxa they are linked to.
SELECT ?c ?sl ?how ?t WHERE {
  hint:Query hint:optimizer "None" .
  ?c wikibase:sitelinks ?sl . hint:Prior hint:rangeSafe true .
  FILTER(?sl >= 60)
  ?c wdt:P31 wd:Q55983715 .
  OPTIONAL { VALUES (?prop ?how) { (wdt:P13176 "known") (wdt:P171 "parent") } ?c ?prop ?t . ?t wdt:P31 wd:Q16521 }
}
"""

# The taxa with given scientific names: for a taxon whose chain of parent taxa names no kingdom (taxa_table).
TAXON_NAMES = """# The taxa with these scientific names.
SELECT ?name ?p WHERE {
  VALUES ?name { {VALUES} }
  ?p wdt:P225 ?name ; wdt:P31 wd:Q16521 .
}
"""

# Per taxon: the scientific names, its rank and labels (en, de, mul).
TAXON_FACTS = """# Scientific name, rank, labels (en, de, mul) of a batch of taxa.
SELECT ?t ?name ?rank ?en ?de ?mul WHERE {
  VALUES ?t { {VALUES} }
  OPTIONAL { ?t wdt:P225 ?name }
  OPTIONAL { ?t wdt:P105 ?rank }
  OPTIONAL { ?t rdfs:label ?en FILTER(lang(?en) = "en") }
  OPTIONAL { ?t rdfs:label ?de FILTER(lang(?de) = "de") }
  OPTIONAL { ?t rdfs:label ?mul FILTER(lang(?mul) = "mul") }
}
"""

# Per taxon: every taxon above it (best-rank parent statements, followed upwards) whose rank is kingdom (Q36732),
# class (Q37517) or order (Q36602), with its scientific name: an animal is a taxon with Animalia (Q729) above it,
# and its class and order are what the class-to-group table reads.
TAXON_ABOVE = """# The kingdoms, classes and orders above a batch of taxa, with their scientific names.
SELECT ?t ?a ?ar ?aname WHERE {
  VALUES ?t { {VALUES} }
  ?t wdt:P171+ ?a . hint:Prior hint:gearing "forward" .
  ?a wdt:P105 ?ar . FILTER(?ar IN (wd:Q36732, wd:Q37517, wd:Q36602))
  OPTIONAL { ?a wdt:P225 ?aname }
}
"""

# The planets: anything typed a planet (or a subclass of it) whose parent body is the Sun (Q525), with its types
# (English labels: a hypothetical planet is no planet) and every semi-major axis statement normalized to metres:
# the second reader of the planets' order.
PLANETS = """# Planets of the Sun: types, labels (en, de, mul), sitelinks, semi-major axis in metres (normalized).
SELECT ?p ?type ?typeEn ?en ?de ?mul ?sl ?axis WHERE {
  ?p wdt:P31/wdt:P279* wd:Q634 ; wdt:P397 wd:Q525 .
  OPTIONAL { ?p wdt:P31 ?type . OPTIONAL { ?type rdfs:label ?typeEn FILTER(lang(?typeEn) = "en") } }
  OPTIONAL { ?p wikibase:sitelinks ?sl }
  OPTIONAL { ?p p:P2233/psn:P2233/wikibase:quantityAmount ?axis }
  OPTIONAL { ?p rdfs:label ?en FILTER(lang(?en) = "en") }
  OPTIONAL { ?p rdfs:label ?de FILTER(lang(?de) = "de") }
  OPTIONAL { ?p rdfs:label ?mul FILTER(lang(?mul) = "mul") }
}
"""

# Every item whose parent body (P397, any rank) is one of a list of planets: the moons, with type, sitelinks and
# labels.
MOONS = """# Items whose parent body is one of the planets, any rank: types, sitelinks, labels (en, de, mul).
SELECT ?m ?p ?rank ?end ?type ?sl ?en ?de ?mul WHERE {
  VALUES ?p { {VALUES} }
  ?m p:P397 ?st . ?st ps:P397 ?p ; wikibase:rank ?rank .
  OPTIONAL { ?st pq:P582 ?end }
  OPTIONAL { ?m wdt:P31 ?type }
  OPTIONAL { ?m wikibase:sitelinks ?sl }
  OPTIONAL { ?m rdfs:label ?en FILTER(lang(?en) = "en") }
  OPTIONAL { ?m rdfs:label ?de FILTER(lang(?de) = "de") }
  OPTIONAL { ?m rdfs:label ?mul FILTER(lang(?mul) = "mul") }
}
"""

# The candidates of the star kind come from two queries, joined: items with a Bright Star Catalogue code and 10
# sitelinks or more, and items with a Henry Draper Catalogue (Q111130) code and 20 sitelinks or more (Sirius has
# no Bright Star code in Wikidata, only an HD one). A query over every HD code, or over every constellation
# statement, runs past the service's time limit. Galaxies, clusters and nebulae go out later by their type.
STARS = """# Items with a Bright Star Catalogue code and 10 or more sitelinks.
SELECT ?s ?sl ?code WHERE {
  VALUES ?catname { "Bright Star Catalogue"@en "Yale Bright Star Catalogue"@en }
  ?ci rdfs:label ?catname .
  ?cs pq:P972 ?ci ; ps:P528 ?code .
  ?s p:P528 ?cs ; wikibase:sitelinks ?sl .
  FILTER(?sl >= 10)
}
"""

STARS_FAMOUS = """# Items with a Henry Draper Catalogue code and 20 or more sitelinks.
SELECT ?s ?sl WHERE {
  hint:Query hint:optimizer "None" .
  ?s wikibase:sitelinks ?sl . hint:Prior hint:rangeSafe true .
  FILTER(?sl >= 20)
  ?s p:P528 ?cs .
  ?cs pq:P972 wd:Q111130 .
}
"""

# Per star: every constellation statement with its rank, the catalogue codes of the Henry Draper and the Bright
# Star catalogue with the catalogue's English label, and its types.
STAR_FACTS = """# Constellation statements (any rank), HD and HR codes, types of a batch of stars.
SELECT ?s ?c ?rank ?cat ?code ?type WHERE {
  VALUES ?s { {VALUES} }
  { ?s p:P59 ?st . ?st ps:P59 ?c ; wikibase:rank ?rank . }
  UNION { ?s p:P528 ?cs . ?cs ps:P528 ?code ; pq:P972 ?ci . ?ci rdfs:label ?cat .
          FILTER(?cat IN ("Henry Draper Catalogue"@en, "Bright Star Catalogue"@en, "Yale Bright Star Catalogue"@en)) }
  UNION { ?s wdt:P31 ?type }
}
"""

# The constellations (Q8928, or a subclass, by a statement of any rank: Aries and Cancer were missing from the
# best-rank direct answer of 2026-12-12): labels, sitelinks and every short text value of three letters
# (plain or in a language), with its property: the IAU's short forms, which the star catalogue writes.
CONSTELLATIONS = """# Constellations: labels (en, de, mul), sitelinks, every three-letter text value with its property.
SELECT DISTINCT ?c ?sl ?en ?de ?mul ?prop ?short WHERE {
  ?c p:P31/ps:P31/wdt:P279* wd:Q8928 .
  OPTIONAL { ?c wikibase:sitelinks ?sl }
  OPTIONAL { ?c rdfs:label ?en FILTER(lang(?en) = "en") }
  OPTIONAL { ?c rdfs:label ?de FILTER(lang(?de) = "de") }
  OPTIONAL { ?c rdfs:label ?mul FILTER(lang(?mul) = "mul") }
  OPTIONAL { ?c ?prop ?short . FILTER(isLiteral(?short) && STRLEN(STR(?short)) = 3
                                      && STRSTARTS(STR(?prop), "http://www.wikidata.org/prop/direct/")) }
}
"""

# Per type item: whether it is a subclass (P279, followed upwards) of a class: a star, a star system, a binary,
# double or multiple star (by the class's English label: their items are many and named alike), or a natural
# satellite (Q2537).
TYPE_UP = """# Whether each of a batch of types is a star (or a star system, a binary or multiple star: seen from the Earth
# one star) or a natural satellite by its subclass statements.
SELECT ?type ?star ?moon WHERE {
  VALUES ?type { {VALUES} }
  BIND(EXISTS { VALUES ?ul { "star"@en "star system"@en "binary star"@en "multiple star"@en "double star"@en }
                ?u rdfs:label ?ul . ?type wdt:P279* ?u . } AS ?star)
  BIND(EXISTS { ?type wdt:P279* wd:Q2537 } AS ?moon)
}
"""

# The museums whose open data checks a painting's maker (all CC0): the Wikidata property of each one's object
# id. Cleveland's is asked of Wikidata (MUSEUM_PROPS), not typed (fix round 1 of the second pack).
MUSEUMS = [('aic', 'P4610'), ('met', 'P3634'), ('nga', 'P4683')]
MUSEUM_PROPS = """# External-id properties whose English label names the Cleveland Museum of Art, with their descriptions.
SELECT ?p ?l ?d WHERE {
  ?p a wikibase:Property ; wikibase:propertyType wikibase:ExternalId ; rdfs:label ?l .
  FILTER(lang(?l) = "en" && CONTAINS(LCASE(?l), "cleveland museum of art"))
  OPTIONAL { ?p schema:description ?d . FILTER(lang(?d) = "en") }
}
"""


def cleveland_prop(rows):
    """The property of MUSEUM_PROPS' answer whose label or description says it holds an artwork's id; None when
    not exactly one does."""
    ps = sorted({qid(x['p']['value']) for x in rows
                 if re.search(r'(?i)\b(artworks?|works?|objects?)\b',
                              x['l']['value'] + ' ' + x.get('d', {}).get('value', ''))})
    return ps[0] if len(ps) == 1 else None


# Paintings (Q3305213) with PAINT_SL_FLOOR sitelinks or more that hold one museum's object id ({PROP}); make.py
# lowers its fame bar in steps down to this floor. The query starts from the museum's ids, far fewer than the
# items with 10 sitelinks.
PAINT_SL_FLOOR = 10
PAINTINGS_AT = """# Paintings with 10 or more sitelinks that hold the object id {PROP} of a museum.
SELECT ?w ?wsl ?id WHERE {
  hint:Query hint:optimizer "None" .
  ?w wdt:{PROP} ?id .
  ?w wdt:P31 wd:Q3305213 ; wikibase:sitelinks ?wsl .
  FILTER(?wsl >= 10)
}
"""

# Per painting: every creator (P170) statement with its rank, the person's sitelinks, birth and death.
MAKERS = """# Creator statements (any rank) of a batch of paintings: the person's sitelinks, birth, death.
SELECT ?w ?p ?a ?rank ?asl ?birth ?death WHERE {
  VALUES ?w { {VALUES} }
  ?w p:P170 ?st . ?st ps:P170 ?a ; wikibase:rank ?rank . BIND("P170" AS ?p)
  OPTIONAL { ?a wikibase:sitelinks ?asl }
  OPTIONAL { ?a wdt:P569 ?birth }
  OPTIONAL { ?a wdt:P570 ?death }
}
"""

# Per work: every person (Q5) any of its statements names, by property: a wrong answer is never one of them.
NAMED = """# Every human that a statement of a batch of works names, with the property.
SELECT ?w ?prop ?h WHERE {
  VALUES ?w { {VALUES} }
  ?w ?prop ?h . ?h wdt:P31 wd:Q5 .
  FILTER(STRSTARTS(STR(?prop), "http://www.wikidata.org/prop/direct/"))
}
"""

# Per work: its types (P31) and its form or genre (P136), with English labels.
WORK_TYPES = """# Types and genres of a batch of works, with English labels.
SELECT ?w ?p ?v ?vEn WHERE {
  VALUES ?w { {VALUES} }
  { ?w wdt:P31 ?v . BIND("type" AS ?p) } UNION { ?w wdt:P136 ?v . BIND("genre" AS ?p) }
  OPTIONAL { ?v rdfs:label ?vEn FILTER(lang(?vEn) = "en") }
}
"""

# The people who may be wrong answers: painters (Q1028181) with 40 sitelinks or more, with birth and death.
PEOPLE = """# Painters with 40 or more sitelinks: occupation, birth, death.
SELECT ?a ?asl ?occ ?birth ?death WHERE {
  hint:Query hint:optimizer "None" .
  ?a wikibase:sitelinks ?asl . hint:Prior hint:rangeSafe true .
  FILTER(?asl >= 40)
  ?a wdt:P106 ?occ . FILTER(?occ = wd:Q1028181)
  OPTIONAL { ?a wdt:P569 ?birth }
  OPTIONAL { ?a wdt:P570 ?death }
}
"""

# How many paintings name each of a batch of people as their creator: a wrong answer for a painting must be a
# painter by works, not a poet, a samurai or a queen whose items also say "painter" (the trial of 2026-12-13).
PAINTER_WORKS = """# For a batch of people: the number of items that are a painting (Q3305213) with them as creator (P170).
SELECT ?a (COUNT(DISTINCT ?w) AS ?n) WHERE {
  VALUES ?a { {VALUES} }
  ?w wdt:P170 ?a .
  ?w wdt:P31 wd:Q3305213 .
} GROUP BY ?a
"""
PAINTER_WORKS_MIN = 5

# How many written works name each of a batch of people as author (P50): a painter with more written works than
# paintings is better known for other work (a writer on art, a playwright) and is no wrong answer (fix round 1).
# Only literary works (Q7725634 or a subclass) count, without manuscripts (Q87167), codices (Q213924) and versions,
# editions or translations (Q3331189): a painter's notebooks do not make him a writer (fix round 3; Leonardo had 49
# items with P50, 28 of them manuscripts). Two questions, so that neither walks the classes of every work (one
# query that did ran into the service's limit, HTTP 500): each work of the people with its classes (P31), then which
# of the four classes above each of those classes is (make.py counts).
AUTHOR_WORK_TYPES = """# For a batch of people: each work with them as author (P50), with its classes.
SELECT ?a ?w ?t WHERE {
  VALUES ?a { {VALUES} }
  ?w wdt:P50 ?a ; wdt:P31 ?t .
}
"""
LITERARY, NOT_LITERARY = 'Q7725634', ('Q87167', 'Q213924', 'Q3331189')
WORK_CLASSES = """# For a batch of classes: which of literary work, manuscript, codex and version or edition each is or falls under.
SELECT ?t ?c WHERE {
  VALUES ?t { {VALUES} }
  VALUES ?c { wd:Q7725634 wd:Q87167 wd:Q213924 wd:Q3331189 }
  ?t wdt:P279* ?c .
}
"""


def literary_counts(work_rows, class_rows):
    """Per person, the number of works with a class that is a literary work and none that is a manuscript, a codex
    or a version or edition (AUTHOR_WORK_TYPES and WORK_CLASSES answers)."""
    above = {}
    for x in class_rows:
        above.setdefault(qid(x['t']['value']), set()).add(qid(x['c']['value']))
    works, classes = {}, {}
    for x in work_rows:
        w = qid(x['w']['value'])
        works.setdefault(qid(x['a']['value']), set()).add(w)
        classes.setdefault(w, set()).update(above.get(qid(x['t']['value']), set()))
    return {a: n for a, ws in works.items()
            if (n := sum(1 for w in ws if LITERARY in classes[w] and not classes[w] & set(NOT_LITERARY)))}


# The German description of each of a batch of people: a wrong painter must be one by it ("Maler", "Malerin",
# "Künstler"), not an actress, a composer or an empress whose item also says "painter" (fix round 3).
DESCRIPTIONS = """# For a batch of people: the German description.
SELECT ?a ?de WHERE {
  VALUES ?a { {VALUES} }
  ?a schema:description ?de . FILTER(lang(?de) = "de")
}
"""

# Of a batch of paintings: a genre (P136) that is the nude (Q40446) or a kind of it, and a depicted thing (P180)
# that is one or nudity (Q10791). A painting with a nude genre or a depicted nude is never asked, whatever its
# title says (the family rule, fix round 3); one that depicts nudity alone is kept and named in review.txt for the
# family read. (A query over every painting with 10 sitelinks ran into the service's limit: HTTP 502.)
NUDES = """# Of a batch of paintings: a genre that is the nude or a kind of it, a depicted nude or nudity.
SELECT ?w ?p ?v WHERE {
  VALUES ?w { {VALUES} }
  { ?w wdt:P136 ?v . BIND("genre" AS ?p) } UNION { ?w wdt:P180 ?v . BIND("depicts" AS ?p) }
  FILTER(?v = wd:Q10791 || EXISTS { ?v wdt:P279* wd:Q40446 })
}
"""


def year(t):
    """The year of a Wikidata time value ('1756-01-27T00:00:00Z', '-0450-...'), None for none or an unknown value
    (a blank node's address)."""
    m = re.match(r'([+-]?)([0-9]+)-', t or '')
    if not m:
        return None
    return -int(m.group(2)) if m.group(1) == '-' else int(m.group(2))


def best_values(rows, key, rank='rank'):
    """The values of the best rank (preferred over normal; deprecated never) among statement rows."""
    pref = [r for r in rows if rank_of(r, rank) == 'preferred']
    norm = [r for r in rows if rank_of(r, rank) == 'normal']
    return sorted({qid(val(r, key)) for r in (pref or norm) if r.get(key) and is_item(val(r, key))}, key=num_key)


def makers_of(rows):
    """Per work: its makers (best-rank creator statements) and per person the latest death year
    the snapshot gives (None: no death date)."""
    by = {}
    death = {}
    for x in rows:
        by.setdefault(qid(val(x, 'w')), []).append(x)
        if is_item(val(x, 'a')):
            a, y = qid(val(x, 'a')), year(val(x, 'death'))
            death.setdefault(a, None)
            if y is not None and (death[a] is None or y > death[a]):
                death[a] = y
    return {w: best_values(rs, 'a') for w, rs in by.items()}, death


def old_works(rows, last=1955):
    """The works whose every maker (makers_of) has a death year up to last: the only ones that can be kept."""
    makers, death = makers_of(rows)
    return sorted((w for w, ms in makers.items() if ms and all(death.get(a) is not None and death[a] <= last
                                                                for a in ms)), key=num_key)

# The animal groups the quiz asks for. Wikidata's class-to-group table: the first class (or order) of the list
# that stands above an animal names its group. Birds come before reptiles, since Wikidata puts Reptilia above
# Aves; the fish classes come last. A class that is in neither list (Sarcopterygii, which stands above every
# land animal with a backbone, too) names no group.
WD_GROUPS = [
    ('Aves', 'bird'),
    ('Mammalia', 'mammal'),
    ('Amphibia', 'amphibian'),
    ('Reptilia', 'reptile'),
    ('Insecta', 'insect'),
    ('Arachnida', 'arachnid'),
    ('Actinopteri', 'fish'),
    ('Actinopterygii', 'fish'),
    ('Teleostei', 'fish'),
    ('Chondrichthyes', 'fish'),
    ('Elasmobranchii', 'fish'),
    ('Gadiformes', 'fish'),
]

# GBIF's table, from the class (or order) its match answer names. GBIF's backbone splits the reptiles into
# three classes, and names no class for the ray-finned fishes, only their order: the orders here are those its
# answers of 2026-12-13 named without a class.
GBIF_GROUPS = {
    'Aves': 'bird',
    'Mammalia': 'mammal',
    'Amphibia': 'amphibian',
    'Reptilia': 'reptile',
    'Squamata': 'reptile',
    'Testudines': 'reptile',
    'Crocodylia': 'reptile',
    'Insecta': 'insect',
    'Arachnida': 'arachnid',
    'Actinopterygii': 'fish',
    'Actinopteri': 'fish',
    'Elasmobranchii': 'fish',
    'Chondrichthyes': 'fish',
    'Holocephali': 'fish',
    'Anguilliformes': 'fish', 'Clupeiformes': 'fish', 'Cypriniformes': 'fish', 'Cyprinodontiformes': 'fish',
    'Esociformes': 'fish', 'Gadiformes': 'fish', 'Gymnotiformes': 'fish', 'Mugiliformes': 'fish',
    'Perciformes': 'fish', 'Salmoniformes': 'fish', 'Siluriformes': 'fish', 'Tetraodontiformes': 'fish',
}

# Ranks an animal of the quiz may have: species (Q7432) and subspecies (Q68947). A higher taxon mostly has its
# scientific name for its English label; only one with a common name may be asked (HIGHER_RANKS).
ANIMAL_RANKS = {'Q7432', 'Q68947'}
# Ranks above the species an animal of the quiz may have when it has a common name in both languages
# (common_names): genus (Q34740) and family (Q35409): the giraffe, the orangutan.
HIGHER_RANKS = {'Q34740', 'Q35409'}

# At most this many animals per group are asked of GBIF (the most sitelinks first): the birds alone are more than
# half of the candidates.
GBIF_PER_GROUP = 80


def strings(xs):
    """A VALUES list of plain strings."""
    return ' '.join('"' + x.replace('\\', '\\\\').replace('"', '\\"') + '"' for x in xs)


def wd_group(classes):
    """The group of an animal from the scientific names of the classes and orders above it (None: no group)."""
    for name, group in WD_GROUPS:
        if name in classes:
            return group
    return None


RANK_ORDER = ('Q7432', 'Q68947', 'Q34740', 'Q35409')     # species, subspecies, genus, family


def gbif_accepts(a):
    """GBIF's match is exact and its name accepted."""
    return bool(a) and a.get('matchType') == 'EXACT' and a.get('status') == 'ACCEPTED'


def taxa_table(taxa, facts, above, common=(), named=(), gbif=None):
    """Per taxon: sitelinks, scientific names, ranks, labels and the names above it by rank (kingdom, class,
    order), from the answers of TAXA, TAXON_FACTS and TAXON_ABOVE (over the taxa and the items COMMON and NAMED
    name). An organism known by a common name (COMMON: the dog) joins as its own entry with its own sitelinks and
    labels: 'links' are the taxa it is linked to ("known", else "parent"), each with one scientific name, by rank
    (RANK_ORDER) and id, as (taxon, name); 'link_groups' the groups the Wikidata table gives them (a link without
    one names none); the scientific name, rank and names above
    are those of the first link GBIF accepts (gbif: taxon -> GBIF's answer), else of the first link ('via'). The dog
    is known as Canis familiaris, a name GBIF does not accept, and Canis lupus familiaris. A taxon whose chain of parent
    taxa names no kingdom (the horse has no parent statement) takes the chain, and its rank when it has none, of the
    taxon NAMED gives for its own scientific name at the same rank (any, when it has none), else for its name without the last word when that
    is a species (the species of a subspecies): 'via' names that taxon."""
    out = {}
    for x in taxa:
        out[qid(val(x, 't'))] = {'sl': int(val(x, 'sl')), 'name': set(), 'rank': set(), 'en': set(), 'de': set(),
                                 'mul': set(), 'kingdom': set(), 'class': set(), 'order': set(), 'via': set()}
    rest = {}       # the taxa COMMON and NAMED name, by the same keys
    links = defaultdict(lambda: defaultdict(set))      # common item -> how -> taxa
    for x in common:
        c = qid(val(x, 'c'))
        if not is_item(val(x, 't') or '') or qid(val(x, 't')) == c:
            continue
        links[c][val(x, 'how')].add(qid(val(x, 't')))
        rest.setdefault(c, {'sl': int(val(x, 'sl'))})
    by_name = defaultdict(set)
    for x in named:
        by_name[val(x, 'name')].add(qid(val(x, 'p')))
    for t in set().union(*(ts for by in links.values() for ts in by.values()), *by_name.values()):
        rest.setdefault(t, {'sl': 0})
    blank = lambda d: {**d, 'name': set(), 'rank': set(), 'en': set(), 'de': set(), 'mul': set(), 'kingdom': set(),
                       'class': set(), 'order': set(), 'via': set()}
    every = dict(out)
    for t, d in rest.items():
        if t not in every:
            every[t] = blank(d)
    for x in facts:
        t = every.get(qid(val(x, 't')))
        if t is None:
            continue
        for k in ('name', 'en', 'de', 'mul'):
            if k in x and val(x, k) not in t[k]:
                t[k].add(val(x, k))
        if is_item(val(x, 'rank') or ''):
            t['rank'].add(qid(val(x, 'rank')))
    by = {'Q36732': 'kingdom', 'Q37517': 'class', 'Q36602': 'order'}
    for x in above:
        t = every.get(qid(val(x, 't')))
        if t is not None and 'aname' in x:
            t[by[qid(val(x, 'ar'))]].add(val(x, 'aname'))
    for c, by in links.items():
        if c in out and out[c]['name']:
            continue        # a taxon with a scientific name of its own is asked as itself
        rank_of = lambda t: min((RANK_ORDER.index(r) for r in every[t]['rank'] if r in RANK_ORDER),
                                default=len(RANK_ORDER))
        ts = sorted((t for t in by.get('known') or by.get('parent') or () if len(every[t]['name']) == 1),
                    key=lambda t: (rank_of(t), num_key(t)))
        if not ts:
            continue
        pick = next((t for t in ts if gbif_accepts((gbif or {}).get(t))), ts[0])
        f = blank({'sl': rest[c]['sl']})
        for k in ('en', 'de', 'mul'):
            f[k] = set(every[c][k])
        for k in ('name', 'rank', 'kingdom', 'class', 'order'):
            f[k] = set(every[pick][k])
        f['via'] = {pick}
        f['links'] = tuple((t, next(iter(every[t]['name']))) for t in ts)
        # a link without a group by the Wikidata table (no class in its chain) names no other group
        f['link_groups'] = frozenset(g for g in (wd_group(every[t]['class'] | every[t]['order']) for t in ts) if g)
        out[c] = f
    for t, f in out.items():
        if f['kingdom'] or f['via']:
            continue
        for n in sorted(f['name']):
            for want in (n, n.rsplit(' ', 1)[0] if ' ' in n else None):
                # the same name names the same taxon only at the same rank, or for a taxon without one (the genus
                # Bacteria of the stick insects is no domain); the species of a subspecies is a species
                ps = sorted(p for p in by_name.get(want, ()) if p != t and every[p]['kingdom']
                            and ((not f['rank'] or every[p]['rank'] & f['rank']) if want == n
                                 else 'Q7432' in every[p]['rank']))
                if want and len(ps) == 1:
                    p = every[ps[0]]
                    for k in ('kingdom', 'class', 'order'):
                        f[k] |= p[k]
                    f['rank'] = f['rank'] or set(p['rank']) if want == n else f['rank']
                    f['via'] = {ps[0]}
                    break
            if f['via']:
                break
    return out


def chainless(table):
    """The scientific names to ask NAMED for: of each taxon whose chain names no kingdom, its name and its name
    without the last word."""
    out = set()
    for f in table.values():
        if not f['kingdom'] and not f['via']:
            for n in f['name']:
                out.add(n)
                if ' ' in n:
                    out.add(n.rsplit(' ', 1)[0])
    return sorted(out)


def common_names(t, f):
    """A taxon above the species (genus, family) has a common name when its English and German labels are not its
    scientific name: an English label written small is a common name ("gorilla", the genus Gorilla); a German label
    is compared after folding."""
    sci = set(f['name'])
    en, de = min(f['en'], default=None), min(f['de'], default=None)
    return bool(en and de) and en not in sci and de.casefold() not in {n.casefold() for n in sci}


def animal_candidates(table, child=frozenset()):
    """The animals worth asking GBIF about: in Animalia, one scientific name, a group by the Wikidata table, and
    a species or subspecies (at most GBIF_PER_GROUP per group, the most sitelinks first), or a genus or family
    with a common name in both languages (common_names), or an animal of the desk's child list (taxon ids): these
    two beyond the cap. A list of (animal, taxon asked, its name): an organism known by a common name has each of
    its links asked."""
    per, extra = {}, []
    for t, f in sorted(table.items(), key=lambda kv: (-kv[1]['sl'], num_key(kv[0]))):
        if 'Animalia' not in f['kingdom'] or not f['rank'] or len(f['name']) != 1:
            continue
        g = wd_group(f['class'] | f['order'])
        if g is None:
            continue
        name = next(iter(f['name']))
        if not f['rank'] - ANIMAL_RANKS and len(per.setdefault(g, [])) < GBIF_PER_GROUP:
            per[g].append((t, name))
        elif t in child or not f['rank'] - HIGHER_RANKS and common_names(t, f):
            extra.append((t, name))
    out = []
    for t, name in [x for xs in per.values() for x in xs] + extra:
        if table[t].get('links'):
            out += [(t, l, n) for l, n in table[t]['links']]
        else:
            out.append((t, t, name))
    return sorted(out, key=lambda x: (num_key(x[0]), num_key(x[1])))


def desk_child_taxa(text):
    """The taxa of the desk's child lines for animals (desk.tsv: child, animal:TAXON:GROUP)."""
    out = set()
    for line in text.splitlines():
        f = line.split('\t')
        if len(f) == 3 and f[0] == 'child' and f[1].startswith('animal:'):
            out.add(f[1].split(':')[1])
    return frozenset(out)


def qid(u):
    return u.rsplit('/', 1)[1] if u else None


def is_item(u):
    return u.startswith('http://www.wikidata.org/entity/Q') and u.rsplit('/', 1)[1][1:].isdigit()


def val(x, k):
    return x[k]['value'] if k in x else None


def rank_of(x, k='rank'):
    r = val(x, k)
    return r.rsplit('#', 1)[1].replace('Rank', '').lower() if r else None


def num_key(q):
    return int(q[1:])


def values(qs):
    return ' '.join('wd:' + q for q in sorted(qs, key=num_key))


def batches(xs, n):
    xs = sorted(xs, key=num_key)
    return [xs[i:i + n] for i in range(0, len(xs), n)]


def membership(members):
    """Per member item: its current statements (no end, not deprecated), its ISO code, sovereign or not, and the
    English label (for review.txt only)."""
    out = {}
    for x in members:
        c = qid(val(x, 'c'))
        m = out.setdefault(c, {'current': False, 'any': 0, 'iso': None, 'sov': False, 'en': None})
        m['any'] += 1
        if 'end' not in x and rank_of(x) != 'deprecated':
            m['current'] = True
        m['iso'] = m['iso'] or val(x, 'iso')
        m['sov'] = m['sov'] or val(x, 'sov') == 'true'
        m['en'] = m['en'] or val(x, 'cEn')
    return out


def resolve(members, parts):
    """The member countries: a current, sovereign member with an ISO code is one; a current, sovereign member
    without one (the kingdom that holds Denmark's membership) stands for its part with an ISO code and the same
    capital. Returns ({member item: country item}, notes for review.txt)."""
    ms = membership(members)
    pr = {}
    for x in parts:
        c, p = qid(val(x, 'c')), qid(val(x, 'x'))
        d = pr.setdefault(c, {}).setdefault(p, {'iso': val(x, 'iso'), 'capC': set(), 'capX': set()})
        if 'capC' in x:
            d['capC'].add(qid(val(x, 'capC')))
        if 'capX' in x:
            d['capX'].add(qid(val(x, 'capX')))
    out, notes = {}, []
    for c in sorted(ms, key=num_key):
        m = ms[c]
        if not m['current']:
            continue
        if not m['sov']:
            notes.append(('not sovereign', c, None))
            continue
        if m['iso']:
            out[c] = c
            continue
        same = sorted((p for p, d in pr.get(c, {}).items() if d['capC'] & d['capX']), key=num_key)
        if len(same) == 1:
            out[c] = same[0]
            notes.append(('followed', c, same[0]))
        else:
            notes.append(('lost', c, None))
    return out, notes


def member_countries(members, parts):
    return sorted(set(resolve(members, parts)[0].values()), key=num_key)
