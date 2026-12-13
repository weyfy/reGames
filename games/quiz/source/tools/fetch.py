"""Stage 1, part one: fetches the quiz's facts and its check sources (README.md). Run by hand, never by a build.

    python3 -I fetch.py RAW

RAW is a folder outside the repository. It gets each query's text (NAME.rq), each answer (NAME.json),
the three check files, and fetch.tsv: per request the name, the URL, the time (UTC), bytes, seconds and sha256.

The requests are anonymous: the client name curl-research and the query, nothing else. One at a time, 8 seconds
apart. The first answer that asks to slow down (HTTP 429 or 503, or a Retry-After) or fails stops the run.
Some queries list the items an earlier answer named; so the order below is fixed. A run that stopped goes on
in the same folder: what it already has (the same query text, a check file) is not asked again. A query that
feeds one second source alone (a museum's paintings) and the per-item sources stop only that part (NAME.stopped),
for good; the run goes on without it."""
import datetime
import hashlib
import http.client
import importlib.util
import json
import pathlib
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

# The query texts sit beside this file (python3 -I does not put this folder on the path).
_here = pathlib.Path(__file__).resolve().parent
_spec = importlib.util.spec_from_file_location('queries', _here / 'queries.py')
queries = importlib.util.module_from_spec(_spec)
sys.dont_write_bytecode = True
_spec.loader.exec_module(queries)

SPARQL = 'https://query.wikidata.org/sparql'
CHECKS = [
    ('countryInfo.txt', 'https://download.geonames.org/export/dump/countryInfo.txt'),
    ('pubchem-periodictable.csv', 'https://pubchem.ncbi.nlm.nih.gov/rest/pug/periodictable/CSV'),
    ('pg_catalog.csv', 'https://www.gutenberg.org/cache/epub/feeds/pg_catalog.csv'),
]
PAUSE = 8

# The second pack's second sources (the brief names each).
GBIF = 'https://api.gbif.org/v1/species/match?'
JPL = 'https://ssd.jpl.nasa.gov/sats/discovery.html'
BSC = 'http://tdc-www.harvard.edu/catalogs/bsc5.dat.gz'
AIC = 'https://api.artic.edu/api/v1/artworks/{}?fields=id,title,artist_title,artist_id'
MET = 'https://collectionapi.metmuseum.org/public/collection/v1/objects/{}'
CMA = 'https://openaccess-api.clevelandart.org/api/artworks/{}'
NGA = 'https://raw.githubusercontent.com/NationalGalleryOfArt/opendata/main/data/{}'
NGA_TABLES = ['objects.csv', 'objects_constituents.csv', 'constituents.csv']

raw = pathlib.Path(sys.argv[1])
log = raw / 'fetch.tsv'
first = [True]


class Stop(Exception):
    """The service refused, asked to wait, or the answer broke off: the run stops for that source."""


def get(name, url, data=None, accept='*/*', missing=False):
    """The answer's bytes; None for a 404 when missing is true (a per-item source that does not know the item)."""
    if not first[0]:
        time.sleep(PAUSE)
    first[0] = False
    req = urllib.request.Request(url, data=data, headers={'User-Agent': 'curl-research', 'Accept': accept})
    t = time.time()
    when = datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')
    try:
        with urllib.request.urlopen(req, timeout=120) as r:
            body = r.read()
            if r.headers.get('Retry-After'):
                raise Stop(f'{name}: the service asks to wait (Retry-After {r.headers.get("Retry-After")}); stopping')
    except urllib.error.HTTPError as e:
        if e.code == 404 and missing and not e.headers.get('Retry-After'):
            body = None
        else:
            raise Stop(f'{name}: HTTP {e.code} {e.reason}; Retry-After {e.headers.get("Retry-After")}; stopping')
    except (OSError, http.client.HTTPException) as e:
        raise Stop(f'{name}: the answer broke off ({type(e).__name__}); stopping')
    secs = time.time() - t
    size, digest = (len(body), hashlib.sha256(body).hexdigest()) if body is not None else (0, '404')
    with open(log, 'a') as f:
        f.write(f'{name}\t{url}\t{when}\t{size}\t{secs:.1f}\t{digest}\n')
    print(f'{name}: {size} bytes in {secs:.1f} s, sha256 {digest[:16]}', flush=True)
    return body


def per_item(source, keys, url_of, accept='application/json'):
    """Asks a per-item source for each key, one at a time: RAW/SOURCE/KEY.json holds each answer (.404 when the
    source does not know the item), RAW/SOURCE.all the sorted lines "key<TAB>answer" whose sha256 SOURCES gives.
    The first refusal stops this source (RAW/SOURCE.stopped says why) and the run goes on with the next."""
    d = raw / source
    d.mkdir(exist_ok=True)
    stopped = raw / f'{source}.stopped'
    if stopped.exists():
        print(f'{source}: stopped before ({stopped.read_text().strip()}); not asked again')
        return
    for k in keys:
        if (d / f'{k}.json').exists() or (d / f'{k}.404').exists():
            continue
        try:
            body = get(f'{source}/{k}', url_of(k), accept=accept, missing=True)
        except Stop as e:
            stopped.write_text(f'{e}\n')
            print(e)
            return
        if body is None:
            (d / f'{k}.404').write_text('')
        else:
            (d / f'{k}.json').write_bytes(body)
    lines = []
    for k in keys:
        f = d / f'{k}.json'
        body = f.read_bytes().decode().replace('\n', ' ').replace('\t', ' ') if f.exists() else '404'
        lines.append(f'{k}\t{body}\n')
    (raw / f'{source}.all').write_text(''.join(sorted(lines)))


