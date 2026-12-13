# Page shape

Write the sections in this order. Each one feeds the next.

| # | Section | Holds |
|---|---|---|
| 0 | Banner | "Proposal, not decided", and the key to the source tags. |
| 1 | The event | What happened, with ids, in three to six sentences. The owner's concern in their words. A diagram of the event when its shape matters, such as a commit graph of each branch shape that the system treats otherwise. Then the impact: who meets the problem on the normal path, with the findings that show it, drawn under "Who meets it". |
| 2 | What it is for | What the concept is for, and each project word the page uses, such as H0 or the own change, introduced before the breaks use it. Each item is a Fact with a source the reader can check. |
| 3 | Where it breaks | A table: break, evidence. Three to six rows. |
| 4 | What gets cleared | The current rules built on the concept, struck through, each with its source. Then the rules that stay as given. |
| 5 | What any answer must keep | Four to six checkable requirements, each in a short card or row. |
| 6 | A worked case | One case the approaches can all run. Use the real event; if the event cannot show the concept, add one example tagged "Hypothetical" and say the event shows nothing. |
| 7 | Three approaches | One block each, with the approach table below and a diagram on the shared canvas (see "The diagrams"). |
| 8 | Side by side | The three diagrams in one row, small, and the state diagrams small, one row per subject. Then one table with approaches as columns. Mark each row of the event as caught or missed. |
| 9 | The lean | Tagged "a view, not a decision", with the condition under which it stops being right. |
| 10 | Open questions | One to three, each one the owner can answer. |
| 11 | The wants | Only on a top page, and only after it and its child pages are settled. Each want and each of its parts, as `references/wants.md` says. |

## When a section is full

A section is full when it holds the most items that the table gives it. Then the owner's
next word goes on a new page of its concept, with its own wants. That page is a top page:
no item of its section 1 names the full page in its source. From then on, the full page
takes only links and Goal names. A link is an item whose source names the new page.

## The data file

The page is drawn from one JSON file by `scripts/draw_page.py`, so the page and its data
never disagree. `scripts/check_items.py` checks the file first. The file holds one
object with these fields, and no others:

| Field | Holds |
|---|---|
| `id` | The page id, such as `finding-key`. An item id is the page id, a dash and a label. The label of a new item is a number that `scripts/mint_ids.py` gives out, such as `finding-key-41`. The label has no meaning. What an item is lives in its tag, its section and its fields. An id of the old form has letters in its label, such as `finding-key-K3`. It stays as it is, because records outside the page cite it. The page id stays the same when the page is rewritten, so an item id names the same item in every version of the page. |
| `minted`, `old_ids`, `quotes_from` | Only `scripts/mint_ids.py` writes them. `minted` is the highest number it gave out on the page. It never gives out a number twice. `old_ids` is the count of item ids of the old form when it first ran on the page. `scripts/check_items.py` refuses a label above `minted`, and more ids of the old form than `old_ids` (`id-unminted`). `quotes_from` is `minted` + 1 at the first run on a page that lacks it. `scripts/check_items.py` judges each Owner said item from that number on, as the rules below say. |
| `title` | Optional. The page title. |
| `concept` | Optional. The concept's name, as the diagrams label it. |
| `items` | Every claim of the page, in reading order. |
| `parties` | The parties of the shared canvas, each `{"id", "label"}`, declared once. |
| `approaches` | The three approaches, each with where the concept sits, its steps and its state diagrams. |
| `diagrams` | Optional. Diagrams of the event that are not the shared canvas, such as a commit graph. |

An item is `{"id", "tag", "date", "text", "section", "source", "findings", "want",
"rests_on", "needs", "carried_from"}`. The tag is one of `Owner said`, `Proposed`, `Open`,
`Fact` or `Hypothetical`. The date is the day its words were written. The section is the
number of the section it sits in, 1 to 11. An item with no section is drawn under "Other
items". `source` is optional. It says where the reader checks the item, such as a path
with its line, a commit or a finding id. The page shows it after the text. `findings` is
optional: the ids of the findings the item rests on. Only section 11 holds `want`,
`rests_on` and `needs`. `carried_from` is optional: the child item id that a carried
item holds.

Five rules `scripts/check_items.py` checks:

- **The page opens with a picture of the problem.** The data holds at least one diagram
  of section 0. The page draws it in a block above "1. The event". A page with none is
  refused (`picture-missing`); a diagram of section 1 does not stand in for it. When the
  problem is numbers against a limit, draw bars (below), not a graph.
- **Section 1 is short.** It holds at most six items besides the one impact item
  (`event-too-long`).
- **Section 1 names who meets the problem.** When section 1 holds items, one of them is
  the impact item. It names the `findings` that show who meets the problem on the normal
  path. The page draws it under "Who meets it". A section 1 with items and no impact item
  is refused (`impact-missing`).
