"""Stage 1's drop rules over a tiny raw snapshot, offline: one fact that each of r3 to r12 drops, three kept, and
the desk's lines: surprising marks a kept border, never puts an item on a kept fact's never list, child marks a
kept element; and make.py stops at each kind of desk line that does nothing. The second pack: per kind (animals,
planets, moons, stars, paintings) a fact each of its rules drops (r6 to r15) and one kept by the second source;
GBIF's family marks a mammal surprising and its class Crocodylia a reptile; a synonym, a group word in one language
(each of "bird" and "Spinne" alone), a genus without common names or without a German name of one animal, a genus
GBIF matches at another rank, a moon JPL does not list and a star named by capitals, a small letter or the desk each
drop; of three animals of one name the child line's stays; a taxon without a chain takes that of its species, and
an organism known by a common name the first of its taxa GBIF accepts; an English name is written in one form; a
painting that Wikidata calls a nude, whose museum names no painter or another name drops; the fame bar stops at the
step where exactly the number wanted pass, after at most three paintings of one painter stay (the best known, a tie
by the smaller id); the National Gallery's tables count artists only, with their prefix; a wrong painter is a
painter by the German description before its first comma, the painter of a kept painting and a person of the
desk's painter line a choice all the same, a person of the desk's nowrong line none; a
painter with as many literary works as paintings stays one; two stars at one declination far apart in right
ascension stay, and a cluster whose ids run against its order in the sky is one; and make.py stops when the two
readers of the planets disagree, the desk names too many classics for children or labels.tsv names no item of the
snapshot.

    python3 -I test_make.py        (tools/quiz-bank.sh check runs it)

It copies make.py and queries.py into a temporary folder beside a tiny desk.tsv, writes a tiny RAW folder in the
form fetch.py leaves it, and gives make.py a stand-in export check that refuses one made-up word, so that no word of
the real check is ever written here. Then it reads the verdicts.tsv make.py writes.
"""
import csv
import gzip
import hashlib
import json
import pathlib
import shutil
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
WD = 'http://www.wikidata.org/entity/'
RANK = 'http://wikiba.se/ontology#'
REFUSED = 'zorbleq'     # the one word the stand-in export check refuses

# The facts and the verdict each must get.
WANT = {
    'capital:Q101:Q201': 'kept',
    'capital:Q102:Q202': 'r3',     # its only statement has ended
    'capital:Q103:Q203': 'r4',     # disputed
    'capital:Q104:Q204': 'r5',     # two current capitals
    'capital:Q105:Q205': 'r6',     # the capital has no German label
    'capital:Q106:Q206': 'r7',     # the second source names another capital
    'capital:Q107:Q207': 'r8',     # on the desk's touchy list
    'border:Q101:Q102': 'r9',      # the desk: a far part
    'border:Q101:Q103': 'kept',    # both sources; the desk marks it surprising
    'work:Q301:Q401': 'r10',       # the author died in 1950
    'capital:Q108:Q208': 'r11',    # the capital's name holds the country's
    'capital:Q109:Q209': 'r12',    # the capital's name holds the refused word
    'element:Q501': 'kept',        # both sources; the desk marks it child
    # the second pack
    'animal:Q601:mammal': 'kept',      # GBIF agrees
    'animal:Q602:mammal': 'kept',      # GBIF agrees; its family is often taken for fish (marks.tsv, surprising)
    'animal:Q603:mammal': 'r6',        # its English label is the scientific name
    'animal:Q604:bird': 'r11',         # its name holds a group word
    'animal:Q605:mammal': 'r7',        # GBIF has no exact match
    'animal:Q606:bird': 'r14',         # its name is also a mammal's
    'animal:Q607:mammal': 'r14',       # its name is also a bird's
    'animal:Q608:bird': 'r7',          # GBIF puts it in another group
    'animal:Q609:mammal': 'r15',       # the sixth mammal: beyond the most known asked of GBIF
    'animal:Q610:bird': 'r7',          # GBIF's exact match is a synonym
    'animal:Q611:reptile': 'kept',     # GBIF's class Crocodylia: often taken for an amphibian (surprising)
    'animal:Q612:fish': 'r11',         # its English name holds a group word, its German name none
    'animal:Q613:fish': 'r11',         # its German name holds a group word, its English name none
    'animal:Q614:bird': 'r9',          # a genus whose labels are its scientific name
    'animal:Q615:bird': 'kept',        # a genus with common names; labels.tsv gives its German name of one bird
    'animal:Q616:bird': 'r6',          # a genus with common names; its German label names the group
    'animal:Q617': 'r1',               # its chain of parent taxa names no kingdom
    'animal:Q618:mammal': 'kept',      # no chain of its own: that of the taxon of its species' name; a child line
    'animal:Q620:bird': 'kept',        # known by a common name: GBIF accepts its second taxon, not the first
    'animal:Q623:mammal': 'r9',        # the desk: no animal of the quiz
    'animal:Q624': 'r1',               # no chain; an insect genus of its name is no taxon of its rank
    'animal:Q627:bird': 'r11',         # a genus: its English name holds "bird" and its German name no group word
    'animal:Q628:arachnid': 'r11',     # a genus: its German name holds "Spinne", its English name no group word
    'animal:Q630:bird': 'r7',          # a genus GBIF matches as a species
    'animal:Q631:reptile': 'kept',     # one name, three reptiles: the desk's child line wins over fame
    'animal:Q632:reptile': 'r14',      # the best known of the three
    'animal:Q633:reptile': 'r14',      # the third
    'planet:Q2:3': 'kept',             # both readers agree on the order
    'moon:Q701:Q319': 'kept',          # JPL lists it under the planet
    'moon:Q702:Q319': 'r9',            # a designation, no name
    'moon:Q703:Q319': 'r7',            # JPL lists it under another planet
    'moon:Q405:Q2': 'r9',              # the Moon
    'moon:Q704:Q319': 'r7',            # JPL lists it under no planet
    'star:Q801:Q901': 'kept',          # the Bright Star Catalogue gives the same constellation
    'star:Q806:Q901': 'r15',           # a name few know: fewer than 26 sitelinks
    'star:Q802:Q901': 'r9',            # a Greek letter, no own name
    'star:Q803:Q901': 'r7',            # the catalogue gives another constellation
    'star:Q804:Q902': 'r14',           # another star has its name
    'star:Q805:Q902': 'r14',
    'star:Q807:Q901': 'r9',            # a variable star's capital letters
    'star:Q808:Q901': 'r9',            # a small Bayer letter
    'star:Q809:Q902': 'r9',            # the desk: its name is the constellation's in the other language
    'star:Q810:Q901': 'kept',          # five stars of a cluster (each within 2 degrees of the next): the four
    'star:Q811:Q901': 'kept',          # best known stay
    'star:Q812:Q901': 'kept',
    'star:Q813:Q901': 'kept',
    'star:Q814:Q901': 'r15',           # the fifth of the cluster, the least known
    'star:Q815:Q901': 'kept',          # 2.5 degrees from the cluster's nearest star: none of it
    'star:Q816:Q902': 'kept',          # half a degree from the cluster, but of another constellation: none of it
    'star:Q817:Q901': 'kept',          # at Q811's declination, 30 degrees of right ascension away: no cluster
    'star:Q820:Q902': 'kept',          # a cluster of five whose ids run against its order in the sky (Q820, Q822,
    'star:Q821:Q902': 'kept',          # Q824, Q821, Q823, each 1.5 degrees from the next): the four best known
    'star:Q822:Q902': 'kept',          # stay
    'star:Q823:Q902': 'kept',
    'star:Q824:Q902': 'r15',           # the least known of that cluster
    'painter:Q1001:Q1101': 'kept',     # the museum names the same painter
    'painter:Q1002:Q1102': 'r13',      # the painter died in 1970
    'painter:Q1003:Q1101': 'r9',       # a generic title
    'painter:Q1004:Q1103': 'r7',       # the museum names another painter
    'painter:Q1005:Q1101': 'r11',      # the title holds the painter's surname
    'painter:Q1006:Q1103': 'r8',       # the title names a death
    'painter:Q1007:Q1101': 'r8',       # the desk: a work its title does not show unfit
    'painter:Q1008:Q1103': 'kept',     # the National Gallery's table gives the same painter's Wikidata id
    'painter:Q1009:Q1101': 'r7',       # Chicago names the painter, Cleveland only "attributed to"
    'painter:Q1010:Q1105': 'r9',       # its painter has more literary works than paintings (Q1101's notebooks
                                       # and letters do not count)
    'painter:Q1011:Q1103': 'r15',      # 12 sitelinks: exactly seven (the number wanted) pass at 15, the bar;
                                       # Cleveland's donor row names no one
    'painter:Q1012:Q1101': 'kept',     # 15 sitelinks: the bar falls from 20 (six pass once the cap has counted;
                                       # seven before it) to 15
    'painter:Q1013:Q1103': 'r7',       # the National Gallery says "workshop of"
    'painter:Q1014:Q1101': 'r7',       # Chicago names another painter, without an id: not her surname
    'painter:Q1015:Q1103': 'r7',       # Cleveland's only row is a donor's: it names no painter
    'painter:Q1016:Q1101': 'r8',       # Wikidata: its genre is the nude
    'painter:Q1017:Q1103': 'r8',       # Wikidata: it depicts a kind of nude
    'painter:Q1018:Q1101': 'kept',     # Wikidata: it depicts nudity, no nude (a Christ child): review.txt names it
    'painter:Q1019:Q1107': 'kept',     # four paintings of one painter: the three best known stay
    'painter:Q1020:Q1107': 'kept',
    'painter:Q1021:Q1107': 'kept',     # 25 sitelinks like Q1022: the smaller id stays
    'painter:Q1022:Q1107': 'r15',      # the fourth (r15, beyond the cap of three)
}
NEVER = ('border:Q101:Q103', 'Q104')   # the desk's never line: the item joins the fact's never list


