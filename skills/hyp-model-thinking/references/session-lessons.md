# Session lessons

The rules of this skill came from the design sessions of one system. In it, an
agent proposes rival changes, and checks decide whether each change does what
the owner asked. Several lessons came from one talk that started from an open
item: wrong test code can fail a good change before any review sees it.

Each lesson gives one event behind one rule: what was proposed or what
happened, what the owner said, and what it taught. Text in quotes is the
owner's own words; the rest is a summary.

## A check that gives one answer whatever the truth is teaches nothing

- **Event:** the owner's model was that every new version of a check runs on
  the version before the change and on a version with it. A real run did that.
  It kept one log of the check failing before the change and one log of it
  passing on the change.
- **Taught:** a check is evidence only after it has shown both answers. A check
  that passes on everything, or fails on everything, says nothing about the
  change.

## Use what exists to show both answers

- **Proposed:** each check needs a "hand-made case" as its known pass, beside
  the version before the change.
- **Owner asked:** "What does a hand-made case look like?", and how a test
  would run on it. It turned out to be a frozen output that only the scoring
  part reads. Such an output cannot exist for a test of code.
- **Taught:** the version before the change shows the fail, and the first real
  version with the change that passes shows the pass. A third thing invented to fill the slot is not
  evidence.

## The same check on the same bytes teaches nothing new

- **Proposed:** a new version of a test suite marks every case "not run".
- **Event:** a run's 10 tests passed on one commit. A reviewer then added 4.
  The proposal would have rerun the 10 on the same bytes.
- **Taught:** an unchanged case keeps its answer on the same input. Only new
  cases run.

## One case, one answer

- **Proposed:** a sampled check: "5 runs, passes when 4 pass".
- **Owner said:** "I don't like the '3 of 5' line of reasoning at all since the
  beginning of this project", because the owner learns nothing from a ratio.
- **Taught:** each case is one concrete scenario with one answer. A new case
  runs twice; two answers on the same input mark it unstable.

## No ranking between rivals

- **Proposed:** a rival is "unbeaten" unless another rival does better on every
  check.
- **Owner said:** "Thinking of it as 'unbeaten' introduces a scoring concept we
  have to prevent." A retry can be worse than the attempt before it, and a
  score that has nothing to do with the owner's request must not limit what the
  agent tries.
- **Taught:** read each claim against what the owner asked for, and nothing
  else.

## The size of the prior is a choice about knowledge, and what a discovery learns becomes the next prior

- **Proposed:** store each piece of work as one of two types, discovery or
  build.
- **Owner said:** the choice between a coarse start and a detailed one "is not
  a gap, it is a trade-off in what the owner knows. To discover, they give up
  what they think is right and set a very small prerequisite. This is inspired
  by Bayes."
- **Taught:** the size of the prior is a choice, not a stored type. A start that
  states much detail is a warning sign for a discovery: the owner already knows
  a lot. The second half of the rule, that a discovery's result becomes the
  next prior, has no event of its own. It follows from this one.

## A loop needs a stop that Bayes does not give

- **Event:** the system named its stops before the loop ran: wait for the
  owner, done, a budget, and no honest next step. The budget counted only the
  runs the system recorded. Tries that the agent did not record cost nothing,
  so the agent could always go around the budget, and it never stopped
  anything. The owner removed the budget.
- **Taught:** updating never ends by itself, so name the stops. A count is a
  stop only when every try goes through it.

## Evidence never creates the prior

- **Event:** a draft let a reviewer write new cases, which the owner then
  approved. The owner saw that the reviewer could invent a want with no sign
  that it served the request. Cases exist to explain what the owner asked for,
  "Not to achive the 'correct' in some evaluation that reviewer invented
  themselves."
- **Taught:** only the owner adds a want. An agent's idea of "correct" stays the
  agent's, also after the owner approves it.

## The judge must not share the reasoning it judges

- **Proposed:** the old version of the system judges the new version that
  replaces it.
- **Owner said:** no, because of "the leak of reasoning" from the old version
  into the new version's architecture, and "that's include the skill".
- **Event:** the owner then removed the old version's code, records and skills
  from the new build's workspace. The build starts from one clean handoff.
- **Taught:** a judge built from the same ideas as the work it judges passes
  what those ideas got wrong. Name what the judge and the work share before
  the judge runs.

## Find the hidden translation

- **Event:** after three drafts failed, the owner called the stored case itself
  the wrong abstraction. The owner said a short plain output is something they
  can judge: "test table, technically speaking". Then: "specification by
  example sounds like what I expected".
