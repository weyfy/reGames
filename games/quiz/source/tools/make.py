"""Stage 1, part two: the drop rules, the check against the second sources, and the snapshot (README.md).

    python3 -I make.py RAW SOURCE EXPORTCHECK

RAW is the folder fetch.py filled. SOURCE is games/quiz/source/: this writes its reduced TSVs, SOURCES,
verdicts.tsv, marks.tsv and review.txt, and reads accepted.tsv, labels.tsv and tools/desk.tsv (people write those).
EXPORTCHECK is the repository's public export check (bin/games-paper-export): its refused words are read at
run time and never written down here. No network.

A fact id is KIND:SUBJECT[:ANSWER] with Wikidata item ids: country:Q865, capital:Q183:Q64, border:Q183:Q40
(the smaller number first), continent:Q183:Q46, element:Q556, work:Q480:Q692.
"""
import csv
import gzip
import hashlib
import importlib.machinery
import importlib.util
import itertools
import json
import math
import pathlib
import re
import sys
import unicodedata
from collections import Counter, defaultdict

sys.dont_write_bytecode = True
RAW, SRC, EXPORT = (pathlib.Path(a) for a in sys.argv[1:4])
csv.field_size_limit(10 ** 8)

_here = pathlib.Path(__file__).resolve().parent
_spec = importlib.util.spec_from_file_location('queries', _here / 'queries.py')
Q = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(Q)
_l = importlib.machinery.SourceFileLoader('gpe', str(EXPORT))
gpe = importlib.util.module_from_spec(importlib.util.spec_from_loader('gpe', _l))
_l.exec_module(gpe)

qid, val, rank_of, num_key = Q.qid, Q.val, Q.rank_of, Q.num_key


def refused(s):
    """True when the public export check refuses a word of s (the word itself is never shown or written)."""
    return bool(s) and bool(gpe.line_hits('games/quiz/source/items.tsv', s))


def B(name):
    return json.loads((RAW / f'{name}.json').read_bytes())['results']['bindings']


def Bs(prefix):
    out, i = [], 0
    while (RAW / f'{prefix}-{i}.json').exists():
        out += B(f'{prefix}-{i}')
        i += 1
    return out


def item(u):
    return qid(u) if u and Q.is_item(u) else None


def fold(s):
    """Lower case, accents off, ß as ss: the form the give-away rule and the name match compare."""
    s = (s or '').replace('ß', 'ss').replace('ẞ', 'ss')
    s = unicodedata.normalize('NFKD', s)
    return ''.join(ch for ch in s if not unicodedata.combining(ch)).lower()


def words(s):
    return re.findall(r'[a-z]+', fold(s))


def joined(s):
    return ''.join(re.findall(r'[a-z0-9]+', fold(s)))


# The give-away rule (r11), the same as stage 2's: a word of four letters or more in both subject and answer,
# outside these common words (English and German, in folded form).
STOP = {'republic', 'democratic', 'central', 'united', 'islands', 'island', 'kingdom', 'saint', 'city', 'state',
        'states', 'republik', 'demokratische', 'demokratischen', 'zentral', 'zentrale', 'zentralen', 'vereinigte',
        'vereinigten', 'inseln', 'insel', 'konigreich', 'sankt', 'stadt', 'staat', 'staaten'}


def gives_away(subj, right):
    a = {w for w in words(subj) if len(w) >= 4} - STOP
    return bool(a & {w for w in words(right) if len(w) >= 4})


# ------------------------------------------------------------------------------------------------ inputs of people
def read_tsv(path, n):
    rows = []
    if path.exists():
        for i, line in enumerate(path.read_text().splitlines(), 1):
            if not line.strip() or line.startswith('#'):
                continue
            f = line.split('\t')
            if len(f) != n or not all(f):
                sys.exit(f'{path.name}:{i}: {n} fields, none empty')
            rows.append(f)
    return rows


DESK = defaultdict(dict)       # rule -> {fact id or item: reason}
for rule, fid, why in read_tsv(_here / 'desk.tsv', 3):
    if rule not in ('r8', 'r9', 'surprising', 'never', 'child', 'painter', 'nowrong'):
        sys.exit(f'desk.tsv: rule {rule}?')
    if fid in DESK[rule]:
        sys.exit(f'desk.tsv: {rule} {fid} twice')
    DESK[rule][fid] = why
# never: fact id -> the items the desk keeps out of its choices
DESK_NEVER = defaultdict(set)
for key in DESK['never']:
    fact, _, q = key.partition('/')
    if not re.fullmatch(r'Q[0-9]+', q):
        sys.exit(f'desk.tsv: never {key} is no fact/item')
    DESK_NEVER[fact].add(q)
ACCEPTED = {f[0]: f[1] for f in read_tsv(SRC / 'accepted.tsv', 3)}
OVER = {}
for key, label, why in read_tsv(SRC / 'labels.tsv', 3):
    q, lang = key.split(':')
    OVER[(q, lang)] = label

# ------------------------------------------------------------------------------------------------ labels and fame
LAB = {}        # item -> {'en','de','mul'}
SL = {}         # item -> sitelinks
ALT = defaultdict(set)


def note_item(q, sl=None, en=None, de=None, mul=None):
    if not q:
        return
    d = LAB.setdefault(q, {'en': None, 'de': None, 'mul': None})
    for k, t in (('en', en), ('de', de), ('mul', mul)):
        d[k] = d[k] or t
    if sl is not None:
        SL[q] = int(sl)


def label(q, lang):
    """labels.tsv first, then the snapshot's label in the language, then its "mul" label (as stage 2 does)."""
    if q in HIT:
        return None
    d = LAB.get(q, {})
    return OVER.get((q, lang)) or d.get(lang) or d.get('mul')


def shown(q):
    """A label for review.txt: English, or the id when it has none or the export check refuses it."""
    return label(q, 'en') or q


counts = defaultdict(Counter)
verdicts = {}                  # fact id -> (verdict, never ids)
SURPRISING = {}                # kept fact id -> why it surprises: never a question for children (marks.tsv)
DESK_USED = defaultdict(set)   # rule -> the desk's ids a fact took (r8, r9); a line no fact took stops the run
DESK_IDLE = []                 # never lines whose item the sources had put on the fact's never list already
review = defaultdict(list)


def verdict(kind, fid, v, never=()):
    if fid in verdicts:
        return
    src = {n for n in never if n}
    DESK_IDLE.extend(f'{fid}/{q}' for q in sorted(DESK_NEVER.get(fid, set()) & src, key=num_key))
    verdicts[fid] = (v, sorted(src | DESK_NEVER.get(fid, set()), key=num_key))
    counts[kind][v] += 1


def labels_rule(*qs):
    """r12 before r6: an item whose label the export check refuses has no label in the snapshot at all."""
    if any(q in HIT for q in qs):
        return 'r12'
    if any(not label(q, l) for q in qs for l in ('en', 'de')):
        return 'r6'
    return None


def give_away_rule(subj, right):
    """The language in which the subject gives the right answer away: its own ('en', 'de'), or across the two
    ('en>de': the English subject shares a word with the German answer, as stage 2 checks too)."""
    for l in ('en', 'de'):
        if gives_away(label(subj, l), label(right, l)):
            return l
    for l, o in (('en', 'de'), ('de', 'en')):
        if gives_away(label(subj, l), label(right, o)):
            return f'{l}>{o}'
    return None


def give_line(fid, subj, right, l):
    """review.txt's line for a give-away in language l (give_away_rule)."""
    a, _, b = l.partition('>')
    return f'{fid} ({l}): "{label(subj, a)}" and "{label(right, b or a)}"'


# ------------------------------------------------------------------------------------------------ check sources
GEO = {}
for line in (RAW / 'countryInfo.txt').read_text(encoding='utf-8').splitlines():
    if line.startswith('#') or not line.strip():
        continue
    f = line.split('\t')
    GEO[f[0]] = {'capital': f[5], 'continent': f[8], 'neighbours': set(filter(None, f[17].split(',')))}
PUBCHEM = {}
with open(RAW / 'pubchem-periodictable.csv', newline='', encoding='utf-8') as f:
    for row in csv.DictReader(f):
        PUBCHEM[int(row['AtomicNumber'])] = row['Symbol']
PG_ROLE = re.compile(r'\[([^\]]*)\]')   # a role: [Translator]; parentheses hold the full first names
PG_BY_ID, PG_BY_TITLE = {}, defaultdict(list)
with open(RAW / 'pg_catalog.csv', newline='', encoding='utf-8') as f:
    for row in csv.DictReader(f):
        if row['Type'] != 'Text':
            continue
        people = []
        for a in row['Authors'].split(';'):
            a = a.strip()
            if not a:
                continue
            m = PG_ROLE.search(a)
            role = m.group(1).strip() if m else ''
            name = re.sub(r'\([^)]*\)', '', PG_ROLE.sub('', a)).strip()
            people.append((name, role))
        PG_BY_ID[row['Text#']] = people
        PG_BY_TITLE[joined(re.split(r'[:;\n]', row['Title'])[0])].append(people)

# ------------------------------------------------------------------------------------------------ countries
members, parts = B('members'), B('member-parts')
member_of, notes = Q.resolve(members, parts)
COUNTRIES = sorted(set(member_of.values()), key=num_key)
if len(COUNTRIES) != 193:
    sys.exit(f'{len(COUNTRIES)} member countries before the drop rules, not 193: see the members answer')
ms = Q.membership(members)
for what, c, x in notes:
    if what == 'followed':
        review['countries'].append(f'membership held by {c} ({ms[c]["en"]}), followed to its part {x} '
                                   f'(the same capital); the part counts')
    elif what == 'not sovereign':
        review['countries'].append(f'member item {c} ({ms[c]["en"]}) is not typed a sovereign state: not '
                                   f'counted (its sovereign state is counted on its own item)')
    else:
        review['countries'].append(f'member item {c} ({ms[c]["en"]}) has no ISO code and no part with its '
                                   f'capital: LOST')
# r0: an item with an ISO code whose memberships all ended (it was a member once and is not now).
for c, m in sorted(ms.items(), key=lambda kv: num_key(kv[0])):
    if m['iso'] and not m['current'] and m['sov'] and c not in COUNTRIES:
        verdict('countries', f'country:{c}', 'r0')
        review['countries'].append(f'country:{c} dropped (r0): its UN membership has ended')

ISO, ISO_Q = {}, {}
caps = defaultdict(list)       # country -> capital statements (cap, rank, ended, disputed)
for x in B('countries'):
    c = qid(val(x, 'c'))
    ISO[c] = val(x, 'iso')
    ISO_Q[val(x, 'iso')] = c
    note_item(c, val(x, 'csl'), val(x, 'cEn'), val(x, 'cDe'), val(x, 'cMul'))
    cap = item(val(x, 'cap'))
    if cap:
        note_item(cap, val(x, 'capsl'), val(x, 'capEn'), val(x, 'capDe'), val(x, 'capMul'))
        st = (cap, rank_of(x), 'end' in x, 'disp' in x)
        if st not in caps[c]:
            caps[c].append(st)
for x in B('capital-names'):
    ALT[qid(val(x, 'x'))].add(val(x, 'alt'))

