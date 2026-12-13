#!/usr/bin/env python3
"""Draw a whole rethink page from its data file.

Usage: draw_page.py PAGE.json PAGE.html
Checks the data with check_items.py first and draws nothing when it finds a
defect. Then writes one self-contained HTML page: the banner, sections 1 to 10
of the page shape with each item in its section (an item with no section goes
under "Other items"), each diagram of the data file in its section, the impact
items of section 1 under "Who meets it", a diagram for each approach in section 7,
and the same diagrams small in section 8 above the side-by-side table. An item
shows its source and the findings it names.

Section 11, "The wants", follows section 10 only when the page holds an item of it.
Each want item shows its tag, its text and a "Needs:" line of the want ids it needs.
Its parts follow under it, each with its tag, its text and a "Rests on:" line of the
item ids it rests on. An id the page holds links to that item.

A diagram of section 0 is the picture of the problem: it is drawn in a block above
section 1, and the checker refuses a page that holds none. A diagram with "bars"
and a "limit" is drawn as bars to scale, each over the limit marked "over"; any
other diagram of the data file, such as a commit graph, is drawn left to right: each
node one column right of the nodes its edges come from, with an arrow per edge.

Every diagram is drawn on one canvas: the parties the page declares, in the order
it declares them, at the same places. The concept is the one highlighted shape,
above the party where the approach places it. The steps are numbered; a step with
a from and a to party is also drawn as a numbered arrow.

Each approach also gets its state diagrams, in order under its canvas in section 7
and small in section 8: every state with no children is a box on one row, a parent
is a frame around its children with its name at the bottom, and each move is an
arrow above the boxes with the move's name on it. A move between two states of one
parent stays inside that parent; a move from a parent leaves the parent's frame. A
table of each state's condition and events follows each diagram in section 7, then a
table of its moves: one row per move, in data order, with its act, name, from, to and
when. A note under the moves table names each parent a move leaves, whose move is a move
from each state inside it, and says that a move with the same from and to keeps the
state it starts in. A diagram that names its subject names it in its caption.
Section 8 draws the state diagrams in one row per subject, so a row compares
diagrams of one subject only; an approach with no diagram of that subject is left
out of the row, and the row keeps the column width of a full row. A subject that
only one approach draws gets no row, only a line that names the approach and points
to section 7. When no diagram names a subject, section 8 draws them all in one row.

Exit 0 when the page is written, 1 when the data has defects, 2 when a file cannot
be read or written. Python 3 standard library only.
"""
import html, os, sys

sys.dont_write_bytecode = True  # keep the skill folder free of caches
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import check_items  # noqa: E402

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
    (11, 'The wants'),
)
APPROACHES, SIDE = 7, 8
TAG_CLASS = {'Owner said': 'owner', 'Proposed': 'proposed', 'Open': 'open',
             'Fact': 'fact', 'Hypothetical': 'hypo'}
MARK = {'caught': '✓', 'missed': '✗'}
BOX_W, GAP, BOX_H = 140, 40, 44

CSS = """
:root{--bg:#fbfaf7;--fg:#1d1d1b;--muted:#6b6a66;--line:#d8d5cc;--box:#ffffff;
--hl:#c2410c;--hl-bg:#fff1e6;--owner:#1f6f43;--proposed:#2856a3;--open:#9a6700;
--fact:#4b5563;--hypo:#7c3aed}
@media (prefers-color-scheme: dark){:root:not([data-theme="light"]){--bg:#171716;
--fg:#ecebe7;--muted:#a3a19a;--line:#3a3935;--box:#22221f;--hl:#fb923c;
--hl-bg:#3a2416;--owner:#4ade80;--proposed:#7aa7ff;--open:#facc15;--fact:#cbd5e1;
--hypo:#c4b5fd}}
:root[data-theme="dark"]{--bg:#171716;--fg:#ecebe7;--muted:#a3a19a;--line:#3a3935;
--box:#22221f;--hl:#fb923c;--hl-bg:#3a2416;--owner:#4ade80;--proposed:#7aa7ff;
--open:#facc15;--fact:#cbd5e1;--hypo:#c4b5fd}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--fg);
font:16px/1.55 system-ui,-apple-system,"Segoe UI",sans-serif}
main{max-width:960px;margin:0 auto;padding:24px 16px 64px}
h1{font-size:1.6rem;margin:0 0 8px}h2{margin-top:2.2rem;font-size:1.25rem}
.banner{border:1px solid var(--line);border-radius:8px;padding:12px 14px;
background:var(--box)}
.banner p{margin:.2rem 0}
ul.items{list-style:none;padding:0;margin:0}
ul.items li{padding:8px 0;border-bottom:1px solid var(--line)}
.tag{display:inline-block;font-size:.75rem;font-weight:600;padding:1px 8px;
border-radius:999px;border:1px solid currentColor;margin-right:6px}
.t-owner{color:var(--owner)}.t-proposed{color:var(--proposed)}.t-open{color:var(--open)}
.t-fact{color:var(--fact)}.t-hypo{color:var(--hypo)}
.iid{font-family:ui-monospace,Menlo,monospace;font-size:.8rem;color:var(--muted);
margin-right:6px}
.date{font-size:.8rem;color:var(--muted);margin-right:6px}
.src,.fnd{font-size:.8rem;color:var(--muted);margin-left:6px}
.src code,.fnd code{font-family:ui-monospace,Menlo,monospace;overflow-wrap:anywhere}
.empty{color:var(--muted)}
.ids{font-size:.85rem;color:var(--muted);margin:4px 0 0}
.ids code{font-family:ui-monospace,Menlo,monospace;overflow-wrap:anywhere}
.ids a{color:inherit}
ul.parts{margin:8px 0 0;padding-left:14px;border-left:2px solid var(--line)}
ul.parts li:last-child{border-bottom:0}
figure{margin:12px 0}
figure svg{width:100%;height:auto;display:block}
figcaption{color:var(--muted);font-size:.9rem}
.row{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:12px}
table{border-collapse:collapse;width:100%;font-size:.92rem}
th,td{border:1px solid var(--line);padding:6px 8px;text-align:left;vertical-align:top}
.scroll{overflow-x:auto}
.moves{margin-top:8px}
.moves .word{white-space:nowrap}
.note{color:var(--muted);font-size:.9rem;margin:4px 0 0}
svg .party{fill:var(--box);stroke:var(--line);stroke-width:1.5}
svg .party.at{stroke:var(--hl)}
svg .label{fill:var(--fg);font-size:14px}
svg .concept{fill:var(--hl-bg);stroke:var(--hl);stroke-width:2}
svg .clabel{fill:var(--hl);font-size:13px;font-weight:600}
svg .step{fill:var(--fg);font-size:12px}
svg .arrow{stroke:var(--muted);stroke-width:1.5;fill:none}
svg .num{fill:var(--muted);font-size:12px;font-weight:600}
svg .head{fill:var(--muted)}
svg .bar{fill:var(--proposed)}svg .bar.over{fill:var(--hl)}
svg .limit{stroke:var(--hl);stroke-width:2;stroke-dasharray:5 4}
svg .node{fill:var(--box);stroke:var(--fg);stroke-width:1.5}
svg .state{fill:var(--box);stroke:var(--fg);stroke-width:1.5}
svg .frame{fill:none;stroke:var(--muted);stroke-width:1.5}
svg .pname{fill:var(--muted);font-size:13px;font-weight:600}
svg .move{stroke:var(--muted);stroke-width:1.5;fill:none}
svg .act{fill:var(--fg);font-size:12px}
"""