- **Taught:** the case joined the owner's want and an agent's translation of it
  in one row. Specification by example splits them: examples the owner reads,
  code that records outputs, and a fixed comparison that the system owns.

## Plain data must map to the model it checks

This lesson is behind "read and map to the rule it checks" in "Find the hidden
translation" in SKILL.md.

- **Event:** the first examples of a new build were plain text files of
  commands and their command-line output. An agent had asked the owner whether
  each check pins the want or only the wording.
- **Owner said:** "I cannot judge 'Does the check pin what I care about, or
  only the wording?'", because the output "is just cli output". So the owner
  "cannot know if the fresh session agent could understand the idea". The
  system's core idea is a "state machine based on the status of problem space
  and solution space", and the examples did "not reflect what state machine
  should be".
- **Taught:** plain data is not enough. The owner must be able to map each
  example to the state or rule it checks. Output that the owner can read but
  cannot map still hides the translation.

## The judge's output is a fact; what it means is the owner's

- **Proposed:** a reviewer checks that the test code reads each case "the way
  its words say".
- **Owner said:** the proposal "sounds wrong, but I don't know why". Then:
  "(1) it's agent problem but (2) it's my problem. since I don't think I have
  bandwith to judge the code."
- **Taught:** words allow many readings, so such a check is only another
  agent's reading. No agent decides what the judge's output means, and the
  owner judges no code.

## One slot, one concept

- **Proposed:** keep the reviewer's cases in the same table as the owner's
  statements of what they want.
- **Owner said:** one stored case served both as a want and as the place where
  review lives, and "this is a problem about the concept".
- **Taught:** the owner's want and an agent's attack in one table mix the prior
  with the evidence.

## The owner decides better from consequences

- **Event:** in an earlier round of up-front questions, the owner approved every
  agent recommendation over two rounds and five read-backs.
- **Owner said:** too much fine detail before the start makes "the human become
  the bottleneck again, which defeat the purpose of agentic coding in the first
  place". And: "if I have to make too much decision first hand, my decision as
  an owner would be low quality".
- **Taught:** keep the up-front prior to key examples. Add detail when a real
  output shows a gap, as a choice between concrete outputs.

## A slot that only fills with an invented object is a break

This lesson is behind the rule under "The five slots" in SKILL.md.

- **Proposed:** key each review to the part it read, valid while those bytes
  stay the same.
- **Owner said:** "your suggestion is just ad-hoc on top of the handoff, not
  think in how it's fit in architecture".
- **Taught:** find where each slot lives on the system's map before choosing a
  mechanism. The proposal put stored review state on the one part of the
  system that stores no state.

## An example with no observable outcome is unfinished

This lesson is behind the rule of the same name in
`specification-by-example.md`.

- **Proposed:** the owner labels real outputs when a want has no plain expected
  output.
- **Owner asked:** "Why you suggest B as fallback to A?"
- **Taught:** outputs that resist a fixed rule vary on every run, so labels
  rarely match and every run returns to the owner. Sharpen the words instead.

## Model lessons

These lessons are behind "Map first" and "Signs that a design left the model" in
SKILL.md. They came from the rehearsals that moved an actor's program into the app.

### A list of outside tools means the concept is outside the model

- **Event:** a want said that a reading of a reply must not drop its rows. Its
  rehearsal gave the owner a choice: which tools of the platform may stand between
  the app and the reader.
- **Owner said:** the app should not control which tool passes through it, because
  examples must work across apps; the foundation must not list every tool.
- **Taught:** a reading is a list of calls of the app, with nothing between. The app
  already put each changing value in place. The hand-made filter was a weaker copy.

### A rule of the app settles the reach of a word

- **Event:** the same rehearsal asked which names in a sentence count as calls. The
  agent read it one way, and a variant read it another way.
- **Taught:** the app already defines a call as a command that it offers. An agent's
  reading decides no reach. A rule of the app, or the owner, does.

### Each part of an example maps onto a kind

- **Owner asked:** if the reading is calls, is the set-up not calls too, and must
  each part of an example map onto the model?
- **Taught:** the words are text given in a call; the inputs are the world; a set-up
  and a reading are calls; a check is a rule on a reply; the judge's output is a reply. A
  set-up that fits none is a call that the app lacks.

### A landed change leaves the prose that the app does not state

- **Event:** a change put a whole rehearsal into one read of the app. It removed no
  sentence of the instruction.