def uri(q):
    return {'type': 'uri', 'value': WD + q}


def lit(s):
    return {'type': 'literal', 'value': s}


def rank(r='Normal'):
    return {'type': 'uri', 'value': f'{RANK}{r}Rank'}


def answer(path, bindings):
    path.write_text(json.dumps({'results': {'bindings': bindings}}))


# country, ISO code, en, de, [(capital, en, de, extra fields of the statement)], GeoNames capital
COUNTRIES = [
    ('Q101', 'XA', 'Norland', 'Nordland', [('Q201', 'Kesta', 'Kesta', {})], 'Kesta'),
    ('Q102', 'XB', 'Pellia', 'Pellien', [('Q202', 'Dovra', 'Dovra', {'end': lit('2001-01-01T00:00:00Z')})],
     'Dovra'),
    ('Q103', 'XC', 'Quessa', 'Quessa', [('Q203', 'Ambel', 'Ambel', {'disp': uri('Q111')})], 'Ambel'),
    ('Q104', 'XD', 'Ruvana', 'Ruvanien', [('Q204', 'Tolle', 'Tolle', {}), ('Q214', 'Yerne', 'Yerne', {})],
     'Tolle'),
    ('Q105', 'XE', 'Sallow', 'Sallow', [('Q205', 'Brisk', None, {})], 'Brisk'),
    ('Q106', 'XF', 'Osterra', 'Osterra', [('Q206', 'Lumen', 'Lumen', {})], 'Varde'),
    ('Q107', 'XG', 'Tirrel', 'Tirrel', [('Q207', 'Cosk', 'Cosk', {})], 'Cosk'),
    ('Q108', 'XH', 'Mount Rosk', 'Roskberg', [('Q208', 'Rosk Harbour', 'Roskhafen', {})], 'Rosk Harbour'),
    ('Q109', 'XI', 'Unvara', 'Unvara', [('Q209', 'Port ' + REFUSED.capitalize(), 'Hafen', {})],
     'Port ' + REFUSED.capitalize()),
]
NEIGHBOURS = {'XA': 'XC', 'XC': 'XA'}       # the second source's neighbours (countryInfo.txt, by ISO code)
DESK = ('# rule\tfact or item\treason\n'
        'r8\tQ107\ta touchy capital\n'
        'r8\tQ1007\ta work its title does not show unfit\n'
        'r9\tborder:Q101:Q102\ta far part\n'
        'surprising\tborder:Q101:Q103\ta short line\n'
        'never\tborder:Q101:Q103/Q104\ta country that could be counted as a neighbour\n'
        'child\telement:Q501\tan everyday element\n'
        'child\tanimal:Q618:mammal\tan animal every child knows\n'
        'child\tanimal:Q631:reptile\tthe sand lizard of the playground\n'
        'r9\tstar:Q809:Q902\tthe name is the constellation\'s in the other language\n'
        'r9\tanimal:Q623:mammal\tno animal of the quiz\n'
        'painter\tQ1114\tthe founder of a school of painting, a painter by his works\n'
        'nowrong\tQ1115\ta painter of a tradition no painting of the bank shows\n')
# Desk lines that do nothing, each added alone to DESK: make.py must stop and name the line.
IDLE = [
    ('r8\tQ999\tno member has this id\n', 'r8 Q999'),
    ('r9\tborder:Q102:Q101\tthe larger id first\n', 'r9 border:Q102:Q101'),
    ('surprising\tcapital:Q101:Q201\tno such rule for a capital\n', 'surprising capital:Q101:Q201'),
    ('never\tborder:Q101:Q103/Q201\ta capital is no choice of a border\n', 'never border:Q101:Q103/Q201'),
    ('never\tborder:Q101:Q103/Q102\tthe sources keep this neighbour out already\n', 'never border:Q101:Q103/Q102'),
    ('child\telement:Q502\tno such element\n', 'child element:Q502'),
    ('r8\tQ107\tthe same line again\n', 'r8 Q107 twice'),
    ('child\tanimal:Q603:mammal\ta dropped animal\n', 'child animal:Q603:mammal is no kept animal'),
    ('r9\tstar:Q801:Q902\tnot the star\'s constellation\n', 'r9 star:Q801:Q902'),
    ('surprising\tanimal:Q618:mammal\ta child\'s animal too\n', 'animal:Q618:mammal has a child line and a surprising'),
    ('painter\tQ1998\tno such person\n', 'painter Q1998: no person of the people query'),
    ('painter\tQ1113\ta painter by the description already\n', 'painter Q1113: the rule keeps Ola Fern already'),
    ('painter\tQ1103\tthe painter of a kept painting\n', 'painter Q1103: the rule keeps Lina Sorrel already'),
    ('painter\tQ1105\ta writer more than a painter\n', 'painter Q1105: another rule drops Harald Quist'),
    ('painter\tQ1116\tdied after 1955\n', 'painter Q1116: another rule drops Bo Lager'),
    ('nowrong\tQ1998\tno such person\n', 'nowrong Q1998: no person of the people query'),
    ('nowrong\tQ1106\tno painter anyway\n', 'nowrong Q1106: Greta Holm is no wrong answer of any painting anyway'),
    ('nowrong\tQ1101\tthe painter of a kept painting\n',
     'nowrong Q1101: Ottilie Brannmark is the painter of a kept painting'),
    ('nowrong\tQ1114\ta painter line keeps him in\n', 'nowrong Q1114: the desk\'s painter line keeps Rune Moss in'),
]
FILLERS = [f'Q{2000 + i}' for i in range(193 - len(COUNTRIES))]   # make.py wants all 193 members


