#!/usr/bin/env python3
"""Check the data file of a rethink page before the page is drawn from it.

Usage: check_items.py PAGE.json
Prints one line per defect, as CODE PATH: message, where PATH names the place in
the file, such as items[2] or approaches[0].concept_at. The codes:

  id-missing      the page or an item has no id, or a state or a move has no name
  id-duplicate    an item repeats the id of an earlier item, or a state or a move
                  repeats a name of its state diagram
  id-prefix       an item id does not start with the page id and a dash
  id-unminted     an item id that mint_ids.py did not give out: the page has no
                  minted field, an id ends in a number above minted, or the page
                  holds more ids of the old form than old_ids
  tag-unknown     an item tag is not one of the tags in TAGS
  date-missing    an item has no date
  text-missing    an item has no text
  sentence-too-long a sentence of an item's text has more than MAX_WORDS words; a
                  quotation in double quotes and a `code` span each count as one
                  word, so the owner's exact words never make an item too long
  section-unknown an item names a section that is not 1 to 11, or a diagram one
                  that is not 0 to 10
  picture-missing the page has no diagram of section 0, the picture of the problem
                  that is drawn above section 1
  event-too-long  section 1 holds more than MAX_EVENT items besides one impact item
  bar-number-missing a bar, or the limit of a bar diagram, has no label or no number
  impact-missing  section 1 has items, and none of them names the findings that
                  show who meets the problem
  purpose-not-fact an item of section 2, "What it is for", is not tagged Fact
  source-missing  an item of section 2 has no source
  party-unknown   an approach places its concept at a party the page does not declare
  node-unknown    a diagram edge names a node the diagram does not declare
  states-missing  an approach has no state diagram
  subject-missing a state diagram names no subject, and it sits in a list of state
                  diagrams or another state diagram of the page names one
  condition-missing a state names no condition
  events-missing  a state names no recorded event it is derived from
  parent-unknown  a state names a parent the state diagram does not declare
  parent-cycle    a state is its own parent, or a parent of one of its parents
  parent-one-child a parent holds one state; a parent is a condition that several
                  states share
  act-missing     a move has no act: the command, or the event outside the
                  commands, that takes the move
  when-missing    a move has no when: the sentence that says when its act takes
                  this edge
  state-unknown   a move names a from or to state the state diagram does not declare
  state-names-act a state has the name of an act or a move, so it names its own act
  move-names-act  a move has the name of its act, and that act has two or more moves
                  in the state diagram; the stored facts choose which move happens,
                  so each move of the act names its own case
  move-repeated   a move is drawn more than once: a child that repeats a move of its
                  parent, or a move that every child of a parent makes, which is the
                  parent's move
  state-unreached more than one state that no move enters from outside it; only the
                  start state has no move in
  want-tag        an item of section 11, "The wants", is not tagged Proposed or
                  Owner said
  want-unknown    a part names no want item of the page in its want field
  parts-missing   a want item has no part: no part names it
  needs-unknown   needs names an id that is no want item of the page
  needs-cycle     a want needs itself, directly or through other wants
  rests-on-missing a part has no rests_on, an empty one, or one that is not a list of
                  item ids
  rests-on-unknown rests_on names an id that starts with the page id and a dash, and
                  the page holds no item with that id
  field-misplaced want, rests_on or needs sits outside section 11, or on the wrong
                  kind of item: needs only on a want item, rests_on only on a part
  field-unknown   a field this format does not hold, such as a "replaced" marker
  owner-said-not-quote an item tagged Owner said, with a number of quotes_from or
                  more and no carried_from, holds more than the owner's words: its
                  text is not one quotation in curly quotes or more, with only spaces
                  or punctuation between them
  shape           a value of the wrong type, such as items that is not a list, or an
                  approach that holds both state_diagram and state_diagrams; also a
                  carried_from that names an item of this page, or a quotes_from that
                  is not a whole number from 1 to minted + 1

An item id is the page id, a dash and a number that mint_ids.py gives out, such as
demo-41. The number is a label with no meaning. What an item is lives in its tag,
its section and its fields. mint_ids.py keeps three page fields: minted, the highest
number it gave out, and old_ids, the count of ids of the old form, such as demo-K3,
when it first ran on the page. An id of the old form stays as it is. The checker
counts the ids of the old form, and it cannot tell which one is new. The third field,
quotes_from, is minted + 1 at the first run of mint_ids.py on a page that lacked it:
the next number that it gives out.

An Owner said item holds only the owner's words. The checker judges an Owner said
item only when its number is quotes_from or more. It judges no item of a page with
no quotes_from, no id of the old form, and no carried item: a carried item copies the
text of its child item. So an item written before quotes_from stays as it was.

A carried item holds carried_from: the id of the child item it carries, on another
page. check_chain.py reads the carry from it.

An approach holds one state diagram in state_diagram, or a list of them in
state_diagrams, one per subject. Every check of a state diagram runs on each one.
An id-duplicate code also names a subject that one approach draws twice.

Section 11, "The wants", holds two kinds of item and no diagram. A want item has no
want field; its needs lists the want items of the page that must land before it. A
part has a want field, which names a want item of the page, and a rests_on list of
the item ids it rests on. An id of rests_on that names a child page is checked by
check_chain.py.

Exit 0 when the file is whole, 1 with defects, 2 when the file cannot be read or
is not JSON. Python 3 standard library only.
"""
import json, re, sys, unicodedata