- **Taught:** the builder was right: a sentence is needless only when the app states
  it. The read lacked some cases, so their prose stayed. Name each missing call as
  a want before you expect the prose to go.

### More prose is the cost of a missing call

- **Event:** each fault of a rehearsal added a rule to the instruction, and it grew.
- **Taught:** work that must give two actors the same result is a call of the app.
  A rule added after each fault shows a guard or a call that the app lacks.

### Check every case of a rule at once

- **Event:** the owner found three readings that dropped rows, one per round.
- **Taught:** the machine judges all at once. So does the agent: apply a rule to
  every case before the owner sees one.

### Grow the evidence toward the words

- **Event:** twice, a want named more than the trial did. The agent had to pick:
  narrow the words, or grow the trial.
- **Taught:** each thing that the words name gets a check that fails where it is
  missing. Never narrow the words alone. A word that no check can reach is a split.

### Keep the app's sense of a word

- **Event:** a page used a word of the app for another thing.
- **Taught:** a word that the app states keeps its sense; the page took another word.

### The lens holds the model, not its representation

- **Owner said:** the skill may drop the name of Bayes, but the foundation is the
  same; it reflects the model in philosophy, not by one representation of it.
- **Taught:** the lens names kinds and principles only. A command, a rule id or a
  word of one implementation ties it to that implementation.

## Consulting lessons

These lessons are behind "Consult the owner" in SKILL.md and the rejections in
`consult-shape.md`. They came from one design question asked three times: which
part of a system is its origin, the record of what happened or the rules that
compute from it. Two answers were rejected; the third became the model.

### Restate the problem with no mechanism

- **Proposed:** an answer whose "problem with no mechanism" named the parts and
  types of the current design, then filled the gap it found with a new place
  for values and a new meaning for a word the owner had chosen.
- **Owner did:** rejected it, and stated the core problem in plain words:
  should the record or the rules come first?
- **Taught:** a problem stated in the design's own terms already assumes its
  answer. State what must be true and why each obvious answer fails, with no
  part of the design in it.

### Take the owner's frame first

- **Proposed:** an answer said a call must "see" something before it can
  produce a record entry.
- **Owner said:** in functional terms, the call is the function, and what is
  recorded is what happens at its input and output.
- **Taught:** the accepted answer began "under your frame" and tested it. An
  agent's own frame, kept after the owner states one, makes the owner argue
  the frame instead of deciding the question.

### Weigh each tension at full strength

- **Event:** the owner added a second tension after the question went out: a
  raw store of "everything" cannot exist before the system that produces it.
- **Taught:** the accepted answer weighed it as strongly as the first, said
  plainly that it holds, and in which sense. It also tested the relayed reading
  of it and corrected one step ("circular" was a loop whose two arrows touch
  different parts).

### Dissolve before you choose

- **Event:** "which is the origin, A or B?" had no answer as asked.
- **Taught:** one word held two jobs: the part that decides what can be
  recorded, and the part that computes from the record. Split, each question
  had a plain answer. The owner's own phrase had come to hold two
  senses, so the answer advised to stop using it instead of defending one.

### Ground in decisions and fetched work, not in the current design

- **Owner asked:** whether a rejected answer's sources were "cited from
  memory?"
- **Taught:** the accepted answer fetched its sources, quoted them, named the
  two it cited from memory and the one that did not load, and rested nothing
  on those. It cited each owner decision by id.

### Prefer an answer the owner already gave

- **Event:** three rival rules competed for the same question.
- **Taught:** the accepted answer found that one owner decision already
  answered it, and that the other two were the same rule seen from
  the reader's side and from the computing side. No new concept was needed.

### Borrow no label that collides with a system word

- **Event:** an answer named itself with an outside label that shared a word
  with a concept of the system. The owner asked how the two were related.
- **Taught:** a borrowed label that reuses a system word is a hidden link the
  owner must untangle before reading the answer.

### Account for every decision the answer touches

- **Proposed:** a recommendation whose cost was "one decided item reverses",
  stated as a cost and not asked.
- **Taught:** the accepted answer listed what it confirms, sharpens and
  reverses, said it reverses no decided item, turned a sharpening of the
  owner's chosen words into a question, and named a reversed choice as a
  builder's pick, never the owner's.

### Turn the rule into checks with two halves

- **Taught:** the accepted answer stated its rule as "nothing lost" and
  "nothing leaks", and gave each half a check that a run could make, with the
  variant that would fail it. A rule with no check is prose that nothing runs.
