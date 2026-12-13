# Living page

A rethink page often becomes the record of a long design talk. The owner decides item
after item. At every moment, the page must say what is decided and what is proposed.
Each rule below guards against a defect of such a page.

## Where the page lives

- Edit the page's data file in place, under the project's plans or visuals folder, and
  draw the page again from it. The data file in the project is the only source. A copy
  kept in a temporary folder is lost with the session.
- Before each edit, copy the data file to a backup named for the change. A wrong edit is
  then one copy away from undone. The backups are the page's history.
- Make each edit a replacement that must match exactly once, and stop when it does not.
  A pattern that matches zero or two places means the page is not what you think it is.

## Tags change only with the owner's words

- **A yes leaves Proposed as it is.** When the owner accepts a Proposed item, add a Fact
  item that quotes the yes and names each item it accepts. "Agree all" accepts what the
  reply in front of it listed, nothing more.
- **A Proposed item stays Proposed.** When the owner gives its content in their own
  words in this conversation, add an Owner said item that holds only that quote. The
  Proposed item keeps its tag as your reading of the quote. Its source names the Owner
  said item.
- **Open → decided** only by the owner's answer to that question. The answer is an
  Owner said item that holds only the owner's quoted words. When a decision on another
  item seems to imply an answer, keep the question Open and show the implication as
  Proposed, beside it.
- **The page keeps its id.** A rewrite of the page, of any size, keeps the page id, so
  every item id that starts with it stays valid. A new concept gets a new page with a
  new id.
- **A replaced item keeps its id.** The owner can replace an item, a proposal or the
  owner's own words. Then write the new words and the date of the owner's answer into
  that item. The item keeps its id and shows only its new words and date. Add no "replaced"
  marker, no "later" tag and no field for the old words: the backups hold them. An Owner
  said item then holds only the owner's new words.
- Quote the owner exactly inside curly quotes (“…”). A paraphrase is not a quote. An
  Owner said item holds its quotations and no word of yours, as SKILL.md, "Tag every
  claim's source", says.
- An item the owner left for later stays tagged "Open", not dropped.

## After each decision, sweep the page

A decision removes a word, a rule or a step. Every other place that still uses it now
contradicts the decision.

- After a decision that removes or renames something, scan the whole page for it: the
  word, its synonyms, and rules that depend on it. For a long page, give the scan to a
  subagent. Give it the page as plain text, the list of what was removed, and the
  instruction to quote each hit with its section.
- When the page defines actors and their acts, the scan also checks both directions.
  Every action an actor takes maps to a defined act. Every state comes from an act. A
  sentence saying the owner does something they have no act for is a defect.
- Fix what needs no decision. Bring the rest to the owner as questions.
- A decision can add or change a step, a rule or a table cell of an approach. After it,
  check the new text against the project's principles and section 5 of the page. Fix a
  step that breaks one, or bring it to the owner.
- When a review of the page arrives, sort each gap the same way. Apply a gap that
  needs no owner decision as "Proposed", with the review as its source. Ask the owner
  about a gap that changes an owner decision or needs a choice.

## One home per rule

- State each rule in one section, and link it from the others. When a rule moves into a
  new section, delete it from the old one in the same edit.
- When two sections disagree, the owner has one rule in mind: ask which, then fix both.

## Keep the page whole

After each set of edits, run the three steps of "Output" in SKILL.md again: check the
data, draw the page, check the page. `check_page.py` checks four things that went wrong
by hand:

- Section numbers run in order, and no "section N" reference points at a missing section.
  It cannot tell whether a reference points at the *right* section; read the ones near
  what moved.
- Every id in the page is unique, figure ids and arrow markers included. A copied figure
  keeps its ids, and the second one then breaks the first.
- Every descriptive sentence has 25 words or fewer. A long table cell or a quote may be a
  false hit; split it, or leave a quote as the owner said it.
- Section 7 holds a diagram per approach, and section 8 holds the visual comparison. A page
  written before that rule fails here: add the diagrams on its next update.

A data file written before the state diagram fails `check_items.py` with
`states-missing`. Add a state diagram to each approach on its next update. A section 7
diagram that draws the same states as nodes then repeats the state diagram: remove it.

Then look at each new or changed figure rendered, or say in the reply that you did not.

## A page and its child pages

A rethink often finds a fact that its own concept cannot settle. The talk then goes one
page deeper, to a child page, sometimes several times. A child page can have child pages
of its own. When the deepest page settles, its conclusion goes back up one page at a
time. The top page is the page with no parent.

### Going down

- Go down when the owner asks to rethink one fact of the page. Also go down when you
  cannot back a claim from the code, the spec or the model: that gap is the next event.
  Also go down when a part of an approach fits no state or move, as step 6 of SKILL.md
  says. That part is the child page's concept.
- The fact gets a new page with a new id. Its section 1 names the parent page and the
  parent item as its event, in that item's `source`.
- Only that item links the child to its parent. A section 1 item that only quotes the
  owner's words from another page is no link.
- On the parent, the item that raised the fact stays Open, and its source names the new
  page. While the child is open, change the parent only when the owner asks. What the
  child decides waits for the way back up.