TAGS = ('Owner said', 'Proposed', 'Open', 'Fact', 'Hypothetical')
PAGE_FIELDS = ('id', 'title', 'concept', 'minted', 'old_ids', 'quotes_from', 'items',
               'parties', 'approaches', 'diagrams')
ITEM_FIELDS = ('id', 'tag', 'date', 'text', 'section', 'source', 'findings', 'want',
               'rests_on', 'needs', 'carried_from')
COUNTS = ('minted', 'old_ids')  # the page fields that mint_ids.py writes on a first run
QUOTES_FROM = 'quotes_from'  # the page field from whose number Owner said is judged
OWNER = 'Owner said'
SECTION_COUNT = 11
EVENT, PURPOSE = 1, 2
PICTURE = 0  # the section of the picture drawn above section 1
WANTS = 11  # the section of the wants: want items and their parts, and no diagram
WANT_TAGS = ('Proposed', 'Owner said')
WANT_FIELDS = ('want', 'rests_on', 'needs')
MAX_EVENT = 6
MAX_WORDS = 25
QUOTE = re.compile(r'"[^"]{0,800}?"|\u201c[^\u201d]{0,800}?\u201d|`[^`]*`')
SAID = re.compile('\u201c[^\u201d]*\u201d')  # a quotation in curly quotes
PARTY_FIELDS = ('id', 'label')
APPROACH_FIELDS = ('name', 'concept_at', 'steps', 'caption', 'table', 'state_diagram',
                   'state_diagrams')
STEP_FIELDS = ('text', 'from', 'to', 'mark')
STATE_DIAGRAM_FIELDS = ('subject', 'caption', 'states', 'moves')
STATE_FIELDS = ('name', 'condition', 'events', 'parent')
MOVE_FIELDS = ('name', 'act', 'from', 'to', 'when')
DIAGRAM_FIELDS = ('id', 'section', 'caption', 'nodes', 'edges', 'bars', 'limit')
BAR_FIELDS = ('label', 'value')
NODE_FIELDS = ('id', 'label')
EDGE_FIELDS = ('from', 'to')


def _text(v):
    return isinstance(v, str) and v.strip() != ''


def long_sentences(text):
    """Each sentence of text with more than MAX_WORDS words, with its count."""
    out = []
    for s in re.split(r'(?<=[.!?])\s+', QUOTE.sub('Q', text)):
        n = len([w for w in s.split() if re.search(r'\w', w)])
        if n > MAX_WORDS:
            out.append((n, s))
    return out


def _unknown(obj, allowed, path, out):
    for k in obj:
        if k not in allowed:
            out.append(('field-unknown', f'{path}.{k}' if path else k,
                        f'"{k}" is not a field of this format'))


def _list(obj, key, out, path=''):
    v = obj.get(key, [])
    if not isinstance(v, list):
        where = f'{path}.{key}' if path else key
        out.append(('shape', where, f'{key} must be a list'))
        return []
    return v