def raw(d):
    d.mkdir()
    members, countries, info = [], [], []
    for c, iso, en, de, caps, geo in COUNTRIES:
        members.append({'c': uri(c), 'cEn': lit(en), 'iso': lit(iso), 'rank': rank(), 'sov': lit('true')})
        for cap, cen, cde, extra in caps:
            x = {'c': uri(c), 'iso': lit(iso), 'cEn': lit(en), 'cDe': lit(de), 'csl': lit('50'), 'cap': uri(cap),
                 'capEn': lit(cen), 'capsl': lit('20'), 'rank': rank()}
            if cde:
                x['capDe'] = lit(cde)
            countries.append({**x, **extra})
        info.append('\t'.join([iso, '', '', '', en, geo, '', '', 'EU'] + [''] * 8 + [NEIGHBOURS.get(iso, '')]))
    for i, c in enumerate(FILLERS):     # no labels: country r6, nothing else asked of them
        iso = f'Y{i:03d}'
        members.append({'c': uri(c), 'iso': lit(iso), 'rank': rank(), 'sov': lit('true')})
        countries.append({'c': uri(c), 'iso': lit(iso)})
    answer(d / 'members.json', members)
    answer(d / 'member-parts.json', [])
    answer(d / 'countries.json', countries)
    answer(d / 'capital-names.json', [])
    answer(d / 'continents.json', [])
    answer(d / 'elements.json', [{'e': uri('Q501'), 'eEn': lit('Norvium'), 'eDe': lit('Norvium'), 'sl': lit('40'),
                                  'sym': lit('Nv'), 'symRank': rank(), 'num': lit('7'), 'numRank': rank()}])
    answer(d / 'borders.json', [{'a': uri('Q101'), 'b': uri('Q102'), 'rank': rank()},
                                {'a': uri('Q101'), 'b': uri('Q103'), 'rank': rank()}])
    answer(d / 'works.json', [{'w': uri('Q301'), 'wsl': lit('40')}])
    answer(d / 'work-authors-0.json', [{'w': uri('Q301'), 'a': uri('Q401'), 'rank': rank(),
                                        'death': lit('1950-05-01T00:00:00Z'), 'asl': lit('30')}])
    answer(d / 'labels-0.json', [{'x': uri('Q301'), 'en': lit('The Grey Lantern'), 'de': lit('Die graue Laterne')},
                                 {'x': uri('Q401'), 'en': lit('Anna Quellmoor'), 'de': lit('Anna Quellmoor')}])
    (d / 'countryInfo.txt').write_text('# ISO\t...\n' + '\n'.join(info) + '\n')
    (d / 'pubchem-periodictable.csv').write_text('AtomicNumber,Symbol\n7,Nv\n')
    (d / 'pg_catalog.csv').write_text('Text#,Type,Title,Authors\n')
    data = (d / 'members.json').read_bytes()
    (d / 'members.rq').write_text('# the members\n')
    (d / 'fetch.tsv').write_text('\t'.join(['members', 'https://query.invalid/sparql', '2026-01-01T00:00:00Z',
                                           str(len(data)), '1', hashlib.sha256(data).hexdigest()]) + '\n')


PLANETS = [('Q308', 'Mercury', 'Merkur', 0.39), ('Q313', 'Venus', 'Venus', 0.72), ('Q2', 'Earth', 'Erde', 1.0),
           ('Q111', 'Mars', 'Mars', 1.52), ('Q319', 'Jupiter', 'Jupiter', 5.2), ('Q193', 'Saturn', 'Saturn', 9.5),
           ('Q324', 'Uranus', 'Uranus', 19.2), ('Q332', 'Neptune', 'Neptun', 30.1)]
AU = 149597870700


def bsc(hr, abbr, hd, decl, at=None):
    """A line of the Bright Star Catalogue in its fixed columns (the rest blank); at: the position of 2000
    (right ascension in minutes of time, declination in minutes of arc), else only the declination's degrees."""
    line = [' '] * 197
    fields = [(0, f'{hr:>4}'), (11, abbr), (25, f'{hd:>6}'), (83, f'{decl:+03d}')]
    if at:
        ra, de = at
        fields += [(75, f'{ra // 60:02d}{ra % 60:02d}00.0'),
                   (83, f'{"-" if de < 0 else "+"}{abs(de) // 60:02d}{abs(de) % 60:02d}00')]
    for at_, text in fields:
        line[at_:at_ + len(text)] = text
    return ''.join(line)


