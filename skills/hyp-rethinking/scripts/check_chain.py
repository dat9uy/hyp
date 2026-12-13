#!/usr/bin/env python3
"""Print each top page and its child pages that the page data files of one folder hold.

Usage: check_chain.py FOLDER [--want ID]
Reads every page data file of FOLDER (*.json; a .bak-* copy is not read) and writes
nothing. The links come from fields that the pages already hold:

  parent link  an item of section 1 of a child page names an item id, or the page id,
               of another page in its source. That page is a parent of the child.
               A named item that only quotes the owner is no link: it is tagged
               Owner said, it sits outside section 10, the open questions, and its
               own source names no item or page id of the child.
  carried item an item of a parent whose carried_from field names a child item id.
               An item with no carried_from is a carried item when its id is the
               parent page id, a dash, and a child item id in full. It also links
               the two pages.
  wait         an Open item of a parent that names the child page or a child item in
               its source, or the parent Open item that a child's section 1 names.

The print of each top page opens with the row "chain from TOP:". Each page that it
prints, the top page first, gets one state:

  carried  a parent holds a carried item of the page; the line names each parent
           that holds none
  waiting  the page has an Open item; it waits on each child that is not carried into
           it, through the Open item that names that child, or else on the owner
  settled  the page has no Open item

For each parent and child with a carried item, the script lists the child items that
no parent item carries, by tag. It lists the carried-looking ids that name no child
item in full, such as goal-model-check-up-ww-Q2, and does not guess their child. It
lists each item whose carried_from names no item of another page. A page that names
no link prints "no link found".

When a top page holds want items in section 11, "The wants", the script prints three
reads of it and its child pages. A page with no link and with want items is a top page
with no child page.

  wants of CHAIN         each want item: its id, its tag, the want ids it needs, and
                         its count of parts
  not under a want in CHAIN
                         the Owner said items of the top page and its child pages
                         that the rests_on of no part names, all of them, grouped by
                         page. A carried item and its child item count as one: a
                         part that names either covers both, and the list names the
                         carried item only. The items of section 11 are the wants,
                         so the list leaves them out.
  rests on a Proposed item
                         each part and the ids of its rests_on whose item is not
                         tagged Owner said; an item with another tag than Proposed
                         shows its tag

Exit 1 when a carried item, or its child item, is tagged Owner said and the two
differ in tag or text. Exit 1 also when an id of a part's rests_on names no item of
its top page or its child pages; the script lists each such id. Exit 2 when FOLDER
cannot be read. Exit 0 otherwise. Python 3 standard library only.

With --want ID, the script shows the read of one want, and nothing else:

  want ID        the want item: an item of section 11 with no want field
  part           each item of the page of ID whose want field is ID, in data order
  rests on       under each part, each id of its rests_on
  names no call  under a part whose text holds no call in backticks, such as
                 `hyp status NAME`: a command word, a space and its arguments
  named by       each other item of any page of FOLDER whose text, needs or rests_on
                 names ID. A name is ID in full. When the part of ID after its page id
                 holds a letter, such as WANT4, that part is a name too. So are its
                 letters and its number apart, such as want 4.

Each line of an item gives its id, its tag, its page and its full text. An item that
the read already showed gets "shown above" in place of its text. The items that a want
needs and that a part rests on come from the page of ID or one of its child pages.
Exit 1 when an id of a rests_on names no item of these pages; its line says so. Exit 2
when ID names no want item.
"""
import json, os, re, sys

OWNER = 'Owner said'
TAGS = ('Owner said', 'Proposed', 'Open', 'Fact', 'Hypothetical')
TOKEN = re.compile(r'[A-Za-z0-9][A-Za-z0-9-]*[A-Za-z0-9]|[A-Za-z0-9]')
SHOWN = 5  # unresolved ids printed per page before "and N more"
QUESTIONS = 10  # the section of the open questions
WANTS = 11  # the section of the wants, on a top page whose child pages are settled


CALL = re.compile(r'`[a-z][\w.-]* [^`]+`')


def names_call(text):
    """True when text names a call in backticks: a command word, a space and more."""
    return isinstance(text, str) and CALL.search(text) is not None