# The continents (P30): the six of the kind, Oceania under one item.
SIX = {'Q15': 'AF', 'Q48': 'AS', 'Q46': 'EU', 'Q49': 'NA', 'Q18': 'SA', 'Q55643': 'OC'}
SAME = {'Q538': 'Q55643', 'Q3960': 'Q55643'}
SIX_Q = {v: k for k, v in SIX.items()}
conts = defaultdict(list)
for x in B('continents'):
    c, k = qid(val(x, 'c')), item(val(x, 'k'))
    if k:
        note_item(k, val(x, 'ksl'), val(x, 'kEn'), val(x, 'kDe'), val(x, 'kMul'))
        conts[c].append((k, rank_of(x), 'end' in x))

elements = defaultdict(lambda: {'sym': set(), 'num': set()})
for x in B('elements'):
    e = qid(val(x, 'e'))
    note_item(e, val(x, 'sl'), val(x, 'eEn'), val(x, 'eDe'), val(x, 'eMul'))
    if 'sym' in x:
        elements[e]['sym'].add((val(x, 'sym'), rank_of(x, 'symRank')))
    if 'num' in x:
        elements[e]['num'].add((val(x, 'num'), rank_of(x, 'numRank')))

works = {qid(val(x, 'w')): int(val(x, 'wsl')) for x in B('works')}
wauth = defaultdict(set)       # work -> (author or None for unknown value, rank)
death = defaultdict(set)       # author -> death years
pg = defaultdict(set)
for x in Bs('work-authors'):
    w = qid(val(x, 'w'))
    a = item(val(x, 'a'))
    wauth[w].add((a, rank_of(x)))
    if a and 'death' in x:
        m = re.match(r'([+-]?\d+)-', val(x, 'death'))
        death[a].add(int(m.group(1)) if m else None)
    elif a:
        death[a]
    if a and 'asl' in x:
        SL[a] = int(val(x, 'asl'))
    if 'pg' in x:
        pg[w].add(val(x, 'pg'))
wprops = defaultdict(lambda: defaultdict(set))   # work -> form|lang|type|role -> (value, English label)
for x in Bs('work-facts'):
    wprops[qid(val(x, 'w'))][val(x, 'p')].add((item(val(x, 'v')) or '', val(x, 'vEn') or ''))
for x in Bs('labels'):
    note_item(qid(val(x, 'x')), val(x, 'sl'), val(x, 'en'), val(x, 'de'), val(x, 'mul'))
for w, sl in works.items():
    SL[w] = sl

# ------------------------------------------------------------------------------------------------ second pack: inputs
def per_item(source):
    """The answers of a per-item source (fetch.py's per_item): key -> parsed JSON, None for a 404; and why the
    source stopped ('' when it did not)."""
    d, out = RAW / source, {}
    if d.is_dir():
        for f in sorted(d.iterdir()):
            if f.suffix == '.json':
                out[f.stem] = json.loads(f.read_bytes())
            elif f.suffix == '.404':
                out[f.stem] = None
    stop = RAW / f'{source}.stopped'
    return out, (stop.read_text().strip() if stop.exists() else '')


def nga_table():
    """The National Gallery of Art's open data (three CSV tables, fetch.py's once): object id -> its artists
    [(name, Wikidata id or None, qualifier or '')], in the gallery's display order; a role other than artist does
    not count. The qualifier is the prefix of the artist's row ("Workshop of", "Attributed to" ...). And why the
    source stopped ('' when it did not)."""
    stops = [(RAW / f'nga-{t}.stopped') for t in ('objects.csv', 'objects_constituents.csv', 'constituents.csv')]
    stop = '; '.join(f.read_text().strip() for f in stops if f.exists())
    files = [RAW / f'nga-{t}' for t in ('objects_constituents.csv', 'constituents.csv')]
    if stop or not all(f.exists() for f in files):
        return {}, stop or 'the tables are not in the snapshot'

    def rows(f):
        with f.open(newline='', encoding='utf-8') as fh:
            yield from csv.DictReader(fh)

    people = {r['constituentid']: (r.get('forwarddisplayname') or r.get('preferreddisplayname') or '',
                                   (r.get('wikidataid') or '').strip() or None) for r in rows(files[1])}
    out = defaultdict(list)
    for r in sorted(rows(files[0]), key=lambda r: (r['objectid'], int(r.get('displayorder') or 0))):
        if (r.get('roletype') or '').strip().lower() != 'artist':
            continue
        name, wd = people.get(r['constituentid'], ('', None))
        out[r['objectid']].append((name, wd, (r.get('prefix') or '').strip()))
    return dict(out), ''


# animals
# Words an English animal name writes with a capital inside it: names of places, peoples and persons. Every other
# word after the first is written small ("Little owl", "Black mamba"); the first word starts with a capital.
NAME_WORDS = {
    'African', 'American', 'Asian', 'European', 'Eurasian', 'Indian', 'Nile', 'Komodo', 'Bengal',
}
_NAME_WORDS = {w.casefold(): w for w in NAME_WORDS}


def name_case(t):
    """An English animal name in one form: the first letter a capital, the other words small but NAME_WORDS."""
    if not t:
        return t
    ws = t.split(' ')
    ws = [_NAME_WORDS.get(w.casefold(), w if i == 0 else w.lower()) for i, w in enumerate(ws)]
    return ws[0][:1].upper() + ' '.join(ws)[1:]


CHILD_TAXA = Q.desk_child_taxa((_here / 'desk.tsv').read_text(encoding='utf-8'))
GBIF, GBIF_STOP = per_item('gbif')
# fetch.py's answers over the taxa (-0, -1 ...), the items COMMON names (-c-) and the taxa NAMED gives (-n-)
TAXA = Q.taxa_table(B('taxa'), Bs('taxon-facts') + Bs('taxon-facts-c') + Bs('taxon-facts-n'),
                    Bs('taxon-above') + Bs('taxon-above-c') + Bs('taxon-above-n'), B('common'), B('taxon-names'),
                    GBIF)
for t, f in TAXA.items():
    note_item(t, f['sl'], name_case(min(f['en'], default=None)), min(f['de'], default=None),
              min(f['mul'], default=None))

# planets and moons
planet_rows = B('planets')
for x in planet_rows:
    note_item(qid(val(x, 'p')), val(x, 'sl'), val(x, 'en'), val(x, 'de'), val(x, 'mul'))
moon_rows = B('moons')
for x in moon_rows:
    note_item(qid(val(x, 'm')), val(x, 'sl'), val(x, 'en'), val(x, 'de'), val(x, 'mul'))
IS = {'star': set(), 'moon': set()}     # the types that are a star or a natural satellite
for x in Bs('types'):
    for k in IS:
        if val(x, k) == 'true':
            IS[k].add(qid(val(x, 'type')))

# stars and constellations
STAR_SL = {qid(val(x, 's')): int(val(x, 'sl')) for x in B('stars') + B('stars-famous')}
for x in Bs('star-labels'):
    note_item(qid(val(x, 'x')), val(x, 'sl'), val(x, 'en'), val(x, 'de'), val(x, 'mul'))
star_facts = Bs('star-facts')
CONST = defaultdict(set)    # constellation -> its three-letter text values
for x in B('constellations'):
    c = qid(val(x, 'c'))
    note_item(c, val(x, 'sl'), val(x, 'en'), val(x, 'de'), val(x, 'mul'))
    if 'short' in x:
        CONST[c].add(val(x, 'short'))
    else:
        CONST[c]
# The Bright Star Catalogue (fixed columns, its ReadMe): HR in bytes 1-4, the name in 5-14 (the constellation's
# short form in 12-14), HD in 26-31, the position of 2000 in 76-90 (right ascension: hours, minutes, seconds;
# declination: sign, degrees, minutes, seconds).
BSC = {'HR': {}, 'HD': {}}
POS = {}                    # ('HR' or 'HD', number) -> (right ascension, declination) in degrees
DECL = defaultdict(list)    # constellation short form -> declinations (degrees) of its catalogue stars
for line in gzip.decompress((RAW / 'bsc5.dat.gz').read_bytes()).decode('latin-1').splitlines():
    if len(line) < 90:
        continue
    abbr, hr, hd = line[11:14].strip(), line[0:4].strip(), line[25:31].strip()
    if hr:
        BSC['HR'][hr] = abbr
    if hd:
        BSC['HD'][hd] = abbr
    if abbr and line[84:86].strip():
        DECL[abbr].append(int(line[84:86]) * (-1 if line[83] == '-' else 1))
    if line[75:77].strip() and line[84:90].strip():
        sign = -1 if line[83] == '-' else 1
        at = ((int(line[75:77]) + int(line[77:79]) / 60 + float(line[79:83]) / 3600) * 15,
              sign * (int(line[84:86]) + int(line[86:88]) / 60 + int(line[88:90]) / 3600))
        for cat, n in (('HR', hr), ('HD', hd)):
            if n:
                POS[(cat, n)] = at

# JPL's page of the moons' discoveries: one table; a row "Satellites of <planet>: <count>" opens each planet's rows,
# whose columns are the IAU number, the IAU name, the provisional designation, the year, the discoverers.
JPL = defaultdict(set)      # folded planet name -> folded moon names
_html = (RAW / 'jpl-discovery.html').read_text(encoding='utf-8', errors='replace')
_planet = None
for tr in re.findall(r'(?is)<tr[^>]*>(.*?)</tr>', _html):
    cells = [re.sub(r'\s+', ' ', re.sub(r'(?s)<[^>]+>', ' ', c)).strip()
             for c in re.findall(r'(?is)<t[dh][^>]*>(.*?)</t[dh]>', tr)]
    head = re.fullmatch(r'Satellites of (.+):( [0-9]+)?', cells[0]) if len(cells) == 1 else None   # and a count
    if head:
        _planet = fold(head.group(1))
    elif _planet and len(cells) >= 2 and cells[1]:
        JPL[_planet].add(fold(cells[1]))

# paintings: the works, their makers, the people who may be wrong answers
# PAINT: work -> {museum: [its object ids]}, from each museum's paintings query (fetch.py's paintings()); the
# Cleveland Museum of Art's property is the one Wikidata names (Q.cleveland_prop). A museum whose query stopped
# holds no painting here (PAINT_STOP says why).
CMA_PROP = Q.cleveland_prop(B('museum-props'))
MUSEUMS = Q.MUSEUMS + [('cma', CMA_PROP)]
PAINT, PAINT_STOP = {}, {}
for _m, _p in MUSEUMS:
    if not (RAW / f'paintings-{_m}.json').exists():
        _stop = RAW / f'paintings-{_m}.stopped'
        PAINT_STOP[_m] = _stop.read_text().strip() if _stop.exists() else 'not asked'
        continue
    for x in B(f'paintings-{_m}'):
        w = qid(val(x, 'w'))
        SL[w] = int(val(x, 'wsl'))
        PAINT.setdefault(w, {}).setdefault(_m, []).append(val(x, 'id'))
maker_rows = Bs('makers')
MADE = defaultdict(list)    # work -> (property, maker or None, rank)
BORN, DIED = {}, defaultdict(set)


def note_person(x):
    a = item(val(x, 'a'))
    if not a:
        return
    if 'asl' in x:
        SL[a] = int(val(x, 'asl'))
    if 'birth' in x and Q.year(val(x, 'birth')) is not None:
        BORN.setdefault(a, set()).add(Q.year(val(x, 'birth')))
    DIED[a].add(Q.year(val(x, 'death')) if 'death' in x else None)


for x in maker_rows:
    MADE[qid(val(x, 'w'))].append((val(x, 'p'), item(val(x, 'a')), rank_of(x)))
    note_person(x)
OCC = defaultdict(set)      # person -> painter (the people query)
for x in B('people'):
    if qid(val(x, 'occ')) == 'Q1028181':
        note_person(x)
        OCC[qid(val(x, 'a'))].add('painter')