- A Fact of a waiting page that you find wrong needs no decision. Back up the page, fix
  the Fact, and say so in the reply. Do not change an Owner said item.

### Show the pages in each reply

- When a page has a parent or a child page, end each reply with the top page and its
  child pages, top page first. Take them from `scripts/check_chain.py`, not from memory.
  Give each page, its concept and what it waits on, and mark the page you work on now.

### Coming back up

- Go back up when the owner asks, or when the deepest page has no open question left.
  Rewrite one page at a time, nearest parent first, up to the top page.
- A child can have more than one parent. Carry it up into each parent in turn, and list
  the parents in the reply.
- A page that is not a parent can hold a fact that the child changed. Sweep it as "After
  each decision, sweep the page" says, and name it in the reply.
- Each Owner said item of the child enters the parent as a requirement, unless the
  parent already holds that decision. It keeps the tag and the exact quote. Its source
  is the child item. The item that records the child's chosen approach is one of them.
- A carried Owner said item holds the child's words and no more. Write its check as a
  separate Proposed item, with an id from `scripts/mint_ids.py`. Its source names the
  carried item it checks.
- Each Proposed item of the child enters the parent as Proposed when it belongs to the
  chosen approach or answers an item of the parent. Its source is the child item. Put it in
  the section it had, or in section 9 when a check of that section refuses it.
- A break, a Fact and a question that is still Open stay on the child page. So does an
  item of an approach that the owner set aside. A question the owner answered is an
  Owner said item. It enters the parent.
- Give the count of each tag that stayed, in one item of section 4 and in the reply.
- After each carry, run `scripts/check_chain.py`. Fix each carried item of that carry
  that differs from its child item.
- A child that is already carried can gain a decision later. When it holds no Open item,
  carry each new Owner said item up in the same step, into each parent. While it holds
  one, the carry waits for the owner's answer. `scripts/check_chain.py` lists each such
  item under "not carried" until it is carried.
- A combined page joins the top page and its child pages. Each carry that reaches the
  top page reaches the combined page too. Its script can hold lists that you wrote by
  hand. A new run does not change them. So rewrite each of its sections that the carry
  changes: what was chosen, the wants, the decisions under no want, and what is left
  open. Its count of decisions under no want then equals the count that
  `scripts/check_chain.py` lists.
- A carried item gets a new id from `scripts/mint_ids.py`, and a `carried_from` field
  with the child item id. `scripts/check_chain.py` reads the carry from that field.
- A source that points at a parent or a child page names the item id, never the
  page's file. The pages are local files. A reader of another record sees only the ids.
- Test each approach of the parent against those requirements again. Remove or rebuild
  an approach that breaks one, and say which in the reply. The page keeps its id.
- The parent's Open item that raised the child stays Open. Show beside it, as Proposed,
  the answer you read from the child for that question, and ask the owner.
- Check again each "today" fact of the parent that the child's work touched. Then sweep
  the parent, as "After each decision, sweep the page" says.
- The way back up is done when the top page is rewritten and its open questions are in
  front of the owner. The top page is the one with the real event. Write the combined
  page when the next section asks for one.

### The combined page

Write it when the owner asks for one report of a page and its child pages, or when two
or more of these pages hold a chosen approach. It is a read for the owner. It is not a
source: the data files of these pages are. Each carry still reaches it, as "Coming back
up" says. Write it as one file beside the data files, in HTML or Markdown, in this
order. It has no data file. The page checks do not run on it.

1. The one problem behind the pages, in three points or fewer.
2. What was chosen: one block for each page, with the page, the approach, and only its
   Owner said items.
3. Each open finding that the events name, sorted against the chosen approaches. The
   kinds are: answered, likely and not verified, needs a new rule or a new line of
   output, or outside. Give the count of each kind.
4. The wants that the choices make. A want is the unit of work that one Goal rehearsal
   takes. hyp's own word "build" names the bytes of one folder or commit. So the pages
   never call a want a build.
   - Before you write this page, write each want and its parts as items of section 11
     of the top page's data file. `references/wants.md` gives their form. Each item is
     Proposed, and the owner's yes goes in a Fact item.
   - `needs` holds the order of the wants. The order is Proposed, and the owner's
     ruling goes in a Fact item.
   - This page shows the want items and their parts by id. It holds no want of its own.
   - Run `scripts/check_chain.py`. It lists the Owner said items that are "not under a
     want". Name each of them in the `rests_on` of a part. Or show it to the owner on
     this page as left out.
5. The order of the wants, as a section of its own. The owner reads it to see what
   lands next, and why.
   - List each want in the order it lands. Give the wants its `needs` names, and the
     reason for each need: what the later want reads or builds on.
   - Give the Goal name of each want that is added or landed, and its state.
   - Name each pair of wants that this page orders, but that no `needs` orders. Ask
     the owner whether a need joins them. Until the owner rules, a later round can take
     them in either order.
6. What was not verified.
7. What is left open, and who set it aside.

Record that an approach is chosen only in the owner's words, as an Owner said item of
that page. When the owner's answers imply an approach, show the page and the approach
you read from them, and ask.

## The reply after an update

Say what changed on the page and which tags moved, in a few lines. End with the open
questions that block the next item.