def in_wants(it):
    """True for an item of section 11: a want item, or a part with a want field."""
    return it.get('section') == WANTS and not isinstance(it.get('section'), bool)


def id_list(v):
    """The ids of a list field, such as rests_on or needs; [] when it is no list."""
    return [i for i in v if isinstance(i, str)] if isinstance(v, list) else []


def load_folder(folder):
    """Return (pages by id, notes). Raise OSError when the folder cannot be read."""
    pages, notes = {}, []
    for name in sorted(os.listdir(folder)):
        if not name.endswith('.json') or '.bak-' in name:
            continue
        path = os.path.join(folder, name)
        try:
            with open(path, encoding='utf-8') as f:
                page = json.load(f)
        except (OSError, ValueError) as e:
            notes.append(f'skipped {name}: {e}')
            continue
        if not isinstance(page, dict) or not isinstance(page.get('id'), str) \
                or not isinstance(page.get('items'), list):
            notes.append(f'skipped {name}: not a page data file')
            continue
        if page['id'] in pages:
            notes.append(f'skipped {name}: page id {page["id"]} is already read')
            continue
        page['items'] = [it for it in page['items']
                         if isinstance(it, dict) and isinstance(it.get('id'), str)]
        pages[page['id']] = page
    return pages, notes


class Folder:
    def __init__(self, pages):
        self.pages = pages
        self.item = {}   # item id -> (page id, item)
        for pid, page in pages.items():
            for it in page['items']:
                self.item.setdefault(it['id'], (pid, it))
        self.parents = {pid: [] for pid in pages}
        self.children = {pid: [] for pid in pages}
        self.carried = {}     # (parent, child) -> [(carried item, child item)]
        self.unresolved = {}  # page id -> [ids]
        self.lost = {}        # page id -> [ids of items whose carried_from names nothing]
        self.waits = {}       # (parent, child) -> set of parent Open item ids
        self._links()

    def names(self, source, own):
        """The (page id, item id or None) pairs that a source names, other than own."""
        out = []
        if not isinstance(source, str):
            return out
        for tok in TOKEN.findall(source):
            if tok in self.item and self.item[tok][0] != own:
                out.append((self.item[tok][0], tok))
            elif tok in self.pages and tok != own:
                out.append((tok, None))
        return out

    def _link(self, parent, child):
        if parent == child:
            return
        if child not in self.children[parent]:
            self.children[parent].append(child)
        if parent not in self.parents[child]:
            self.parents[child].append(parent)

    def _quote_only(self, ref, cid):
        """True when the named item only quotes the owner: tagged Owner said, outside
        section 10, the open questions, and its own source names nothing of the child."""
        named = self.item[ref][1]
        if named.get('tag') != OWNER or named.get('section') == QUESTIONS:
            return False
        return not any(p == cid for p, _ in self.names(named.get('source'), None))

    def _carry_of(self, pid, it):
        """The child item id an item of page pid carries: its carried_from, or for an
        item with no carried_from, the child item id its own id names in full. '' for
        an item that carries nothing, such as the check item of a carry. None when
        carried_from, or a carried-looking id, names no item of another page."""
        if 'carried_from' in it:
            ref = it['carried_from']
            hit = self.item.get(ref) if isinstance(ref, str) else None
            return ref if hit and hit[0] != pid else None
        iid = it['id']
        rest = iid[len(pid) + 1:] if iid.startswith(pid + '-') else ''
        if '-' not in rest:
            return ''
        if rest in self.item and self.item[rest][0] != pid:
            return rest
        base = rest.rstrip('abcdefghijklmnopqrstuvwxyz')
        if base != rest and base in self.item and self.item[base][0] != pid:
            return ''
        return None

    def _links(self):
        for cid, page in self.pages.items():
            for it in page['items']:
                if it.get('section') != 1 or isinstance(it.get('section'), bool):
                    continue
                for pid, ref in self.names(it.get('source'), cid):
                    if ref and self._quote_only(ref, cid):
                        continue
                    self._link(pid, cid)
                    if ref and self.item[ref][1].get('tag') == 'Open':
                        self.waits.setdefault((pid, cid), set()).add(ref)
        for pid, page in self.pages.items():
            for it in page['items']:
                child_id = self._carry_of(pid, it)
                if child_id is None:
                    lost = self.lost if 'carried_from' in it else self.unresolved
                    lost.setdefault(pid, []).append(it['id'])
                elif child_id:
                    cpage, child = self.item[child_id]
                    self._link(pid, cpage)
                    self.carried.setdefault((pid, cpage), []).append((it, child))
        for pid, page in self.pages.items():
            for it in page['items']:
                if it.get('tag') != 'Open':
                    continue
                for cid, _ in self.names(it.get('source'), pid):
                    if cid in self.children[pid]:
                        self.waits.setdefault((pid, cid), set()).add(it['id'])

    def state(self, pid):
        """(state, detail) of a page."""
        parents = self.parents[pid]
        into = [p for p in parents if (p, pid) in self.carried]
        if into:
            left = [p for p in parents if p not in into]
            return 'carried', 'into ' + ', '.join(into) + (
                f'; not into {", ".join(left)}' if left else '')
        opens = [it['id'] for it in self.pages[pid]['items'] if it.get('tag') == 'Open']
        if not opens:
            return 'settled', 'no Open item'
        on = [f'{c} through {", ".join(sorted(self.waits[(pid, c)]))}'
              for c in self.children[pid]
              if (pid, c) in self.waits and (pid, c) not in self.carried]
        if on:
            return 'waiting', 'waits on ' + '; '.join(on)
        return 'waiting', f'waits on the owner: Open items {len(opens)}'

    def mismatches(self):
        out = []
        for (pid, cid), pairs in sorted(self.carried.items()):
            for it, child in pairs:
                if OWNER not in (it.get('tag'), child.get('tag')):
                    continue
                if it.get('tag') != child.get('tag'):
                    out.append(f'{it["id"]} is {it.get("tag")}, {child["id"]} is '
                               f'{child.get("tag")}')
                elif it.get('text') != child.get('text'):
                    out.append(f'{it["id"]} text differs from {child["id"]}')
        return out

    def not_carried(self, pid, cid):
        """The child items that no item of the parent carries, by tag."""
        done = {child['id'] for _, child in self.carried.get((pid, cid), [])}
        by_tag = {}
        for it in self.pages[cid]['items']:
            if it['id'] not in done:
                by_tag.setdefault(str(it.get('tag')), []).append(it['id'])
        return by_tag

    def chain_of(self, top):
        """The top page and its child pages: top first, then each page under it."""
        out, stack = [], [top]
        while stack:
            pid = stack.pop()
            if pid not in out:
                out.append(pid)
                stack += reversed(self.children[pid])
        return out

    def wants(self, top):
        """(want items, parts) of section 11 of a page, in data order."""
        sec = [it for it in self.pages[top]['items'] if in_wants(it)]
        return [it for it in sec if 'want' not in it], [it for it in sec if 'want' in it]

    def under_wants(self, top):
        """Read the parts of the top page against it and its child pages. Return (not
        under, soft, gone): the Owner said ids that no part covers, by page; each part
        with the ids it rests on that are not Owner said; each part with the ids that
        name no item of these pages."""
        chain = self.chain_of(top)
        _, parts = self.wants(top)
        link, carriers = {}, {}  # a carried item and its child item count as one
        for pairs in self.carried.values():
            for it, child in pairs:
                link.setdefault(it['id'], set()).add(child['id'])
                link.setdefault(child['id'], set()).add(it['id'])
                carriers.setdefault(child['id'], set()).add(it['id'])
        covered = set()
        stack = [r for p in parts for r in id_list(p.get('rests_on'))]
        while stack:
            i = stack.pop()
            if i not in covered:
                covered.add(i)
                stack += link.get(i, ())
        left = {}
        for pid in chain:
            for it in self.pages[pid]['items']:
                if it.get('tag') == OWNER and it['id'] not in covered \
                        and not (pid == top and in_wants(it)):
                    left.setdefault(pid, []).append(it['id'])
        listed = {i for ids in left.values() for i in ids}
        not_under = {}
        for pid, ids in left.items():
            ids = [i for i in ids if not carriers.get(i, set()) & listed]
            if ids:
                not_under[pid] = ids
        soft, gone = [], []
        for p in parts:
            weak, none = [], []
            for r in id_list(p.get('rests_on')):
                hit = self.item.get(r)
                if hit is None or hit[0] not in chain:
                    none.append(r)
                elif hit[1].get('tag') != OWNER:
                    tag = hit[1].get('tag')
                    weak.append(r if tag == 'Proposed' else f'{r} ({tag})')
            if weak:
                soft.append((p['id'], weak))
            if none:
                gone.append((p['id'], none))
        return not_under, soft, gone

    def want_read(self, wid):
        """The read of one want: the want item, each want it needs, each of its parts,
        and each item that a part rests on, with its tag, its page and its full text. Return (lines, the ids
        that name no item of these pages), or None when wid names no want item."""
        hit = self.item.get(wid)
        if hit is None or not in_wants(hit[1]) or 'want' in hit[1]:
            return None
        top = hit[0]
        chain = self.chain_of(top)
        lines, shown, gone = [], set(), []

        def show(head, pid, it):
            line = f'{head} {it["id"]} ({it.get("tag")}, page {pid})'
            if it['id'] in shown:
                return line + ', shown above'
            shown.add(it['id'])
            return f'{line}: {it.get("text")}'

        lines.append(show('want', top, hit[1]))
        for n in id_list(hit[1].get('needs')):
            need = self.item.get(n)
            if need is None or need[0] not in chain:
                lines.append(f'  needs {n}: names no item of the chain from {top}')
                gone.append(n)
            else:
                lines.append(show('  needs', *need))
        parts = [it for it in self.pages[top]['items']
                 if in_wants(it) and it.get('want') == wid]
        if not parts:
            lines.append(f'  no part names {wid}')
        for p in parts:
            lines.append(show('  part', top, p))
            if not names_call(p.get('text')):
                lines.append('    names no call: name the call that shows this part, in backticks')
            ids = id_list(p.get('rests_on'))
            if not ids:
                lines.append('    rests on: none')
            for r in ids:
                hit = self.item.get(r)
                if hit is None or hit[0] not in chain:
                    lines.append(f'    rests on {r}: names no item of the chain from {top}')
                    gone.append(r)
                else:
                    lines.append(show('    rests on', *hit))
        for pid, it in self.named_by(wid, shown):
            lines.append(show('  named by', pid, it))
        return lines, gone

    def named_by(self, wid, shown):
        """Each item of any page that names wid in its text, its needs or its rests_on,
        and that the read did not show, as (page id, item). A name is wid in full. When
        the part of wid after its page id holds a letter, such as WANT4, that part is a
        name too, and so are its letters and its number apart, such as want 4."""
        pid = self.item[wid][0]
        tail = wid[len(pid) + 1:] if wid.startswith(pid + '-') else ''
        names, spaced = {wid}, None
        if re.search('[A-Za-z]', tail):
            names.add(tail)
            m = re.fullmatch(r'([A-Za-z]+)([0-9]+)', tail)
            if m:
                spaced = re.compile(rf'\b{m.group(1)} {m.group(2)}\b', re.IGNORECASE)
        out = []
        for page_id, p in self.pages.items():
            for it in p['items']:
                if it['id'] in shown:
                    continue
                text = it.get('text') if isinstance(it.get('text'), str) else ''
                ids = (set(TOKEN.findall(text)) | set(id_list(it.get('needs')))
                       | set(id_list(it.get('rests_on'))))
                if names & ids or (spaced and spaced.search(text)):
                    out.append((page_id, it))
        return out