NAMED = defaultdict(set)    # work -> every human a statement of it names
for x in Bs('named'):
    NAMED[qid(val(x, 'w'))].add(qid(val(x, 'h')))
WTYPES = defaultdict(set)   # work -> English labels of its types and genres
for x in Bs('work-types'):
    WTYPES[qid(val(x, 'w'))].add(val(x, 'vEn') or '')
# The nudes (r8): a painting whose genre is the nude (Q40446) or a kind of it, or that depicts one. Depicting
# nudity (Q10791) alone is no reason: a Christ child or Adam and Eve depicts it; review.txt names those paintings
# for the family read.
NUDITY = 'Q10791'
NUDE, NUDITY_ONLY = defaultdict(set), set()     # painting -> "genre Q40446", "depicts Q27539800" ...
for x in Bs('nudes'):
    if qid(val(x, 'v')) == NUDITY:
        NUDITY_ONLY.add(qid(val(x, 'w')))
    else:
        NUDE[qid(val(x, 'w'))].add(f"{val(x, 'p')} {qid(val(x, 'v'))}")
NUDITY_ONLY -= set(NUDE)
DESC_DE = {qid(val(x, 'a')): val(x, 'de') for x in Bs('painter-descriptions')}   # person -> German description
for x in Bs('art-labels'):
    note_item(qid(val(x, 'x')), val(x, 'sl'), val(x, 'en'), val(x, 'de'), val(x, 'mul'))
AIC, AIC_STOP = per_item('aic')
MET, MET_STOP = per_item('met')
CMA, CMA_STOP = per_item('cma')
NGA, NGA_STOP = nga_table()

# The word rule (r12) on every label in the snapshot.
HIT = {q for q, d in LAB.items() if any(refused(t) for t in d.values())}
HIT |= {q for q, l in OVER if refused(OVER[(q, l)])}

for c in COUNTRIES:
    v = labels_rule(c) or 'kept'
    verdict('countries', f'country:{c}', v)
COUNTRY_OK = {c for c in COUNTRIES if verdicts[f'country:{c}'][0] == 'kept'}

# GeoNames writes names: map them to the snapshot's items by the labels and other names.
NAMES = defaultdict(set)       # joined name -> capital items
for c in COUNTRIES:
    for cap, *_ in caps[c]:
        for t in [LAB[cap]['en'], LAB[cap]['mul'], LAB[cap]['de']] + sorted(ALT[cap]):
            if t:
                NAMES[joined(t)].add(cap)


def geo_capitals(c):
    g = GEO.get(ISO.get(c), {})
    return NAMES.get(joined(g.get('capital', '')), set()) if g.get('capital') else set()


EVER_CAP = defaultdict(set)    # capital -> countries that have it in any statement
for c in COUNTRIES:
    for cap, *_ in caps[c]:
        EVER_CAP[cap].add(c)
GEO_CAP_OF = defaultdict(set)  # capital -> countries whose GeoNames capital is that name
for c in COUNTRIES:
    for cap in geo_capitals(c):
        GEO_CAP_OF[cap].add(c)


def best(sts):
    """Wikidata's best rank: preferred if any, else normal; deprecated never."""
    sts = [s for s in sts if s[1] != 'deprecated']
    if any(s[1] == 'preferred' for s in sts):
        sts = [s for s in sts if s[1] == 'preferred']
    return sts


# ------------------------------------------------------------------------------------------------ capitals
K = 'capital'
for c in COUNTRIES:
    if c not in COUNTRY_OK:
        continue
    sts = caps[c]
    never = {s[0] for s in sts} | geo_capitals(c)
    if not sts:
        verdict(K, f'capital:{c}', 'r1', never)
        continue
    cur = [s for s in best(sts) if not s[2]]
    cands = sorted({s[0] for s in (cur or sts)}, key=num_key)
    for cap in cands:
        fid = f'capital:{c}:{cap}'
        nev = (never - {cap}) | ((EVER_CAP[cap] | GEO_CAP_OF[cap]) - {c})
        g = GEO.get(ISO[c], {}).get('capital', '')
        if c in DESK['r8']:     # the desk's decision first: a line no fact takes stops the run
            v = 'r8'
            DESK_USED['r8'].add(c)
            review['capital'].append(f'{fid} dropped (r8): {DESK["r8"][c]}')
        elif any(s[3] for s in sts):
            v = 'r4'
        elif not cur:
            v = 'r3'
        elif len(cands) > 1:
            v = 'r5'
            review['capital'].append(f'{fid} dropped (r5): {shown(c)} has several capitals: '
                                     + ', '.join(shown(x) for x in cands))
        else:
            v = labels_rule(c, cap)
        if not v:
            if fid in ACCEPTED:
                review['capital'].append(f'{fid} kept by accepted.tsv: {shown(cap)} against "{g}"')
            elif not g:
                v = 'r7'
                review['capital'].append(f'{fid} dropped (r7): the second source has no capital for {shown(c)}')
            elif cap not in geo_capitals(c):
                v = 'r7'
                near = set(words(label(cap, 'en'))) & set(words(g))
                review['capital'].append(f'{fid} dropped (r7): {"near miss" if near else "disagree"}: '
                                         f'{shown(c)}: Wikidata "{shown(cap)}", second source "{g}"')
        if not v:
            l = give_away_rule(c, cap)
            if l:
                v = 'r11'
                review['give-away'].append(give_line(fid, c, cap, l))
        verdict(K, fid, v or 'kept', nev)

# ------------------------------------------------------------------------------------------------ borders
K = 'border'
pairs = defaultdict(list)
anyb = defaultdict(set)
for x in B('borders'):
    a, b = qid(val(x, 'a')), item(val(x, 'b'))
    if not b:
        continue
    anyb[a].add(b)
    anyb[b].add(a)
    if a in COUNTRIES and b in COUNTRIES:
        p = tuple(sorted((a, b), key=num_key))
        pairs[p].append((rank_of(x), 'end' in x, 'disp' in x, item(val(x, 'part'))))


def geo_nb(c):
    return {ISO_Q[i] for i in GEO.get(ISO.get(c), {}).get('neighbours', ()) if i in ISO_Q}


geo_pairs = {tuple(sorted((a, b), key=num_key)) for a in COUNTRIES for b in geo_nb(a)}
for p in sorted(geo_pairs - set(pairs), key=lambda p: (num_key(p[0]), num_key(p[1]))):
    review['border'].append(f'border:{p[0]}:{p[1]} only in the second source, never asked: '
                            f'{shown(p[0])} and {shown(p[1])}')
for p in sorted(pairs, key=lambda p: (num_key(p[0]), num_key(p[1]))):
    a, b = p
    fid = f'border:{a}:{b}'
    sts = pairs[p]
    nev = (anyb[a] | anyb[b] | geo_nb(a) | geo_nb(b)) - {a, b}
    if a not in COUNTRY_OK or b not in COUNTRY_OK:
        v = 'r12' if (a in HIT or b in HIT) else 'r6'
    elif fid in DESK['r9']:     # the desk's decision before the sources' (a line no fact takes stops the run)
        v = 'r9'
        DESK_USED['r9'].add(fid)
        review['border'].append(f'{fid} dropped (r9): {shown(a)} and {shown(b)}: {DESK["r9"][fid]}')
    elif any(s[2] for s in sts):
        v = 'r4'
    elif any(s[0] == 'deprecated' or s[1] for s in sts):
        v = 'r3'
    elif b not in geo_nb(a) or a not in geo_nb(b):
        v = 'r7' if fid not in ACCEPTED else None
    else:
        v = None
    if not v:
        l = give_away_rule(a, b)
        if l:
            v = 'r11'
            review['give-away'].append(give_line(fid, a, b, l))
        elif fid in DESK['surprising']:
            review['surprising'].append(f'{fid} kept: {shown(a)} and {shown(b)}: {DESK["surprising"][fid]}')
            SURPRISING[fid] = DESK['surprising'][fid]
        elif GEO[ISO[a]]['continent'] != GEO[ISO[b]]['continent']:
            review['surprising'].append(f'{fid} kept, a border between continents: {shown(a)} and {shown(b)}')
            SURPRISING[fid] = f'a border between continents: {shown(a)} and {shown(b)}'

    verdict(K, fid, v or 'kept', nev)

# ------------------------------------------------------------------------------------------------ continents
K = 'continent'
for c in COUNTRIES:
    if c not in COUNTRY_OK:
        continue
    sts = conts[c]
    g = GEO.get(ISO[c], {}).get('continent')
    never = {s[0] for s in sts} | {SAME.get(s[0], s[0]) for s in sts} | ({SIX_Q[g]} if g in SIX_Q else set())
    if not sts:
        verdict(K, f'continent:{c}', 'r1', never)
        continue
    cur = [s for s in best(sts) if not s[2]]
    ks = sorted({SAME.get(s[0], s[0]) for s in (cur or sts)}, key=num_key)
    for k in ks:
        fid = f'continent:{c}:{k}'
        if not cur:
            v = 'r3'
        elif any(x not in SIX for x in ks):
            v = 'r9'
        elif len(ks) > 1:
            v = 'r5'
        else:
            v = labels_rule(c, k)
        if not v and SIX[k] != g:
            v = 'r7'
            review['continent'].append(f'{fid} dropped (r7): {shown(c)}: Wikidata {shown(k)}, second source {g}')
        if not v:
            l = give_away_rule(c, k)
            if l:
                v = 'r11'
                review['give-away'].append(give_line(fid, c, k, l))
        if not v and fid in DESK['surprising']:
            review['surprising'].append(f'{fid} kept: {shown(c)}, {shown(k)}: {DESK["surprising"][fid]}')
            SURPRISING[fid] = DESK['surprising'][fid]
        for key, why in DESK['never'].items():
            if not v and key.partition('/')[0] == fid:
                review['surprising'].append(f'{fid} kept: {shown(c)}, {shown(k)}; never a choice: '
                                            f'{shown(key.partition("/")[2])}: {why}')
        verdict(K, fid, v or 'kept', never - {k})

# ------------------------------------------------------------------------------------------------ elements
K = 'element'
bysym, bynum = defaultdict(set), defaultdict(set)
for e, d in elements.items():
    for s, _ in d['sym']:
        bysym[s].add(e)
    for n, _ in d['num']:
        bynum[n].add(e)
ELEM = {}
for e in sorted(elements, key=num_key):
    d = elements[e]
    fid = f'element:{e}'
    nev = set().union(*(bysym[s] for s, _ in d['sym']), *(bynum[n] for n, _ in d['num'])) - {e}
    nums = {n for n, _ in best(list(d['num']))}
    syms = {s for s, _ in best(list(d['sym']))}
    if len(nums) != 1 or not re.fullmatch(r'[0-9]+', next(iter(nums))):
        v = 'r1'
    elif not 1 <= int(next(iter(nums))) <= 118:
        v = 'r9'
    elif len(syms) != 1:
        v = 'r5'
    else:
        v = labels_rule(e)
    if not v:
        n, s = int(next(iter(nums))), next(iter(syms))
        if PUBCHEM.get(n) != s:
            v = 'r7'
            review['element'].append(f'{fid} dropped (r7): number {n}: Wikidata "{s}", second source '
                                     f'"{PUBCHEM.get(n, "")}"')
        else:
            ELEM[e] = (n, s)
    verdict(K, fid, v or 'kept', nev)