- **Section 2 holds only facts.** Each item of section 2 is tagged `Fact` and has a
  `source` (`purpose-not-fact`, `source-missing`).
- **An Owner said item holds only the owner's words.** Its text is one quotation in
  curly quotes (“…”) or more, with only spaces or punctuation between them. Your
  reading of the words is a separate Proposed item, as SKILL.md, "Tag every claim's
  source", says. The check judges each Owner said item whose number is `quotes_from`
  or more (`owner-said-not-quote`). It judges no id of the old form and no carried
  item. So an item written before `quotes_from` stays as it was written.

A diagram is `{"id", "section", "caption", "nodes", "edges"}`, with `section` 0 to 10.
Each node is `{"id", "label"}`. Each edge `{"from", "to"}` names two nodes of the same
diagram. The page draws it in its section, left to right. Each node sits one column right
of the nodes its edges come from. An edge that skips a column arcs above the boxes. Use
one diagram per shape the event can take. Give each a caption that names what the system does with it,
so the owner sees why the two shapes differ.

A diagram of numbers is `{"id", "section", "caption", "bars", "limit"}` in place of nodes
and edges. Each bar is `{"label", "value"}` and `limit` is `{"label", "value"}`. The page
draws each bar to scale with its number, marks "over" on each bar above the limit, and draws
the limit as a line. A bar or a limit with no number is refused (`bar-number-missing`).

An approach is `{"name", "concept_at", "steps", "caption", "table", "state_diagram"}`.
`concept_at` is the id of the party where the concept lives. `steps` are the numbered steps
of the event. A step is a text, or `{"text", "from", "to", "mark"}`. In it, `from` and `to`
are party ids, and `mark` is `caught` or `missed`. Such a step is drawn as a numbered arrow.
`caption` and `table` are optional: `table` maps each row of the approach table to its text.
A state diagram is required: one in `state_diagram`, or a list of them in `state_diagrams`
in its place. The next section gives their form. An approach gives no positions and no
colors. The script draws each diagram on the one canvas, so only the concept moves.

### The state diagram

`state_diagram` holds the approach's states and moves, as step 6 of SKILL.md says. It
is `{"subject", "caption", "states", "moves"}`; `subject` and `caption` are optional.

- A state is `{"name", "condition", "events", "parent"}`. `condition` is the one
  condition the state names. `events` lists the recorded events it is derived from.
  `parent` is optional: it names the state whose condition this state shares.
- A move is `{"name", "act", "from", "to", "when"}`, and `from` and `to` name declared
  states. `name` is the move's own name, shown on its arrow and in its row. `act` is the
  act that takes the move, for example the command `withdraw`. For a subject outside the
  commands, it is a short phrase from the page, for example "a copy of another store".
  `when` is one short plain sentence: when the act takes this edge. Take it from the
  page's items, steps and captions. When the page leaves it open, write that, for
  example "the page leaves this open (Q4)". A move with the same `from` and `to` keeps
  the state. A move from a parent is a move from each of its children.
- **One act can have several moves.** The stored facts choose which one happens. For
  example, the act `withdraw` has two moves. `withdraw-meets` goes from no candidate to
  has a candidate when "you withdraw an example, and a build then meets every example
  left". `withdraw-keeps` keeps the state in every other case. So a move of such an act
  never takes the act's own name, because a reader would take the move for the act.
  An act with one move, for example `land`, may give that move the act's name.

A rethink often needs the states of more than one subject, such as a Goal, one event
and a link. One diagram draws one subject: two subjects in one diagram join independent
conditions. So an approach that needs two subjects holds `state_diagrams` in place of
`state_diagram`: a list with one diagram per subject. Each diagram of the list names
its subject in `subject`, in a few words such as "one event" or "a land D". Use the
same words for one subject in every approach: section 8 matches diagrams by them. When
one diagram of the page names a subject, each diagram of the page names one.

```json
"state_diagrams": [
  {"subject": "one event",
   "states": [{"name": "absent", "condition": "The store holds no file of the event.",
               "events": ["the event's file"]},
              {"name": "in the set", "condition": "The store holds the event.",
               "events": ["the event's file"]}],
   "moves": [{"name": "an act writes it", "act": "any act", "from": "absent",
              "to": "in the set", "when": "an act writes the event's file into the store"}]},
  {"subject": "a land D", "caption": "Only later events move D.",
   "states": [{"name": "unanswered", "condition": "No act names D in its tail.",
               "events": ["the tails of acts"]},
              {"name": "answered", "condition": "An act names D in its tail.",
               "events": ["the tails of acts"]}],
   "moves": [{"name": "name D", "act": "your add, place, land or close",
              "from": "unanswered", "to": "answered", "when": "your act names D"}]}]
```

