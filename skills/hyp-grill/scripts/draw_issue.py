#!/usr/bin/env python3
"""Draw the body of an issue from the data files of a chain of rethink pages.

Usage: draw_issue.py TOP.json [BELOW.json ...]
Checks each data file with check_items.py of the hyp-rethinking skill, beside
this skill, and draws nothing when it finds a defect. Then prints one Markdown
body: for each page, top page first, the page's sections that hold items, in
page order, each item with its id, tag, date, text, source and findings (an
item with no section goes under "Other items"), and one holder table,
| Item | Tag | Holder |, with one row for each item of every page and its
holder empty. The grill fills each holder; check_holders.py checks them.

A record cites only what others can read, so the draw also finds these
defects:

  id-duplicate    an item repeats the id of an item of an earlier page
  local-source    an item's text or source names this conversation, or a local
                  file: an absolute path such as /Users/me/x, a path that
                  starts with ~/ or file:, or a page file whose name ends in
                  .html or .htm

A file of the repository at a commit, such as "skills/x/SKILL.md at 1a03ff1f",
is no local file.

Exit 0 when the body is printed, 1 when the data has defects (each printed as
CODE PATH: message), 2 when a file or check_items.py cannot be read.
Python 3 standard library only.
"""
import os, re, sys

sys.dont_write_bytecode = True  # keep the skill folder free of caches
HERE = os.path.dirname(os.path.abspath(__file__))
RETHINK = os.path.join(HERE, '..', '..', 'hyp-rethinking', 'scripts')

# The section names of a rethink page, as hyp-rethinking's page shape gives them.
SECTIONS = (
    (1, 'The event'),
    (2, 'What it is for'),
    (3, 'Where it breaks'),
    (4, 'What gets cleared'),
    (5, 'What any answer must keep'),
    (6, 'A worked case'),
    (7, 'Three approaches'),
    (8, 'Side by side'),
    (9, 'The lean'),
    (10, 'Open questions'),
)

# What no other reader can open, each with the words a defect names it by.
LOCAL = (
    ('this conversation', re.compile(r'\bthis conversation\b', re.I)),
    ('a local path', re.compile(r'(?:^|[\s`\'"(,;])(?:~/|/[^\s/]+/|file:)\S')),
    ('a page file', re.compile(r'[A-Za-z0-9_-]\.html?\b', re.I)),
)


def local_defects(pages):
    """The defects no check of one page finds, as (code, path, message) tuples."""
    out, seen = [], {}
    for name, page in pages:
        for i, it in enumerate(page.get('items', [])):
            where = (f'{name}: ' if len(pages) > 1 else '') + f'items[{i}]'
            if it['id'] in seen:
                out.append(('id-duplicate', where,
                            f"the item {it['id']} is an item of {seen[it['id']]} too"))
            seen.setdefault(it['id'], name)
            for field in ('text', 'source'):
                v = it.get(field)
                if not isinstance(v, str):
                    continue
                for what, rx in LOCAL:
                    if rx.search(v):
                        out.append(('local-source', f'{where}.{field}',
                                    f'the {field} names {what}, which no other reader can '
                                    'open: cite an issue, a PR, a commit, or a file of the '
                                    'repository at a commit'))
    return out


def cell(text):
    """Text safe inside one cell of a Markdown table."""
    return ' '.join(str(text).split()).replace('|', '\\|')


def item_line(it, check_items):
    parts = [f"- **{it['id']}** ({it['tag']}, {it['date']}): {' '.join(it['text'].split())}"]
    if it.get('source'):
        parts.append(f"Source: `{it['source']}`.")
    fs = check_items.findings_of(it)
    if fs:
        parts.append('Findings: ' + ', '.join(f'`{f}`' for f in fs) + '.')
    return ' '.join(parts)


def named(page):
    return f"`{page['id']}`" + (f", {page['title']}" if page.get('title') else '')


def draw(pages, check_items):
    """Return the issue body of a chain of pages, top first, whose data has no defect."""
    if len(pages) == 1:
        head = f'Drawn from the rethink page {named(pages[0])}.'
    else:
        head = ('Drawn from a chain of rethink pages, top page first: '
                + '; '.join(named(p) for p in pages) + '.')
    out = [head, 'Every item keeps its id and tag. Each item is held by the holder in the '
           'last table.', '']
    known = {n for n, _ in SECTIONS}
    for page in pages:
        items = page.get('items', [])
        at = '' if len(pages) == 1 else f"{page['id']}, "
        for n, name in SECTIONS:
            here = [it for it in items if it.get('section') == n]
            if here:
                out += [f'## {at}{n}. {name}', '']
                out += [item_line(it, check_items) for it in here] + ['']
        rest = [it for it in items if it.get('section') not in known]
        if rest:
            out += [f'## {at}Other items', '']
            out += [item_line(it, check_items) for it in rest] + ['']
    out += ['## Holders', '', '| Item | Tag | Holder |', '|---|---|---|']
    out += [f"| {cell(it['id'])} | {cell(it['tag'])} |  |"
            for page in pages for it in page.get('items', [])]
    return '\n'.join(out) + '\n'


def main(argv):
    if not argv:
        print('usage: draw_issue.py TOP.json [BELOW.json ...]', file=sys.stderr)
        return 2
    sys.path.insert(0, RETHINK)
    try:
        import check_items
    except ImportError:
        print(f'cannot read check_items.py: the hyp-rethinking skill is not at {RETHINK}',
              file=sys.stderr)
        return 2
    pages, defects = [], []
    for name in argv:
        try:
            page = check_items.load(name)
        except (OSError, ValueError) as e:
            print(f'cannot read {name}: {e}', file=sys.stderr)
            return 2
        pages.append((name, page))
        at = '' if len(argv) == 1 else f'{name}: '
        defects += [(code, at + path, msg) for code, path, msg in check_items.check(page)]
    if not defects:
        defects = local_defects(pages)
    if defects:
        for code, path, msg in defects:
            print(f'{code} {path}: {msg}', file=sys.stderr)
        print('no body drawn: fix the data files first', file=sys.stderr)
        return 1
    sys.stdout.write(draw([p for _, p in pages], check_items))
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