def raw2(d, swap=False):
    """The second pack's raw files; swap: the second reader of the planets finds Venus beyond the Earth."""
    # animals: taxon, sitelinks, scientific name, en, de, class, order, GBIF answer (None: not asked)
    exact = {'matchType': 'EXACT', 'status': 'ACCEPTED'}
    taxa = [('Q601', 90, 'Felis grisea', 'Graywhisk', 'Grauschnurr', 'Mammalia', 'Carnivora',
             {**exact, 'class': 'Mammalia', 'order': 'Carnivora', 'family': 'Felidae'}),
            ('Q602', 80, 'Delphinus argens', 'Silverfin', 'Silberflosse', 'Mammalia', 'Artiodactyla',
             {**exact, 'class': 'Mammalia', 'order': 'Artiodactyla', 'family': 'Delphinidae'}),
            ('Q603', 70, 'Ursus palla', 'Ursus palla', 'Blassbar', 'Mammalia', 'Carnivora',
             {**exact, 'class': 'Mammalia', 'order': 'Carnivora', 'family': 'Ursidae'}),
            ('Q604', 70, 'Turdus rufa', 'Reed bird', 'Rohrvogel', 'Aves', 'Passeriformes',
             {**exact, 'class': 'Aves', 'order': 'Passeriformes', 'family': 'Turdidae'}),
            ('Q605', 70, 'Lepus vagus', 'Dunehopper', 'Dunenhopser', 'Mammalia', 'Lagomorpha',
             {'matchType': 'FUZZY', 'status': 'ACCEPTED', 'class': 'Mammalia', 'order': 'Lagomorpha'}),
            ('Q606', 70, 'Pica tenuis', 'Pallo', 'Pallo', 'Aves', 'Passeriformes',
             {**exact, 'class': 'Aves', 'order': 'Passeriformes', 'family': 'Corvidae'}),
            ('Q607', 70, 'Mustela tenuis', 'Pallo', 'Pallo', 'Mammalia', 'Carnivora',
             {**exact, 'class': 'Mammalia', 'order': 'Carnivora', 'family': 'Mustelidae'}),
            ('Q608', 70, 'Columba saxa', 'Rockcooer', 'Felsgurrer', 'Aves', 'Columbiformes',
             {**exact, 'class': 'Squamata', 'order': 'Squamata', 'family': 'Lacertidae'}),
            ('Q609', 60, 'Sorex minimus', 'Tinyshrew', 'Zwergspitzer', 'Mammalia', 'Eulipotyphla', None),
            ('Q610', 70, 'Sturnus pallens', 'Duskling', 'Dämmerling', 'Aves', 'Passeriformes',
             {'matchType': 'EXACT', 'status': 'SYNONYM', 'class': 'Aves', 'order': 'Passeriformes'}),
            # the English name in one form: the first word with a capital, a name word with its own, the other words
            # small ("Great Komodo mudjaw"); GBIF's order is a stand-in in CONFUSED of its own group (reptile),
            # never its confused group: the next name, its class, gives that
            ('Q611', 70, 'Crocodylus rivalis', 'great komodo Mudjaw', 'Schlammkiefer', 'Reptilia', 'Crocodylia',
             {**exact, 'class': 'Crocodylia', 'order': 'Caudata', 'family': 'Crocodylidae'}),
            ('Q612', 70, 'Lucius vitreus', 'Glassfish', 'Glasling', 'Actinopterygii', 'Esociformes',
             {**exact, 'class': 'Actinopterygii', 'order': 'Esociformes'}),
            ('Q613', 70, 'Lucius stagni', 'Pondlurker', 'Teichfisch', 'Actinopterygii', 'Esociformes',
             {**exact, 'class': 'Actinopterygii', 'order': 'Esociformes'}),
            ('Q614', 70, 'Corvella', 'Corvella', 'Corvella', 'Aves', 'Passeriformes',
             {**exact, 'rank': 'GENUS', 'class': 'Aves', 'order': 'Passeriformes'}, 'Q34740'),
            ('Q615', 70, 'Ardeola', 'Marsh heron', 'Sumpfreiher', 'Aves', 'Pelecaniformes',
             {**exact, 'rank': 'GENUS', 'class': 'Aves', 'order': 'Pelecaniformes'}, 'Q34740'),
            ('Q616', 70, 'Pelecanoides', 'Diving petrel', 'Lummensturmvögel', 'Aves', 'Procellariiformes',
             {**exact, 'rank': 'GENUS', 'class': 'Aves', 'order': 'Procellariiformes'}, 'Q34740'),
            ('Q627', 70, 'Nectarinia', 'Sunbird', 'Nektarvögel', 'Aves', 'Passeriformes', None, 'Q34740'),
            ('Q628', 70, 'Linyphia', 'Sheetweaver', 'Baldachinspinnen', 'Arachnida', 'Araneae', None, 'Q34740'),
            ('Q630', 70, 'Panurella', 'Reedling', 'Bartmeisen', 'Aves', 'Passeriformes',
             {**exact, 'rank': 'SPECIES', 'class': 'Aves', 'order': 'Passeriformes'}, 'Q34740'),
            ('Q631', 60, 'Lacerta arenaria', 'Sandcreeper', 'Sandkriecher', 'Reptilia', 'Squamata',
             {**exact, 'class': 'Reptilia', 'order': 'Squamata', 'family': 'Lacertidae'}),
            ('Q632', 75, 'Lacerta dunalis', 'Sandcreeper', 'Sandkriecher', 'Reptilia', 'Squamata',
             {**exact, 'class': 'Reptilia', 'order': 'Squamata', 'family': 'Lacertidae'}),
            ('Q633', 72, 'Lacerta ripae', 'Sandcreeper', 'Sandkriecher', 'Reptilia', 'Squamata',
             {**exact, 'class': 'Reptilia', 'order': 'Squamata', 'family': 'Lacertidae'}),
            ('Q623', 55, 'Homo fictus', 'Townfolk', 'Stadtvolk', 'Mammalia', 'Primates',
             {**exact, 'class': 'Mammalia', 'order': 'Primates'}),
            ('Q624', 70, 'Phasma', 'Ghostgerm', 'Geisterkeim', None, None, None, 'Q146481'),
            ('Q617', 70, 'Vermis nullus', 'Nullworm', 'Nullwurm', None, None, None),
            ('Q618', 50, 'Equus pallidus domesticus', 'Stablerunner', 'Stallläufer', None, None,
             {**exact, 'class': 'Mammalia', 'order': 'Perissodactyla'}, 'Q68947')]
    answer(d / 'taxa.json', [{'t': uri(t), 'sl': lit(str(sl))} for t, sl, *_ in taxa])
    facts, above = [], []

    def chain(t, cls, order):
        for a, ar, aname in (('Q729', 'Q36732', 'Animalia'), ('Q9' + t[1:], 'Q37517', cls),
                             ('Q8' + t[1:], 'Q36602', order)):
            above.append({'t': uri(t), 'a': uri(a), 'ar': uri(ar), 'aname': lit(aname)})

    for t, sl, name, en, de, cls, order, gbif, *rk in taxa:
        facts.append({'t': uri(t), 'name': lit(name), 'rank': uri(rk[0] if rk else 'Q7432'), 'en': lit(en),
                      'de': lit(de)})
        if cls:
            chain(t, cls, order)
        if gbif:
            (d / 'gbif').mkdir(exist_ok=True)
            (d / 'gbif' / f'{t}.json').write_text(json.dumps(gbif))
    answer(d / 'taxon-facts-0.json', facts)
    answer(d / 'taxon-above-0.json', above)
    # the taxon of Q618's species name (NAMED), with its chain
    answer(d / 'taxon-names.json', [{'name': lit('Equus pallidus'), 'p': uri('Q619')},
                                    {'name': lit('Phasma'), 'p': uri('Q625')}])
    facts, above = [{'t': uri('Q619'), 'name': lit('Equus pallidus'), 'rank': uri('Q7432')},
                    {'t': uri('Q625'), 'name': lit('Phasma'), 'rank': uri('Q34740')}], []
    chain('Q619', 'Mammalia', 'Perissodactyla')
    chain('Q625', 'Insecta', 'Phasmatodea')
    answer(d / 'taxon-facts-n-0.json', facts)
    answer(d / 'taxon-above-n-0.json', above)
    # an organism known by a common name (COMMON), linked to a species GBIF calls a synonym, its subspecies and a
    # species without a chain (no group: no other group)
    answer(d / 'common.json', [{'c': uri('Q620'), 'sl': lit('75'), 'how': lit('known'), 't': uri(t)}
                               for t in ('Q621', 'Q622', 'Q626')])
    facts = [{'t': uri('Q620'), 'en': lit('Yardhen'), 'de': lit('Hofhenne')},
             {'t': uri('Q621'), 'name': lit('Gallus fictus'), 'rank': uri('Q7432')},
             {'t': uri('Q622'), 'name': lit('Gallus fictus domesticus'), 'rank': uri('Q68947')},
             {'t': uri('Q626'), 'name': lit('Gallus incertus'), 'rank': uri('Q7432')}]
    above = []
    chain('Q621', 'Aves', 'Galliformes')
    chain('Q622', 'Aves', 'Galliformes')
    answer(d / 'taxon-facts-c-0.json', facts)
    answer(d / 'taxon-above-c-0.json', above)
    (d / 'gbif' / 'Q621.json').write_text(json.dumps({'matchType': 'EXACT', 'status': 'SYNONYM', 'class': 'Aves'}))
    (d / 'gbif' / 'Q622.json').write_text(json.dumps({**exact, 'class': 'Aves', 'order': 'Galliformes'}))
    # planets: the fixed order; the axis in metres; a dwarf planet farther out is none
    rows = []
    for p, en, de, au in PLANETS + [('Q339', 'Pluto', 'Pluto', 39.5)]:
        if swap and p == 'Q313':
            au = 1.1
        rows.append({'p': uri(p), 'type': uri('Q634' if p != 'Q339' else 'Q12802'),
                     'typeEn': lit('planet' if p != 'Q339' else 'dwarf planet'), 'en': lit(en), 'de': lit(de),
                     'sl': lit('200'), 'axis': lit(str(au * AU))})
    answer(d / 'planets.json', rows)
    # moons: moon, planet, en, de
    moons = [('Q701', 'Q319', 'Orvane', 'Orvane'), ('Q702', 'Q319', 'S/2003 J 2', 'S/2003 J 2'),
             ('Q703', 'Q319', 'Kelmis', 'Kelmis'), ('Q405', 'Q2', 'Moon', 'Mond'), ('Q704', 'Q319', 'Tavrin', 'Tavrin')]
    answer(d / 'moons.json', [{'m': uri(m), 'p': uri(p), 'rank': rank(), 'type': uri('Q2537'), 'sl': lit('50'),
                               'en': lit(en), 'de': lit(de)} for m, p, en, de in moons])
    (d / 'jpl-discovery.html').write_text(
        '<table><thead><tr><th>IAU<br>number</th><th>IAU<br>name</th><th>year</th></tr></thead>\n'
        '<tr><td colspan="6">Satellites of  Jupiter:\n    1</td></tr>\n<tr><td>I</td><td>Orvane</td><td>1610</td></tr>\n'
        '<tr><td colspan="6">Satellites of  Saturn:</td></tr>\n<tr><td>I</td><td>Kelmis</td><td>1655</td></tr>\n'
        '<tr><td colspan="6">Satellites of Dwarf Planet Pluto:</td></tr>\n<tr><td>I</td><td>Charon</td><td>1978</td></tr>'
        '</table>\n')
    # stars: star, en, de, constellation, HR code
    stars = [('Q801', 'Kessrin', 'Kessrin', 'Q901', '11'), ('Q802', 'Alpha Dovri', 'Alpha Dovri', 'Q901', '12'),
             ('Q803', 'Pellux', 'Pellux', 'Q901', '13'), ('Q804', 'Varne', 'Varne', 'Q902', '14'),
             ('Q805', 'Varne', 'Varne', 'Q902', '15'), ('Q806', 'Quellan', 'Quellan', 'Q901', '16'),
             ('Q807', 'T Lantern', 'T Laterne', 'Q901', '17'), ('Q808', 'q Lantern', 'q Laterne', 'Q901', '18'),
             ('Q809', 'Morrow', 'Morrow', 'Q902', '19'), ('Q810', 'Aurel', 'Aurel', 'Q901', '20'),
             ('Q811', 'Bessa', 'Bessa', 'Q901', '21'), ('Q812', 'Corra', 'Corra', 'Q901', '22'),
             ('Q813', 'Dalen', 'Dalen', 'Q901', '23'), ('Q814', 'Esker', 'Esker', 'Q901', '24'),
             ('Q815', 'Fennel', 'Fennel', 'Q901', '25'), ('Q816', 'Gorse', 'Gorse', 'Q902', '26'),
             ('Q817', 'Halden', 'Halden', 'Q901', '27'), ('Q820', 'Ilsa', 'Ilsa', 'Q902', '28'),
             ('Q821', 'Joran', 'Joran', 'Q902', '29'), ('Q822', 'Kestel', 'Kestel', 'Q902', '30'),
             ('Q823', 'Lorn', 'Lorn', 'Q902', '31'), ('Q824', 'Mirren', 'Mirren', 'Q902', '32')]
    star_sl = {'Q806': '12', 'Q810': '40', 'Q811': '39', 'Q812': '38', 'Q813': '37', 'Q814': '31', 'Q815': '30',
               'Q816': '45', 'Q817': '50', 'Q820': '35', 'Q821': '34', 'Q822': '33', 'Q823': '32', 'Q824': '29'}
    answer(d / 'stars.json', [{'s': uri(s), 'sl': lit(star_sl.get(s, '30')), 'code': lit(f'HR {hr}')}
                              for s, *_, hr in stars])
    answer(d / 'stars-famous.json', [])
    sf, sl_ = [], []
    for s, en, de, c, hr in stars:
        sf += [{'s': uri(s), 'c': uri(c), 'rank': rank()}, {'s': uri(s), 'type': uri('Q523')},
               {'s': uri(s), 'cat': lit('Bright Star Catalogue'), 'code': lit(f'HR {hr}')}]
        sl_.append({'x': uri(s), 'sl': lit(star_sl.get(s, '30')), 'en': lit(en), 'de': lit(de)})
    answer(d / 'star-facts-0.json', sf)
    answer(d / 'star-labels-0.json', sl_)
    answer(d / 'types-0.json', [{'type': uri('Q523'), 'star': lit('true'), 'moon': lit('false')},
                                {'type': uri('Q2537'), 'star': lit('false'), 'moon': lit('true')}])
    answer(d / 'constellations.json', [
        {'c': uri('Q901'), 'sl': lit('80'), 'en': lit('Lantern'), 'de': lit('Laterne'), 'short': lit('Lan')},
        {'c': uri('Q902'), 'sl': lit('80'), 'en': lit('Anchor'), 'de': lit('Anker'), 'short': lit('Anc')}])
    cat = [bsc(11, 'Lan', 1011, 40), bsc(12, 'Lan', 1012, 42), bsc(13, 'Anc', 1013, -30), bsc(14, 'Anc', 1014, -35),
           bsc(15, 'Anc', 1015, -38), bsc(16, 'Lan', 1016, 44),
           # a cluster in a chain, each star 1.5 degrees from the next along the declination (Q810 to Q814), and
           # one 2.5 degrees beyond its last (Q815); a star of the Anchor half a degree from the first (Q816), better
           # known than all of them, which would push the fourth out if it counted as one of them
           bsc(20, 'Lan', 1020, 40, (180, 2400)), bsc(21, 'Lan', 1021, 41, (180, 2490)),
           bsc(22, 'Lan', 1022, 43, (180, 2580)), bsc(23, 'Lan', 1023, 44, (180, 2670)),
           bsc(24, 'Lan', 1024, 46, (180, 2760)), bsc(25, 'Lan', 1025, 48, (180, 2910)),
           bsc(26, 'Anc', 1026, 40, (180, 2430)),
           # a star at Q811's declination, 120 minutes (30 degrees) of right ascension away, better known than the
           # cluster: it would push the fourth out if right ascension did not count
           bsc(27, 'Lan', 1027, 41, (300, 2490)),
           # a chain of five along the declination, each 1.5 degrees from the next, whose ids run against it: Q820
           # (-60), Q822, Q824, Q821, Q823 (-66); no two stars next in id order are within 2 degrees
           bsc(28, 'Anc', 1028, -60, (600, -3600)), bsc(29, 'Anc', 1029, -64, (600, -3870)),
           bsc(30, 'Anc', 1030, -61, (600, -3690)), bsc(31, 'Anc', 1031, -66, (600, -3960)),
           bsc(32, 'Anc', 1032, -63, (600, -3780))]
    (d / 'bsc5.dat.gz').write_bytes(gzip.compress(('\n'.join(cat) + '\n').encode('latin-1')))
    # paintings: work, en, de, painter, sitelinks, the museums' answers: AIC's artist_title, the Met's (name,
    # Wikidata id), Cleveland's (description, qualifier, a row of another role or None), the National Gallery's
    # (name, Wikidata id, prefix)
    paintings = [('Q1001', 'Harbour at Dusk', 'Hafen in der Dämmerung', 'Q1101', 40, {'aic': 'Ottilie Brannmark'}),
                 ('Q1002', 'Blue Orchard', 'Blauer Obstgarten', 'Q1102', 40, {'aic': 'Jonas Feldt'}),
                 ('Q1003', 'Still Life', 'Stillleben', 'Q1101', 40, {'aic': 'Ottilie Brannmark'}),
                 ('Q1004', 'The Mill Pond', 'Der Mühlteich', 'Q1103', 40, {'met': ('Jonas Feldt', 'Q1102')}),
                 ('Q1005', 'Brannmark Garden', 'Brannmarks Garten', 'Q1101', 40, {'aic': 'Ottilie Brannmark'}),
                 ('Q1006', 'Death of a Fox', 'Tod eines Fuchses', 'Q1103', 40, {'met': ('Lina Sorrel', 'Q1103')}),
                 ('Q1007', 'Morning by the River', 'Morgen am Fluss', 'Q1101', 40, {'aic': 'Ottilie Brannmark'}),
                 ('Q1008', 'Evening Bell', 'Abendglocke', 'Q1103', 40, {'nga': ('Lina Sorrel', 'Q1103', '')}),
                 ('Q1009', 'The Orchard Gate', 'Das Gartentor', 'Q1101', 40,
                  {'aic': 'Ottilie Brannmark',
                   'cma': ('Ottilie Brannmark (Nordland, 1840-1890)', 'attributed to', None)}),
                 ('Q1010', 'Snow on the Pier', 'Schnee auf dem Steg', 'Q1105', 40, {'aic': 'Harald Quist'}),
                 ('Q1011', 'Two Sisters Reading', 'Zwei lesende Schwestern', 'Q1103', 12,
                  {'cma': ('Lina Sorrel (Nordland, 1850-1900)', None, 'Hedda Lunn (Nordland, 1845-1900)')}),
                 ('Q1012', 'The Red Boat', 'Das rote Boot', 'Q1101', 15, {'met': ('Ottilie Brannmark', 'Q1101')}),
                 ('Q1013', 'Girl at a Window', 'Mädchen am Fenster', 'Q1103', 30,
                  {'nga': ('Lina Sorrel', 'Q1103', 'Workshop of')}),
                 ('Q1014', 'A Quiet Lane', 'Stille Gasse', 'Q1101', 40, {'aic': 'Hedda Lunn'}),
                 ('Q1015', 'The Ferry Landing', 'Die Fährstelle', 'Q1103', 40,
                  {'cma': (None, None, 'Hedda Lunn (Nordland, 1845-1900)')}),
                 ('Q1016', 'Bather by the Reeds', 'Badende am Schilf', 'Q1101', 40, {'aic': 'Ottilie Brannmark'}),
                 ('Q1017', 'Spring Morning', 'Frühlingsmorgen', 'Q1103', 40, {'aic': 'Lina Sorrel'}),
                 ('Q1018', 'Madonna in the Garden', 'Madonna im Garten', 'Q1101', 40, {'aic': 'Ottilie Brannmark'}),
                 ('Q1019', 'Fjord Morning', 'Fjordmorgen', 'Q1107', 30, {'aic': 'Arne Vik'}),
                 ('Q1020', 'The Birch Grove', 'Der Birkenhain', 'Q1107', 30, {'aic': 'Arne Vik'}),
                 ('Q1021', 'Winter Harbour', 'Winterhafen', 'Q1107', 25, {'aic': 'Arne Vik'}),
                 ('Q1022', 'Haymaking', 'Heuernte', 'Q1107', 25, {'aic': 'Arne Vik'})]
    # Wikidata's nudes (fetch.py's nudes answer): a genre that is the nude, a depicted kind of nude, nudity
    nudes = [('Q1016', 'genre', 'Q40446'), ('Q1017', 'depicts', 'Q27539800'), ('Q1018', 'depicts', 'Q10791')]
    # person, name, born, died, the German description (None: none); all painters by occupation
    people = [('Q1101', 'Ottilie Brannmark', 1840, 1890, 'norländische Malerin'),
              ('Q1102', 'Jonas Feldt', 1880, 1970, 'norländischer Maler'),
              ('Q1103', 'Lina Sorrel', 1850, 1900, 'norländische Radiererin, Malerin'),  # no painter before the
              # comma, but the painter of a kept painting: a choice all the same
              ('Q1104', 'Hedda Lunn', 1845, 1900, 'norländische Malerin'),        # of one painting
              ('Q1105', 'Harald Quist', 1842, 1912, 'norländischer Maler'),       # more written works than paintings
              ('Q1106', 'Greta Holm', 1848, 1910, 'norländische Schauspielerin'),  # no painter by the description
              ('Q1107', 'Arne Vik', 1852, 1920, 'norländischer Landschaftsmaler'),  # a painter inside a word (and
              # the painter of kept paintings)
              ('Q1108', 'Siri Dahl', 1846, 1915, 'norländische Künstlerin'),       # an artist
              ('Q1109', 'Elin Strand', 1849, 1911, 'norländische Schriftstellerin, Malerin und Kritikerin'),  # the
              # painter only after the first comma
              ('Q1110', 'Nils Berg', 1843, 1907, 'norländischer Professor für Malerei'),  # painting, no painter
              ('Q1111', 'Tor Lind', 1851, 1918, 'norländischer Dichter und Maler'),  # as many literary works as
              # paintings
              ('Q1112', 'Karin Ek', 1847, 1909, None),                              # no German description
              ('Q1113', 'Ola Fern', 1844, 1910, 'norländischer Porträtmaler'),      # a painter at a word's end
              ('Q1114', 'Rune Moss', 1845, 1912, 'Begründer der norländischen Malerschule'),  # no painter by the
              # description, a painter by the desk's painter line
              ('Q1115', 'Aki Mori', 1846, 1905, 'japanischer Maler'),   # a painter by the description, kept out of
              # every painting's wrong answers by the desk's nowrong line
              ('Q1116', 'Bo Lager', 1890, 1962, 'Begründer der norländischen Freskomalerei')]  # many paintings, no
              # painter by the description, died after 1955: a painter line on him stops make.py
    answer(d / 'museum-props.json', [{'p': uri('P9001'), 'l': lit('Cleveland Museum of Art ID'),
                                      'd': lit('identifier for works in the Cleveland Museum of Art')},
                                     {'p': uri('P9002'), 'l': lit('Cleveland Museum of Art person ID')}])
    for m in ('aic', 'met', 'nga', 'cma'):
        answer(d / f'paintings-{m}.json', [{'w': uri(w), 'wsl': lit(str(sl)), 'id': lit(m + w[1:])}
                                           for w, en, de, a, sl, at in paintings if m in at])
    born = {a: (b, dd) for a, _, b, dd, _ in people}
    makers, labels = [], []
    for w, en, de, a, sl, _ in paintings:
        b, dd = born[a]
        makers.append({'w': uri(w), 'p': lit('P170'), 'a': uri(a), 'rank': rank(), 'asl': lit('60'),
                       'birth': lit(f'{b}-01-01T00:00:00Z'), 'death': lit(f'{dd}-01-01T00:00:00Z')})
        labels.append({'x': uri(w), 'sl': lit(str(sl)), 'en': lit(en), 'de': lit(de)})
    for a, name, *_ in people:
        labels.append({'x': uri(a), 'sl': lit('60'), 'en': lit(name), 'de': lit(name)})
    answer(d / 'makers-0.json', makers)
    answer(d / 'people.json', [{'a': uri(a), 'asl': lit('60'), 'occ': uri('Q1028181'),
                                'birth': lit(f'{b}-01-01T00:00:00Z'), 'death': lit(f'{dd}-01-01T00:00:00Z')}
                               for a, _, b, dd, _ in people])
    answer(d / 'painter-descriptions-0.json', [{'a': uri(a), 'de': lit(de)} for a, *_, de in people if de])
    answer(d / 'nudes-0.json', [{'w': uri(w), 'p': lit(p), 'v': uri(v)} for w, p, v in nudes])
    answer(d / 'painter-works-0.json', [{'a': uri(a), 'n': lit(str(n))}
                                         for a, n in (('Q1101', 12), ('Q1102', 8), ('Q1103', 6), ('Q1104', 1),
                                                      ('Q1105', 7), ('Q1106', 9), ('Q1107', 6), ('Q1108', 5),
                                                      ('Q1109', 6), ('Q1110', 6), ('Q1111', 6), ('Q1112', 6),
                                                      ('Q1113', 6), ('Q1114', 6), ('Q1115', 6), ('Q1116', 8))])
    # written works: Q1101 two poems (a literary class), twenty notebooks that are poems and manuscripts too, five
    # letters (no literary class): 2 literary works against 12 paintings; Q1105 thirty novels against 7 paintings;
    # Q1111 six poems against 6 paintings
    rows = [('Q1101', f'Q2{n:03d}', 'Q9101') for n in range(2)]
    rows += [('Q1101', f'Q21{n:02d}', t) for n in range(20) for t in ('Q9101', 'Q9103')]
    rows += [('Q1101', f'Q22{n:02d}', 'Q9104') for n in range(5)]
    rows += [('Q1105', f'Q23{n:02d}', 'Q9102') for n in range(30)]
    rows += [('Q1111', f'Q24{n:02d}', 'Q9101') for n in range(6)]
    answer(d / 'author-work-types-0.json', [{'a': uri(a), 'w': uri(w), 't': uri(t)} for a, w, t in rows])
    # the classes above them: a poem and a novel are literary works, a notebook a manuscript (its class itself
    # counts, P279* of length 0)
    answer(d / 'work-classes-0.json', [{'t': uri(t), 'c': uri(c)} for t, c in (
        ('Q9101', 'Q7725634'), ('Q9102', 'Q7725634'), ('Q9103', 'Q87167'), ('Q7725634', 'Q7725634'))])
    answer(d / 'named-0.json', [])
    answer(d / 'work-types-0.json', [])
    answer(d / 'art-labels-0.json', labels)
    nga = []
    for w, en, de, a, sl, at in paintings:
        for site, says in at.items():
            k = site + w[1:]
            if site == 'nga':
                nga.append((k, en, says))
                continue
            (d / site).mkdir(exist_ok=True)
            body = {'aic': lambda: {'data': {'id': int(w[1:]), 'title': en, 'artist_title': says}},
                    'met': lambda: {'objectID': int(w[1:]), 'artistDisplayName': says[0], 'artistPrefix': '',
                                    'artistWikidata_URL': WD + says[1]},
                    'cma': lambda: {'data': {'id': int(w[1:]), 'title': en, 'creators': ([
                        {'description': says[0], 'qualifier': says[1], 'role': 'artist'}] if says[0] else []) + ([
                        {'description': says[2], 'qualifier': None, 'role': 'donor'}] if says[2] else [])}}}[site]()
            (d / site / f'{k}.json').write_text(json.dumps(body))
    nga_tables(d, nga)