def findings_of(it):
    """The finding ids an item names, or an empty list."""
    v = it.get('findings')
    return [f for f in v if _text(f)] if isinstance(v, list) else []


def _section(v, first=1, last=SECTION_COUNT):
    return v in range(first, last + 1) and not isinstance(v, bool)


def _ids(v):
    """True when v is a list of item ids."""
    return isinstance(v, list) and all(_text(i) for i in v)


def is_want_item(it):
    """An item of section 11 with no want field: one want."""
    return it.get('section') == WANTS and not isinstance(it.get('section'), bool) \
        and 'want' not in it


def is_part(it):
    """An item of section 11 with a want field: one part of a want."""
    return it.get('section') == WANTS and not isinstance(it.get('section'), bool) \
        and 'want' in it


def _number(v):
    return isinstance(v, (int, float)) and not isinstance(v, bool)


def is_count(v):
    """True when v is a whole number, 0 or more."""
    return isinstance(v, int) and not isinstance(v, bool) and v >= 0


def is_quotes_from(v, minted):
    """True when v is a whole number from 1 to minted + 1, or 1 or more when minted
    is no count."""
    return is_count(v) and v >= 1 and (not is_count(minted) or v <= minted + 1)


def only_quotes(text):
    """True when text is one quotation in curly quotes or more, with only spaces and
    punctuation between them, and a word inside a quotation."""
    rest = SAID.sub('', text)
    return any(re.search(r'\w', q) for q in SAID.findall(text)) and all(
        ch.isspace() or unicodedata.category(ch).startswith('P') for ch in rest)


def minted_number(pid, iid):
    """The number of an id that mint_ids.py gives out: the page id, a dash and a bare
    number, such as demo-41. None for an id of the old form, such as demo-K3."""
    if not (_text(pid) and _text(iid) and iid.startswith(pid + '-')):
        return None
    label = iid[len(pid) + 1:]
    return int(label) if label.isascii() and label.isdigit() and label[0] != '0' else None


def old_form_count(page):
    """The count of the page's item ids of the old form: each id that is not the page
    id, a dash and a bare number."""
    items = page.get('items') if isinstance(page.get('items'), list) else []
    return sum(1 for it in items if isinstance(it, dict) and _text(it.get('id'))
               and minted_number(page.get('id'), it['id']) is None)


def name_key(name):
    """A name as the checks compare it: case and separators do not count."""
    return ''.join(ch for ch in name.lower() if ch.isalnum())


def state_diagrams(ap):
    """An approach's state diagrams in order: its list, or its one state_diagram."""
    if 'state_diagrams' in ap:
        return ap['state_diagrams'] if isinstance(ap['state_diagrams'], list) else []
    return [ap['state_diagram']] if 'state_diagram' in ap else []


def subject_of(sd):
    """The subject a state diagram names, or None."""
    return sd['subject'] if isinstance(sd, dict) and _text(sd.get('subject')) else None


def ancestors(name, parent_of):
    """The parents of a state, nearest first. Stops before a state repeats."""
    out, cur = [], parent_of.get(name)
    while cur is not None and cur != name and cur not in out:
        out.append(cur)
        cur = parent_of.get(cur)
    return out


def _in_cycle(name, parent_of):
    seen, cur = set(), parent_of.get(name)
    while cur is not None and cur not in seen:
        if cur == name:
            return True
        seen.add(cur)
        cur = parent_of.get(cur)
    return False