The page draws each diagram under the approach's canvas in section 7, in the order of
the list, each followed by its two tables. A diagram with a subject names it in its
caption. Section 8 draws the diagrams small, one row per subject, so a row compares
diagrams of one subject only. An approach with no diagram of that subject is left out of
its row. A subject that only one approach draws gets no row, because the row would
compare nothing. Section 8 then prints one line instead, with the approach's name in
quotes: "Only approach “3” draws the states of a land D; see section 7." When no diagram
names a subject, section 8 draws all of them in one row. A parent is a frame around its
children, drawn once, with its name at the bottom. A move from a parent leaves its
frame. Each arrow carries the name of its move; moves with the same `from` and `to`
share one arrow. A table of each state's condition and events follows the diagram. Under
it, a table of the moves gives each move its row, in data order: Act, Move, From, To and
When. A note under the moves table explains two kinds of move, when the diagram holds
them. A move from a parent is a move from each state inside it. A move with the same
From and To keeps the state it starts in. The data gives no positions: the script places
each box, arrow and label, and no label touches a box, a line or another label.

`scripts/check_items.py` runs each check below on every diagram of a list, and refuses:

- an approach with no state diagram (`states-missing`), or with both `state_diagram`
  and `state_diagrams` (`shape`);
- a diagram of a list with no subject, or a diagram with no subject when another
  diagram of the page names one (`subject-missing`); a subject that one approach draws
  twice (`id-duplicate`);
- a state with no condition, or with no event it is derived from (`condition-missing`,
  `events-missing`);
- a parent that is not declared, a loop of parents, or a parent of one state
  (`parent-unknown`, `parent-cycle`, `parent-one-child`);
- a move with no name, no act, or a `from` or `to` that is not declared (`id-missing`,
  `act-missing`, `state-unknown`); two moves of one diagram with one name (`id-duplicate`);
- a move with no `when`, or an empty one (`when-missing`);
- a move named after its act when the act has two or more moves (`move-names-act`);
- a state with the name of an act or a move, which names its own act (`state-names-act`);
- a move drawn more than once: a child that repeats a move of its parent, or a move
  that every child of a parent makes, which is the parent's move (`move-repeated`);
- more than one state that no move enters from outside it; only the start state has no
  move in (`state-unreached`).

The checker cannot tell whether a state names one condition, or whether its events are
recorded ones. Read each condition: a state that joins two independent conditions is
two states.

```json
{"id": "demo", "minted": 3, "old_ids": 0, "quotes_from": 1, "concept": "the run",
 "items": [{"id": "demo-1", "tag": "Owner said", "date": "2026-12-01",
            "text": "“Keep the words of the owner.”", "section": 1},
           {"id": "demo-2", "tag": "Fact", "date": "2026-12-01", "section": 1, "source": "F-1",
            "text": "The owner meets the refusal at the first land.", "findings": ["F-1"]},
           {"id": "demo-3", "tag": "Fact", "date": "2026-12-01", "section": 2,
            "text": "A candidate is a build that meets every example.", "source": "docs/glossary.md"}],
 "diagrams": [{"id": "problem", "section": 0, "caption": "The land is refused",
               "nodes": [{"id": "land", "label": "land"}, {"id": "refused", "label": "refused"}],
               "edges": [{"from": "land", "to": "refused"}]},
              {"id": "event", "section": 1, "caption": "Refused: a land with no run",
               "nodes": [{"id": "add", "label": "add"}, {"id": "land", "label": "land"}],
               "edges": [{"from": "add", "to": "land"}]}],
 "parties": [{"id": "owner", "label": "Owner"}, {"id": "tool", "label": "Tool"}],
 "approaches": [{"name": "A", "concept_at": "tool",
                 "steps": [{"text": "The owner lands the build.", "from": "owner",
                            "to": "tool", "mark": "caught"}],
                 "state_diagram": {
                   "states": [
                     {"name": "absent", "condition": "No add for the Goal.", "events": ["add"]},
                     {"name": "open", "condition": "An add, and no land or close.",
                      "events": ["add", "land", "close"]},
                     {"name": "unmet", "parent": "open", "condition": "No build meets every example.",
                      "events": ["place", "result"]},
                     {"name": "met", "parent": "open", "condition": "A build meets every example.",
                      "events": ["place", "result"]},
                     {"name": "landed", "condition": "A land event.", "events": ["land"]}],
                   "moves": [{"name": "add", "act": "add", "from": "absent", "to": "unmet",
                              "when": "the owner adds a Goal whose examples pass Kind"},
                             {"name": "place", "act": "place", "from": "open", "to": "unmet",
                              "when": "the owner places new examples that pass Kind"},
                             {"name": "run-meets", "act": "run", "from": "unmet", "to": "met",
                              "when": "a run meets each check of every example on a build"},
                             {"name": "run-fails", "act": "run", "from": "open", "to": "open",
                              "when": "a run fails a check on a build"},
                             {"name": "land", "act": "land", "from": "met", "to": "landed",
                              "when": "the owner lands a build that meets every example"}]}}]}
```

