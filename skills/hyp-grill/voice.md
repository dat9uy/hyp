# One voice for the owner

The voice part of hyp-grill. It covers every sentence that an owner or a reader of the
project reads:

- everything the grill writes for the owner: each reply, question and option, the
  restatement of the problem, the hand-off, and each comment it posts;
- the Goal's words and lines;
- a rethink page, which the hyp-rethinking skill draws.

A quote of the owner keeps the owner's words exactly, even when they break a rule
below. The label the owner picked is the recorded text.

## Before you write

1. Read the project glossary, and every source the text will describe.
2. Find the one concept the text is about. Name it, and build the text around it.
3. Decide who reads it, as "Write at the reader's level" below says.

## The voice

Write in ASD-STE100 Simplified Technical English. It is technical reading, not a story.

- **Write at the reader's level.** The owner knows the project's terms. A reader
  outside the project gets plain words first, and a project term only after the text
  introduces it.
- **One idea per sentence.** A sentence has one main clause and 25 words or fewer.
  Split it at a comma that starts a second idea, and at "where", "which", "whatever"
  or "such as". A paragraph has 6 sentences or fewer.
- **A list for the owner to confirm is numbered**, one sentence per item.
- Active voice. The subject is the party that acts: "You write the lines one time",
  "hyp calculates each status", not "lines are written".
- Simple words with one meaning: "examine" not "investigate", "calculate" not "derive",
  "a minimum of two" not "at least two", "one time" not "once". No -ing forms as nouns
  and no phrasal verbs when a single verb exists.
- **Keep each project term in its glossary sense.** Keep names, CLI words and glossary
  terms exactly as they are. A synonym breaks the match with the glossary and the CLI.
  Never use a term in a loose sense. In hyp, "met" is an example's verdict on a build,
  so a tip does not "meet" a Goal.
- Bold-lead bullets for rules: **The rule.** Then one to three short sentences.

## Hard no

The owner rejected each of these in a real review:

- **Clichés and sales patterns.** "This problem is not new, and good answers already
  exist", "With X, your Y becomes Z", "cannot be bent", "the magic of", "seamless".
  Replace with a plain statement whose subject is a real party.
- **Narrative tone.** "hyp began with one investigation…", "Once deciding worked…".
  State the problem and the rule; do not tell how it felt.
- **Jargon leaked into a problem statement for a reader outside the project.** The
  problem is stated at that reader's level ("the agent takes the first design that
  seems to work"), not in the project's words ("does not show which hypothesis
  started the work").
- **A scope that is too narrow.** When the project serves two uses (for example design
  and build), the opening covers both at one level of abstraction; neither sits as an
  afterthought under the other.
- **Display names treated as concepts.** A CLI heading such as `AWAITING OWNER` is
  output. Center the text on the concept behind it (for example "owed"), and mention
  the output only as where the concept prints.
- **Internals in the first lines.** A tagline does not open with storage formats or
  supported harnesses. It names the thing, what the reader does, and what the tool does.
- **A flourish sentence the owner did not ask for.** If a sentence restates the next
  section, cut it.

## When the owner corrects a sentence

- Change that sentence and what depends on it. Keep everything the owner accepted.
- Show the result as the exact new text, then list facts you dropped or narrowed.

## Done when

Every sentence passes "The voice" and no item from "Hard no" remains. Read the text
once only for this check, before the owner reads it.
