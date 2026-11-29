#!/usr/bin/env python3
"""Check that every item of an issue body has a holder of the kind its tag needs.

Usage: check_holders.py BODY.md
Reads every holder table of an issue body that draw_issue.py drew,
| Item | Tag | Holder |, and prints one line per defect, as CODE ITEM: message.
A holder is one of:

  G-XXXXXX line-N "WORDS"  a line of a Goal, with the words the line had when
                           the item was held
  G-XXXXXX line-N/NAME     an example of a Goal's line
  draft NAME line-N/EX     an example in the named draft NAME, before its Goal is added
  F-XXXXXX                 a finding
  owner: "WORDS"           the owner's answer, in the owner's words
  close: "WORDS"           the owner's close of the item, in the owner's words

Each tag takes these kinds of holder:

  Owner said, Proposed   a Goal line, or a close
  Fact                   a finding, a Goal line (evidence in its why), or a close
  Open                   the owner's answer, or a close
  Hypothetical           an example drafted for a line, or a close

The codes:

  table-missing   the body holds no holder table
  tag-unknown     a row's tag is not one of the tags above
  id-duplicate    a row repeats the item of an earlier row, in any table
  holder-missing  a row has no holder
  holder-form     a holder is none of the forms above, such as a Goal line
                  with no words
  holder-kind     a holder's kind does not fit the item's tag
  holder-unknown  a holder names a Goal, or a line of it, that the store does not
                  hold; a finding this clone's trace does not hold; or an example
                  its draft does not hold
  holder-refuted  a holder names a finding that is refuted
  holder-ended    a holder names a Goal that ended with no select: closed, or landed
                  with no selected commit
  holder-words    a Goal line holder's words are not the words the line has now,
                  as after a replace of a written Goal

A Goal holder is read with `hyp status G`, a finding holder with
`hyp finding list --all`, and a draft holder with `hyp draft path NAME`, each
run in the current directory, as $HYP_ACTOR or else as the actor check-holders.
Run the check at every split and before any report of done.

Exit 0 when every item is held, 1 with defects, 2 when the body cannot be read
or hyp cannot run. Python 3 standard library only.
"""
import re, os, subprocess, sys

HEADER = ('Item', 'Tag', 'Holder')
KINDS = {
    'Owner said': ('line', 'close'),
    'Proposed': ('line', 'close'),
    'Fact': ('finding', 'line', 'close'),
    'Open': ('answer', 'close'),
    'Hypothetical': ('example', 'close'),
}
FORMS = (
    ('line', re.compile(r'^(G-[A-Z0-9]+) (line-\d+) "(.+)"$')),
    ('example', re.compile(r'^(G-[A-Z0-9]+) (line-\d+)/[A-Za-z0-9._-]+$')),
    ('draft', re.compile(r'^draft ([A-Za-z0-9._-]+) (line-\d+/[A-Za-z0-9._-]+)$')),
    ('finding', re.compile(r'^(F-[A-Z0-9]+)$')),
    ('answer', re.compile(r'^owner: ".+"$')),
    ('close', re.compile(r'^close: ".+"$')),
)
NAME = {'line': 'a Goal line', 'example': 'an example', 'draft': 'an example',
        'finding': 'a finding',
        'answer': "the owner's answer", 'close': 'a close'}


class HypError(Exception):
    pass


def cells(line):
    """The cells of one Markdown table row, or None when the line is no row."""
    s = line.strip()
    if not (s.startswith('|') and s.endswith('|') and len(s) > 1):
        return None
    parts = re.split(r'(?<!\\)\|', s[1:-1])
    return [p.strip().replace('\\|', '|') for p in parts]


def rows(body):
    """The (item, tag, holder) rows of every holder table, or None when it has none."""
    lines = body.splitlines()
    out, found = [], False
    for i, line in enumerate(lines):
        if tuple(cells(line) or ()) == HEADER:
            found = True
            for row in lines[i + 2:]:
                c = cells(row)
                if c is None:
                    break
                out.append((c + ['', '', ''])[:3])
    return out if found else None


def kind_of(holder):
    """The kind of a holder and its match, or (None, None)."""
    for kind, rx in FORMS:
        m = rx.match(holder)
        if m:
            return kind, m
    return None, None


def line_words(st, line):
    """The words of a line in a Goal's status, or None when the Goal has no such line."""
    m = re.search(rf'^## {re.escape(line)} \([a-z]+\): (.*)$', st, re.M)
    return m.group(1) if m else None


def same(a, b):
    return ' '.join(a.split()) == ' '.join(b.split())