def nga_tables(d, nga):
    """The National Gallery's three CSV tables as its open data writes them, for the objects NGA [(object id,
    title, (name, Wikidata id, prefix))]: each object's artist row, and a donor row that is no artist."""
    def write(name, head, rows):
        with (d / f'nga-{name}').open('w', newline='', encoding='utf-8') as f:
            w = csv.writer(f)
            w.writerow(head)
            w.writerows(rows)

    people = {}
    for _, _, (name, wd, _) in nga:
        people.setdefault(name, (str(9000 + len(people)), wd))
    people['Ada Gift'] = ('8999', '')
    write('objects.csv', ['objectid', 'title', 'attribution', 'classification', 'wikidataid'],
          [[k, title, f'{pre} {name}'.strip(), 'Painting', ''] for k, title, (name, _, pre) in nga])
    write('objects_constituents.csv', ['objectid', 'constituentid', 'displayorder', 'roletype', 'role', 'prefix',
                                       'suffix', 'displaydate', 'beginyear', 'endyear', 'country', 'zipcode'],
          [r for k, _, (name, _, pre) in nga
           for r in ([k, people[name][0], '1', 'artist', 'artist', pre, '', '', '', '', '', ''],
                     [k, '8999', '2', 'owner', 'donor', '', '', '', '', '', '', ''])])
    write('constituents.csv', ['constituentid', 'ulanid', 'preferreddisplayname', 'forwarddisplayname',
                               'wikidataid'],
          [[cid, '', name, name, wd] for name, (cid, wd) in people.items()])