def _check_states(sd, p, out):
    """Check one approach's state diagram: its states, parents and moves."""
    if not isinstance(sd, dict):
        out.append(('shape', p, 'a state diagram is an object with states and moves'))
        return
    _unknown(sd, STATE_DIAGRAM_FIELDS, p, out)
    for k in ('subject', 'caption'):
        if k in sd and not _text(sd[k]):
            out.append(('shape', f'{p}.{k}', f'{k} is a text'))
    where, parents = {}, []
    for j, st in enumerate(_list(sd, 'states', out, p)):
        sp = f'{p}.states[{j}]'
        if not isinstance(st, dict):
            out.append(('shape', sp, 'a state is an object with a name'))
            continue
        _unknown(st, STATE_FIELDS, sp, out)
        name = st.get('name')
        if not _text(name):
            out.append(('id-missing', sp, 'the state has no name'))
            continue
        if name in where:
            out.append(('id-duplicate', sp, f'state "{name}" is declared twice'))
            continue
        where[name] = sp
        if not _text(st.get('condition')):
            out.append(('condition-missing', sp, f'state "{name}" names no condition'))
        ev = st.get('events')
        if not (isinstance(ev, list) and ev and all(_text(e) for e in ev)):
            out.append(('events-missing', sp, f'state "{name}" names no recorded event '
                        'it is derived from'))
        if 'parent' in st:
            parents.append((sp, name, st['parent']))
    if not where:
        out.append(('states-missing', f'{p}.states', 'the state diagram declares no state'))
        return
    parent_of = {}
    for sp, name, par in parents:
        if par in where:
            parent_of[name] = par
        else:
            out.append(('parent-unknown', f'{sp}.parent',
                        f'{json.dumps(par)} is not a state of this diagram'))
    cyclic = [n for n in parent_of if _in_cycle(n, parent_of)]
    for n in cyclic:
        out.append(('parent-cycle', where[n], f'state "{n}" is its own parent, or a parent '
                    'of one of its parents'))
    children = {}
    for n, par in parent_of.items():
        children.setdefault(par, []).append(n)
    for par, kids in children.items():
        if len(kids) == 1 and par not in cyclic:
            out.append(('parent-one-child', where[par], f'state "{par}" holds only "{kids[0]}"; '
                        'a parent is a condition that several states share'))
    moves, acts, names, named = [], {}, {}, []
    for j, mv in enumerate(_list(sd, 'moves', out, p)):
        mp = f'{p}.moves[{j}]'
        if not isinstance(mv, dict):
            out.append(('shape', mp, 'a move is an object with a name, an act, a from, '
                        'a to and a when'))
            continue
        _unknown(mv, MOVE_FIELDS, mp, out)
        whole = True
        name, act = mv.get('name'), mv.get('act')
        if not _text(name):
            out.append(('id-missing', mp, 'the move has no name'))
            whole = False
        elif name_key(name) in names:
            out.append(('id-duplicate', mp, f'move name "{name}" is also the name of '
                        f'{names[name_key(name)][1]}'))
        else:
            names[name_key(name)] = (name, mp)
        if not _text(act):
            out.append(('act-missing', mp, 'the move has no act: the command, or the event '
                        'outside the commands, that takes it'))
            whole = False
        else:
            acts.setdefault(name_key(act), []).append(act)
        if _text(name) and _text(act):
            named.append((mp, name, act))
        if not _text(mv.get('when')):
            out.append(('when-missing', mp, 'the move has no when: one short sentence that '
                        'says when its act takes this edge'))
        for end in ('from', 'to'):
            if mv.get(end) not in where:
                out.append(('state-unknown', f'{mp}.{end}',
                            f'{json.dumps(mv.get(end))} is not a state of this diagram'))
                whole = False
        if whole:
            moves.append((mp, mv['name'], mv['from'], mv['to']))
    for mp, name, act in named:
        k = len(acts[name_key(act)])
        if name_key(name) == name_key(act) and k > 1:
            out.append(('move-names-act', mp, f'move "{name}" has the name of its act, and '
                        f'the act has {k} moves in this diagram: the stored facts choose '
                        'which one happens, so give each move its own name'))
    for n, sp in where.items():
        hit = acts.get(name_key(n), [None])[0] or names.get(name_key(n), (None,))[0]
        if hit:
            out.append(('state-names-act', sp, f'state "{n}" has the name of the act or move '
                        f'"{hit}": a state names a condition, not its own act'))
    if cyclic:
        return  # the checks below walk the parents
    have = {(a, f, t) for _, a, f, t in moves}
    for mp, a, f, t in moves:
        for anc in ancestors(f, parent_of):
            if (a, anc, anc if f == t else t) in have:
                out.append(('move-repeated', mp, f'"{f}" repeats the move "{a}" of its '
                            f'parent "{anc}"'))
                break
    for par, kids in children.items():
        if len(kids) < 2:
            continue
        for a in sorted({a for _, a, f, _ in moves if f in kids}):
            targets = [{t for _, b, f, t in moves if b == a and f == k} for k in kids]
            common = set.intersection(*targets)
            keeps = all(k in tg for k, tg in zip(kids, targets))
            if common or keeps:
                to = f'"{sorted(common)[0]}"' if common else 'the same state'
                out.append(('move-repeated', where[par], f'every child of "{par}" makes the '
                            f'move "{a}" to {to}: it is the move of "{par}", drawn once'))
    inside = {n: {n} | {m for m in where if n in ancestors(m, parent_of)} for n in where}
    unentered = [n for n in where if not any(t in inside[n] and f not in inside[n]
                                              for _, _, f, t in moves)]
    if len(unentered) > 1:
        out.append(('state-unreached', f'{p}.moves', 'no move enters '
                    + ', '.join(f'"{n}"' for n in unentered)
                    + ' from outside it; only the start state has no move in'))