# Two kept elements with one number or one symbol: neither is sure.
for e, (n, s) in list(ELEM.items()):
    if sum(1 for m in ELEM.values() if m[0] == n or m[1] == s) > 1:
        verdicts[f'element:{e}'] = ('r5', verdicts[f'element:{e}'][1])
        counts[K]['kept'] -= 1
        counts[K]['r5'] += 1
for e in [e for e in ELEM if verdicts[f'element:{e}'][0] != 'kept']:
    del ELEM[e]
# The desk's everyday elements: the only elements of the children's questions (marks.tsv).
MARKS = []      # (fact id, mark, reason): what stage 2 reads of the desk and of this run
for fid, why in DESK['child'].items():
    if fid.startswith('animal:'):
        continue        # the children's animals: in the animals' section
    if not fid.startswith('element:') or fid[len('element:'):] not in ELEM:
        sys.exit(f'desk.tsv: child {fid} is no kept element')
    MARKS.append((fid, 'child', why))

# ------------------------------------------------------------------------------------------------ works
K = 'work'
TOUCHY_TYPE = re.compile(r'(?i)relig|bible|epistle|hindu|pseudepigrapha|scripture|church|divination|sacred')
COMPILED = re.compile(r'(?i)anonym|various|collector|compil|editor|anthology|fairy tales|collection of literary'
                      r'|national epic|oral|annals|genealogy|folk')
KILLING = re.compile(r'(?i)murder|kill|assassin|slaughter|massacre|mord|ermord|totschlag|hinrichtung|massaker')
AUTHOR_SURNAMES = defaultdict(set)   # folded surname word -> author items (to map catalogue names to items)
for w in works:
    for a, _ in wauth[w]:
        if a and label(a, 'en'):
            AUTHOR_SURNAMES[(words(label(a, 'en')) or [''])[-1]].add(a)


def surname(a):
    ws = words(label(a, 'en'))
    return ws[-1] if ws else ''


def pg_people(w):
    """The catalogue's entries for the work: by its Gutenberg ids, else by its English title."""
    ids = sorted(pg[w], key=lambda s: int(s) if s.isdigit() else 0)
    found = [PG_BY_ID[i] for i in ids if i in PG_BY_ID]
    if found:
        return found, 'id'
    t = joined(label(w, 'en'))
    return (PG_BY_TITLE.get(t, []), 'title') if t else ([], 'title')


KEPT_WORKS = {}
for w in sorted(works, key=num_key):
    sts = sorted(wauth[w], key=lambda s: (s[0] or '', s[1]))
    nev = {a for a, _ in sts if a}
    bst = {a for a, _ in best(sts)}
    props = wprops[w]
    tlabels = ' / '.join(t for _, t in sorted(props['type'] | props['form'] | props['role']))
    a = next(iter(bst)) if len(bst) == 1 else None
    entries, how = pg_people(w)
    for people in entries:
        for name, role in people:
            for x in AUTHOR_SURNAMES.get((words(name.split(',')[0]) or [''])[-1], ()):
                nev.add(x)
    nev.discard(a)
    if not bst:
        v = 'r1'
    elif None in bst:
        v = 'r9'
    elif len(bst) > 1:
        v = 'r5'
    elif any(TOUCHY_TYPE.search(t) for _, t in props['type']):
        v = 'r8'
        review['work'].append(f'work:{w}:{a} dropped (r8): a religious text ({shown(w)})')
    elif any(COMPILED.search(t) for p in ('type', 'form', 'role') for _, t in props[p]):
        v = 'r9'
        review['work'].append(f'work:{w}:{a} dropped (r9): compiled or anonymous ({shown(w)}: {tlabels})')
    else:
        v = labels_rule(w, a)
    fid = f'work:{w}:{a}' if a else f'work:{w}'
    if not v and any(KILLING.search(label(w, l)) for l in ('en', 'de')):
        v = 'r8'
        review['work'].append(f'{fid} dropped (r8): the title names a killing')
    if not v:
        years = death.get(a, set())
        if not years or None in years or max(years) >= 1926:
            v = 'r10'
    if not v and not props['form']:
        v = 'r1'
    if not v:
        sur = surname(a)
        if sur and any(sur in words(label(w, l)) for l in ('en', 'de')):
            v = 'r11'
            review['give-away'].append(f'{fid}: the title holds the surname: "{label(w, "en")}" by {shown(a)}')
        else:
            l = give_away_rule(w, a)
            if l:
                v = 'r11'
                review['give-away'].append(give_line(fid, w, a, l))
    if not v:
        sur = surname(a)
        authors = [[(n, r) for n, r in people if not r] for people in entries]   # a role: not the author
        roles = [r for people in entries for n, r in people if sur in words(n.split(',')[0])]
        agree = [p for p in authors if any(sur in words(n.split(',')[0]) for n, _ in p)]
        if any(r in ('Compiler', 'Editor') for r in roles) and not agree:
            v = 'r9'
            review['work'].append(f'{fid} dropped (r9): the catalogue names {shown(a)} its compiler or editor')
        elif agree and all(len(p) > 1 for p in agree):
            v = 'r9'
            review['work'].append(f'{fid} dropped (r9): the catalogue names more than one author '
                                  f'({shown(w)})')
        elif not agree:
            if fid in ACCEPTED:
                review['work'].append(f'{fid} kept by accepted.tsv: {shown(w)} by {shown(a)}')
            else:
                v = 'r7'
                if entries:
                    review['work'].append(f'{fid} dropped (r7): the catalogue (by {how}) names another '
                                          f'author: {shown(w)} by {shown(a)}')
    if not v:
        KEPT_WORKS[w] = a
    verdict(K, fid, v or 'kept', nev)

# ------------------------------------------------------------------------------------------------ animals
K = 'animal'
# The group words (folded): an animal whose label holds one gives its answer away (r11).
GROUP_WORDS = ('mammal', 'bird', 'reptile', 'amphibian', 'fish', 'insect', 'arachnid', 'spider',
               'saugetier', 'vogel', 'reptil', 'amphibie', 'lurch', 'fisch', 'insekt', 'spinne')
# The group an animal is often put in, by the order or family GBIF names: it is one of the wrong answers, and the
# animal is a surprising fact (marks.tsv), never a question for children unless the desk's child line names it
# (a classic of school). Only a mix-up many people make: whales and sea cows for fish, bats and the platypus for
# birds, penguins for fish, turtles and crocodiles for amphibians, salamanders and eels for reptiles, spiders and
# scorpions for insects; not seals, sea lions, the walrus (fish) or the ostrich (mammal).
CONFUSED = {
    'Balaenidae': 'fish', 'Balaenopteridae': 'fish', 'Delphinidae': 'fish', 'Eschrichtiidae': 'fish',
    'Monodontidae': 'fish', 'Phocoenidae': 'fish', 'Physeteridae': 'fish', 'Kogiidae': 'fish', 'Ziphiidae': 'fish',
    'Iniidae': 'fish', 'Platanistidae': 'fish', 'Pontoporiidae': 'fish', 'Lipotidae': 'fish', 'Cetacea': 'fish',
    'Sirenia': 'fish',
    'Chiroptera': 'bird', 'Monotremata': 'bird',
    'Sphenisciformes': 'fish',
    'Testudines': 'amphibian', 'Crocodylia': 'amphibian', 'Caudata': 'reptile',
    'Anguilliformes': 'reptile', 'Araneae': 'insect', 'Scorpiones': 'insect',
}
KEPT_ANIMALS = {}       # taxon -> (group, confused group or '-')
GBIF_RANK = {'Q34740': 'GENUS', 'Q35409': 'FAMILY'}     # a taxon above the species: GBIF's match has its rank
cands = {a for a, _, _ in Q.animal_candidates(TAXA, CHILD_TAXA)}
names = defaultdict(set)   # folded label -> the groups of the animals that have it
for t, f in TAXA.items():
    g = Q.wd_group(f['class'] | f['order'])
    if 'Animalia' in f['kingdom'] and g:
        for l in ('en', 'de'):
            if label(t, l):
                names[fold(label(t, l))].add(g)
pending = {}    # taxon -> (fact id, verdict or None, group, the group it is often taken for)
for t in sorted(TAXA, key=num_key):
    f = TAXA[t]
    if f['kingdom'] and 'Animalia' not in f['kingdom']:
        continue        # a plant, a fungus: no animal
    g = Q.wd_group(f['class'] | f['order'])
    fid = f'animal:{t}:{g}' if g else f'animal:{t}'
    sci = {fold(n) for n in f['name']}
    higher = bool(f['rank']) and not f['rank'] - Q.HIGHER_RANKS
    conf = '-'
    if f.get('links'):
        review[K].append(f'{fid}: {shown(t)} is linked to the taxa {", ".join(f"{l} {n}" for l, n in f["links"])}; '
                         f'its scientific name, rank and chain are those of {next(iter(f["via"]))}, the first one '
                         f'GBIF accepts, else the first')
    elif f['via']:
        review[K].append(f'{fid}: the scientific name, rank and chain of {shown(t)} are those of '
                         f'{", ".join(sorted(f["via"], key=num_key))}')
    if not f['kingdom']:
        v = 'r1'
        review[K].append(f'{fid} dropped (r1): the chain of parent taxa names no kingdom ({shown(t)})')
    elif fid in DESK['r9']:     # the desk: no animal of the quiz (the human)
        v = 'r9'
        DESK_USED['r9'].add(fid)
        review[K].append(f'{fid} dropped (r9): {shown(t)}: {DESK["r9"][fid]}')
    elif not f['rank'] or f['rank'] - Q.ANIMAL_RANKS and not (higher and Q.common_names(t, f)):
        v = 'r9'
    elif len(f['name']) != 1:
        v = 'r5'
    elif len(f.get('link_groups', ())) > 1:
        v = 'r5'
        review[K].append(f'{fid} dropped (r5): the taxa it is linked to are in more than one group '
                         f'({", ".join(sorted(map(str, f["link_groups"])))}, {shown(t)})')
    elif not g:
        v = 'r1'
    elif t not in cands:
        v = 'r15'
    else:
        v = labels_rule(t)
    if not v and not higher and any(fold(label(t, l)) in sci for l in ('en', 'de')):
        v = 'r6'
        review[K].append(f'{fid} dropped (r6): a label is the scientific name ({shown(t)})')
    if not v and higher and (t, 'de') not in OVER:
        v = 'r6'
        review[K].append(f'{fid} dropped (r6): a genus or family; its German label "{label(t, "de")}" may name '
                         f'the group (often a plural), and labels.tsv gives no German name of one animal ({shown(t)})')
    if not v:
        for l in ('en', 'de'):
            hit = [w for w in GROUP_WORDS if w in fold(label(t, l))]
            if hit:
                v = 'r11'
                review['give-away'].append(f'{fid} ({l}): "{label(t, l)}" holds a group word')
                break
    if not v and any(len(names[fold(label(t, l))]) > 1 for l in ('en', 'de')):
        v = 'r14'
        review[K].append(f'{fid} dropped (r14): its name also names an animal of another group ({shown(t)})')
    if not v:
        a = GBIF.get(next(iter(f['via'])) if f.get('links') else t)
        gg = None
        if a:
            gg = Q.GBIF_GROUPS.get(a.get('class')) or Q.GBIF_GROUPS.get(a.get('order'))
        want_rank = GBIF_RANK.get(next(iter(f['rank']))) if higher else None
        if not a or a.get('matchType') != 'EXACT' or a.get('status') != 'ACCEPTED':
            v = 'r7'
            review[K].append(f'{fid} dropped (r7): GBIF has no exact accepted name ({shown(t)}, '
                             f'{a.get("matchType") if a else "no answer"} {a.get("status", "") if a else ""})')
        elif want_rank and a.get('rank') != want_rank:
            v = 'r7'
            review[K].append(f'{fid} dropped (r7): GBIF\'s match is a {a.get("rank")}, not a {want_rank} '
                             f'({shown(t)})')
        elif gg != g:
            v = 'r7'
            review[K].append(f'{fid} dropped (r7): Wikidata "{g}", GBIF "{gg}" ({a.get("class")}, {a.get("order")}, '
                             f'{shown(t)})')
        else:
            conf = next((CONFUSED[n] for n in (a.get('family'), a.get('order'), a.get('class'))
                         if n in CONFUSED and CONFUSED[n] != g), '-')
    pending[t] = (fid, v, g, conf)
