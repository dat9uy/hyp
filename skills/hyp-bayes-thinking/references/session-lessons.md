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
  the baseline and on the candidate. A real run did that. It kept one log of
  the check failing on the baseline and one log of it passing on the change.
- **Taught:** a check is evidence only after it has shown both answers. A check
  that passes on everything, or fails on everything, says nothing about the
  candidate.

## Use what exists to show both answers

- **Proposed:** each check needs a "hand-made case" as its known pass, beside
  the baseline.
- **Owner asked:** "What does a hand-made case look like?", and how a test
  would run on it. It turned out to be a frozen output that only the scoring
  part reads. Such an output cannot exist for a test of code.
- **Taught:** the baseline shows the fail and the first real candidate that
  passes shows the pass. A third thing invented to fill the slot is not
  evidence.

## The same check on the same bytes teaches nothing new

- **Proposed:** a new version of a test suite marks every case "not run".
- **Event:** a run's 10 tests passed on one commit. A reviewer then added 4.
  The proposal would have rerun the 10 on the same bytes.
- **Taught:** an unchanged case keeps its verdict on the same input. Only new
  cases run.

## One case, one verdict

- **Proposed:** a sampled check: "5 runs, passes when 4 pass".
- **Owner said:** "I don't like the '3 of 5' line of reasoning at all since the
  beginning of this project", because the owner learns nothing from a ratio.
- **Taught:** each case is one concrete scenario with one verdict. A new case
  runs twice; two verdicts on the same input mark it unstable.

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
- **Taught:** a judge built from the same ideas as the candidate passes what
  those ideas got wrong. Name what the judge and the candidate share before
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

This lesson is behind the last two sentences of "Find the hidden translation"
in SKILL.md.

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

## A verdict is a fact; what it means is the owner's

- **Proposed:** a reviewer checks that the test code reads each case "the way
  its words say".
- **Owner said:** the proposal "sounds wrong, but I don't know why". Then:
  "(1) it's agent problem but (2) it's my problem. since I don't think I have
  bandwith to judge the code."
- **Taught:** words allow many readings, so such a check is only another
  agent's reading. No agent judges what a verdict means, and the owner judges
  no code.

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