## The approach table

Give each approach these rows. Leave none empty; write "nothing" when nothing applies.

| Row | Says |
|---|---|
| What it is | The concept in one sentence, as this approach shapes it. |
| Stores | What the system records that it does not record today. |
| Derives | What the system calculates from what it stores. |
| Who writes | Which party writes each stored thing (owner, runner, reviewer, tool). |
| Owner cost | What the owner does per run or per use. |
| Under the event | What the real event would have produced. |
| Strength | The one thing this approach does best. |
| Risk | What breaks, or what drifts back toward the old concept. |

## The diagrams

The owner tells the options apart by eye before reading the tables. So the three diagrams
are one picture with one part moved, not three pictures.

- **One canvas.** Draw the same parties and stores (for example owner, agents, the tool,
  the repository) in all three, at the same places, with the same colors. A party an
  approach does not use stays on the canvas, muted.
- **The concept is the one thing that moves.** Draw it as the only highlighted shape, at
  the place where this approach puts it.
- **The event runs on it.** Draw the real event as numbered arrows. Mark where the
  approach catches it (✓) or misses it (✗), at the point where that happens.
- **One caption.** A sentence under each diagram: "Here, <concept> lives in <place>."
- **Section 8 repeats them small.** The three diagrams sit in one row above the table, so
  the owner compares them in one look. The state diagrams sit in the rows below it, one
  row per subject, so no row compares two subjects. The table marks each event row
  caught or missed.
- **Mechanics.** `scripts/draw_page.py` draws each diagram as inline SVG on the page's
  theme tokens, from the parties, steps and state diagrams of the data file. In
  Markdown, use a Mermaid flowchart per approach, with the same node ids in all three.
  Use a Mermaid `stateDiagram-v2` per state diagram, with a composite state for each
  parent. Follow it with its tables of states and moves.
- **Look at it rendered.** No label, mark or arrow may cross a shape or another label. A
  highlighted concept drawn on top of an existing box hides that box's name. Render the
  page when a browser is available and fix overlaps; otherwise say you did not look.

A diagram that only restates the approach table, such as one box per row, does not count.

## Three approaches that differ in kind

Pick three different answers to "what is this concept, and where does it live?". Patterns
that worked:

- **A node, an edge pattern, a part of an existing thing.** The concept is stored as its
  own item; or it is never stored and is calculated from links between items; or it
  merges into an item that already exists.
- **Meaning held in cases, in words, or in a track record.** Concrete examples the owner
  placed; definitions the owner wrote; or the owner's rulings, against which an agent
  earns trust.
- **Centred on the question, on the candidates, or on the requirement.** The structure
  hangs from where the choice was found, from the things being chosen between, or from
  the rule that decides.

Three variants of one answer (three field names, three triggers) do not count.

## Worked example, compressed

Concept: the run, the act that moves a Goal from unmet to met. Event: a draft drew
"open selected" as a state that waits for the owner, and the owner asked "what act will
change something from unmet".

- Breaks: "open selected" names a choice, but no act selects and no event holds one;
  two acts move a Goal to a candidate; a refused land loses the states of the checks that it read; the
  stored failures are a sample that the runner chose.
- Cleared: the states open selected and open two candidates; the moves that count
  candidates; a land from any open state.
- Kept as given: only the owner adds, places, lands and closes; a try writes nothing.
- Must keep: a move takes one act from one state to another, and a refusal is no move;
  each state is calculated from recorded events only; a land names one build.
- Approaches: A, the run stores the state of every check; B, the run admits a candidate, and a
  failing run is no move; C, the land is the run, so open has no children.
- State diagram of A: absent; open, the parent of unmet and met; landed; closed. Its
  moves, each with its act; run has two moves, so neither of them takes the name run:
  - Act add, move add: absent to unmet, when the owner adds a Goal.
  - Act place, move place: open to unmet, when the owner places new examples.
  - Act run, move run-meets: unmet to met, when the run's build then meets every example.
  - Act run, move run-fails: open to open, when the run's build fails an example.
  - Act land, move land: met to landed, when the owner lands a build that meets every example.
  - Act close, move close: open to closed, when the owner closes the Goal.
- Lean: B. It stops being right when an example fails and then passes on one build:
  that build becomes a candidate on luck.