def esc(s):
    return html.escape(str(s), quote=True)


def wrap(text, width):
    lines, cur = [], ''
    for w in text.split():
        if cur and len(cur) + 1 + len(w) > width:
            lines.append(cur)
            cur = w
        else:
            cur = f'{cur} {w}' if cur else w
    return lines + ([cur] if cur else [])


def step_parts(st):
    if isinstance(st, str):
        return st, None, None, None
    return st['text'], st.get('from'), st.get('to'), st.get('mark')


def diagram(page, ap, n, key, concept):
    """One approach on the shared canvas, as an inline SVG."""
    parties = page.get('parties', [])
    xs = {p['id']: 20 + i * (BOX_W + GAP) for i, p in enumerate(parties)}
    width = max(40 + len(parties) * BOX_W + max(len(parties) - 1, 0) * GAP, 360)
    box_y = 70
    out = []
    marker = f'arrow-{key}-{n}'
    out.append(f'<defs><marker id="{marker}" viewBox="0 0 10 10" refX="9" refY="5" '
               'markerWidth="7" markerHeight="7" orient="auto-start-reverse">'
               '<path class="head" d="M0,0 L10,5 L0,10 z"/></marker></defs>')
    for p in parties:
        x = xs[p['id']]
        cls = 'party at' if p['id'] == ap['concept_at'] else 'party'
        out.append(f'<rect class="{cls}" x="{x}" y="{box_y}" width="{BOX_W}" '
                   f'height="{BOX_H}" rx="6"/>')
        out.append(f'<text class="label" x="{x + BOX_W / 2}" y="{box_y + 27}" '
                   f'text-anchor="middle">{esc(p.get("label", p["id"]))}</text>')
    cx = xs.get(ap['concept_at'], 20)
    out.append(f'<rect class="concept" x="{cx + 10}" y="14" width="{BOX_W - 20}" '
               'height="34" rx="17"/>')
    out.append(f'<text class="clabel" x="{cx + BOX_W / 2}" y="36" '
               f'text-anchor="middle">{esc(concept)}</text>')
    out.append(f'<line class="arrow" x1="{cx + BOX_W / 2}" y1="48" '
               f'x2="{cx + BOX_W / 2}" y2="{box_y}"/>')
    y = box_y + BOX_H + 26
    for i, st in enumerate(ap.get('steps', []), 1):
        text, a, b, mark = step_parts(st)
        if a in xs and b in xs and a != b:
            x1, x2 = xs[a] + BOX_W / 2, xs[b] + BOX_W / 2
            out.append(f'<path class="arrow" d="M{x1},{box_y + BOX_H} '
                       f'C{x1},{y} {x2},{y} {x2},{box_y + BOX_H}" '
                       f'marker-end="url(#{marker})"/>')
            apex = box_y + BOX_H + 0.75 * (y - box_y - BOX_H)
            out.append(f'<text class="num" x="{(x1 + x2) / 2}" y="{apex + 15}" '
                       f'text-anchor="middle">{i}</text>')
            y += 30
    y += 8
    for i, st in enumerate(ap.get('steps', []), 1):
        text, _, _, mark = step_parts(st)
        line = f'{i}. {text}' + (f' {MARK[mark]}' if mark else '')
        for k, part in enumerate(wrap(line, max(width // 8, 30))):
            out.append(f'<text class="step" x="20" y="{y}">{esc(part)}</text>')
            y += 17
        y += 4
    label = f'Approach {ap.get("name", n)}: {concept} at ' + next(
        (p.get('label', p['id']) for p in parties if p['id'] == ap['concept_at']), '')
    return (f'<svg viewBox="0 0 {width} {y + 6}" role="img" aria-label="{esc(label)}" '
            f'xmlns="http://www.w3.org/2000/svg">' + ''.join(out) + '</svg>')


def graph(dg, n):
    """One diagram of the data file, such as a commit graph, as an inline SVG."""
    nodes = dg.get('nodes', [])
    ids = [nd['id'] for nd in nodes]
    edges = [e for e in dg.get('edges', []) if e['from'] in ids and e['to'] in ids]
    col = {i: 0 for i in ids}
    for _ in ids:  # longest path from a node with no edge in; a cycle stops at len(ids)
        for e in edges:
            if e['from'] != e['to']:
                col[e['to']] = max(col[e['to']], min(col[e['from']] + 1, len(ids) - 1))
    row, rows = {}, {}
    for i in ids:
        row[i] = rows.get(col[i], 0)
        rows[col[i]] = row[i] + 1
    # an edge that skips a column, or goes back, arcs above the boxes it passes
    arcs = [e for e in edges if col[e['to']] - col[e['from']] != 1]
    lift = max((26 + 12 * abs(col[e['to']] - col[e['from']]) for e in arcs), default=0)
    top = 20 + lift
    pos = {i: (20 + col[i] * (BOX_W + GAP), top + row[i] * (BOX_H + 30)) for i in ids}
    width = 40 + (max(col.values(), default=0) + 1) * (BOX_W + GAP) - GAP
    height = top + 20 + max(rows.values(), default=1) * (BOX_H + 30) - 30
    marker = f'arrow-graph-{n}'
    out = [f'<defs><marker id="{marker}" viewBox="0 0 10 10" refX="9" refY="5" '
           'markerWidth="7" markerHeight="7" orient="auto-start-reverse">'
           '<path class="head" d="M0,0 L10,5 L0,10 z"/></marker></defs>']
    for e in edges:
        (x1, y1), (x2, y2) = pos[e['from']], pos[e['to']]
        if e in arcs:
            high = top - 26 - 12 * abs(col[e['to']] - col[e['from']])
            a, b = x1 + BOX_W / 2, x2 + BOX_W / 2
            if a == b:
                b += BOX_W / 4
            d = f'M{a},{y1} C{a},{high} {b},{high} {b},{y2}'
        else:
            d = f'M{x1 + BOX_W},{y1 + BOX_H / 2} L{x2},{y2 + BOX_H / 2}'
        out.append(f'<path class="arrow" d="{d}" marker-end="url(#{marker})"/>')
    for nd in nodes:
        x, y = pos[nd['id']]
        out.append(f'<rect class="node" x="{x}" y="{y}" width="{BOX_W}" height="{BOX_H}" rx="6"/>')
        lines = wrap(str(nd.get('label', nd['id'])), 18)
        for k, part in enumerate(lines):
            ty = y + 27 + (k - (len(lines) - 1) / 2) * 16
            out.append(f'<text class="label" x="{x + BOX_W / 2}" y="{ty}" '
                       f'text-anchor="middle">{esc(part)}</text>')
    label = dg.get('caption') or dg['id']
    return (f'<svg viewBox="0 0 {max(width, 200)} {height}" role="img" '
            f'aria-label="{esc(label)}" xmlns="http://www.w3.org/2000/svg">'
            + ''.join(out) + '</svg>')


BAR_X, BAR_MAX, ROW = 170, 400, 34


def bars(dg):
    """A diagram of numbers against a limit: one bar to scale per number, a mark on
    each bar over the limit, and the limit as a dashed line through the bars."""
    rows, lim = dg.get('bars', []), dg.get('limit')
    top = 30 if lim else 8
    scale = max([b['value'] for b in rows] + [lim['value'] if lim else 0, 1])
    out = []
    for i, b in enumerate(rows):
        y = top + i * ROW
        w = max(b['value'] / scale * BAR_MAX, 1)
        over = bool(lim) and b['value'] > lim['value']
        out.append(f'<text class="label" x="{BAR_X - 10}" y="{y + 19}" '
                   f'text-anchor="end">{esc(b["label"])}</text>')
        out.append(f'<rect class="bar{" over" if over else ""}" x="{BAR_X}" y="{y + 4}" '
                   f'width="{w:.1f}" height="{ROW - 12}" rx="3"/>')
        out.append(f'<text class="label" x="{BAR_X + w + 8:.1f}" y="{y + 19}">'
                   f'{b["value"]:,}{" over" if over else ""}</text>')
    height = top + len(rows) * ROW + 4
    if lim:
        x = BAR_X + lim['value'] / scale * BAR_MAX
        out.append(f'<line class="limit" x1="{x:.1f}" y1="22" x2="{x:.1f}" y2="{height - 4}"/>')
        out.append(f'<text class="clabel" x="{x:.1f}" y="14" text-anchor="start">'
                   f'{esc(lim["label"])} {lim["value"]:,}</text>')
    label = dg.get('caption') or dg['id']
    return (f'<svg viewBox="0 0 {BAR_X + BAR_MAX + 120} {height}" role="img" '
            f'aria-label="{esc(label)}" xmlns="http://www.w3.org/2000/svg">'
            + ''.join(out) + '</svg>')


# A state diagram, in px. Heights in state_layout are measured up from the top of
# the row of boxes; state_svg turns them into SVG coordinates. A label sits just
# above its own line, so LANE leaves room for one label and a clear gap above it.
ST_H, ST_PAD, ST_FOOT, ST_GAP, STRIP_GAP = BOX_H, 14, 24, 28, 8
PORT, LANE, LANE_BASE, LANE_TOP, LABEL_H = 14, 28, 22, 24, 16
NAME_CH, ACT_CH = 8.4, 7.2


def _overlap(a, b):
    """Two boxes (x0, y0, x1, y1) overlap. A line is a box with no width or height."""
    return a[0] < b[2] and b[0] < a[2] and a[1] < b[3] and b[1] < a[3]


def state_layout(sd):
    """Place the states and moves of one approach. Returns every box, arc and label.

    States with no children sit on one row; a parent is a frame around its children.
    Moves with the same from and to share one arc, and the arc carries their names.
    An arc leaves and enters a box through its top edge. It is drawn in the lowest
    parent that holds both of its ends, or above every box when none does, in the
    lowest lane where it touches no other arc.

    An arc's line rises only from a box, so the space above a gap between two boxes
    holds no line that rises. Each label sits just above its own line, centred over
    one such gap inside its line, and the gap is made wide enough for it. So no label
    touches a box, a rising line or another label. A loop's label sits over the
    loop's own part of its box.
    """
    states = sd.get('states', [])
    names = [s['name'] for s in states]
    parent_of = {s['name']: s['parent'] for s in states if 'parent' in s}
    anc = {n: check_items.ancestors(n, parent_of) for n in names}
    arcs, at = [], {}
    for mv in sd.get('moves', []):
        k = (mv['from'], mv['to'])
        if k not in at:
            at[k] = len(arcs)
            arcs.append({'from': k[0], 'to': k[1], 'names': []})
        if mv['name'] not in arcs[at[k]]['names']:
            arcs[at[k]]['names'].append(mv['name'])
    for a in arcs:
        a['label'] = ', '.join(a['names'])
        a['lw'] = len(a['label']) * ACT_CH + 10
        common = [p for p in anc[a['from']] if p in anc[a['to']]]
        a['in'] = common[0] if common else None

    def ordered(group):
        """Siblings left to right: each one column right of those its moves come from."""
        def holder(n):
            return next((p for p in [n] + anc[n] if p in group), None)
        col = {g: 0 for g in group}
        edges = [(holder(a['from']), holder(a['to'])) for a in arcs]
        edges = [(u, v) for u, v in edges if u is not None and v is not None and u != v]
        for _ in group:  # a cycle stops at len(group)
            for u, v in edges:
                col[v] = max(col[v], min(col[u] + 1, len(group) - 1))
        return sorted(group, key=lambda g: (col[g], names.index(g)))

    kids = {n: ordered([m for m in names if parent_of.get(m) == n]) for n in names}
    roots = ordered([n for n in names if n not in parent_of])
    first, last, row = {}, {}, []

    def walk(n):
        first[n] = len(row)
        for c in kids[n]:
            walk(c)
        if not kids[n]:
            row.append(n)
        last[n] = len(row) - 1
    for r in roots:
        walk(r)
    mid = {n: (first[n] + last[n]) / 2 for n in names}

    # Each box holds the ends of its own arcs on its top edge: those that go left,
    # then its loops, then those that go right. A parent holds them beside its
    # children, so no child's arc rises through them, and an arc into one of its
    # own children takes the end nearest the children.
    ends = {n: {'L': [], 'S': [], 'R': []} for n in names}
    for i, a in enumerate(arcs):
        if a['from'] == a['to']:
            ends[a['from']]['S'].append(i)
            continue
        for b, o, role in ((a['from'], a['to'], 0), (a['to'], a['from'], 1)):
            if o in anc[b]:  # the other end is a parent of this one, on the side nearer it
                side = 'L' if mid[b] < mid[o] else 'R'
                key = first[o] - 0.5 if side == 'L' else last[o] + 0.5
            else:
                side, key = ('L' if mid[o] < mid[b] else 'R'), mid[o]
            inward = b in anc[o]
            ends[b][side].append((key, i, role, inward if side == 'L' else not inward))
    for e in ends.values():
        for side in 'LR':  # the arc to the farther box takes the outer end, and arcs
            # between the same two boxes nest: the first is outer at both ends
            e[side].sort(key=lambda k: (k[3], -k[0], k[1] if side == 'R' else -k[1]))

    def own(n):
        e = ends[n]
        return (len(e['L']) + len(e['R'])) * PORT + sum(arcs[i]['lw'] + 16 for i in e['S'])

    # The gaps a label can sit over: between two roots, between two children of a
    # parent, and between a parent's own ends and its children.
    want = {}

    def gap(key):
        base = STRIP_GAP if key[1] in ('L', 'R') else ST_GAP
        return max(base, want.get(key, 0))
    w, x, px, slot = {}, {}, {}, {}

    def size(n):
        if not kids[n]:
            w[n] = max(len(n) * NAME_CH + 24, own(n) + 24, 64)
            return
        for c in kids[n]:
            size(c)
        e = ends[n]
        inner = sum(w[c] for c in kids[n]) + sum(gap((n, k)) for k in range(len(kids[n]) - 1))
        sides = (gap((n, 'L')) if e['L'] else 0) + (gap((n, 'R')) if e['S'] or e['R'] else 0)
        w[n] = max(2 * ST_PAD + own(n) + sides + inner, len(n) * NAME_CH + 2 * ST_PAD)

    def put(n, group, cx):
        for _, i, role, _ in group:
            px[(i, role)] = cx + PORT / 2
            cx += PORT
        return cx

    def put_loops(n, cx):
        for i in ends[n]['S']:
            px[(i, 0)], px[(i, 1)] = cx + 4, cx + arcs[i]['lw'] + 12
            cx += arcs[i]['lw'] + 16
        return cx

    def place(n, x0):
        x[n] = x0
        e = ends[n]
        if not kids[n]:
            put(n, e['R'], put_loops(n, put(n, e['L'], x0 + (w[n] - own(n)) / 2)))
            return
        cx = put(n, e['L'], x0 + ST_PAD)
        if e['L']:
            slot[(n, 'L')] = (cx, cx + gap((n, 'L')))
            cx += gap((n, 'L'))
        for k, c in enumerate(kids[n]):
            if k:
                slot[(n, k - 1)] = (cx, cx + gap((n, k - 1)))
                cx += gap((n, k - 1))
            place(c, cx)
            cx += w[c]
        if e['S'] or e['R']:
            slot[(n, 'R')] = (cx, cx + gap((n, 'R')))
            cx += gap((n, 'R'))
        inward = [k for k in e['R'] if not k[3]]
        put(n, [k for k in e['R'] if k[3]], put_loops(n, put(n, inward, cx)))

    def lay_out():
        slot.clear()
        cx = 0
        for k, r in enumerate(roots):
            if k:
                slot[(None, k - 1)] = (cx, cx + gap((None, k - 1)))
                cx += gap((None, k - 1))
            size(r)
            place(r, cx)
            cx += w[r]
        for i, a in enumerate(arcs):
            a['x1'], a['x2'] = px[(i, 0)], px[(i, 1)]
            a['lo'], a['hi'] = min(a['x1'], a['x2']), max(a['x1'], a['x2'])

    lay_out()
    # Widest labels first: each takes the gap inside its line that must grow least,
    # and of those the one nearest the middle of its line. Widening a gap keeps the
    # order of every gap and end, so each line still holds the same gaps after.
    use = {}
    for i in sorted(range(len(arcs)), key=lambda i: (-arcs[i]['lw'], i)):
        a = arcs[i]
        if a['from'] == a['to']:
            continue
        inside = [g for g, (s, e) in slot.items() if s >= a['lo'] and e <= a['hi']]
        if not inside:  # every line between two boxes holds a gap; this guards the draw
            continue
        use[i] = min(inside, key=lambda g: (max(0, a['lw'] + 6 - gap(g)),
                                            abs((slot[g][0] + slot[g][1] - a['lo'] - a['hi']) / 2)))
        want[use[i]] = max(want.get(use[i], 0), a['lw'] + 6)
    lay_out()
    for i, a in enumerate(arcs):
        s, e = slot[use[i]] if i in use else (a['lo'], a['hi'])
        a['cx'] = (s + e) / 2

    by_box = {}
    for i, a in enumerate(arcs):
        by_box.setdefault(a['in'], []).append(i)
    lane = {}
    for ids in by_box.values():  # shorter arcs take the lower lanes
        for i in sorted(ids, key=lambda i: (arcs[i]['hi'] - arcs[i]['lo'], i)):
            lane[i] = 0
            while any(lane.get(j) == lane[i] and arcs[i]['lo'] - 4 < arcs[j]['hi']
                      and arcs[j]['lo'] - 4 < arcs[i]['hi'] for j in ids if j != i):
                lane[i] += 1
    lanes = {b: 1 + max(lane[i] for i in ids) for b, ids in by_box.items()}
    top, bottom = {}, {}

    def lift(n):
        if not kids[n]:
            top[n], bottom[n] = 0, -ST_H
            return
        for c in kids[n]:
            lift(c)
        k = lanes.get(n, 0)
        top[n] = max(top[c] for c in kids[n]) + (
            LANE_BASE + (k - 1) * LANE + LANE_TOP if k else ST_PAD)
        bottom[n] = min(bottom[c] for c in kids[n]) - ST_FOOT
    for r in roots:
        lift(r)
    for i, a in enumerate(arcs):
        base = max(top[c] for c in (kids[a['in']] if a['in'] is not None else roots))
        a['y'] = base + LANE_BASE + lane[i] * LANE
        a['y1'], a['y2'] = top[a['from']], top[a['to']]
    xs = [x[n] for n in names] + [x[n] + w[n] for n in names]
    xs += [a['cx'] + s * (a['lw'] / 2 + 2) for a in arcs for s in (-1, 1)]
    return {'names': names, 'kids': kids, 'x': x, 'w': w, 'top': top, 'bottom': bottom,
            'arcs': arcs, 'left': min(xs, default=0), 'right': max(xs, default=0),
            'high': max([a['y'] for a in arcs] + [top[r] for r in roots] + [0]) + LANE_TOP,
            'low': min(bottom.values(), default=-ST_H)}


def state_svg(sd, n, key, name):
    """One state diagram of an approach as an inline SVG."""
    lay = state_layout(sd)
    ox, oy = 10 - lay['left'], lay['high'] + 4

    def X(v):
        return round(v + ox, 1)

    def Y(h):
        return round(oy - h, 1)
    marker = f'move-{key}-{n}'
    out = [f'<defs><marker id="{marker}" viewBox="0 0 10 10" refX="9" refY="5" '
           'markerWidth="7" markerHeight="7" orient="auto-start-reverse">'
           '<path class="head" d="M0,0 L10,5 L0,10 z"/></marker></defs>']
    for s in lay['names']:
        x0, w = lay['x'][s], lay['w'][s]
        t, b = lay['top'][s], lay['bottom'][s]
        if lay['kids'][s]:
            out.append(f'<rect class="frame" x="{X(x0)}" y="{Y(t)}" width="{w}" '
                       f'height="{t - b}" rx="12"/>')
            out.append(f'<text class="pname" x="{X(x0 + 10)}" y="{Y(b + 8)}">{esc(s)}</text>')
        else:
            out.append(f'<rect class="state" x="{X(x0)}" y="{Y(t)}" width="{w}" '
                       f'height="{ST_H}" rx="8"/>')
            out.append(f'<text class="label" x="{X(x0 + w / 2)}" y="{Y(-ST_H / 2) + 5}" '
                       f'text-anchor="middle">{esc(s)}</text>')
    for a in lay['arcs']:
        x1, x2, y = a['x1'], a['x2'], a['y']
        r = min(6, (a['hi'] - a['lo']) / 2)
        sg = 1 if x2 >= x1 else -1
        out.append(f'<path class="move" d="M{X(x1)},{Y(a["y1"])} L{X(x1)},{Y(y - r)} '
                   f'Q{X(x1)},{Y(y)} {X(x1 + sg * r)},{Y(y)} L{X(x2 - sg * r)},{Y(y)} '
                   f'Q{X(x2)},{Y(y)} {X(x2)},{Y(y - r)} L{X(x2)},{Y(a["y2"])}" '
                   f'marker-end="url(#{marker})"/>')
    for a in lay['arcs']:
        out.append(f'<text class="act" x="{X(a["cx"])}" y="{Y(a["y"] + 5)}" '
                   f'text-anchor="middle">{esc(a["label"])}</text>')
    width = round(lay['right'] - lay['left'] + 20, 1)
    height = round(oy - lay['low'] + 6, 1)
    label = f'Approach {name}: states and moves' + (
        f' of {sd["subject"]}' if check_items.subject_of(sd) else '')
    return (f'<svg viewBox="0 0 {width} {height}" style="max-width:{width}px" role="img" '
            f'aria-label="{esc(label)}" '
            f'xmlns="http://www.w3.org/2000/svg">' + ''.join(out) + '</svg>')


def state_key(i, j):
    """The id part of approach i's diagram j: the first keeps the approach's own."""
    return i if j == 0 else f'{i}-{j}'


def state_caption(sd, name):
    """A state diagram's caption in section 7; a diagram with a subject names it first."""
    subject = check_items.subject_of(sd)
    if subject is None:
        return sd.get('caption') or f'Approach {name}, states and moves.'
    return ' '.join(filter(None, (f'Approach {name}, states of {subject}.', sd.get('caption'))))


def by_subject(aps):
    """The page's state diagrams as rows of (approach index, diagram index, diagram),
    one row per subject in the order each first appears. Diagrams with no subject
    share one row."""
    rows = {}
    for i, ap in enumerate(aps):
        for j, sd in enumerate(check_items.state_diagrams(ap)):
            s = check_items.subject_of(sd)
            rows.setdefault(s and check_items.name_key(s), []).append((i, j, sd))
    return list(rows.values())


def states_table(sd):
    rows = ''.join(
        f'<tr><td>{esc(s["name"])}</td><td>{esc(s.get("parent", ""))}</td>'
        f'<td>{esc(s["condition"])}</td><td>{esc(", ".join(s["events"]))}</td></tr>'
        for s in sd.get('states', []))
    return ('<div class="scroll"><table><tr><th>State</th><th>Inside</th><th>Condition</th>'
            '<th>Derived from</th></tr>' + rows + '</table></div>')


def moves_table(sd):
    """Every move of a state diagram, one row each in data order, so each arrow has a
    row. A note names each parent a move leaves, and says what a move that keeps its
    state does, only when the diagram holds such a move. A diagram with no move, such
    as one state alone, gets no table."""
    moves = sd.get('moves', [])
    if not moves:
        return ''
    def cell(text):  # a name of one word, such as withdraw-meets, never breaks at a dash
        return f'<td class="word">{esc(text)}</td>' if len(text.split()) == 1 else \
            f'<td>{esc(text)}</td>'
    rows = ''.join(
        f'<tr>{cell(m["act"])}{cell(m["name"])}<td>{esc(m["from"])}</td>'
        f'<td>{esc(m["to"])}</td><td>{esc(m["when"])}</td></tr>' for m in moves)
    parents = {s['parent'] for s in sd.get('states', []) if 'parent' in s}
    left = []
    for m in moves:
        if m['from'] in parents and m['from'] not in left:
            left.append(m['from'])
    notes = [f'A move from {esc(p)} is a move from each state inside it.' for p in left]
    if any(m['from'] == m['to'] for m in moves):
        notes.append('A move with the same From and To keeps the state it starts in.')
    return ('<div class="scroll moves"><table><tr><th>Act</th><th>Move</th><th>From</th>'
            '<th>To</th><th>When</th></tr>' + rows + '</table></div>'
            + ''.join(f'<p class="note">{n}</p>' for n in notes))


def graphs_html(page, n):
    out = []
    for i, dg in enumerate(page.get('diagrams', [])):
        if dg.get('section') == n:
            cap = (f'<figcaption>{esc(dg["caption"])}</figcaption>'
                   if dg.get('caption') else '')
            out.append(f'<figure id="d-{esc(dg["id"])}">{bars(dg) if 'bars' in dg else graph(dg, i)}{cap}</figure>')
    return ''.join(out)


def caption(page, ap, concept):
    if ap.get('caption'):
        return ap['caption']
    where = next((p.get('label', p['id']) for p in page.get('parties', [])
                  if p['id'] == ap['concept_at']), ap['concept_at'])
    return f'Here, {concept} lives in {where}.'


def item_li(it, under=''):
    """One item as a list entry; under is drawn after the item's own lines."""
    t = it['tag']
    return (f'<li id="{esc(it["id"])}"><span class="tag t-{TAG_CLASS[t]}">{esc(t)}</span>'
            f'<span class="iid">{esc(it["id"])}</span>'
            f'<span class="date">{esc(it["date"])}</span> {esc(it["text"])}'
            + (f'<span class="src">source: <code>{esc(it["source"])}</code></span>'
               if it.get('source') else '')
            + (f'<span class="fnd">findings: ' + ', '.join(
                f'<code>{esc(f)}</code>' for f in check_items.findings_of(it)) + '</span>'
               if check_items.findings_of(it) else '')
            + under + '</li>')


def items_html(items):
    if not items:
        return '<p class="empty">No items yet.</p>'
    return '<ul class="items">' + ''.join(item_li(it) for it in items) + '</ul>'


def ids_line(label, ids, held):
    """A line of item ids after a label. An id the page holds links to its item. The ids
    sit in code, so a long list wraps and the page check counts them as no words."""
    if not ids:
        return f'<p class="ids">{label}: none</p>'
    return f'<p class="ids">{label}: ' + ', '.join(
        f'<a href="#{esc(i)}"><code>{esc(i)}</code></a>' if i in held
        else f'<code>{esc(i)}</code>' for i in ids) + '</p>'


def wants_html(page, items):
    """Section 11: each want item with its Needs line, and its parts under it, each
    with its Rests on line."""
    held = {it['id'] for it in page.get('items', [])}
    out = []
    for w in (it for it in items if check_items.is_want_item(it)):
        parts = ''.join(item_li(p, ids_line('Rests on', p['rests_on'], held))
                        for p in items if check_items.is_part(p) and p['want'] == w['id'])
        out.append(item_li(w, ids_line('Needs', w.get('needs', []), held)
                           + f'<ul class="items parts">{parts}</ul>'))
    return '<ul class="items">' + ''.join(out) + '</ul>'


def draw(page):
    concept = page.get('concept') or 'the concept'
    title = page.get('title') or f'Rethink: {page["id"]}'
    items = page.get('items', [])
    aps = page.get('approaches', [])
    by = {n: [it for it in items if it.get('section') == n] for n, _ in SECTIONS}
    other = [it for it in items if 'section' not in it]
    body = [f'<h1>{esc(title)}</h1>',
            '<div class="banner"><p><strong>Proposal, not decided.</strong></p>'
            '<p>Each item carries its source tag and the date of its words. '
            '<span class="tag t-owner">Owner said</span> '
            '<span class="tag t-proposed">Proposed</span> '
            '<span class="tag t-open">Open</span> '
            '<span class="tag t-fact">Fact</span> '
            '<span class="tag t-hypo">Hypothetical</span></p></div>']
    picture = graphs_html(page, check_items.PICTURE)
    if picture:
        body.append(f'<h2 id="s0">The problem</h2>{picture}')
    for n, name in SECTIONS:
        if n == check_items.WANTS and not by[n]:
            continue  # only a top page whose child pages are settled holds the wants
        body.append(f'<h2 id="s{n}">{n}. {esc(name)}</h2>')
        figs = graphs_html(page, n)
        if n == check_items.WANTS:
            body.append(wants_html(page, by[n]))
        elif n == check_items.EVENT:
            impact = [it for it in by[n] if check_items.findings_of(it)]
            rest = [it for it in by[n] if not check_items.findings_of(it)]
            if rest or not (impact or figs):
                body.append(items_html(rest))
            body.append(figs)
            if impact:
                body.append('<h3>Who meets it</h3>')
                body.append(items_html(impact))
        elif n == APPROACHES:
            for i, ap in enumerate(aps):
                body.append(f'<h3>Approach {esc(ap.get("name", i + 1))}</h3>')
                body.append(f'<figure>{diagram(page, ap, i, "big", concept)}'
                            f'<figcaption>{esc(caption(page, ap, concept))}</figcaption>'
                            '</figure>')
                name = ap.get('name', i + 1)
                for j, sd in enumerate(check_items.state_diagrams(ap)):
                    body.append(f'<figure>{state_svg(sd, state_key(i, j), "big", name)}'
                                f'<figcaption>{esc(state_caption(sd, name))}'
                                '</figcaption></figure>' + states_table(sd)
                                + moves_table(sd))
                table = ap.get('table') or {}
                if table:
                    body.append('<div class="scroll"><table>' + ''.join(
                        f'<tr><th>{esc(k)}</th><td>{esc(v)}</td></tr>'
                        for k, v in table.items()) + '</table></div>')
            body.append(figs)
            if by[n] or not (aps or figs):
                body.append(items_html(by[n]))
        elif n == SIDE:
            body.append('<div class="row">' + ''.join(
                f'<figure>{diagram(page, ap, i, "small", concept)}'
                f'<figcaption>Approach {esc(ap.get("name", i + 1))}</figcaption></figure>'
                for i, ap in enumerate(aps)) + '</div>')
            rows = by_subject(aps)
            cols = ''
            if any(check_items.subject_of(sd) for row in rows for _, _, sd in row):
                # A row of one subject can hold fewer diagrams than there are approaches.
                # Its columns keep the width of a full row, so each diagram stays small;
                # the 1px keeps a full row from wrapping on rounding.
                k = len(aps)
                cols = (' style="grid-template-columns:repeat(auto-fill,minmax(max(220px,'
                        f'calc((100% - {12 * (k - 1)}px) / {k} - 1px)),1fr))"')
            for row in rows or [[]]:
                if len(row) == 1 and len(aps) > 1 and check_items.subject_of(row[0][2]):
                    # One approach draws this subject, so the row would compare nothing.
                    i, _, sd = row[0]
                    # The name is quoted, because a name such as "3: the land is the
                    # check" would otherwise run into the sentence.
                    body.append(f'<p>Only approach “{esc(aps[i].get("name", i + 1))}” draws the '
                                f'states of {esc(sd["subject"])}; see '
                                f'<a href="#s{APPROACHES}">section {APPROACHES}</a>.</p>')
                    continue
                body.append(f'<div class="row"{cols}>' + ''.join(
                    f'<figure>{state_svg(sd, state_key(i, j), "small", aps[i].get("name", i + 1))}'
                    f'<figcaption>Approach {esc(aps[i].get("name", i + 1))}, states'
                    + (f' of {esc(sd["subject"])}' if check_items.subject_of(sd) else '')
                    + '</figcaption></figure>'
                    for i, j, sd in row) + '</div>')
            if aps:
                body.append(side_by_side(page, aps))
            body.append(figs)
            if by[n]:
                body.append(items_html(by[n]))
        else:
            body.append(figs)
            if by[n] or not figs:
                body.append(items_html(by[n]))
    if other:
        body.append('<h2 id="other">Other items</h2>')
        body.append(items_html(other))
    return ('<!doctype html><html lang="en"><head><meta charset="utf-8">'
            '<meta name="viewport" content="width=device-width,initial-scale=1">'
            f'<title>{esc(title)}</title><style>{CSS}</style></head>'
            f'<body><main>{"".join(body)}</main></body></html>\n')


def side_by_side(page, aps):
    labels = {p['id']: p.get('label', p['id']) for p in page.get('parties', [])}
    rows = [('Concept sits at', [labels.get(ap['concept_at'], '') for ap in aps])]
    names = []
    for ap in aps:
        for k in (ap.get('table') or {}):
            if k not in names:
                names.append(k)
    rows += [(k, [(ap.get('table') or {}).get(k, 'nothing') for ap in aps]) for k in names]
    depth = max((len(ap.get('steps', [])) for ap in aps), default=0)
    for j in range(depth):
        cells = []
        for ap in aps:
            st = ap.get('steps', [])
            if j < len(st):
                text, _, _, mark = step_parts(st[j])
                cells.append(f'{mark}: {text}' if mark else text)
            else:
                cells.append('nothing')
        rows.append((f'Step {j + 1}', cells))
    head = ''.join(f'<th>Approach {esc(ap.get("name", i + 1))}</th>' for i, ap in enumerate(aps))
    return ('<div class="scroll"><table><tr><th></th>' + head + '</tr>' + ''.join(
        f'<tr><th>{esc(k)}</th>' + ''.join(f'<td>{esc(c)}</td>' for c in cells) + '</tr>'
        for k, cells in rows) + '</table></div>')


def main(argv):
    if len(argv) != 2:
        print('usage: draw_page.py PAGE.json PAGE.html', file=sys.stderr)
        return 2
    try:
        page = check_items.load(argv[0])
    except (OSError, ValueError) as e:
        print(f'cannot read {argv[0]}: {e}', file=sys.stderr)
        return 2
    defects = check_items.check(page)
    if defects:
        for code, path, msg in defects:
            print(f'{code} {path}: {msg}')
        return 1
    try:
        with open(argv[1], 'w', encoding='utf-8') as f:
            f.write(draw(page))
    except OSError as e:
        print(f'cannot write {argv[1]}: {e}', file=sys.stderr)
        return 2
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