# One name, one animal: of two animals of one group that would be kept under one name (the hare and its genus),
# an animal of the desk's child list stays, else the better known (sitelinks, then the smaller id).
by_name = defaultdict(list)
for t, (fid, v, g, conf) in pending.items():
    if not v:
        for l in ('en', 'de'):
            by_name[(l, fold(label(t, l)))].append(t)
for (l, _), ts in sorted(by_name.items()):
    ts = sorted(ts, key=lambda t: (t not in CHILD_TAXA, -TAXA[t]['sl'], num_key(t)))
    for t in ts[1:]:
        fid, v, g, conf = pending[t]
        if not v:
            pending[t] = (fid, 'r14', g, conf)
            review[K].append(f'{fid} dropped (r14): its name "{label(t, l)}" is also that of {shown(ts[0])} '
                             f'({ts[0]}), {"on the desk\'s child list" if ts[0] in CHILD_TAXA else "better known"}')
for t in sorted(pending, key=num_key):
    fid, v, g, conf = pending[t]
    if not v:
        KEPT_ANIMALS[t] = (g, conf)
    verdict(K, fid, v or 'kept')
# The children's animals: exactly the desk's child lines (marks.tsv), each a kept animal. A child line wins over
# the surprising mark of an animal often taken for another group (a classic of school: the whale, the bat); at most
# CLASSICS of them.
CLASSICS = 8
CHILD_ANIMALS = {}
for fid, why in DESK['child'].items():
    if not fid.startswith('animal:'):
        continue
    if verdicts.get(fid, ('',))[0] != 'kept':
        sys.exit(f'desk.tsv: child {fid} is no kept animal ({verdicts.get(fid, ("no fact",))[0]})')
    CHILD_ANIMALS[fid] = why
    MARKS.append((fid, 'child', why))
classics = [fid for fid in CHILD_ANIMALS if KEPT_ANIMALS[fid.split(':')[1]][1] != '-']
if len(classics) > CLASSICS:
    sys.exit(f'desk.tsv: {len(classics)} children\'s animals are often taken for another group, at most {CLASSICS}: '
             f'{", ".join(classics)}')
for t, (g, conf) in KEPT_ANIMALS.items():
    fid = f'animal:{t}:{g}'
    if conf != '-' and fid in CHILD_ANIMALS:
        review[K].append(f'{fid}: often taken for {"an" if conf[0] in "aeiou" else "a"} {conf}, a children\'s '
                         f'animal by the desk\'s child line (a classic of school), not surprising')
    elif conf != '-':
        SURPRISING[fid] = f'often taken for {"an" if conf[0] in "aeiou" else "a"} {conf}'
for fid, why in DESK['surprising'].items():
    if fid.startswith('animal:') and verdicts.get(fid, ('',))[0] == 'kept':
        if fid in CHILD_ANIMALS:
            sys.exit(f'desk.tsv: {fid} has a child line and a surprising line')
        SURPRISING[fid] = why

# ------------------------------------------------------------------------------------------------ planets
K = 'planet'
# The first reader: the planets in their order from the Sun, fixed (Mercury to Neptune).
PLANET_ORDER = ['Q308', 'Q313', 'Q2', 'Q111', 'Q319', 'Q193', 'Q324', 'Q332']
# The second reader: the planets answer, sorted by the semi-major axis; an item typed hypothetical, dwarf or
# former is no planet of today.
NOT_PLANET = re.compile(r'(?i)hypothetic|dwarf|former|fictional|exoplanet|candidate')
axes, ptypes = defaultdict(set), defaultdict(set)
for x in planet_rows:
    p = qid(val(x, 'p'))
    ptypes[p].add(val(x, 'typeEn') or '')
    if 'axis' in x:
        axes[p].add(float(val(x, 'axis')))
second = sorted((p for p in axes if not any(NOT_PLANET.search(t) for t in ptypes[p])),
                key=lambda p: (min(axes[p]), num_key(p)))
if second != PLANET_ORDER:
    sys.exit('the two readers of the planets disagree: fixed ' + ' '.join(PLANET_ORDER) + ', by the axis '
             + ' '.join(second) + '; nothing written')
KEPT_PLANETS = {}
for n, p in enumerate(PLANET_ORDER, 1):
    v = labels_rule(p)
    verdict(K, f'planet:{p}:{n}', v or 'kept')
    if not v:
        KEPT_PLANETS[p] = n

# ------------------------------------------------------------------------------------------------ moons
K = 'moon'
MOONS_MAX = 40      # the most known named moons, at most (60 in the trial's first round: too many no adult knows)
DESIGNATION = re.compile(r'[0-9/]|^S ')
msts, mtypes = defaultdict(set), defaultdict(set)
for x in moon_rows:
    m = qid(val(x, 'm'))
    msts[m].add((qid(val(x, 'p')), rank_of(x), 'end' in x))
    if 'type' in x:
        mtypes[m].add(qid(val(x, 'type')))
moon_ok = []
for m in sorted(msts, key=num_key):
    cur = best([s for s in msts[m] if not s[2]])
    ps = sorted({s[0] for s in cur}, key=num_key)
    fid = f'moon:{m}:{ps[0]}' if len(ps) == 1 else f'moon:{m}'
    if not mtypes[m] & IS['moon'] or m == 'Q405':
        v = 'r9'
    elif not ps:
        v = 'r3'
    elif len(ps) > 1:
        v = 'r5'
    else:
        v = labels_rule(m, ps[0])
    if not v and any(DESIGNATION.search(label(m, l)) for l in ('en', 'de')):
        v = 'r9'
    if not v:
        l = give_away_rule(m, ps[0])
        if l:
            v = 'r11'
            review['give-away'].append(give_line(fid, m, ps[0], l))
    if not v:
        where = [p for p, ns in JPL.items() if fold(label(m, 'en')) in ns]
        if where != [fold(label(ps[0], 'en'))]:
            v = 'r7'
            review[K].append(f'{fid} dropped (r7): JPL lists "{label(m, "en")}" under {where or "no planet"}')
    if v:
        verdict(K, fid, v, {s[0] for s in msts[m]})
    else:
        moon_ok.append((m, ps[0]))
moon_ok.sort(key=lambda mp: (-SL.get(mp[0], 0), num_key(mp[0])))
KEPT_MOONS = {}
for i, (m, p) in enumerate(moon_ok):
    verdict(K, f'moon:{m}:{p}', 'kept' if i < MOONS_MAX else 'r15', {s[0] for s in msts[m]} - {p})
    if i < MOONS_MAX:
        KEPT_MOONS[m] = p

# ------------------------------------------------------------------------------------------------ stars
K = 'star'
GREEK = {'alpha', 'beta', 'gamma', 'delta', 'epsilon', 'zeta', 'eta', 'theta', 'iota', 'kappa', 'lambda', 'mu',
         'nu', 'xi', 'omicron', 'pi', 'rho', 'sigma', 'tau', 'upsilon', 'phi', 'chi', 'psi', 'omega'}


def own_name(t):
    """A star's own name: no Greek letter (as a word or a character), no digit, no word of one or two capitals
    (a variable star's designation), no single small Latin letter (a Bayer letter beside the constellation's name:
    "j Centauri"), no catalogue's name."""
    if re.search(r'[0-9Ͱ-Ͽ]', t) or re.search(r'\b[A-Z]{1,2}\b|\b[a-z]\b', t):
        return False
    return not ({w for w in words(t)} & (GREEK | {'nova', 'supernova', 'hd', 'hr', 'hip', 'gliese', 'catalogue'}))


SHORT = defaultdict(set)    # three-letter short form -> constellations
for c, ss in CONST.items():
    for s_ in ss:
        SHORT[s_].add(c)
_bsc_forms = set(DECL)
review[K].append(f'the constellations table names {len(_bsc_forms & set(SHORT))} of the catalogue\'s '
                 f'{len(_bsc_forms)} short forms' + (f'; missing {sorted(_bsc_forms - set(SHORT))}'
                                                     if _bsc_forms - set(SHORT) else ''))
sts_c, codes, stypes = defaultdict(set), defaultdict(set), defaultdict(set)
for x in star_facts:
    s_ = qid(val(x, 's'))
    if 'c' in x and item(val(x, 'c')):
        sts_c[s_].add((item(val(x, 'c')), rank_of(x), False))
    if 'code' in x:
        cat = 'HD' if 'Draper' in val(x, 'cat') else 'HR'
        m_ = re.fullmatch(rf'{cat} ?([0-9]+)[A-Z]?', val(x, 'code').strip())
        if m_:
            codes[s_].add((cat, m_.group(1)))
    if 'type' in x:
        stypes[s_].add(qid(val(x, 'type')))
KEPT_STARS = {}
STARS_MIN_SL = 26   # fewer sitelinks: a name few know (the trial's first round: the names given since 2015)
star_ok = []
for s_ in sorted(STAR_SL, key=num_key):
    cs = sorted({c for c, *_ in best(list(sts_c[s_]))}, key=num_key)
    fid = f'star:{s_}:{cs[0]}' if len(cs) == 1 else f'star:{s_}'
    if not stypes[s_] & IS['star']:
        v = 'r9'
    elif not cs:
        v = 'r1'
    elif len(cs) > 1:
        v = 'r5'
    else:
        v = labels_rule(s_, cs[0])
    if not v and not all(own_name(label(s_, l)) for l in ('en', 'de')):
        v = 'r9'
    if not v and fid in DESK['r9']:     # the desk: a name that is the constellation's in the other language
        v = 'r9'
        DESK_USED['r9'].add(fid)
        review[K].append(f'{fid} dropped (r9): {shown(s_)} in {shown(cs[0])}: {DESK["r9"][fid]}')
    if not v:
        l = give_away_rule(s_, cs[0])
        if l:
            v = 'r11'
            review['give-away'].append(give_line(fid, s_, cs[0], l))
    if not v:
        abbr = {BSC[cat].get(n) for cat, n in codes[s_]} - {None, ''}
        found = set().union(*(SHORT.get(a, set()) for a in abbr)) if abbr else set()
        if found != {cs[0]}:
            v = 'r7'
            review[K].append(f'{fid} dropped (r7): the Bright Star Catalogue gives {sorted(abbr) or "nothing"} '
                             f'({shown(s_)} in {shown(cs[0])})')
    if not v and STAR_SL[s_] < STARS_MIN_SL:
        v = 'r15'
    if v:
        verdict(K, fid, v, {c for c, *_ in sts_c[s_]})
    else:
        star_ok.append((s_, cs[0]))
# Famous stars that are no question (the review of 2026-12-13): the second source cannot check what Wikidata does
# not give, and the stars query does not find the last.
review[K].append('not asked: Regulus, Castor, Fomalhaut and Alpha Centauri have no HD or HR code in Wikidata, so '
                 'the Bright Star Catalogue cannot check their constellation; Aldebaran is not found by the stars '
                 'query')