class Store:
    """Reads Goals, findings and drafts with hyp, once each."""

    def __init__(self):
        self.seen, self.found, self.drafts = {}, None, {}

    def hyp(self, *args):
        actor = os.environ.get('HYP_ACTOR') or 'check-holders'
        try:
            return subprocess.run(['hyp', *args, '--actor', actor],
                                  capture_output=True, text=True)
        except OSError as e:
            raise HypError(f'cannot run hyp: {e}')

    def status(self, goal):
        if goal not in self.seen:
            p = self.hyp('status', goal)
            if p.returncode == 0:
                self.seen[goal] = p.stdout
            elif f'no Goal {goal}' in p.stderr:
                self.seen[goal] = None
            else:
                raise HypError(f'hyp status {goal} exit {p.returncode}: {p.stderr.strip()}')
        return self.seen[goal]

    def finding(self, f):
        """The state word of a finding this clone's trace holds, or None."""
        if self.found is None:
            p = self.hyp('finding', 'list', '--all')
            if p.returncode != 0:
                raise HypError(f'hyp finding list exit {p.returncode}: {p.stderr.strip()}')
            self.found = dict(re.findall(r'^(F-[A-Z0-9]+)  (\S+)', p.stdout, re.M))
        return self.found.get(f)

    def draft(self, name, example):
        """Whether the draft NAME of this clone's trace holds the example LINE/NAME."""
        if name not in self.drafts:
            p = self.hyp('draft', 'path', name)
            if p.returncode != 0:
                raise HypError(f'hyp draft path {name} exit {p.returncode}: '
                               f'{p.stderr.strip()}')
            self.drafts[name] = p.stdout.strip()
        return os.path.isfile(os.path.join(self.drafts[name], example, 'example.txtar'))


def ended_with_no_select(st):
    lines = st.splitlines()
    if not lines or lines[0].split()[1:2] != ['ended']:
        return False
    if any(l.startswith('closed: ') for l in lines):
        return True
    return not any(l.startswith('stop: selected') for l in lines)


def goal_defect(kind, m, store):
    """The defect of a Goal holder, as (code, message), or None."""
    goal, line = m.group(1), m.group(2)
    st = store.status(goal)
    if st is None:
        return 'holder-unknown', f'the store holds no Goal {goal}'
    words = line_words(st, line)
    if words is None:
        return 'holder-unknown', f'{goal} has no {line}'
    if ended_with_no_select(st):
        return 'holder-ended', f'{goal} ended with no select, so it holds no item'
    if kind == 'line' and not same(words, m.group(3)):
        return 'holder-words', (f'{goal} {line} now says "{words}", not the words the '
                                'holder names: read the line and hold the item again')
    return None


def holder_defect(kind, m, store):
    """The defect of a holder of a known form and kind, as (code, message), or None."""
    if kind in ('line', 'example'):
        return goal_defect(kind, m, store)
    if kind == 'finding':
        state = store.finding(m.group(1))
        if state is None:
            return 'holder-unknown', f"this clone's trace holds no finding {m.group(1)}"
        if state == 'refuted':
            return 'holder-refuted', f'{m.group(1)} is refuted, so it holds no item'
    if kind == 'draft' and not store.draft(m.group(1), m.group(2)):
        return 'holder-unknown', f'draft {m.group(1)} holds no example {m.group(2)}'
    return None


def check(body, store):
    """Return the defects of a body's holder tables as (code, item, message) tuples."""
    table = rows(body)
    if table is None:
        return [('table-missing', '-', 'the body holds no table | Item | Tag | Holder |')]
    out, seen = [], set()
    for item, tag, holder in table:
        if item in seen:
            out.append(('id-duplicate', item, 'the item has a row above'))
        seen.add(item)
        if tag not in KINDS:
            out.append(('tag-unknown', item, f'tag "{tag}" is not one of: ' + ', '.join(KINDS)))
            continue
        if not holder:
            out.append(('holder-missing', item, 'the item has no holder'))
            continue
        kind, m = kind_of(holder)
        if kind is None:
            out.append(('holder-form', item, f'"{holder}" is not a holder of a known form; '
                        'a Goal line holder names its words: G-X line-N "WORDS"'))
            continue
        if (kind if kind != 'draft' else 'example') not in KINDS[tag]:
            out.append(('holder-kind', item, f'a {tag} item is held by '
                        + ' or '.join(NAME[k] for k in KINDS[tag]) + f', not {NAME[kind]}'))
            continue
        d = holder_defect(kind, m, store)
        if d:
            out.append((d[0], item, d[1]))
    return out


def main(argv):
    if len(argv) != 1:
        print('usage: check_holders.py BODY.md', file=sys.stderr)
        return 2
    try:
        with open(argv[0], encoding='utf-8') as f:
            body = f.read()
    except OSError as e:
        print(f'cannot read {argv[0]}: {e}', file=sys.stderr)
        return 2
    try:
        out = check(body, Store())
    except HypError as e:
        print(str(e), file=sys.stderr)
        return 2
    for code, item, msg in out:
        print(f'{code} {item}: {msg}')
    return 1 if out else 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