def tree(f, pid, depth, seen, lines):
    state, detail = f.state(pid)
    concept = f.pages[pid].get('concept')
    pad = '  ' * depth
    if pid in seen:
        lines.append(f'{pad}{pid}: {state}, shown above')
        return
    seen.add(pid)
    also = f.parents[pid][1:] if len(f.parents[pid]) > 1 else []
    lines.append(f'{pad}{pid}: {state}; {detail}'
                 + (f'; concept: {concept}' if isinstance(concept, str) else '')
                 + (f'; parents: {", ".join(f.parents[pid])}' if also else ''))
    for c in f.children[pid]:
        tree(f, c, depth + 1, seen, lines)


def report(f):
    lines, seen = [], set()
    linked = [p for p in f.pages if f.parents[p] or f.children[p]]
    tops = [p for p in linked if not f.parents[p]]
    for top in tops:
        lines.append(f'chain from {top}:')
        tree(f, top, 1, seen, lines)
    rest = [p for p in linked if p not in seen]
    while rest:
        lines.append(f'chain with no top page, from {rest[0]}:')
        tree(f, rest[0], 1, seen, lines)
        rest = [p for p in linked if p not in seen]
    for p in f.pages:
        if p not in linked:
            lines.append(f'{p}: no link found')
    for (pid, cid) in sorted(f.carried):
        by_tag = f.not_carried(pid, cid)
        lines.append(f'not carried from {cid} into {pid}:'
                     + ('' if by_tag else ' none'))
        for tag in TAGS + tuple(t for t in sorted(by_tag) if t not in TAGS):
            if tag in by_tag:
                lines.append(f'  {tag} {len(by_tag[tag])}: {", ".join(by_tag[tag])}')
    gone = []
    for top in tops + [p for p in f.pages if p not in linked]:
        gone += wants_report(f, top, lines)
    for pid in sorted(f.unresolved):
        ids = f.unresolved[pid]
        more = f', and {len(ids) - SHOWN} more' if len(ids) > SHOWN else ''
        lines.append(f'{pid}: {len(ids)} carried-looking ids name no child item in full: '
                     f'{", ".join(ids[:SHOWN])}{more}')
    for pid in sorted(f.lost):
        lines.append(f'{pid}: {len(f.lost[pid])} items have a carried_from that names no '
                     f'item of another page: {", ".join(f.lost[pid])}')
    bad = f.mismatches()
    if bad:
        lines.append(f'carried Owner said items that differ from their child item: {len(bad)}')
        lines += [f'  {b}' for b in bad]
    return lines, bad + gone