# A name two kept stars have names neither.
seen_names = Counter((l, fold(label(s_, l))) for s_, _ in star_ok for l in ('en', 'de'))
for s_, c in star_ok:
    twice = any(seen_names[(l, fold(label(s_, l)))] > 1 for l in ('en', 'de'))
    if twice:
        review[K].append(f'star:{s_}:{c} dropped (r14): another star has the name "{label(s_, "en")}"')
    if not twice:
        KEPT_STARS[s_] = c
    else:
        verdict(K, f'star:{s_}:{c}', 'r14', {x for x, *_ in sts_c[s_]} - {c})
# A star cluster asks the same thing again and again (the Pleiades: 8 of 16 rows of a level): of the kept stars of
# one constellation that stand within CLUSTER_DEG of each other by the catalogue's positions (one after another),
# at most CLUSTER_MOST stay, the best known (sitelinks, then the id); the others go as beyond the most known (r15).
# So no level holds more than CLUSTER_MOST of one cluster.
CLUSTER_DEG, CLUSTER_MOST = 2.0, 4


def apart(a, b):
    """The angle between two positions (right ascension, declination) in degrees."""
    (ra1, de1), (ra2, de2) = [(math.radians(x), math.radians(y)) for x, y in (a, b)]
    c = math.sin(de1) * math.sin(de2) + math.cos(de1) * math.cos(de2) * math.cos(ra1 - ra2)
    return math.degrees(math.acos(max(-1.0, min(1.0, c))))


star_pos = {s_: next(POS[k] for k in sorted(codes[s_]) if k in POS) for s_ in KEPT_STARS
            if any(k in POS for k in codes[s_])}
cluster_of = {s_: s_ for s_ in star_pos}


def cluster_root(s_):
    while cluster_of[s_] != s_:
        s_ = cluster_of[s_]
    return s_


for a_, b_ in itertools.combinations(sorted(star_pos, key=num_key), 2):
    if KEPT_STARS[a_] == KEPT_STARS[b_] and apart(star_pos[a_], star_pos[b_]) <= CLUSTER_DEG:
        cluster_of[cluster_root(b_)] = cluster_root(a_)
clusters = defaultdict(list)
for s_ in star_pos:
    clusters[cluster_root(s_)].append(s_)
for ss in clusters.values():
    ss.sort(key=lambda s_: (-STAR_SL[s_], num_key(s_)))
    for s_ in ss[CLUSTER_MOST:]:
        c = KEPT_STARS.pop(s_)
        review[K].append(f'star:{s_}:{c} dropped (r15): one of {len(ss)} kept stars of a cluster in {shown(c)} '
                         f'(within {CLUSTER_DEG:g} degrees); the {CLUSTER_MOST} best known stay '
                         f'({", ".join(shown(x) for x in ss[:CLUSTER_MOST])}), not {shown(s_)}')
for s_, c in star_ok:
    if s_ in KEPT_STARS:
        verdict(K, f'star:{s_}:{c}', 'kept', {x for x, *_ in sts_c[s_]} - {c})
    elif not any(seen_names[(l, fold(label(s_, l)))] > 1 for l in ('en', 'de')):
        verdict(K, f'star:{s_}:{c}', 'r15', {x for x, *_ in sts_c[s_]} - {c})
# The half of the sky of each constellation: where the mean declination of its catalogue stars lies.
HALF = {}
for c, ss in sorted(CONST.items(), key=lambda kv: num_key(kv[0])):
    ds = [d for s_ in ss if SHORT[s_] == {c} for d in DECL.get(s_, [])]
    if ds:
        HALF[c] = 'N' if sum(ds) / len(ds) >= 0 else 'S'

# ------------------------------------------------------------------------------------------------ paintings
# The family rule (r8): a title that names a killing, a war, a nude or death.
FAMILY = re.compile(r'(?i)murder|kill|assassin|slaughter|massacre|mord|ermord|totschlag|hinrichtung|massaker'
                    r'|execution|war\b|wars\b|krieg|battle|schlacht|nude|nackt|akt\b|death|dead|dying|tod\b|tode|tot\b'
                    r'|toten|sterb|corpse|leiche|crucifi|kreuzigung|martyr|suicide|selbstmord|grave|grab\b|funeral'
                    r'|begr[aä]bnis')
GENERIC_PAINT = {'self', 'portrait', 'selbstbildnis', 'selbstportrat', 'bildnis', 'portrat', 'still', 'life',
                 'stillleben', 'landscape', 'landschaft', 'untitled', 'ohne', 'titel', 'of', 'a', 'an', 'the', 'with',
                 'man', 'woman', 'young', 'old', 'girl', 'boy', 'lady', 'mann', 'frau', 'junge', 'junger', 'junges',
                 'madchen', 'alter', 'alte', 'eines', 'einer', 'ein', 'eine', 'des', 'der', 'die', 'das', 'mit',
                 'flowers', 'blumen', 'vase', 'study', 'studie', 'head', 'kopf', 'composition', 'komposition'}
ANTHEM = re.compile(r'(?i)anthem|hymne|national song|patriotic')
LAST_YEAR = 1955


def makers(w, prop):
    sts = [(a, r) for p, a, r in MADE[w] if p == prop]
    return {a for a, _ in best(sts)}, {a for a, _ in sts if a}


def died_ok(a):
    ys = DIED.get(a, {None})
    return None not in ys and max(ys) <= LAST_YEAR


def title_twice(ws):
    """The works whose English or German title another work of ws also has."""
    c = Counter((l, fold(label(w, l))) for w in ws for l in ('en', 'de'))
    return {w for w in ws if any(c[(l, fold(label(w, l)))] > 1 for l in ('en', 'de'))}


def maker_kind(K, works, prop, extra, check, fame=None, cap=0):
    """The rules both maker kinds share: one best maker, died by 1955, labels, the family rule, the kind's own
    rule (extra: a reason or None), a title twice, a title that names the maker, then the second source (check:
    None, or the rule and the reason that drop the work), then the cap (cap: at most so many works of one maker
    pass, the best known, a tie by the id; the others r15), then the fame bar (fame: the passing works -> the least
    sitelinks a kept work has; below it r15). The cap counts before the bar, so the bar may fall a step to reach
    the number it wants. Returns the kept works -> maker."""
    kept, pend = {}, []
    for w in sorted(works, key=num_key):
        bst, alls = makers(w, prop)
        nev = (alls | NAMED[w]) - bst
        a = next(iter(bst)) if len(bst) == 1 else None
        fid = f'{K}:{w}:{a}' if a else f'{K}:{w}'
        if not bst:
            v = 'r1'
        elif None in bst:
            v = 'r9'
        elif len(bst) > 1:
            v = 'r5'
        elif not died_ok(a):
            v = 'r13'
        elif a not in BORN:
            v = 'r1'
        else:
            v = labels_rule(w, a)
        if not v and any(FAMILY.search(label(w, l)) for l in ('en', 'de')):
            v = 'r8'
            review[K].append(f'{fid} dropped (r8): the title names a killing, a war, a nude or death')
        if not v and NUDE.get(w):         # Wikidata: its genre is the nude, or it depicts one or nudity
            v = 'r8'
            review[K].append(f'{fid} dropped (r8): a nude by Wikidata ({", ".join(sorted(NUDE[w]))}); '
                             f'its title does not say so ({shown(w)})')
        if not v and w in DESK['r8']:      # the desk's family decision: the work, not its title
            v = 'r8'
            DESK_USED['r8'].add(w)
            review[K].append(f'{fid} dropped (r8): {DESK["r8"][w]}')
        if not v:
            why = extra(w)
            if why:
                v = 'r9'
                review[K].append(f'{fid} dropped (r9): {why} ({shown(w)})')
        if not v:
            sur = surname(a)
            if sur and any(sur in words(label(w, l)) for l in ('en', 'de')):
                v = 'r11'
                review['give-away'].append(f'{fid}: the title holds the surname: "{label(w, "en")}" by {shown(a)}')
            else:
                l = give_away_rule(w, a)
                if l:
                    v = 'r11'
                    review['give-away'].append(give_line(fid, w, a, l))
        if v:
            verdict(K, fid, v, nev)
        else:
            pend.append((w, a, fid, nev))
    twice = title_twice([w for w, *_ in pend])
    got_v = {}
    for w, a, fid, nev in pend:
        v = None
        if w in twice:
            v = 'r14'
            review[K].append(f'{fid} dropped (r14): another work has the title "{label(w, "en")}"')
        else:
            got = check(w, a)
            if got:
                v, why = got
                review[K].append(f'{fid} dropped ({v}): {why}')
        got_v[w] = v
    if cap:
        by = defaultdict(list)
        for w, a, fid, nev in pend:
            if not got_v[w]:
                by[a].append(w)
        over = {}
        for a, ws in by.items():
            ws.sort(key=lambda w: (-SL.get(w, 0), num_key(w)))
            for w in ws[cap:]:
                over[w] = ws[:cap]
        for w, a, fid, nev in pend:
            if w in over:
                got_v[w] = 'r15'
                review[K].append(f'{fid} dropped (r15): the {cap} best known works of {shown(a)} stay (sitelinks: '
                                 f'{", ".join(f"{shown(x)} {SL.get(x, 0)}" for x in over[w])}), not this one '
                                 f'({SL.get(w, 0)})')
    bar = fame([w for w in got_v if not got_v[w]]) if fame else 0
    for w, a, fid, nev in pend:
        v = got_v[w]
        if not v and SL.get(w, 0) < bar:
            v = 'r15'
        if not v:
            kept[w] = a
        verdict(K, fid, v or 'kept', nev)
    return kept


def fame_bar(K, steps, want):
    """The fame bar of a kind: the first of steps (sitelinks, falling) at which want works or more pass every other
    rule; the last step when none does. review.txt gets the count at each step."""
    def bar(passing):
        counts = [(st, sum(1 for w in passing if SL.get(w, 0) >= st)) for st in steps]
        got = next((st for st, n in counts if n >= want), steps[-1])
        review[K].append('the fame bar: ' + ', '.join(f'{n} works with {st} sitelinks or more' for st, n in counts)
                         + f'; the bar is {got} (the first step with {want} or more, else the last)')
        return got
    return bar


def generic_title(w):
    for l in ('en', 'de'):
        if set(words(label(w, l))) <= GENERIC_PAINT:
            return f'a generic title ("{label(w, l)}")'
    return None


# Painters by works: how many paintings and how many literary works (P50, a class under literary work and none
# under manuscript, codex or edition: queries.literary_counts) name each person. One with more literary works than
# paintings is better known for other work (a writer on art, a playwright): no wrong answer, and a painting of
# theirs is not asked (r9). A painter's notebooks do not make him a writer (fix round 3).
PWORKS = {qid(val(x, 'a')): int(val(x, 'n')) for x in Bs('painter-works')}
AWORKS = Q.literary_counts(Bs('author-work-types'), Bs('work-classes'))


def writer_more(a):
    return AWORKS.get(a, 0) > PWORKS.get(a, 0)


# A wrong painter is a painter by the German description of the person: before its first comma a word ends in
# "Maler", "Malerin", "Künstler" or "Künstlerin" ("japanischer Dichter und Maler", "Landschaftsmaler", "Landschafts-
# und Porträtmaler"). An actress, a composer or an empress whose item also says "painter" is none (fix round 3); nor
# is a writer, critic or inventor whose description names painting after the first comma ("englischer
# Schriftsteller, Maler, ..."), nor "Professor für Malerei", nor a person without a German description (fix round
# 4). The right painters of the kept paintings are choices whatever their description says (PEOPLE below).
PAINTER_WORD = re.compile(r'(?i)(?:maler|künstler)(?:in)?\b')


