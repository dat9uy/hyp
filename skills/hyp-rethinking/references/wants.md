# The wants

Section 11, "The wants", holds the work that a settled page and its child pages hand to
Goal rehearsals. Only the top page holds it: the page with no parent. It holds it only
after the top page and its child pages are settled. A page with no link is a top page
with no child page. Write the wants when `references/living-page.md`, "The combined
page", says.

## Two kinds of item

Section 11 holds two kinds of item, and nothing else. It holds no diagram.

- **A want item** has no `want` field. Its text says the want in one or two sentences.
  Its `needs` is optional. It lists the want items of this page whose rows the Goal of
  this want rests on. The rehearsal makes each one a keep line, so hyp-cli refuses the
  add on a base that lacks them. It can be empty.
- **A part** has a `want` field. The field holds the id of a want item of this page. A
  part becomes one Goal line at the rehearsal. Its `rests_on` lists the ids of the items
  it rests on. Each id names an item of this page or of one of its child pages.
- **A part names its call.** Its text holds, in backticks, the call that a reader makes
  to see it, such as `hyp status NAME`. The rehearsal takes the look from that call, so
  the drafting agent does not choose what the line shows. A part that no call shows yet
  names the call that the want adds.

An item of section 11 keeps the tag it was written with. A want item that you wrote
stays `Proposed` when the owner accepts it. Record the yes as a `Fact` item outside
section 11 that quotes the owner and names the want. An item tagged `Owner said` holds
only the owner's quoted words, as SKILL.md, "Tag every claim's source", says. The
rehearsal takes a want item of either tag once the owner said yes to it.

## When a want splits

A want is the owner's, and a Goal is hyp-cli's. One want can hold several Goals, and the
agent splits it, because a split is technical. A split makes Goals of the same want, never
a new want. The want keeps its id, its words, its parts and the owner's yes. Make a later
Goal when a part rests on what another part of the same want makes. For example, one part
removes a rule that is needless only after another part lands. Make one also where the
trial stops short of a word. The later Goal takes the parts that rest on the others.

Record the Goals of a want in one Proposed item outside section 11. It names the want,
each Goal with its parts, and the rows that each later Goal rests on. A Goal that the owner
adds then gets a Fact item with its name. Show the split in your reply, so the owner can
undo it. Size alone is no reason to split. A want that is still too big shows it as a
failed run of its Goal.

In hyp-cli, a Goal stays open until its landing ends, and its picks wait for that end.
A landing is each Goal that is open in the store, of any want. The want stays on the
rethink pages only.
A fault in what a want built comes back as a new Goal of that want, with a new part.

One change splits the want itself: a change that breaks what the store holds. A new store
then starts. The parts after that change go to a new want, and its `needs` names the
earlier want. The Goal of that change is the last Goal of its landing.

A want that an earlier split made joins the want whose rule it serves. Each of its parts
then names that want in its `want` field. Its want item leaves section 11 and keeps its
tag and its text. The Proposed item of the Goals names it.

## When wants merge

The agent may also merge wants into one Goal, because one trial build serves them all.
Merge wants only when no merged want needs another, and no part of one rests on what a
part of another makes. The base of the Goal must hold each want that a merged want needs.
One Goal then takes each part of each merged want as one line. Each want keeps its id
and its parts. Record why in a Proposed item that names each merged want. Show the merge
in your reply, so the owner can undo it. A merge never joins the parts of two wants into
one line.

```json
{"id": "demo-21", "tag": "Proposed", "date": "2026-12-01", "section": 11,
 "text": "The tool prints the key of each Goal."},
{"id": "demo-22", "tag": "Proposed", "date": "2026-12-01", "section": 11,
 "want": "demo-21", "rests_on": ["demo-4", "child-3"],
 "text": "One line of the status prints the key."},
{"id": "demo-23", "tag": "Proposed", "date": "2026-12-01", "section": 11,
 "needs": ["demo-21"], "text": "The tool refuses a key that it cannot read."},
{"id": "demo-24", "tag": "Proposed", "date": "2026-12-01", "section": 11,
 "want": "demo-23", "rests_on": ["child-4"], "text": "The refusal names the key."}
```

## The checks

`scripts/check_items.py` refuses:

- an item of section 11 with a tag other than `Proposed` or `Owner said` (`want-tag`);
- a new want item or part tagged `Owner said` that holds a word outside its quotations
  (`owner-said-not-quote`), as `references/page-shape.md` says;
- a part whose `want` names no want item of the page (`want-unknown`), and a want item
  that no part names (`parts-missing`);
- an id of `needs` that is no want item of the page (`needs-unknown`), and a want that
  needs itself, directly or through other wants (`needs-cycle`);
- a part whose `rests_on` is missing, empty or not a list of ids (`rests-on-missing`);
- an id of `rests_on` that starts with the page id and a dash, when the page holds no
  such item (`rests-on-unknown`);
- `want`, `rests_on` or `needs` outside section 11, `needs` on a part, or `rests_on` on
  a want item (`field-misplaced`).

`check_items.py` checks one page only. It cannot tell whether the page is a top page
whose child pages are settled. Read that in the pages that `scripts/check_chain.py`
prints.

`check_chain.py` reads each id of `rests_on` against the top page and each of its child
pages. For a top page with want items, it prints three reads:

- `wants of CHAIN`: each want, with its tag, the wants it needs and its count of parts.
- `not under a want in CHAIN`: each Owner said item of the top page and its child pages
  that no part names, by page. A carried item and its child item count as one.
- `rests on a Proposed item`: each part, with each id it rests on whose item is not
  tagged Owner said.

It exits 1 when an id of `rests_on` names no item of the top page or its child pages.

`check_chain.py FOLDER --want ID` shows one want for its Goal rehearsal, and nothing
else:

- the want item ID;
- each want item that ID needs;
- each part of ID, in data order;
- under each part, `names no call` when its text holds no call in backticks;
- under each part, each item of its `rests_on`, from the top page or one of its child
  pages;
- under `named by`, each other item that names ID in its text, `needs` or `rests_on`,
  from any page of the folder. The short form names it too, such as `WANT4` or
  `want 4`.

Each line gives the item's id, tag, page and full text. An item that the read already
showed has "shown above" in place of its text. The read exits 1 when an id of `needs` or
`rests_on` names no item of the top page or its child pages. Its line says so. The read
exits 2 when ID names no want item.

## The drawing

`scripts/draw_page.py` draws section 11 after section 10, only when the page holds an
item of it. Each want shows its tag, its text and a "Needs:" line of ids. Its parts
follow under it, each with its tag, its text and a "Rests on:" line. An id that the page
holds links to its item.
