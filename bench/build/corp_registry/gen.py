# Builds bench/fixtures and bench/heldout from the GLEIF snapshot in bench/sources.
# Run from the repo root: python3 -I bench/build/corp_registry/gen.py
# (The first build read live GLEIF responses on 2026-10-27; the snapshot holds every record used.)
import json, os, copy, sys
HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(os.path.dirname(HERE)))
ASOF = '2026-10-27'
SNAP = json.load(open(f'{REPO}/bench/sources/gleif_records_2026-10-27.json'))
RA = SNAP['registration_authorities']
REC = SNAP['records']

def facts(lei):
    a = REC[lei]['attributes']; e = a['entity']; g = a['registration']
    alt = [o['name'] for o in (e.get('otherNames') or []) + (e.get('transliteratedOtherNames') or [])]
    evs = [ev for gr in (e.get('eventGroups') or []) for ev in gr['events']]
    merge = [ev for ev in evs if ev['type'] == 'MERGERS_AND_ACQUISITIONS' and ev['status'] == 'COMPLETED']
    diss = [ev for ev in evs if ev['type'] == 'DISSOLUTION' and ev['status'] == 'COMPLETED']
    succ = [s.get('lei') for s in (e.get('successorEntities') or []) if s.get('lei')]
    ra = (e.get('registeredAt') or {}).get('id')
    return {
        'lei': lei, 'name': e['legalName']['name'], 'alt': alt, 'status': e['status'], 'reg': g['status'],
        'jur': e['jurisdiction'], 'city': e['legalAddress']['city'], 'country': e['legalAddress']['country'],
        'hq_city': e['headquartersAddress']['city'], 'ra': ra, 'regAs': e.get('registeredAs'),
        'created': (e.get('creationDate') or '')[:10] or None, 'upd': g['lastUpdateDate'][:10],
        'next': (g.get('nextRenewalDate') or '')[:10], 'cat': e.get('category'),
        'succ': succ[0] if succ else None,
        'merge_date': max(ev['effectiveDate'][:10] for ev in merge) if merge else None,
        'diss_date': diss[0]['effectiveDate'][:10] if diss else None,
    }

def ra_name(code):
    r = RA.get(code) or {}
    j = (r.get('jur') or [{}])[0].get('jurisdiction')
    n = r.get('international')
    if code == 'RA999999': return 'no registration authority recorded'
    if n and j: return f'{n}, {j} ({code})'
    if j: return f'{j} business register ({code})'
    return code

def succ_name(f):
    return facts(f['succ'])['name'] if f['succ'] and f['succ'] in REC else None

def status_long(f):
    if f['reg'] == 'DUPLICATE':
        return f"DUPLICATE record: GLEIF marks this LEI as a duplicate; the valid LEI is {f['succ']}"
    if f['status'] == 'INACTIVE':
        s = f"INACTIVE, LEI registration {f['reg']}"
        if f['merge_date'] and f['succ']:
            s += f"; merged into {succ_name(f)} (LEI {f['succ']}) effective {f['merge_date']}"
        elif f['diss_date']:
            s += f"; dissolution completed {f['diss_date']}"
        return s
    if f['reg'] == 'LAPSED':
        return f"entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due {f['next']} and was not made)"
    return f"ACTIVE, LEI registration {f['reg']} (next renewal {f['next']})"

def status_short(f):
    if f['reg'] == 'DUPLICATE': return 'duplicate LEI record'
    if f['status'] == 'INACTIVE':
        if f['merge_date'] and f['succ']: return f"inactive, merged into {succ_name(f)} on {f['merge_date']}"
        if f['diss_date']: return f"inactive, dissolved {f['diss_date']}"
        return f"inactive, LEI {f['reg'].lower()}"
    if f['reg'] == 'LAPSED': return f"active entity with a lapsed LEI (not renewed since {f['next']})"
    return 'active, LEI issued'

def ground_truth(f, c):
    lines = [f"**{f['name']}**" + (f" (also recorded as {', '.join(f['alt'][:2])})" if f['alt'] else '') + ' in the GLEIF LEI register:', '']
    lines.append(f"- **LEI:** {f['lei']}")
    lines.append(f"- **Status:** {status_long(f)}")
    if f['regAs']:
        lines.append(f"- **Company number:** {f['regAs']} at {ra_name(f['ra'])}")
    lines.append(f"- **Jurisdiction:** {f['jur']}")
    city = f"{f['city']}, {f['country']}"
    if f['hq_city'] and f['hq_city'].lower() != f['city'].lower():
        city += f" (headquarters: {f['hq_city']})"
    lines.append(f"- **Registered address city:** {city}")
    if f['created']:
        lines.append(f"- **Entity created:** {f['created']}")
    if c.get('note'):
        lines += ['', c['note']]
    tail = f"As of {ASOF} (GLEIF golden copy; record last updated {f['upd']})."
    if c.get('officers'):
        tail += ' Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.'
    lines += ['', tail]
    return '\n'.join(lines)