def _reaches(start, goal, edges):
    """True when goal is reached from start along one edge or more."""
    stack, seen = list(edges.get(start, [])), set()
    while stack:
        cur = stack.pop()
        if cur == goal:
            return True
        if cur not in seen:
            seen.add(cur)
            stack += edges.get(cur, [])
    return False


def _check_wants(items, pid, held, out):
    """Check section 11: its tags, the place of its fields, and the links between the
    want items and their parts. held is the set of the page's item ids."""
    wants, parts = {}, []  # want id -> (path, item); [(path, part)]
    for i, it in enumerate(items):
        if not isinstance(it, dict):
            continue
        p = f'items[{i}]'
        if not (is_want_item(it) or is_part(it)):
            for k in WANT_FIELDS:
                if k in it:
                    out.append(('field-misplaced', f'{p}.{k}', f'{k} sits only on an item of '
                                'section 11, "The wants"'))
            continue
        if it.get('tag') in TAGS and it.get('tag') not in WANT_TAGS:
            out.append(('want-tag', p, f'an item of section 11, "The wants", is tagged '
                        f'{it["tag"]}: it keeps the tag it was written with, Proposed or '
                        'Owner said, and a yes to a want is a Fact outside section 11'))
        if is_part(it):
            parts.append((p, it))
            if 'needs' in it:
                out.append(('field-misplaced', f'{p}.needs', 'needs sits only on a want '
                            'item: an item of section 11 with no want field'))
            if not (_ids(it.get('rests_on')) and it['rests_on']):
                out.append(('rests-on-missing', p, 'the part names no item it rests on: '
                            'rests_on is a list of one item id or more'))
            continue
        if _text(it.get('id')):
            wants.setdefault(it['id'], (p, it))
        if 'rests_on' in it:
            out.append(('field-misplaced', f'{p}.rests_on', 'rests_on sits only on a part: '
                        'an item of section 11 with a want field'))
        if 'needs' in it and not _ids(it['needs']):
            out.append(('shape', f'{p}.needs', 'needs is a list of want item ids'))
    named = set()
    for p, it in parts:
        w = it['want']
        if isinstance(w, str) and w in wants:
            named.add(w)
        else:
            out.append(('want-unknown', f'{p}.want', f'{json.dumps(w)} is not a want item '
                        'of this page'))
    needs = {}
    for wid, (p, it) in wants.items():
        if wid not in named:
            out.append(('parts-missing', p, f'want "{wid}" has no part: no item of section '
                        '11 names it in its want field'))
        v = it.get('needs') if _ids(it.get('needs')) else []
        for n in v:
            if n not in wants:
                out.append(('needs-unknown', f'{p}.needs', f'{json.dumps(n)} is not a want '
                            'item of this page'))
        needs[wid] = [n for n in v if n in wants]
    for wid, (p, _) in wants.items():
        if _reaches(wid, wid, needs):
            out.append(('needs-cycle', p, f'want "{wid}" needs itself, directly or through '
                        'other wants'))
    for p, it in parts:
        for r in (it['rests_on'] if pid and _ids(it.get('rests_on')) else []):
            if r.startswith(pid + '-') and r not in held:
                out.append(('rests-on-unknown', f'{p}.rests_on', f'"{r}" starts with '
                            f'"{pid}-", and the page holds no item with that id'))