def ask(name, text, part=False):
    # A run that stopped can go on in the same folder: an answer already there for the same text is used again.
    # part: the query feeds one second source alone (a museum's paintings); a failure stops that part for good
    # (RAW/NAME.stopped) and the run goes on without it.
    q, j, stopped = raw / f'{name}.rq', raw / f'{name}.json', raw / f'{name}.stopped'
    if q.exists() and j.exists() and q.read_text() == text:
        return json.loads(j.read_bytes())['results']['bindings']
    if part and stopped.exists():
        print(f'{name}: stopped before ({stopped.read_text().strip()}); not asked again')
        return None
    q.write_text(text)
    try:
        body = get(name, SPARQL, urllib.parse.urlencode({'query': text, 'format': 'json'}).encode(),
                   'application/sparql-results+json')
    except Stop as e:
        if part:
            stopped.write_text(f'{e}\n')
            print(e)
            return None
        sys.exit(str(e))
    try:
        rows = json.loads(body)['results']['bindings']
    except (ValueError, KeyError):
        # The service stops a query at its time limit in the middle of the answer and appends the error to it.
        (raw / f'{name}.broken').write_bytes(body)
        if part:
            stopped.write_text(f'{name}: the answer is not whole (kept as {name}.broken)\n')
            return None
        sys.exit(f'{name}: the answer is not whole (kept as {name}.broken); stopping')
    (raw / f'{name}.json').write_bytes(body)
    return rows


def main():
    members = ask('members', queries.MEMBERS)
    parts = ask('member-parts', queries.MEMBER_PARTS)
    countries = queries.member_countries(members, parts)
    if len(countries) != 193:
        print(f'warning: {len(countries)} member countries, not 193 (make.py stops on it)')
    vals = queries.values(countries)
    rows = ask('countries', queries.COUNTRIES.replace('{VALUES}', vals))
    caps = sorted({queries.qid(x['cap']['value']) for x in rows if 'cap' in x})
    ask('capital-names', queries.CAPITAL_NAMES.replace('{VALUES}', queries.values(caps)))
    ask('borders', queries.BORDERS.replace('{VALUES}', vals))
    ask('continents', queries.CONTINENTS.replace('{VALUES}', vals))
    ask('elements', queries.ELEMENTS)
    works = ask('works', queries.WORKS)
    ws = sorted({queries.qid(x['w']['value']) for x in works})
    authors = set()
    for i, batch in enumerate(queries.batches(ws, 300)):
        rows = ask(f'work-authors-{i}', queries.WORK_AUTHORS.replace('{VALUES}', queries.values(batch)))
        # An author of unknown value comes as a blank node, not an item (make.py: anonymous, r9).
        authors |= {queries.qid(x['a']['value']) for x in rows if queries.is_item(x['a']['value'])}
    for i, batch in enumerate(queries.batches(ws, 400)):
        ask(f'work-facts-{i}', queries.WORK_FACTS.replace('{VALUES}', queries.values(batch)))
    for i, batch in enumerate(queries.batches(sorted(set(ws) | set(authors)), 500)):
        ask(f'labels-{i}', queries.LABELS.replace('{VALUES}', queries.values(batch)))
    for name, url in CHECKS:
        if not (raw / name).exists():
            try:
                (raw / name).write_bytes(get(name, url))
            except Stop as e:
                sys.exit(str(e))
    pack2()


def ids(rows, k):
    return sorted({queries.qid(x[k]['value']) for x in rows if k in x and queries.is_item(x[k]['value'])},
                  key=queries.num_key)


def batched(prefix, text, xs, n):
    out = []
    for i, batch in enumerate(queries.batches(xs, n)):
        out += ask(f'{prefix}-{i}', text.replace('{VALUES}', queries.values(batch)))
    return out