def painter_by_description(a):
    return bool(PAINTER_WORD.search(DESC_DE.get(a, '').split(',')[0]))


def painting_extra(w):
    why = generic_title(w)
    if why:
        return why
    bst, _ = makers(w, 'P170')
    a = next(iter(bst)) if len(bst) == 1 else None
    if a and writer_more(a):
        return f'its painter is better known for other work ({AWORKS.get(a, 0)} literary works, ' \
               f'{PWORKS.get(a, 0)} paintings: {shown(a)})'
    return None


def museum(w, a):
    why = museum_says(w, a)
    return ('r7', why) if why else None


def museum_says(w, a):
    """None when every museum that holds the painting names its Wikidata painter, flatly (r7): by the Wikidata id
    the museum gives, else by the painter's surname in its name. A museum's name with a qualifier (attributed to,
    workshop of, follower of ...) or another painter, no answer, or a source that stopped drops the painting."""
    sur = surname(a)
    for key, ids in sorted(PAINT[w].items(), key=lambda kv: [m for m, _ in MUSEUMS].index(kv[0])):
        stop = {'aic': AIC_STOP, 'met': MET_STOP, 'cma': CMA_STOP, 'nga': NGA_STOP}[key]
        for oid in ids:
            got = museum_answer(key, oid)
            if got is None:
                return f'the {key} source stopped ({stop})' if stop else f'no {key} answer for {oid} ({shown(w)})'
            for name, wd, qual in got:
                if qual:
                    return f'the {key} source says "{qual} {name}", Wikidata {shown(a)} ({shown(w)})'
                if wd:
                    if wd != a:
                        return f'the {key} source names {wd}, Wikidata {shown(a)} ({shown(w)})'
                elif not (sur and sur in words(name)):
                    return f'the {key} source names "{name}", Wikidata {shown(a)} ({shown(w)})'
            if not got:
                return f'the {key} source names no painter for {oid} ({shown(w)})'
    return None


def museum_answer(key, oid):
    """A museum's makers of an object: [(name, Wikidata id or None, qualifier or '')], None without an answer."""
    if key == 'aic':
        got = AIC.get(oid)
        body = (got or {}).get('data') or {}
        return [(body.get('artist_title') or '', None, '')] if got else None
    if key == 'met':
        body = MET.get(oid)
        if not body:
            return None
        wd = qid(body['artistWikidata_URL']) if body.get('artistWikidata_URL') else None
        return [(body.get('artistDisplayName') or '', wd, body.get('artistPrefix') or '')]
    if key == 'cma':
        body = (CMA.get(oid) or {}).get('data')
        if not body:
            return None
        return [(c.get('description') or '', None, c.get('qualifier') or '') for c in body.get('creators', [])
                if c.get('role') == 'artist']
    return NGA.get(oid)


# The paintings' fame bar falls in steps until PAINT_WANT paintings pass, never below the floor of the query. At
# most PAINTER_CAP paintings of one painter pass, before the bar counts (fix round 4: a painter asked 7 times was
# the answer whenever he was shown).
PAINT_STEPS, PAINT_WANT = (20, 15, 12, Q.PAINT_SL_FLOOR), 40
PAINTER_CAP = 3
KEPT_PAINTINGS = maker_kind('painter', [w for w in PAINT if w in MADE], 'P170', painting_extra, museum,
                            fame_bar('painter', PAINT_STEPS, PAINT_WANT), PAINTER_CAP)
for w in sorted(NUDITY_ONLY & set(KEPT_PAINTINGS), key=num_key):
    review['painter'].append(f'painter:{w}:{KEPT_PAINTINGS[w]} kept: Wikidata says it depicts nudity, not a nude; '
                             f'read for the family rule ({shown(w)})')
# The people the painter kind may offer: its kept painters and the painters of the people query who died by 1955,
# with a birth year and labels in both languages. A painter of the people query must also be the creator of at
# least PAINTER_WORKS_MIN paintings, have no more written works than paintings (writer_more) and be a painter by
# the German description (painter_by_description). The kept painters need none of these three: each is the
# answer of a row, so he is a choice (review.txt names one whose description fails). The desk's painter lines
# (fix round 5) name a person who is a painter in spite of the description ("Malerschule", "Malerei"); the word
# rule stays as it is. make.py stops at such a line that does nothing: a person not in the people query, one the
# rule keeps already (a painter by the description, or the painter of a kept painting), or one another rule
# drops (too few paintings, a writer, died after 1955, no birth year or labels).
PEOPLE = {}


def painter_by_works(a):
    return 'painter' in OCC.get(a, ()) and PWORKS.get(a, 0) >= Q.PAINTER_WORKS_MIN and not writer_more(a) \
        and died_ok(a) and a in BORN and not labels_rule(a)


for a in DESK['painter']:
    if a not in OCC:
        sys.exit(f'desk.tsv: painter {a}: no person of the people query; the line does nothing')
    if a in KEPT_PAINTINGS.values() or painter_by_works(a) and painter_by_description(a):
        sys.exit(f'desk.tsv: painter {a}: the rule keeps {shown(a)} already; the line does nothing')
    if not painter_by_works(a):
        sys.exit(f'desk.tsv: painter {a}: another rule drops {shown(a)} (paintings, written works, death, birth '
                 f'or labels); the line does nothing')
ps = set(KEPT_PAINTINGS.values()) | {a for a, o in OCC.items()
                                     if 'painter' in o and PWORKS.get(a, 0) >= Q.PAINTER_WORKS_MIN
                                     and not writer_more(a) and painter_by_description(a)} | set(DESK['painter'])
for a in ps:
    if died_ok(a) and a in BORN and not labels_rule(a):
        PEOPLE[(a, 'painter')] = min(BORN[a])
# The desk's nowrong lines (fix round 6) keep a person out of every painting's wrong answers: no painting of his
# tradition is kept, so beside the others he is struck out at a glance (the painters of Japan and China). A line on
# a person, not on rows, so that no redraw puts him into the next row. make.py stops at such a line on a kept
# painting's painter (he is its answer), on a person a painter line keeps in, and at one that does nothing: a
# person not in the people query, or one who is no wrong answer of any painting anyway.
for a, why in DESK['nowrong'].items():
    if a in KEPT_PAINTINGS.values():
        sys.exit(f'desk.tsv: nowrong {a}: {shown(a)} is the painter of a kept painting, its answer')
    if a not in OCC:
        sys.exit(f'desk.tsv: nowrong {a}: no person of the people query; the line does nothing')
    if a in DESK['painter']:
        sys.exit(f'desk.tsv: nowrong {a}: the desk\'s painter line keeps {shown(a)} in; one of the two lines goes')
    if (a, 'painter') not in PEOPLE:
        sys.exit(f'desk.tsv: nowrong {a}: {shown(a)} is no wrong answer of any painting anyway; the line does nothing')
    del PEOPLE[(a, 'painter')]
    review['painter'].append(f'{shown(a)} is a wrong answer of no painting by the desk\'s line '
                             f'("{DESC_DE.get(a, "")}"): {why}')
for a in sorted({a for a in OCC if painter_by_works(a) and not painter_by_description(a)}
                - set(KEPT_PAINTINGS.values()), key=num_key):
    if a in DESK['painter']:
        review['painter'].append(f'{shown(a)} is a wrong answer as a painter by the desk\'s line, though the German '
                                 f'description names no painter before its first comma ("{DESC_DE.get(a, "")}"): '
                                 f'{DESK["painter"][a]}')
    else:
        review['painter'].append(f'{shown(a)} is no wrong answer: the German description names no painter before '
                                 f'its first comma ("{DESC_DE.get(a, "")}")')
for a in sorted({a for a in KEPT_PAINTINGS.values() if not painter_by_description(a)}, key=num_key):
    review['painter'].append(f'{shown(a)} is a choice as the painter of a kept painting, though the German '
                             f'description names no painter before its first comma ("{DESC_DE.get(a, "")}")')

# ------------------------------------------------------------------------------------------------ the snapshot
lines = defaultdict(list)


def row(name, *fields):
    for t in fields:
        if '\t' in t or '\n' in t:
            sys.exit(f'{name}: a field holds a tab or a line break')
    lines[name].append('\t'.join(fields))


def keyq(q):
    return num_key(q) if q and q[0] == 'Q' and q[1:].isdigit() else 0


for c in COUNTRIES:
    row('countries.tsv', c, GEO.get(ISO[c], {}).get('continent', ''))
for c in COUNTRIES:
    for cap in sorted({s[0] for s in caps[c]}, key=num_key):
        if f'capital:{c}:{cap}' in verdicts:
            row('capitals.tsv', c, cap)
for fid in verdicts:
    k, *ids = fid.split(':')
    if k == 'border':
        row('borders.tsv', *ids)
    elif k == 'continent' and len(ids) == 2:
        row('continents.tsv', *ids)
    elif k == 'work' and len(ids) == 2:
        row('works.tsv', *ids)
for e, (n, s) in sorted(ELEM.items(), key=lambda kv: num_key(kv[0])):
    row('elements.tsv', e, str(n), s)
for a in sorted({a for a in KEPT_WORKS.values()}, key=num_key):
    row('authors.tsv', a, str(max(death[a])))
for w in sorted(KEPT_WORKS, key=num_key):
    for f in sorted({v for v, _ in wprops[w]['form'] if v}, key=num_key):
        row('work-props.tsv', w, 'form', f)
    langs = {(words(t) or [v])[-1] for v, t in wprops[w]['lang'] if v}
    for l in sorted(langs):
        row('work-props.tsv', w, 'lang', l)
for fid in verdicts:
    k, *ids = fid.split(':')
    if len(ids) == 2 and k in ('moon', 'star', 'painter'):
        row({'moon': 'moons.tsv', 'star': 'stars.tsv', 'painter': 'paintings.tsv'}[k], *ids)
    elif len(ids) == 2 and k == 'planet':
        row('planets.tsv', *ids)
    elif len(ids) == 2 and k == 'animal':
        row('animals.tsv', ids[0], ids[1], KEPT_ANIMALS.get(ids[0], (None, '-'))[1])
for c, h in sorted(HALF.items(), key=lambda kv: num_key(kv[0])):
    row('constellations.tsv', c, h)
for (a, kind), y in sorted(PEOPLE.items(), key=lambda kv: (num_key(kv[0][0]), kv[0][1])):
    row('people.tsv', a, kind, str(y))
# The desk's surprising and never lines name kept facts; a surprising fact is never a question for children.
for fid in list(DESK['surprising']) + list(DESK_NEVER):
    if verdicts.get(fid, ('none',))[0] != 'kept':
        sys.exit(f'desk.tsv: {fid} is no kept fact')
for fid in DESK['surprising']:      # a desk line that no section applied would pass unseen
    if fid not in SURPRISING:
        sys.exit(f'desk.tsv: surprising {fid}: this rule marks a border, a continent or an animal fact only')
for fid in DESK['r8']:
    if fid not in DESK_USED['r8']:
        sys.exit(f'desk.tsv: r8 {fid}: no fact took this line (the id: a kept member country, or a painting)')
