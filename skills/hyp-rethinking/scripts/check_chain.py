#!/usr/bin/env python3
"""Print the chains of rethink pages that the page data files of one folder hold.

Usage: check_chain.py FOLDER
Reads every page data file of FOLDER (*.json; a .bak-* copy is not read) and writes
nothing. The links come from fields that the pages already hold:

  parent link  an item of section 1 of a child page names an item id, or the page id,
               of another page in its source. That page is a parent of the child.
               A named item that only quotes the owner is no link: it is tagged
               Owner said, its id is no question id (such as X-Q3), and its own
               source names no item or page id of the child.
  carried item an item of a parent whose id is the parent page id, a dash, and a child
               item id in full. It also links the two pages.
  wait         an Open item of a parent that names the child page or a child item in
               its source, or the parent Open item that a child's section 1 names.

Each page of a chain gets one state:

  carried  a parent holds a carried item of the page; the line names each parent
           that holds none
  waiting  the page has an Open item; it waits on each child that is not carried into
           it, through the Open item that names that child, or else on the owner
  settled  the page has no Open item

For each parent and child with a carried item, the script lists the child items that
no parent item carries, by tag. It lists the carried-looking ids that name no child
item in full, such as goal-model-check-up-ww-Q2, and does not guess their child. A
page that names no link prints "no link found".

Exit 1 when a carried item, or its child item, is tagged Owner said and the two
differ in tag or text. Exit 2 when FOLDER cannot be read. Exit 0 otherwise.
Python 3 standard library only.
"""
import json, os, re, sys

OWNER = 'Owner said'
TAGS = ('Owner said', 'Proposed', 'Open', 'Fact', 'Hypothetical')
TOKEN = re.compile(r'[A-Za-z0-9][A-Za-z0-9-]*[A-Za-z0-9]|[A-Za-z0-9]')
QUESTION = re.compile(r'-[Qq][0-9]+[a-z]*$')
SHOWN = 5  # unresolved ids printed per page before "and N more"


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
        """True when the named item only quotes the owner: tagged Owner said, no
        question id, and its own source names nothing of the child."""
        named = self.item[ref][1]
        if named.get('tag') != OWNER or QUESTION.search(ref):
            return False
        return not any(p == cid for p, _ in self.names(named.get('source'), None))

    def _carry_of(self, pid, iid):
        """The child item id a carried id names in full, '' for the check item of a
        carry, or None when the id names no child item."""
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
                child_id = self._carry_of(pid, it['id'])
                if child_id is None:
                    self.unresolved.setdefault(pid, []).append(it['id'])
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
    for pid in sorted(f.unresolved):
        ids = f.unresolved[pid]
        more = f', and {len(ids) - SHOWN} more' if len(ids) > SHOWN else ''
        lines.append(f'{pid}: {len(ids)} carried-looking ids name no child item in full: '
                     f'{", ".join(ids[:SHOWN])}{more}')
    bad = f.mismatches()
    if bad:
        lines.append(f'carried Owner said items that differ from their child item: {len(bad)}')
        lines += [f'  {b}' for b in bad]
    return lines, bad


def main(argv):
    if len(argv) != 1:
        print('usage: check_chain.py FOLDER', file=sys.stderr)
        return 2
    try:
        pages, notes = load_folder(argv[0])
    except OSError as e:
        print(f'cannot read {argv[0]}: {e}', file=sys.stderr)
        return 2
    for n in notes:
        print(n, file=sys.stderr)
    lines, bad = report(Folder(pages))
    print('\n'.join(lines))
    return 1 if bad else 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
