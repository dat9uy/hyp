# A rethink page and its issue

The rethink part of hyp-grill. Read it when the owner wants the items of a
rethink page built. A rethink page, which the hyp-rethinking skill draws, is
scratch. It changes while the owner talks, and it is a local file, so no
record cites it. Its items are where a Goal's lines come from, and every item
counts, a Proposed item too. The owner chooses an option of the page, not
each item: the option's Proposed details come into its Goal with it, as
"Write each holder" says, and the owner is not asked about them one by one.

## The page rethinks a part of an issue written by hand

When the page rethinks a part of an issue that already exists, and no page
drew that issue's body (for example an issue that holds an event, advice and
an order of work), that issue is the page's issue: one event gets one issue.
Draw no body, replace none, and draw no holder table. As your first act, before
any draft, post one comment on that issue with `gh issue comment`: the owner's
decisions from the page in the owner's words, the chosen option's Proposed
details apart from them, and the part of the issue each decision changes. Then
grill the chosen option as one Goal, and bring each item into it as "Write
each holder" says. The comment is the record; with no holder table,
`check_holders.py` has nothing to read.

## The page opens an issue

Do not expect an issue to exist otherwise: the grill opens the issue from the
page itself, and the issue then holds each item until a record holds it.

1. Check the page's data file with hyp-rethinking's `check_items.py` until it
   exits 0.
2. From this skill's folder, run
   `python3 scripts/draw_issue.py PAGE.json > body.md`. It draws the body: the
   page's sections that hold items, in page order, each item with its id, tag
   and text, and a holder table, `| Item | Tag | Holder |`, with one row for
   each item and its holder empty. It draws nothing while the data has a
   defect, and exits 1. An item whose text or source names this conversation
   or a local file, such as a page file `NAME.html` or a path under `/` or
   `~/`, is a defect (`local-source`): cite an issue, a PR, a commit, or a
   file of the repository at a commit instead.
3. The grill opens the issue with that body:
   `gh issue create --title "PAGE TITLE" --body-file body.md`. When the page
   changes, draw the body again, carry over each holder already written, and
   replace the issue's body with `gh issue edit N --body-file body.md`.
4. For a chain of pages, draw them into one body, top page first:
   `python3 scripts/draw_issue.py TOP.json BELOW.json ... > body.md`. Each
   page's sections carry its id, and the one holder table has a row for each
   item of every page. A comment is evidence: the holder check reads only the
   body, so a decision counts only as a row of the body.

## Write each holder

Write each holder as the owner decides. Each tag has its kind of holder:

- **Owner said**: a line of an open or written Goal, with the line's words
  as `hyp status G` prints them, `G-XXXXXX line-N "WORDS"`. When a replace of
  a written Goal changes the line's words, the check refuses the holder
  (`holder-words`): read the line again and hold the item with its new words,
  or with another line.
- **Proposed**, a detail of the option the owner chose: a rule of the Goal's
  model, tagged `\* source: G-XXXXXX:line-N` with the line it follows from,
  in words that need nothing outside the Goal to be read. Its holder is that
  line, in the form above. The detail is never a line of its own: the Goal's
  words and lines come from the owner's words for the option. A detail the
  model cannot state, such as a test the build must add, and each detail of a
  Goal with no model, go inside a line the owner agrees to: a rule of the
  model binds the model, not the build.
- **Fact**: a finding, `F-XXXXXX`, when the page wants the fact gone;
  otherwise the Goal line whose why holds the fact as evidence, in the same
  form with its words.
- **Open**: the owner's answer, `owner: "WORDS"`.
- **Hypothetical**: an example drafted for a line, `G-XXXXXX line-N/NAME`, or
  `draft NAME line-N/NAME` before the Goal is added.
- **Any tag**: the owner's close of the item, `close: "WORDS"`, in the
  owner's words.

Several items may name one line, and an item carried from a page below takes
the holder of the item it repeats. An item too vague for a sharp line is held
by a line of a written Goal that holds the item's words, and the grill
sharpens that line with the owner before the Goal opens. A finding never
holds a vague item: a finding is a fact, and a vague item is a want.

A holder names a record that exists, never a placeholder id. Before a split
of the items into Goals, draft each Goal of the split for the owner's add as a
written Goal, its words and lines with no examples, so that each holder names
a line the store holds. A split the owner drops is the owner's close of each
of its Goals.

An item whose words hold two wants that sit on two lines is split on the page
into one item per want, with the hyp-rethinking skill, before its holders are
written: a row takes one holder, and no check sees the want it leaves out.
Draw the body again after the split.

Run `python3 scripts/check_holders.py body.md` on the issue's current body
(`gh issue view N --json body -q .body > body.md`) at every split of the
items into Goals and before any report of done, in the clone that holds the
store. It reads every holder table of the body. It lists each item with no
holder (`holder-missing`), a holder of no known form, such as a Goal line
with no words (`holder-form`), a holder whose kind does not fit its tag
(`holder-kind`), a Goal or line the store does not hold, a finding this
clone's trace does not hold, or an example its draft does not hold
(`holder-unknown`), a refuted finding (`holder-refuted`), a Goal that ended
with no select (`holder-ended`), and a Goal line whose words changed
(`holder-words`), and exits 1. A report of done waits until it exits 0. The
talk needs no end: the items stay in the table, so the check reads them at
any time.

At the end of each Goal, the land and each remainder go to the tracking issue
with their records: the land with its commit, and each remainder, a part the
Goal left out or fixed only in part, with the finding or the written Goal that
holds it. Write the new holder into the table and run the check again. With no
tracking issue, each remainder is a finding only: record it with
`hyp finding add`, and open no issue for it.