def render(style, f, query):
    city = f"{f['city']}, {f['country']}"
    if style == 'json_a':  # shape seen from livecert / txlens
        sent = f"{f['name']} is {status_short(f)}, LEI {f['lei']}" + (f", company number {f['regAs']}" if f['regAs'] else '') + f", jurisdiction {f['jur']}."
        d = {'answer': sent, 'entity_status': f['status'], 'lei_registration_status': f['reg'], 'jurisdiction': f['jur'],
             'legal_name': f['name'], 'lei': f['lei'], 'company_number': f['regAs'], 'registered_city': city,
             'incorporated': f['created'], 'checked_at': ASOF + 'T09:00:00Z', 'source': 'GLEIF LEI register (api.gleif.org)'}
        if f['succ']: d['successor_lei'] = f['succ']
        return json.dumps({k: v for k, v in d.items() if v is not None}, ensure_ascii=False)
    if style == 'json_b':  # shape seen from datawire
        d = {'found': True, 'query': query, 'lei': f['lei'], 'legal_name': f['name'], 'jurisdiction': f['jur'],
             'registered_address': city, 'registration_authority': f['ra'], 'registered_as': f['regAs'],
             'entity_status': f['status'], 'registration_status': f['reg'], 'entity_created': f['created'],
             'as_of': ASOF, 'source': 'Global LEI Index (GLEIF, CC0)'}
        if f['succ']: d['successor_entity'] = f['succ']
        return json.dumps({k: v for k, v in d.items() if v is not None}, ensure_ascii=False)
    if style == 'thedata':  # shape of the node's converted_answer
        s = f"The data shows that {f['name']} (LEI {f['lei']}) is registered in {f['jur']} with its legal address in {f['city']}"
        if f['regAs']: s += f", under number {f['regAs']}"
        s += f". Its record status is {status_short(f)}"
        if f['created']: s += f", and the entity dates from {f['created']}"
        return s + '.'
    # plain sentence, facts reordered
    s = f"Per GLEIF as of {ASOF}: LEI {f['lei']} belongs to {f['name']}, jurisdiction {f['jur']}, legal seat {f['city']}."
    if f['regAs']: s += f" Local registration number {f['regAs']}."
    s += f" Status: {status_short(f)}."
    return s

def mutate(f, bad):
    k = bad['kind']
    if k == 'other_entity':
        return facts(bad['lei'])
    g = copy.deepcopy(f)
    if k == 'wrong_lei':
        o = facts(bad['lei']); g['lei'] = o['lei']; g['regAs'] = o['regAs']
    for key in ('status', 'reg', 'jur', 'city', 'country', 'regAs', 'created', 'succ', 'merge_date', 'diss_date', 'next'):
        if key in bad: g[key] = bad[key]
    if k == 'wrong_status' and bad.get('reg') == 'ISSUED':
        g['succ'] = None; g['merge_date'] = None; g['diss_date'] = None
    return g

STYLES = ['json_a', 'sentence', 'thedata', 'json_b']

def build(cases, split):
    out, snap = [], {}
    for i, c in enumerate(cases):
        style = c.get('style') or STYLES[i % 4]
        if c.get('custom'):
            case = {k: c[k] for k in ('id', 'question', 'ground_truth', 'good_answer', 'bad_answer')}
            case.update({'bad_kind': c['bad_kind'], 'gleif_url': c['gleif_url'], 'source_question': c.get('source', 'new')})
            out.append(case); continue
        f = facts(c['lei']); snap[c['lei']] = REC[c['lei']]
        if f['succ'] and f['succ'] in REC: snap[f['succ']] = REC[f['succ']]
        if c['bad'].get('lei'): snap[c['bad']['lei']] = REC[c['bad']['lei']]
        q = c.get('query', f['name'])
        b = mutate(f, c['bad'])
        bad_txt = render(style, b, q)
        good_txt = render(style, f, q)
        assert bad_txt != good_txt, c['id']
        out.append({'id': c['id'], 'question': c['q'], 'ground_truth': ground_truth(f, c),
                    'good_answer': good_txt, 'bad_answer': bad_txt,
                    'bad_kind': c['bad']['kind'] + (f" ({c['bad']['lei']})" if c['bad'].get('lei') else ''),
                    'gleif_url': 'https://api.gleif.org/api/v1/lei-records/' + c['lei'],
                    'source_question': c.get('source', 'new')})
    return out, snap

if __name__ == '__main__':
    sys.path.insert(0, HERE)
    from cases import FIXTURES, HELDOUT
    allsnap = {}
    for name, cs, d in (('fixtures', FIXTURES, 'fixtures'), ('heldout', HELDOUT, 'heldout')):
        out, snap = build(cs, name); allsnap.update(snap)
        os.makedirs(f'{REPO}/bench/{d}', exist_ok=True)
        json.dump({'intent': 'CORPORATE_REGISTRY_LOOKUP', 'cases': out}, open(f'{REPO}/bench/{d}/CORPORATE_REGISTRY_LOOKUP.json', 'w'), indent=1, ensure_ascii=False)
        print(name, len(out))
