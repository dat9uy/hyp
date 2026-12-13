---
name: hyp-rethinking
description: "Rethink one concept of a system from scratch: show where the concept breaks, set aside the rules built on it, state what any replacement must keep, and give three different ways to build it, each tested against the real event. Use when the owner says a concept feels wrong, asks to go back to square one, to remove the existing behaviour and suggest ways from scratch, rejects advice that only repairs the current mechanism, or asks what a loose word in the model means. Also use to update an existing rethink or proposal page as the owner decides its items, or to grill the owner on one section of such a page. Not for a new feature that has no existing concept to rethink."
metadata:
  version: 2.27.0
---

# Rethinking

Produces a proposal that lets the owner choose a new shape for one concept of their
system. The owner reads it, pushes back, and often asks for the same exercise on a
smaller concept that the first one exposed. The bar has three parts. The owner can see
why the concept breaks. The owner can compare three real alternatives. The page presents
no repair of the old mechanism as a new idea.

## When to use

- The owner says a concept "feels wrong", "doesn't make sense", or "doesn't move the
  architecture forward".
- The owner asks to "go back to square one", to "skip the current X", or to "remove the
  existing behaviour, then suggest three ways from scratch".
- A definition in the current discussion uses a loose word ("grows", "shows a choice")
  and the owner asks what it means.