def wants_report(f, top, lines):
    """Add the three reads of the wants of top and its child pages, when top holds want
    items. Return the parts whose rests_on names no item of these pages."""
    wants, parts = f.wants(top)
    if not wants:
        return []
    lines.append(f'wants of {top}:')
    for w in wants:
        n = sum(1 for p in parts if p.get('want') == w['id'])
        lines.append(f'  {w["id"]}: {w.get("tag")}; needs '
                     f'{", ".join(id_list(w.get("needs"))) or "none"}; parts {n}')
    not_under, soft, gone = f.under_wants(top)
    lines.append(f'not under a want in {top}:' + ('' if not_under else ' none'))
    for pid, ids in not_under.items():
        lines.append(f'  {pid}, {OWNER} {len(ids)}: {", ".join(ids)}')
    lines.append('rests on a Proposed item:' + ('' if soft else ' none'))
    lines += [f'  {part}: {", ".join(ids)}' for part, ids in soft]
    if gone:
        lines.append(f'rests on no item of the chain from {top}: {len(gone)}')
        lines += [f'  {part}: {", ".join(ids)}' for part, ids in gone]
    return gone


def main(argv):
    want = None
    if len(argv) == 3 and argv[1] == '--want':
        argv, want = argv[:1], argv[2]
    if len(argv) != 1:
        print('usage: check_chain.py FOLDER [--want ID]', file=sys.stderr)
        return 2
    try:
        pages, notes = load_folder(argv[0])
    except OSError as e:
        print(f'cannot read {argv[0]}: {e}', file=sys.stderr)
        return 2
    for n in notes:
        print(n, file=sys.stderr)
    if want is not None:
        read = Folder(pages).want_read(want)
        if read is None:
            print(f'{want} names no want item of a page in {argv[0]}.', file=sys.stderr)
            return 2
        lines, gone = read
        print('\n'.join(lines))
        return 1 if gone else 0
    lines, bad = report(Folder(pages))
    print('\n'.join(lines))
    return 1 if bad else 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