def check(page):
    """Return the defects of a page's data as (code, path, message) tuples."""
    out = []
    if not isinstance(page, dict):
        return [('shape', '$', 'the file must hold one JSON object')]
    _unknown(page, PAGE_FIELDS, '', out)
    pid = page.get('id')
    if not _text(pid):
        out.append(('id-missing', 'id', 'the page has no id'))
        pid = None
    for k in COUNTS:
        if k in page and not is_count(page[k]):
            out.append(('shape', k, f'{k} is a whole number, 0 or more, that mint_ids.py '
                        'writes'))
    if 'minted' not in page:
        out.append(('id-unminted', 'minted', 'the page has no minted field: run mint_ids.py '
                    'PAGE.json 0 one time, then take each new id from it'))
    elif 'old_ids' not in page:
        out.append(('shape', 'old_ids', 'a page with minted holds old_ids too'))
    minted = page['minted'] if is_count(page.get('minted')) else None
    said_from = None
    if QUOTES_FROM in page:
        if is_quotes_from(page[QUOTES_FROM], page.get('minted')):
            said_from = page[QUOTES_FROM]
        else:
            out.append(('shape', QUOTES_FROM, 'quotes_from is a whole number from 1 to '
                        'minted + 1, that mint_ids.py writes'))
    seen, carries = {}, []
    for i, it in enumerate(_list(page, 'items', out)):
        p = f'items[{i}]'
        if not isinstance(it, dict):
            out.append(('shape', p, 'an item must be an object'))
            continue
        _unknown(it, ITEM_FIELDS, p, out)
        iid = it.get('id')
        if not _text(iid):
            out.append(('id-missing', p, 'the item has no id'))
        else:
            if iid in seen:
                out.append(('id-duplicate', p, f'id "{iid}" is also the id of {seen[iid]}'))
            else:
                seen[iid] = p
            if pid and not iid.startswith(pid + '-'):
                out.append(('id-prefix', p, f'id "{iid}" does not start with "{pid}-"'))
            n = minted_number(pid, iid)
            if n is not None and minted is not None and n > minted:
                out.append(('id-unminted', p, f'id "{iid}" is above minted {minted}: take '
                            'each new id from mint_ids.py'))
        if 'carried_from' in it:
            if _text(it['carried_from']):
                carries.append((p, it['carried_from']))
            else:
                out.append(('shape', f'{p}.carried_from', 'carried_from is the id of the '
                            'child item that this item carries'))
        if it.get('tag') not in TAGS:
            out.append(('tag-unknown', p, f'tag {json.dumps(it.get("tag"))} is not one of: '
                        + ', '.join(TAGS)))
        if not _text(it.get('date')):
            out.append(('date-missing', p, 'the item has no date'))
        if not _text(it.get('text')):
            out.append(('text-missing', p, 'the item has no text'))
        else:
            for n, s in long_sentences(it['text']):
                out.append(('sentence-too-long', p, f'{n} words, more than {MAX_WORDS}: '
                            f'"{s[:80]}"; split it at the comma that starts a second idea'))
            n = minted_number(pid, iid)
            if it.get('tag') == OWNER and said_from is not None and n is not None \
                    and n >= said_from and 'carried_from' not in it \
                    and not only_quotes(it['text']):
                out.append(('owner-said-not-quote', p, f'the number of id "{iid}" is '
                            f'quotes_from {said_from} or more, so its text holds only the '
                            'owner\'s words, each in curly quotes: write your reading of '
                            'them as a Proposed item whose source names this item'))
        if 'section' in it and not _section(it['section']):
            out.append(('section-unknown', p, f'section {json.dumps(it["section"])} '
                        f'is not 1 to {SECTION_COUNT}'))
        if 'source' in it and not _text(it['source']):
            out.append(('shape', f'{p}.source', 'source is a text, such as a path or an id'))
        if 'findings' in it and not (isinstance(it['findings'], list)
                                     and all(_text(f) for f in it['findings'])):
            out.append(('shape', f'{p}.findings', 'findings is a list of finding ids'))
        if it.get('section') == PURPOSE:
            if it.get('tag') != 'Fact':
                out.append(('purpose-not-fact', p, 'an item of section 2, "What it is for", '
                            'is not tagged Fact'))
            if not _text(it.get('source')):
                out.append(('source-missing', p, 'an item of section 2, "What it is for", '
                            'has no source'))
    for p, ref in carries:
        if ref in seen:
            out.append(('shape', f'{p}.carried_from', f'"{ref}" is an item of this page: '
                        'carried_from names the child item on another page'))
    old = old_form_count(page)
    if is_count(page.get('old_ids')) and old > page['old_ids']:
        out.append(('id-unminted', 'items', f'the page holds {old} ids of the old form, and '
                    f'old_ids is {page["old_ids"]}: take each new id from mint_ids.py'))
    items = page.get('items') if isinstance(page.get('items'), list) else []
    _check_wants(items, pid, set(seen), out)
    event = [it for it in items if isinstance(it, dict) and it.get('section') == EVENT]
    if event and not any(findings_of(it) for it in event):
        out.append(('impact-missing', 'items', 'section 1 holds no impact item: an item that '
                    'says who meets the problem, with the findings that show it'))
    rest = len(event) - (1 if any(findings_of(it) for it in event) else 0)
    if rest > MAX_EVENT:
        out.append(('event-too-long', 'items', f'section 1 holds {rest} items besides the '
                    f'impact item; the most is {MAX_EVENT}'))
    parties = set()
    for i, pa in enumerate(_list(page, 'parties', out)):
        p = f'parties[{i}]'
        if not isinstance(pa, dict):
            out.append(('shape', p, 'a party must be an object'))
            continue
        _unknown(pa, PARTY_FIELDS, p, out)
        if not _text(pa.get('id')):
            out.append(('id-missing', p, 'the party has no id'))
        else:
            parties.add(pa['id'])
    state_paths = []  # each state diagram of the page: (path, diagram, in a list)
    for i, ap in enumerate(_list(page, 'approaches', out)):
        p = f'approaches[{i}]'
        if not isinstance(ap, dict):
            out.append(('shape', p, 'an approach must be an object'))
            continue
        _unknown(ap, APPROACH_FIELDS, p, out)
        if ap.get('concept_at') not in parties:
            out.append(('party-unknown', f'{p}.concept_at',
                        f'{json.dumps(ap.get("concept_at"))} is not a declared party'))
        if 'table' in ap and not (isinstance(ap['table'], dict)
                                  and all(isinstance(v, str) for v in ap['table'].values())):
            out.append(('shape', f'{p}.table', 'table must map each row name to its text'))
        sds = []
        if 'state_diagram' in ap:
            sds.append((f'{p}.state_diagram', ap['state_diagram'], False))
        if 'state_diagram' in ap and 'state_diagrams' in ap:
            out.append(('shape', p, 'an approach holds state_diagram or state_diagrams, '
                        'not both'))
        if 'state_diagrams' in ap:
            sds += [(f'{p}.state_diagrams[{j}]', sd, True)
                    for j, sd in enumerate(_list(ap, 'state_diagrams', out, p))]
        if not sds:
            out.append(('states-missing', p, 'the approach has no state diagram: its states '
                        'and the moves between them'))
        subjects = {}
        for sp, sd, listed in sds:
            _check_states(sd, sp, out)
            state_paths.append((sp, sd, listed))
            s = subject_of(sd)
            if s is None:
                continue
            if name_key(s) in subjects:
                out.append(('id-duplicate', f'{sp}.subject', f'subject "{s}" is also the '
                            f'subject of {subjects[name_key(s)]}'))
            else:
                subjects[name_key(s)] = sp
        steps = ap.get('steps', [])
        if not isinstance(steps, list):
            out.append(('shape', f'{p}.steps', 'steps must be a list'))
            continue
        for j, st in enumerate(steps):
            sp = f'{p}.steps[{j}]'
            if isinstance(st, str):
                continue
            if not isinstance(st, dict) or not _text(st.get('text')):
                out.append(('shape', sp, 'a step is a text, or an object with a text'))
                continue
            _unknown(st, STEP_FIELDS, sp, out)
            for end in ('from', 'to'):
                if end in st and st[end] not in parties:
                    out.append(('party-unknown', f'{sp}.{end}',
                                f'{json.dumps(st[end])} is not a declared party'))
            if st.get('mark') not in (None, 'caught', 'missed'):
                out.append(('shape', f'{sp}.mark', 'mark is caught or missed'))
    named = any(subject_of(sd) for _, sd, _ in state_paths)
    for sp, sd, listed in state_paths:
        if isinstance(sd, dict) and 'subject' not in sd and (listed or named):
            out.append(('subject-missing', sp, 'the state diagram names no subject: '
                        + ('each diagram of a list names the one thing whose states it draws'
                           if listed else 'another state diagram of the page names one, and '
                           'section 8 compares diagrams of one subject only')))
    for i, dg in enumerate(_list(page, 'diagrams', out)):
        p = f'diagrams[{i}]'
        if not isinstance(dg, dict):
            out.append(('shape', p, 'a diagram must be an object'))
            continue
        _unknown(dg, DIAGRAM_FIELDS, p, out)
        if not _text(dg.get('id')):
            out.append(('id-missing', p, 'the diagram has no id'))
        if not _section(dg.get('section'), PICTURE, WANTS - 1):
            out.append(('section-unknown', f'{p}.section', f'section '
                        f'{json.dumps(dg.get("section"))} is not 0 to {WANTS - 1}'))
        for j, br in enumerate(_list(dg, 'bars', out, p)):
            bp = f'{p}.bars[{j}]'
            if not isinstance(br, dict):
                out.append(('shape', bp, 'a bar is an object with a label and a value'))
                continue
            _unknown(br, BAR_FIELDS, bp, out)
            if not _text(br.get('label')) or not _number(br.get('value')):
                out.append(('bar-number-missing', bp, 'a bar has a label and a number'))
        lim = dg.get('limit')
        if 'limit' in dg:
            if not isinstance(lim, dict):
                out.append(('shape', f'{p}.limit', 'limit is an object with a label and a value'))
            else:
                _unknown(lim, BAR_FIELDS, f'{p}.limit', out)
                if not _text(lim.get('label')) or not _number(lim.get('value')):
                    out.append(('bar-number-missing', f'{p}.limit',
                                'the limit has a label and a number'))
        nodes = set()
        for j, nd in enumerate(_list(dg, 'nodes', out, p)):
            np = f'{p}.nodes[{j}]'
            if not isinstance(nd, dict) or not _text(nd.get('id')):
                out.append(('shape', np, 'a node is an object with an id'))
                continue
            _unknown(nd, NODE_FIELDS, np, out)
            if nd['id'] in nodes:
                out.append(('id-duplicate', np, f'node id "{nd["id"]}" is declared twice'))
            nodes.add(nd['id'])
        for j, ed in enumerate(_list(dg, 'edges', out, p)):
            ep = f'{p}.edges[{j}]'
            if not isinstance(ed, dict):
                out.append(('shape', ep, 'an edge is an object with a from and a to'))
                continue
            _unknown(ed, EDGE_FIELDS, ep, out)
            for end in ('from', 'to'):
                if ed.get(end) not in nodes:
                    out.append(('node-unknown', f'{ep}.{end}',
                                f'{json.dumps(ed.get(end))} is not a node of this diagram'))
    diagrams = page.get('diagrams') if isinstance(page.get('diagrams'), list) else []
    if not any(isinstance(d, dict) and d.get('section') == PICTURE
               and not isinstance(d.get('section'), bool) for d in diagrams):
        out.append(('picture-missing', 'diagrams', 'no diagram of section 0: the page opens '
                    'with a picture of the problem, drawn above section 1'))
    return out


def load(path):
    """Read a data file. Raise OSError or ValueError when it cannot be read."""
    with open(path, encoding='utf-8') as f:
        return json.load(f)


def main(argv):
    if len(argv) != 1:
        print('usage: check_items.py PAGE.json', file=sys.stderr)
        return 2
    try:
        page = load(argv[0])
    except (OSError, ValueError) as e:
        print(f'cannot read {argv[0]}: {e}', file=sys.stderr)
        return 2
    out = check(page)
    for code, path, msg in out:
        print(f'{code} {path}: {msg}')
    return 1 if out else 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