def main():
    with tempfile.TemporaryDirectory() as t:
        t = pathlib.Path(t)
        tools = t / 'tools'
        tools.mkdir()
        for name in ('make.py', 'queries.py'):
            shutil.copy(HERE / name, tools / name)
        # five animals per group asked of GBIF, not 80: the sixth mammal of the tiny snapshot is beyond them (r15)
        qp = tools / 'queries.py'
        if 'GBIF_PER_GROUP = 80\n' not in qp.read_text():
            sys.exit('queries.py: GBIF_PER_GROUP = 80 not found; the test cannot lower it')
        qp.write_text(qp.read_text().replace('GBIF_PER_GROUP = 80\n', 'GBIF_PER_GROUP = 5\n'))
        # seven paintings wanted, not 40: the bar stops at the first step where seven of the tiny snapshot pass,
        # exactly seven at 15 once the cap of three per painter has dropped the fourth of Q1107
        mp = tools / 'make.py'
        want40 = 'PAINT_STEPS, PAINT_WANT = (20, 15, 12, Q.PAINT_SL_FLOOR), 40\n'
        if want40 not in mp.read_text():
            sys.exit('make.py: the paintings\' fame steps not found; the test cannot lower the number wanted')
        mp.write_text(mp.read_text().replace(want40, want40.replace('), 40', '), 7')))
        (tools / 'desk.tsv').write_text(DESK)
        make_text = mp.read_text()
        check = t / 'export-check'
        check.write_text('def line_hits(path, line):\n'
                         f'    return ["refused"] if {REFUSED!r} in line.lower() else []\n')
        raw(t / 'raw')
        raw2(t / 'raw')
        src = t / 'source'
        src.mkdir()
        (src / 'accepted.tsv').write_text('# fact id\twhat\twhy\n')
        (src / 'labels.tsv').write_text('# item:language\tlabel\twhy\nQ615:de\tSumpfreiher\tone bird, not the group\n'
                                        'Q627:de\tNektarsauger\tone bird\nQ628:de\tBaldachinspinne\tone spider\n'
                                        'Q630:de\tRöhrichtling\tone bird\n')
        cmd = [sys.executable, '-I', str(tools / 'make.py'), str(t / 'raw'), str(src), str(check)]
        run = subprocess.run(cmd, capture_output=True, text=True)
        if run.returncode != 0:
            sys.exit(f'make.py over the tiny snapshot failed:\n{run.stdout}{run.stderr}')
        got, never = {}, {}
        for line in (src / 'verdicts.tsv').read_text().splitlines()[1:]:
            fid, v, nev = line.split('\t')
            got[fid], never[fid] = v, nev.split(',')
        bad = [f'{fid}: {got.get(fid, "no verdict")}, want {v}' for fid, v in WANT.items() if got.get(fid) != v]
        if bad:
            sys.exit('stage 1 over the tiny snapshot:\n' + '\n'.join(bad))
        kept = sorted(f for f, v in got.items() if v == 'kept' and not f.startswith(('country:', 'planet:')))
        want = sorted(f for f, v in WANT.items() if v == 'kept' and not f.startswith('planet:'))
        if kept != want:
            sys.exit(f'stage 1 over the tiny snapshot: kept {kept}, want only {want}')
        planets = [f for f, v in got.items() if f.startswith('planet:') and v == 'kept']
        if sorted(planets) != sorted(f'planet:{p}:{n}' for n, (p, *_) in enumerate(PLANETS, 1)):
            sys.exit(f'stage 1 over the tiny snapshot: planets {planets}, want the eight in their order')
        if NEVER[1] not in never.get(NEVER[0], []):
            sys.exit(f'stage 1 over the tiny snapshot: the never list of {NEVER[0]} is {never.get(NEVER[0])}, '
                     f'without the desk\'s {NEVER[1]}')
        marks = [line.split('\t')[:2] for line in (src / 'marks.tsv').read_text().splitlines()[1:]]
        want = [['animal:Q618:mammal', 'child'], ['animal:Q631:reptile', 'child'], ['element:Q501', 'child'],
                ['animal:Q602:mammal', 'surprising'],
                ['animal:Q611:reptile', 'surprising'], ['border:Q101:Q103', 'surprising']]
        if marks != want:
            sys.exit(f'stage 1 over the tiny snapshot: marks {marks}, want only {want}')
        # the second pack's tables: the confused group, the halves of the sky, the people who may be choices
        for name, want in (('animals.tsv', ['Q601\tmammal\t-', 'Q602\tmammal\tfish', 'Q611\treptile\tamphibian',
                                            'Q615\tbird\t-', 'Q618\tmammal\t-', 'Q620\tbird\t-',
                                            'Q631\treptile\t-']),
                           ('constellations.tsv', ['Q901\tN', 'Q902\tS']),
                           ('people.tsv', ['Q1101\tpainter\t1840', 'Q1103\tpainter\t1850', 'Q1107\tpainter\t1852',
                                           'Q1108\tpainter\t1846', 'Q1111\tpainter\t1851',
                                           'Q1113\tpainter\t1844', 'Q1114\tpainter\t1845'])):
            rows = (src / name).read_text().splitlines()[1:]
            if name == 'animals.tsv':
                rows = [r for r in rows if got.get('animal:' + ':'.join(r.split('\t')[:2])) == 'kept']
            if rows != want:
                sys.exit(f'stage 1 over the tiny snapshot: {name} {rows}, want {want}')
        if 'Q1102' in (src / 'people.tsv').read_text():
            sys.exit('stage 1 over the tiny snapshot: people.tsv offers a painter who died in 1970')
        if 'Q1104' in (src / 'people.tsv').read_text():
            sys.exit('stage 1 over the tiny snapshot: people.tsv offers a painter of one painting')
        if 'Q1105' in (src / 'people.tsv').read_text():
            sys.exit('stage 1 over the tiny snapshot: people.tsv offers a painter with more written works than '
                     'paintings')
        if 'Q1106' in (src / 'people.tsv').read_text():
            sys.exit('stage 1 over the tiny snapshot: people.tsv offers an actress whose item says painter')
        for a, why in (('Q1109', 'a writer whose description names painting only after its first comma'),
                       ('Q1110', 'a professor of painting, no painter by the description'),
                       ('Q1112', 'a person without a German description')):
            if a in (src / 'people.tsv').read_text():
                sys.exit(f'stage 1 over the tiny snapshot: people.tsv offers {why}')
        review_text = (src / 'review.txt').read_text()
        for line in ('Elin Strand is no wrong answer: the German description names no painter before its first comma',
                     'Nils Berg is no wrong answer: the German description names no painter before its first comma',
                     'Karin Ek is no wrong answer: the German description names no painter before its first comma ("")',
                     'Rune Moss is a wrong answer as a painter by the desk\'s line, though the German description '
                     'names no painter before its first comma ("Begründer der norländischen Malerschule"): the founder '
                     'of a school of painting, a painter by his works',
                     'Lina Sorrel is a choice as the painter of a kept painting, though the German description names '
                     'no painter before its first comma ("norländische Radiererin, Malerin")',
                     'painter:Q1022:Q1107 dropped (r15): the 3 best known works of Arne Vik stay (sitelinks: Fjord '
                     'Morning 30, The Birch Grove 30, Winter Harbour 25), not this one (25)',
                     'Aki Mori is a wrong answer of no painting by the desk\'s line ("japanischer Maler"): a painter '
                     'of a tradition no painting of the bank shows'):
            if line not in review_text:
                sys.exit(f'stage 1 over the tiny snapshot: review.txt does not say: {line}')
        for name in ('Ottilie Brannmark', 'Lina Sorrel', 'Arne Vik'):      # the painters of kept paintings
            if f'{name} is no wrong answer' in review_text:
                sys.exit(f'stage 1 over the tiny snapshot: review.txt says {name}, the painter of a kept painting, '
                         f'is no wrong answer')
        # an English animal name in one form
        items = {r.split('\t')[0]: r.split('\t')[2] for r in (src / 'items.tsv').read_text().splitlines()[1:]}
        if items.get('Q611') != 'Great Komodo mudjaw':
            sys.exit(f'stage 1 over the tiny snapshot: the English name of Q611 is {items.get("Q611")!r}, want '
                     f'\'Great Komodo mudjaw\'')
        if 'painter:Q1018:Q1101 kept: Wikidata says it depicts nudity' not in (src / 'review.txt').read_text():
            sys.exit('stage 1 over the tiny snapshot: review.txt does not name the painting that depicts nudity')
        bar = 'the fame bar: 6 works with 20 sitelinks or more, 7 works with 15 sitelinks or more'
        if bar not in (src / 'review.txt').read_text():
            sys.exit(f'stage 1 over the tiny snapshot: review.txt does not give the fame bar\'s steps ({bar})')
        # the two readers of the planets disagree: the maker stops and writes nothing
        before = (src / 'verdicts.tsv').read_text()
        shutil.rmtree(t / 'raw')
        raw(t / 'raw')
        raw2(t / 'raw', swap=True)
        run = subprocess.run(cmd, capture_output=True, text=True)
        if run.returncode == 0 or 'the two readers of the planets disagree' not in run.stderr:
            sys.exit(f'stage 1 over the tiny snapshot: Venus beyond the Earth did not stop make.py:\n'
                     f'{run.stdout[-300:]}{run.stderr}')
        if (src / 'verdicts.tsv').read_text() != before:
            sys.exit('stage 1 over the tiny snapshot: make.py stopped on the planets but wrote verdicts.tsv')
        shutil.rmtree(t / 'raw')
        raw(t / 'raw')
        raw2(t / 'raw')
        for name in ('items.tsv', 'review.txt', 'verdicts.tsv'):
            if REFUSED in (src / name).read_text().lower():
                sys.exit(f'stage 1 over the tiny snapshot: {name} holds the refused word')
        # A desk line that does nothing must stop the maker, not pass unseen.
        for line, says in IDLE:
            (tools / 'desk.tsv').write_text(DESK + line)
            run = subprocess.run(cmd, capture_output=True, text=True)
            if run.returncode == 0 or says not in run.stderr:
                sys.exit(f'stage 1 over the tiny snapshot: the desk line {line.strip()!r} did not stop make.py '
                         f'with {says!r}:\n{run.stdout[-300:]}{run.stderr}')
        # A labels.tsv line that names no item of the snapshot stops the maker, which writes nothing.
        (tools / 'desk.tsv').write_text(DESK)
        labels_text = (src / 'labels.tsv').read_text()
        (src / 'labels.tsv').write_text(labels_text + 'Q1999:de\tNiemand\tan item the snapshot does not hold\n')
        run = subprocess.run(cmd, capture_output=True, text=True)
        if run.returncode == 0 or 'labels.tsv: Q1999:de names no item of the snapshot' not in run.stderr:
            sys.exit(f'stage 1 over the tiny snapshot: a labels.tsv line of no item did not stop make.py:\n'
                     f'{run.stdout[-300:]}{run.stderr}')
        if (src / 'verdicts.tsv').read_text() != before:
            sys.exit('stage 1 over the tiny snapshot: make.py stopped on labels.tsv but wrote verdicts.tsv')
        (src / 'labels.tsv').write_text(labels_text)
        # More than CLASSICS children's animals often taken for another group stop the maker: here none may be,
        # and the desk names the dolphin a child's animal.
        mp.write_text(make_text.replace('CLASSICS = 8\n', 'CLASSICS = 0\n'))
        if mp.read_text() == make_text:
            sys.exit('make.py: CLASSICS = 8 not found; the test cannot lower it')
        (tools / 'desk.tsv').write_text(DESK + 'child\tanimal:Q602:mammal\ta classic of school\n')
        run = subprocess.run(cmd, capture_output=True, text=True)
        if run.returncode == 0 or 'often taken for another group, at most 0' not in run.stderr:
            sys.exit(f'stage 1 over the tiny snapshot: a classic beyond CLASSICS did not stop make.py:\n'
                     f'{run.stdout[-300:]}{run.stderr}')
    print(f'stage 1 over a tiny snapshot: r3 to r15 each drop their fact, {sum(v == "kept" for v in WANT.values())} '
          f'facts kept, the desk marks a border surprising, an element and an animal child and keeps a country out of a '
          f'border, '
          f'GBIF marks a mammal and a reptile surprising ({len(WANT)} facts); the two readers of the planets disagree and make.py '
          f'stops; {len(IDLE)} desk lines that do nothing stop make.py; a classic beyond CLASSICS stops make.py; a labels.tsv '
          f'line of no item stops make.py')


if __name__ == '__main__':
    main()