def pack2():
    """The second pack's queries: animals, the sky and paintings."""
    taxa_rows = ask('taxa', queries.TAXA)
    taxa = ids(taxa_rows, 't')
    facts = batched('taxon-facts', queries.TAXON_FACTS, taxa, 300)
    above = batched('taxon-above', queries.TAXON_ABOVE, taxa, 100)
    # the organisms known by a common name (the dog) and the taxa they name
    common = ask('common', queries.COMMON)
    more = sorted((set(ids(common, 'c')) | set(ids(common, 't'))) - set(taxa), key=queries.num_key)
    facts += batched('taxon-facts-c', queries.TAXON_FACTS, more, 300)
    above += batched('taxon-above-c', queries.TAXON_ABOVE, more, 100)
    # a taxon whose chain names no kingdom (the horse): the taxa of its scientific name and of the name above it
    table = queries.taxa_table(taxa_rows, facts, above, common)
    named = ask('taxon-names', queries.TAXON_NAMES.replace('{VALUES}', queries.strings(queries.chainless(table))))
    more = sorted(set(ids(named, 'p')) - set(taxa) - set(more), key=queries.num_key)
    facts += batched('taxon-facts-n', queries.TAXON_FACTS, more, 300)
    above += batched('taxon-above-n', queries.TAXON_ABOVE, more, 100)
    table = queries.taxa_table(taxa_rows, facts, above, common, named)
    planets = ids(ask('planets', queries.PLANETS), 'p')
    moons = ask('moons', queries.MOONS.replace('{VALUES}', queries.values(planets)))
    ask('constellations', queries.CONSTELLATIONS)
    stars = sorted(set(ids(ask('stars', queries.STARS), 's'))
                   | set(ids(ask('stars-famous', queries.STARS_FAMOUS), 's')), key=queries.num_key)
    facts = batched('star-facts', queries.STAR_FACTS, stars, 300)
    batched('star-labels', queries.LABELS, stars, 500)
    batched('types', queries.TYPE_UP, sorted(set(ids(moons, 'type')) | set(ids(facts, 'type')),
                                              key=queries.num_key), 300)
    paint = paintings()
    makers = batched('makers', queries.MAKERS, sorted(set(paint), key=queries.num_key), 300)
    # only works whose makers all died by 1955 can be kept (make.py, r13): the rest are not asked about
    old = queries.old_works(makers)
    batched('named', queries.NAMED, old, 200)
    batched('work-types', queries.WORK_TYPES, old, 300)
    batched('nudes', queries.NUDES, old, 300)
    people_rows = ask('people', queries.PEOPLE)
    people = ids(people_rows, 'a')
    # the painters by occupation and the makers of the old paintings: how many paintings and how many written works
    painters = sorted(set(ids([x for x in people_rows if x['occ']['value'].endswith('/Q1028181')], 'a'))
                      | set(ids([x for x in makers if x['p']['value'] == 'P170'
                                    and queries.qid(x['w']['value']) in old], 'a')), key=queries.num_key)
    batched('painter-works', queries.PAINTER_WORKS, painters, 200)
    work_rows = batched('author-work-types', queries.AUTHOR_WORK_TYPES, painters, 200)
    batched('work-classes', queries.WORK_CLASSES, ids(work_rows, 't'), 300)
    batched('painter-descriptions', queries.DESCRIPTIONS, painters, 500)
    batched('art-labels', queries.LABELS, sorted(set(old) | set(ids(makers, 'a')) | set(people),
                                                key=queries.num_key), 300)

    # The second sources, after every Wikidata answer: one request at a time, each source stops at its first refusal.
    names = {k: n for _, k, n in queries.animal_candidates(
        table, queries.desk_child_taxa((_here / 'desk.tsv').read_text()))}
    per_item('gbif', sorted(names, key=queries.num_key),
             lambda t: GBIF + urllib.parse.urlencode({'name': names[t], 'kingdom': 'Animalia'}))
    once('jpl-discovery.html', JPL)
    once('bsc5.dat.gz', BSC)
    for t in NGA_TABLES:
        once(f'nga-{t}', NGA.format(t))
    # The most famous first: a source that stops on the way has checked those.
    for source, url in (('aic', AIC), ('met', MET), ('cma', CMA)):
        held = [(sl, w, k) for w, (sl, at) in paint.items() if w in old for k in at.get(source, ())]
        keys = [k for _, _, k in sorted(held, key=lambda x: (-x[0], queries.num_key(x[1]), x[2]))]
        per_item(source, list(dict.fromkeys(keys)), lambda k, url=url: url.format(k))


def paintings():
    """The paintings each museum holds: {work: (sitelinks, {museum: [object ids]})}. Cleveland's property is the one
    Wikidata names for it (queries.cleveland_prop); the run stops when there is not exactly one."""
    prop = queries.cleveland_prop(ask('museum-props', queries.MUSEUM_PROPS))
    if prop is None:
        sys.exit('museum-props: not exactly one Cleveland Museum of Art artwork id property; stopping')
    out = {}
    for source, p in queries.MUSEUMS + [('cma', prop)]:
        for x in ask(f'paintings-{source}', queries.PAINTINGS_AT.replace('{PROP}', p), part=True) or []:
            w = queries.qid(x['w']['value'])
            sl, at = out.setdefault(w, (int(x['wsl']['value']), {}))
            at.setdefault(source, []).append(x['id']['value'])
    return out


def once(name, url):
    """A whole file of a second source, asked once: RAW/NAME."""
    f = raw / name
    if f.exists():
        return
    try:
        f.write_bytes(get(name, url))
    except Stop as e:
        (raw / f'{name}.stopped').write_text(f'{e}\n')
        print(e)


if __name__ == '__main__':
    main()