- The owner decides, rejects or changes items on a page this skill wrote.
- The owner asks to grill one section of a living page ("grill §3 of <page>").
- The owner asks for a review of a page another session writes ("check the page for
  gaps"): read `references/page-review.md`.
- The owner asks to rethink one fact of a page on its own.
- The owner asks to carry a deeper page's conclusion back up to the pages above it.
- Not for: a new feature with no existing concept, or a decision record after the
  owner chooses.

## Authority

The owner decides. This skill proposes. It records the owner's words only on its own
page, as "Owner said" tags. A builder may change the choice that any item states, of any
tag. What binds a build is what the owner adds to the system's own record. This skill
never edits the system or writes to the project's own records. The page stays marked
"Proposal, not decided" until the owner records the decision elsewhere. Write only the
page and its files.

The page is scratch: no record cites it. When the owner wants its items built, the
owner says where they go. Point that record at the data file and its item ids. For a
Goal, that record is a want item, as `references/wants.md` says. The owner gives its id
to hyp-goal-rehearsal. Do not copy items into an issue or a plan by hand: a copy made
from memory drops items unseen.

## How to work

When the request is only what a loose word means, answer that first and stop. Rewrite
the definition as a sentence with named slots. Give each slot "must be" and "if it can't
be filled". Say which existing concept each slot already belongs to. Run the full rethink
below only when a slot has no home, or when the owner asks for it.

1. **Name the one concept** under rethink, and the event that points at it: a real run,
   a refusal, a defect, or the owner's words. With no event, say so on the page; an
   approach then has nothing real to be tested against.
2. **Gather the facts first.** Read the project's principles or philosophy, its glossary,
   its specs and the code that hold the concept. Every "today it works like this" claim
   cites a file and line or an id the reader can check. Look up each word in the glossary
   before you use it. Keep it in its glossary sense, as `references/voice.md` says. Then
   read what the owner already decided about the concept. Read the record that points at
   it and every record it cites, with their comments. Also read any earlier rethink page
   on the concept. A later comment can replace the decision in a record's body. A closed
   or landed record still holds decisions that nothing has built yet.
3. **Show where it breaks.** List each break with its evidence from the event. Derive
   the breaks from the owner's principles and from what each part of the system is
   for. Never derive them from the design that already assumes the concept. Load
   `hyp-model-thinking` first, and map the concept onto the kinds of the model. Take
   breaks from its map and signs, and requirements from its slots. An approach adds a
   new concept only where that map finds no kind.
4. **Clear the tangle.** List every current rule built on the concept, struck through,
   with its source. Say which rules stay as given (for example "the owner decides
   trade-offs"). The approaches start without the struck rules.
5. **State what any answer must keep.** Four to six requirements, each one checkable.
   A requirement says what must be true, never how it is stored or computed. A
   mechanism in a requirement rules out the approaches that do it another way. Test
   each one: could all three approaches meet it? If not, it is an approach in
   disguise; move it. Example: "a finding names its Goal line in a stored field" rules
   out an approach that derives the line. Write "a finding's Goal line can be found
   without reading prose" instead. Each owner decision found in step 2 enters here as
   a requirement tagged "Owner said": the owner's quoted words, with its source. So
   does each principle of the project that names the concept. One you would rather
   change goes to the open questions. It does not leave the list unseen.
   Your reading of an Owner said requirement and its check are separate Proposed items,
   never part of the owner's item.
6. **Give three approaches that differ in kind.** They differ in what the concept *is*
   or where it lives (a node, a derived pattern, a part of an existing thing), not in
   detail. For each, give the rows of the approach table in
   `references/page-shape.md`, including how the real event runs under it. An approach
   that removes or moves a concept a principle names says so, and cites the principle.
   When the owner asks for a combination of two approaches, add it as a fourth approach.
   Give it the same table and diagrams, and say which of its steps come from which. The
   first three still differ in kind.
   - **Every approach is states and moves.** A state is derived from recorded events;
     a move takes one act from state A to state B. A state names one condition. A
     condition shared by several states is their parent state, drawn once. A flat state
     that joins two independent conditions, or one that names its own act, is not
     atomic: split it. A part that fits no state or move becomes a smaller concept for
     its own rethink, never prose.
   - **Write them as the approach's state diagrams**, in the data file, as
     `references/page-shape.md`, "The state diagram", says. Each state has its
     condition, its events and its parent. Each move has its name, its act and its
     when: one short sentence that says when the act takes that edge. One act can
     have several moves. The stored facts choose which one happens. A move of such
     an act never takes the act's own name. The page draws each diagram as boxes in
     parent frames, with the move's name on each arrow. Under the diagram, a table of
     states and a table of moves give each state and each move a row. The moves table
     names each move's act first, because an arrow label alone hides which act a move
     takes. A move named after its act reads as a second act.
     `scripts/check_items.py` refuses the parts of this rule that a script can check.
   - **One diagram per subject.** An approach can need the states of more than one
     subject, for example a Goal and one of its events. Give it one diagram per
     subject, and name the subject in each. Otherwise section 8 compares diagrams of
     different subjects.
7. **Prefer what exists.** When an approach lands on an existing concept of the system,
   say so and reuse it. Two approaches that collapse into one existing concept become
   one approach; name why.
8. **Compare, then lean.** A side-by-side table, then a short lean marked "a view, not
   a decision". Name when it stops being right, in both directions. One: it misses what
   it should catch. Two: it costs the owner more than it gives, such as a question the
   owner cannot answer. A lean that breaks a rule of a lens you loaded, such as
   hyp-model-thinking, says so.
9. **End with the open questions** the owner must answer to choose. One to three.

## Rules for every rethink

- **Fill an approach from recorded events only.** For each state the approach holds,
  name the events it is calculated from. A state read off another system's history (git
  log, a merge, a file's presence) rests on a side effect. It is a break, not a detail
  of the approach.
- **Clear before you propose.** An answer that patches the current mechanism ("add a
  field to X", "change the trigger of Y") is not a rethink. A patch leaves the concept
  that breaks in place.
- **Tag every claim's source.** "Owner said" marks what the owner stated in this
  conversation. Its text holds only the owner's words, each quotation in curly quotes
  (“…”), with only spaces or punctuation between them. Your reading of those words is a
  separate Proposed item, and its source names the Owner said item. A yes to a Proposed
  item is a Fact that quotes it, and the item stays Proposed. "Proposed" marks yours.
  "Open" marks an undecided point. "Fact" marks a "today" claim with its source.
  "Hypothetical" marks an example that no event produced. These five are the only tags,
  and the checker refuses any other. Never move the owner's words into "Proposed" or the
  reverse. `scripts/check_items.py` refuses a new Owner said item that holds a word
  outside its quotations (`owner-said-not-quote`).
- **Mark foresight.** A requirement, approach or example that no event supports is
  marked as foresight. Run the event under each approach; if it shows nothing, say so.
- **Define loose words into slots.** Rewrite a definition that rests on a vague verb
  ("grows", "shows a choice") into slots, as the opening of "How to work" says. Do this
  also when it turns up inside a full rethink.
- **Settle the concept before the name.** Use the owner's placeholder name if given.
  Do not reuse a word the discussion already used in another sense.
- **Draw each approach on one shared canvas.** The owner tells approaches apart by
  their diagrams, not by their text. Each approach gets a diagram. The three use the
  same parties at the same places. The only thing that moves is where the concept lives.
  Section 8 is visual too. The rules are in `references/page-shape.md`, "The diagrams".
- **Separate fact from interpretation.** A test result is a fact. The choice of the rule
  or requirement that it falls under is interpretation. Interpretation belongs to
  whoever owns meaning.

## Output

Write every sentence in the voice of `references/voice.md`: read it and apply its "The
voice" and "Hard no" rules. Take the page structure from
`references/page-shape.md`. Keep project terms, CLI words and ids exactly as written in
the project.

The page is data first. Write its items, parties and approaches in a data file, as
`references/page-shape.md`, "The data file", says, under the project's plans or visuals
folder (for example `plans/visuals/<concept-slug>.json`). Take the id of each new item
from `python3 scripts/mint_ids.py <page>.json COUNT`. It prints COUNT new ids. Never
write an item id by hand. Then:

1. Run `python3 scripts/check_items.py <page>.json` from the skill folder. Fix each
   defect it names, by its code and path, until it exits 0.
2. Run `python3 scripts/draw_page.py <page>.json <page>.html`. It draws the whole page,
   the diagrams included, and draws nothing while the data has a defect.
3. Run `python3 scripts/check_page.py <page>.html` and fix what it reports in the data
   file, then draw again. Never edit the drawn HTML by hand: the next draw replaces it.

Open the drawn page when the runtime can open one. Otherwise write the same structure as
Markdown in the reply, with Mermaid diagrams per approach, as `references/page-shape.md`,
"The diagrams", says. When the exercise runs again on a smaller concept, make a new page.
Keep a page and its child pages as `references/living-page.md`, "A page and its child
pages", says. The parent waits on the child. The conclusion then goes back up. When the
top page is rewritten, read "The combined page" there.

When the owner asks to update a page, or decides items on it, read
`references/living-page.md` first. It holds how tags move, the sweep after each
decision, and the checks that keep the page whole. When the owner asks to grill one
section, also read `references/section-grill.md`.

## Done when

- The page holds every section of `references/page-shape.md` in order.
- Every "today" claim has a source the reader can check, and was checked this session.
- The three approaches differ in kind. Each shows the event run under it, in words and
  in a diagram on the shared canvas. Section 8 holds a visual comparison.
- Each approach has at least one state diagram, and one per subject, as step 6 says: its
  states, their parents and the moves between them. Each move has its name, its act and
  its when, taken from the page. A part that fits neither went to a child page, not into
  prose.
- `scripts/check_items.py` exits 0 on the data file, and the page is drawn from it.
- Every claim carries a source tag.
- Every sentence passes the "The voice" rules of `references/voice.md`: one main clause,
  and 25 words or fewer. `scripts/check_items.py` refuses an item whose text breaks the
  word limit.
- No item from the "Hard no" list of `references/voice.md` remains.
- After an update: the checks in `references/living-page.md` pass.
- When the page has a parent or a child page, each page above the one you changed
  either waits on it or was rewritten from it. So does the combined page, when there is
  one. The reply shows the top page and its child pages as `scripts/check_chain.py
  <folder>` prints them.
- The reply to the owner gives the page path, two or three lines per approach, the lean,
  and the open questions. It names what was not verified.

## Resources

- `references/page-shape.md`: the page sections, the approach table, and a short worked
  example. Read it before you write the page.
- `references/living-page.md`: how to update a page across a long design talk. Read it
  before you change a page that already exists.
- `references/section-grill.md`: how to grill the owner on one section of a living page,
  or walk a real event through it. It asks one question at a time, and records only the
  owner's words. Read it for a section grill or an event walk.
- `references/page-review.md`: how a second session reviews a page another session
  writes, round by round, and what it sends to the owner.
- `references/voice.md`: the voice every sentence of the page and every reply is written
  in. Read it before you write.
- `references/wants.md`: section 11, "The wants", of a top page whose child pages are
  settled: the want items, their parts, and their checks. Read it before you write the
  wants.
- The data file, its checker and its drawing take their ideas from ak-render (MIT). No
  code is copied from it, and no AgentKit tool is needed.
- `scripts/mint_ids.py <page>.json [COUNT]`: prints COUNT new item ids, 1 when COUNT is
  left out, and keeps the page fields `minted`, `old_ids` and `quotes_from`. It touches
  no item. Exit 1 when the page has no id or a bad count, 2 when the file cannot be read
  or written.
- `scripts/check_items.py <page>.json`: refuses a data file with exit 1 and names each
  defect by its code and path; the codes are listed in the script's header. Exit 2 when
  the file cannot be read.
- `scripts/draw_page.py <page>.json <page>.html`: draws the whole page from its data
  file, the state diagrams included. Exit 1 when the data has a defect, 2 when a file
  cannot be read or written.
- `scripts/check_chain.py <folder> [--want ID]`: reads every page file of the folder and
  prints each top page and its child pages, top page first, with the three lists of the
  wants. With `--want ID`, it prints only the read of that want, and marks each part
  that names no call.
  `references/wants.md` gives both reads, and the script's header gives each exit code.
  Read-only. Python 3 standard library only.
- `scripts/check_page.py <page>`: reports four kinds of finding, and exits 1 when it
  finds one:
  - headings out of order, and references to a missing section;
  - duplicate ids;
  - sentences over 25 words, where a quotation counts as one word;
  - sections 7 and 8 without the diagrams they need.

  Python 3 standard library only. It runs on macOS, Linux and Windows.
- Tests of every script: `python3 -m unittest discover -s scripts/tests`, from the skill
  folder.