for fid in DESK['r9']:
    if fid not in DESK_USED['r9']:
        sys.exit(f'desk.tsv: r9 {fid}: no border, star or animal fact took this line (the id: border:A:B of two '
                 'member countries, the smaller number first, star:STAR:CONSTELLATION or animal:TAXON:GROUP)')
# a never line keeps out an item the fact's kind could offer, which the sources had not kept out already
CHOICES = {'continent': set(SIX), 'border': set(COUNTRIES),
           'capital': set(COUNTRIES) | {s[0] for c in caps for s in caps[c]},
           'work': {a for w in wauth for a, _ in wauth[w] if a}, 'moon': set(KEPT_PLANETS),
           'star': set(HALF), 'painter': {a for a, k in PEOPLE if k == 'painter'}}
for key in DESK['never']:
    fact, _, q = key.partition('/')
    if q not in CHOICES.get(fact.split(':')[0], set()):
        sys.exit(f'desk.tsv: never {key}: {q} is no choice of a {fact.split(":")[0]} fact')
for key in DESK_IDLE:
    sys.exit(f'desk.tsv: never {key}: the sources keep the item out already; the line does nothing')
for fid, why in SURPRISING.items():
    MARKS.append((fid, 'surprising', why))
for fid in sorted(verdicts, key=lambda f: (f.split(':')[0], [keyq(x) for x in f.split(':')[1:]])):
    v, nev = verdicts[fid]
    row('verdicts.tsv', fid, v, ','.join(nev) or '-')
for fid, mark, why in sorted(MARKS, key=lambda m: (m[1], m[0].split(':')[0], [keyq(x) for x in m[0].split(':')[1:]])):
    row('marks.tsv', fid, mark, why)

# Every item named anywhere in source/: its sitelinks and labels (empty when the export check refuses one).
named = set()
for name, ls in lines.items():
    for line in ls:
        named |= set(re.findall(r'\bQ[0-9]+\b', line))
# A labels.tsv line for an item no line names (review.txt aside) does nothing: stop, as for an idle desk line.
idle = [f'{q}:{l}' for q, l in sorted(OVER, key=lambda k: (num_key(k[0]), k[1])) if q not in named]
if idle:
    sys.exit(f'labels.tsv: {", ".join(idle)} names no item of the snapshot; nothing written')
named |= {q for q, _ in OVER}
for q in sorted(named, key=num_key):
    d = LAB.get(q, {}) if q not in HIT else {}
    row('items.tsv', q, str(SL.get(q, '')), d.get('en') or '', d.get('de') or '', d.get('mul') or '')

HEAD = {
    'countries.tsv': '# country\tGeoNames continent code (groups wrong answers)',
    'capitals.tsv': '# country\tcapital (candidate facts; verdicts.tsv says which are kept)',
    'borders.tsv': '# country\tcountry (the smaller id first)',
    'continents.tsv': '# country\tcontinent',
    'elements.tsv': '# element\tatomic number\tsymbol (kept elements only)',
    'works.tsv': '# work\tauthor',
    'authors.tsv': '# author\tyear of death (authors of kept works)',
    'work-props.tsv': '# work\tform (an item) or lang (the last word of the language\'s English label)\tvalue',
    'verdicts.tsv': '# fact id\tkept or the rule that dropped it\tids that may never be a wrong answer',
    'marks.tsv': '# fact id\tmark (child: an everyday element, the only elements for children; surprising: never a '
                 'question for children)\treason',
    'animals.tsv': '# animal\tgroup\tthe group it is often taken for (-: none) (candidate facts; verdicts.tsv '
                   'says which are kept)',
    'planets.tsv': '# planet\tplace from the Sun',
    'moons.tsv': '# moon\tplanet (candidate facts)',
    'stars.tsv': '# star\tconstellation (candidate facts)',
    'constellations.tsv': '# constellation\thalf of the sky (N or S: the mean declination of its catalogue stars)',
    'paintings.tsv': '# painting\tpainter (candidate facts)',
    'people.tsv': '# person\tpainter\tyear of birth (who may be a choice: died by 1955, labels in en and de)',
    'items.tsv': '# item\tsitelinks\ten label\tde label\tmul label (empty: none, or refused by the export check)',
}
for name in HEAD:
    lines[name].insert(0, HEAD[name])

# SOURCES: each query's text (in queries/), date, bytes and sha256 of its raw answer; each check file.
qdir = SRC / 'queries'
qdir.mkdir(exist_ok=True)
for old in qdir.glob('*.rq'):
    old.unlink()
logged = defaultdict(list)
for line in (RAW / 'fetch.tsv').read_text().splitlines():
    name, url, when, size, secs, digest = line.split('\t')
    logged[name].append((url, when, size, digest))
# per name the last request whose answer is the raw file (a broken answer is redone; a query text tried and
# given up leaves its request in the log, and a name no longer asked has neither answer nor query text here);
# a raw file that no request gave stops the run
fetched, stopped_parts = {}, []
for name, reqs in logged.items():
    path = RAW / (name if '.' in name else f'{name}.json')
    if not path.exists() and not (RAW / f'{name}.rq').exists():
        continue
    if not path.exists() and (RAW / f'{name}.stopped').exists():    # a museum's query that stopped (PAINT_STOP)
        stopped_parts.append(f'stopped\t{name}\t{(RAW / f"{name}.stopped").read_text().strip()}\t\t\t')
        continue
    data = path.read_bytes() if path.exists() else b''
    got = [r for r in reqs if r[3] == hashlib.sha256(data).hexdigest()]
    if not got:
        sys.exit(f'{name}: the raw file no longer has the sha256 fetch.tsv recorded')
    fetched[name] = got[-1]
src = ['# Wikidata\'s facts are under CC0 1.0. GeoNames (geonames.org), CC BY 4.0 '
       '(https://creativecommons.org/licenses/by/4.0/):',
       '# of its countryInfo.txt this folder holds, changed, the continent code of each country (countries.tsv), '
       'its neighbours',
       '# and capitals as Wikidata ids (the never lists of verdicts.tsv), and where it differs from Wikidata a '
       'capital name or',
       '# continent code (review.txt).',
       '# Two columns are derived from check sources: the half of the sky of a constellation (constellations.tsv) '
       'from the',
       '# declinations of its stars in the Bright Star Catalogue, and the group an animal is often taken for '
       '(animals.tsv)',
       '# from the class, order and family GBIF gives (CONFUSED in make.py).',
       '# kind\tname\twhere\tfetched (UTC)\tbytes\tsha256 of the raw answer']
items_of = defaultdict(list)
for name in [n for n in fetched if '/' in n]:
    items_of[name.split('/')[0]].append(fetched.pop(name))
for name in sorted(fetched, key=lambda n: (n.endswith(('.txt', '.csv', '.html', '.gz')), n)):
    url, when, size, digest = fetched[name]
    if '.' in name:
        src.append(f'check\t{name}\t{url}\t{when}\t{size}\t{digest}')
    else:
        (qdir / f'{name}.rq').write_text((RAW / f'{name}.rq').read_text())
        src.append(f'query\t{name}\tqueries/{name}.rq, sent to {url}\t{when}\t{size}\t{digest}')
for source, got in sorted(items_of.items()):
    if not (RAW / f'{source}.all').exists():     # a source that stopped writes no list; its kind ships nothing
        stop = (RAW / f'{source}.stopped')
        src.append(f'items\t{source}: {len(got)} answers, then stopped\t'
                   f'{stop.read_text().strip() if stop.exists() else "not asked to the end"}\t\t\t')
        continue
    data = (RAW / f'{source}.all').read_bytes()
    pattern = {'gbif': 'https://api.gbif.org/v1/species/match?name=<scientific name>&kingdom=Animalia',
               'aic': 'https://api.artic.edu/api/v1/artworks/<P4610>?fields=id,title,artist_title,artist_id',
               'met': 'https://collectionapi.metmuseum.org/public/collection/v1/objects/<P3634>',
               'cma': f'https://openaccess-api.clevelandart.org/api/artworks/<{CMA_PROP}>'}[source]
    src.append(f'items\t{source}: {len(got)} answers\t{pattern}\t{min(g[1] for g in got)} to '
               f'{max(g[1] for g in got)}\t{len(data)}\t{hashlib.sha256(data).hexdigest()} (the sorted answers)')
lines['SOURCES'] = src + stopped_parts

# Odd labels of the kept facts: taken from "mul", or long (the page shows at most two lines).
shown_items = set()
for fid, (v, _) in verdicts.items():
    if v == 'kept':
        shown_items |= {x for x in fid.split(':')[1:] if re.fullmatch(r'Q[0-9]+', x)}
for q in sorted(shown_items, key=num_key):
    for l in ('en', 'de'):
        t = label(q, l)
        if not OVER.get((q, l)) and not LAB.get(q, {}).get(l):
            review['labels'].append(f'{q} {l}: "{t}" (from the "mul" label)')
        elif len(t) > 34:
            review['labels'].append(f'{q} {l}: "{t}" ({len(t)} characters)')
for (q, l), t in sorted(OVER.items(), key=lambda kv: (num_key(kv[0][0]), kv[0][1])):
    review['labels'].append(f'{q} {l}: "{t}" from labels.tsv, for "{LAB.get(q, {}).get(l) or LAB.get(q, {}).get("mul")}"')

# review.txt: what each rule cost, then what a person must read.
CODES = {'r0': 'not a current member', 'r1': 'no statement', 'r3': 'only ended or deprecated statements',
         'r4': 'a statement is disputed', 'r5': 'several current values', 'r6': 'a label is missing in en or de (or is the scientific name, or a genus has no German name of one animal)',
         'r7': 'the second source differs or does not know it', 'r8': 'on the desk\'s list (touchy)',
         'r9': 'outside the kind (not one of the six, compiled, anonymous, a far part)',
         'r10': 'author died 1926 or later, or no death date', 'r11': 'the subject gives the answer away',
         'r12': 'a word the export check refuses',
         'r13': 'painter died after 1955, or no death date',
         'r14': 'the name is not one thing\'s (a title or name another work, star or group also has)',
         'r15': 'beyond the most known (the animals asked of GBIF per group, the moons kept, a star of fewer than 26 '
                'sitelinks, the fifth star of a cluster, a painting below the fame bar or beyond the '
                f'{PAINTER_CAP} best known of its painter)'}
rv = ['Stage 1 review (make.py writes it; read it before a release).', '',
      f'Member countries before the drop rules: {len(COUNTRIES)}.', '']
for kind in ('countries', 'capital', 'border', 'continent', 'element', 'work', 'animal', 'planet', 'moon', 'star',
             'painter'):
    c = counts[kind]
    rv.append(f'{kind}: {sum(c.values())} facts, kept {c["kept"]}; '
              + ', '.join(f'{r} {c[r]}' for r in sorted((r for r in c if r != 'kept'), key=lambda r: int(r[1:]))))
rv.append('')
rv += [f'{k}: {v}' for k, v in CODES.items()]
for sec in ('countries', 'capital', 'border', 'continent', 'element', 'work', 'animal', 'moon', 'star', 'painter',
            'give-away', 'surprising', 'labels'):
    if review[sec]:
        rv += ['', f'## {sec}'] + review[sec]
lines['review.txt'] = rv

for name, ls in lines.items():
    for i, line in enumerate(ls, 1):
        if gpe.line_hits(f'games/quiz/source/{name}', line):
            sys.exit(f'{name}:{i}: the export check refuses this line; nothing written')
for name, ls in lines.items():
    (SRC / name).write_text('\n'.join(ls) + '\n')
print('\n'.join(rv[:12]))
