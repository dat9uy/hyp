---
name: hyp-grill
description: "Grill the owner of a hyp v2 Goal into its words, lines and examples, and re-grill a Goal that stopped or was selected. Use when a real event points at a change and the owner wants it held as a hyp Goal, when hyp stops a Goal for the owner, or when a selected Goal is reviewed. Not for building or running a Goal's lines on commits: the runner does that, with the run rules this skill ships."
---

# hyp grill

This skill turns an owner's problem into a hyp Goal that a runner can work
without a prompt written by hand: the Goal's words, its gap and guard lines, and
examples placed on each line that fail or pass on H0 as their line needs. It
also covers the re-grill, which reviews a Goal after hyp stops it or after a
select, and ships the short list of run rules a runner follows that hyp cannot
check. The quality bar: every decision of the owner is held by the words, a
line or an example, and every decision that no example checks is reported.

## When to use

- The owner has a real event (a refusal, a warning, a stop, a flagged run) and
  wants the change it points at held as a Goal.
- hyp stopped a Goal for the owner (`Two candidates` or `Budget used`), a
  selected Goal is to be reviewed, or a runner reports a placed example that
  no build can meet: that is the re-grill, in [re-grill.md](re-grill.md).
- A runner needs the run rules: give it [run-rules.md](run-rules.md), the run
  part of this skill, not a second skill.
- Not for: writing or running the build itself. The runner does that.

## What hyp checks, and what this skill holds

hyp holds the state machine. `hyp help` lists every command, and
`hyp status G --role grill` prints the acts the grill may take now, as ready
command lines with their keys filled in. hyp's rule is: "An agent runs a line
hyp printed. A skill names no write command." So this skill shows only reads
(`hyp help`, `hyp status`, `hyp try`, `hyp show`); every act that writes, you
copy from a line hyp printed. Set `HYP_ACTOR` to your actor name and
`HYP_ROLE=grill` for every command. The owner records the Goal itself, with the
act `hyp help` lists for adding a Goal; you draft the words and lines it takes,
and the draft of examples it carries with `--draft NAME`. Git holds only
the owner's acts: you write no event, and the owner adds a new example to an
open Goal with the place act.

In the owner's draft, set `HYP_ACTOR` to the owner's actor, never a
placeholder: the actor of the `goal.add` events in the store, which the folder
`.tree/events/<actor>/` names (in an older store, `.tree/events/<actor>.jsonl`).
Ask the owner once, only when the store has no Goal yet or several actors
added Goals. The owner's place, land, unselect and close of a Goal are allowed
only to the actor that added it, so a wrong actor locks the owner out of them.

## Decisions

A decision of the owner is held in one of three places: the Goal's words, a
line, or an example. Nothing else carries it to the runner.

A decision that no example checks is a gap. It goes under "Not covered" only
when it names no output, such as "either is fine", or when no example can
check it cheaply. The hand-off gives it with where it came from and that
reason, so the owner sees what the examples cannot catch. It is never passed
to the runner as an extra rule.

## One voice for the owner

Every sentence you write for the owner follows "The voice" and "Hard no" in
[voice.md](voice.md). Read it before your first question. It holds for:

- each reply, question and option, and the restatement of step 1;
- the words and lines, the hand-off and each comment you post.

A quote of the owner keeps the owner's words.

## The issue holds the decisions

A chat, a local page and a memory note are read by no one else, so what the
grill learns goes to the issue you grill, in the same session, with
`gh issue comment`. When the Goal has no issue, the hand-off holds it, and the
land PR's body carries it.
The issue is the owner's record, not a rule for the runner:

- **Each decision of the owner goes to the issue you grill**, with the owner's
  words quoted and kept apart from your proposals. Say which part of the issue
  a decision replaces. Your inference is a proposal: never write it as the
  owner's words, in the issue or anywhere else.
- **A "Not covered" item that another open issue owns** (it waits on that
  issue's change, or that issue decides it) goes to that issue too, with the
  owner's words, and the hand-off names that issue.
- **The issue closes when the last Goal that holds a want of it has landed.**
  An issue tracks the process toward a want: the event, the owner's decisions,
  the split into Goals and where each stands. A Goal is the snapshot of one
  want. Each PR of a Goal says "Part of #N", and the PR of the last land says
  "Closes #N". Each land goes to the issue as "After a land" in
  [re-grill.md](re-grill.md) says, with no word of the owner beyond the land.
  Decisions made after an add still go to that issue. A want whose lines are
  already known needs no issue.
- **One event gets one issue, and the Goals are its split.** A page, or a chain
  of pages that one event started, becomes one issue: the top page is the
  body, and each page below it is one comment. The work splits into
  Goals, and a Goal that needs another names it with `--from`. Open no
  sub-issue: no holder is an issue, so an item parked in one never passes the
  holder check. A part too vague for a sharp line is held as
  [rethink-issue.md](rethink-issue.md) says. A second issue is for a second
  event.
- **A record cites only what others can read**: an issue, a PR or a commit.
  Never a gitignored or local file, such as a design page, a report or a
  memory note, in the Goal's words, a `--why` or a comment.

## A rethink page becomes an issue

When the owner wants the items of a rethink page built, follow
[rethink-issue.md](rethink-issue.md). The grill opens an issue from the page,
or, when the page rethinks a part of an issue written by hand, first posts the
owner's decisions on that issue. A chosen option's Proposed details enter its
Goal with it, as rules of the Goal's model.

## How to grill

When the owner already recorded the Goal (`hyp status G` shows it `written`
with no examples), its recording is the confirmation step 1 asks for: skip that
confirmation and steps 2 to 8, but do every read of step 1. The event is the
Goal's why, each finding it names, and the issue or event the why names; read
them with `hyp status G`. Make the worktree of step 9 on branch `record/<G>`,
then go on with step 10 and the examples.

1. **Read the event, the store and what the issue touches, then confirm the
   problem once.** Read the issue or event that points at the change,
   `hyp help`, `hyp status`, and the spec sections and code the issue touches.
   When the Goal you draft will cite a landed Goal with `--from`, read
   `hyp status` of that Goal: it prints what that Goal decided, its words,
   lines, examples and their verdicts. Read it there, not from the store's
   files. Then, before you draft words or lines:
   - Name each case the issue leaves open and ask it as a product question.
     Ask only the open cases, not every case you can think of.
   - Show the problem restated in the owner's terms with no mechanism in it,
     what is out of scope (name the sibling issues that own it), and a preview
     of what the owner would do and see when the change is done, marked
     "not built".
   - Ask once whether this matches. Draft nothing the owner has not confirmed.
2. **Ask product questions only.** Ask what the owner wants to be true, never
   how to build it: the file layout, the command shape and the names inside the
   build are the runner's to choose, and the owner vetoes them at merge.
3. **Write each option for the owner's choice.** Each option has a short label
   and a description. The description says what the option would make the
   runner build, and the cheapest build that meets it, so the owner sees the
   price of each answer. Check each description as you check a line (step 8)
   before you offer it: the owner picks by the label, so a loose rule in the
   description reaches the line unread.
4. **Record the owner's answer as given.** The label the owner picked is the
   recorded text: keep its exact words, never the option's description or your
   paraphrase of it.
5. **A correction is not consent.** When the owner corrects a draft of the
   words or lines, apply the correction and show the result again. The owner
   records the Goal only after agreeing to the draft. This step is about the
   owner's acts; the examples of a recorded Goal follow "How to grill the
   examples".
6. **Propose missing names.** When the Goal needs a name the owner did not give
   (an example name, a folder, a file), propose one and let the owner veto it;
   do not turn it into a question. Show each proposed name that an example's
   run uses before the owner's add: after it, a new name is a new example key.
7. **A form question names every case.** When you ask about the form of what
   hyp prints (the state block, a report, an error), name every state a Goal
   can be in (`written`, `open`, `selected`, `ended`) and every command that
   prints that form, so the answer covers each one.
8. **Draft the words and lines.** One sentence of words. Each line is `gap`
   (false on H0, the build must make it true) or `guard` (true on H0, the build
   must keep it true). A Goal needs at least one gap line. The owner records it.
   Read the guards of `add goal` in `hyp spec` before you show the lines, such
   as Whole lines. The add you draft runs on today's binary.
   When a line makes something wait for new evidence, or counts acts, check
   whether repeating an earlier act on the same bytes (the same example version
   on the same row) would meet its words. If it would, write the line in terms
   of what changed, not an act being recorded: the same check on the same bytes
   teaches nothing, so it never counts as new evidence. When the words allow
   more than one reading of what changed (for example, whether a version and a
   row that each ran before, but never together, count), show the owner a
   concrete case of each reading and let the owner choose. Place an example for
   the chosen reading. The command you draft carries the words and lines
   exactly as you showed them to the owner.
9. **Keep the Goal off git.** A Goal in work lives in the clone's store:
   the owner's add reads the draft from the clone's trace, records the Goal
   there and writes no file of the checkout, so the grill makes no branch and
   no commit. Another session may work in the main checkout, so never switch
   its branch or commit there. Before you show the owner the act that adds
   the Goal, run `git fetch origin`: the add reads the default tip,
   `origin/HEAD`, as the Goal's H0. The Goal reaches the default branch only
   in its land PR: the owner's land writes the Goal's record, `goals/<G>/`,
   into the worktree of the landed commit, and one PR holds the build and
   the record.
10. **Draft the model with `/hyp-statechart`.** When the change moves through
    states, write the Goal's model in the draft's `specs/` folder with the
    hyp-statechart skill, which ships with hyp, after the owner consents to
    the words and lines and before the examples are final. When the
    repository keeps a model in `goals/model/`, the Goal's model is a change
    to it, drafted in the draft's `specs/` folder; the add carries it into
    the clone's store. Follow [model.md](model.md) for
    where the draft stays and what to ask the owner about each variant the
    statechart tool reports.

## How to grill the examples

When the owner agreed to the Goal's words and lines, read
[examples.md](examples.md) before you ask about the first reading. Its steps
are not in this file. It holds:

- the surfaces of each line, listed before the readings, and the place each
  one ends in;
- the two rounds of questions on the readings of each line;
- the folder and the sections of each example;
- why a gap example fails on H0, and the H0 ceilings;
- the findings an example names, and the owner's add with `--draft NAME`;
- when the Goal has enough.

Draft one example first, of the line whose setup is the hardest. Take it
through its Probe, H0 and, when the Goal has a model, the statechart tool,
before you draft the rest.

## How to re-grill

At a stop for the owner (`Selected`, `Two candidates`, `Budget used`), when a
selected Goal is reviewed, or when a runner reports a placed example that no
build can meet, follow [re-grill.md](re-grill.md). It reviews the Goal from
what builds really printed and turns each change the owner keeps into an
adjust or a new Goal; at `Selected` it walks the difference with the owner;
it says when a Goal must end because an example is wrong; and it says how the
owner's land reaches the default branch and the issue.

## Hand-off

The grill ends with the owner's add, which keeps the Goal, its examples
and its model, from the draft's `specs/` folder, in the clone's store. A
re-grill that drafts an adjust ends with the owner's place. Each ends with
a hand-off for the owner, and "Done when" holds for both:

- the Goal's lines;
- the owner's decisions, numbered, with their words;
- each surface of each line, with the example that holds it or "Not covered";
- "Not covered", with each decision and each surface no example checks.

A runner works from the Goal: what `hyp status G --role runner` prints, which
holds the Goal's words, lines, placed examples and the rules of its model,
with the run rules. If a runner reads the hand-off, it is
background, and no "Not covered" item is a task.

The hand-off ends with where the runner's prompt is: `hyp status G` prints
the Start prompt of an open Goal, ready to copy, with the Goal and the
runner's actor, `runner-` and the Goal id in lower case, filled in. Write no
runner prompt of your own, and add no choice to the hand-off for the runner:
the runner looks for no rivals until the owner unselects.

## Done when

- `hyp status G` shows the Goal `open`, and every placed example gives its
  line's verdict on H0.
- Every variant of the model is separated by an example, or the owner said
  either output is fine and it is listed under "Not covered".
- Each decision of the owner is the words, a line or an example, or is listed
  under "Not covered" with its reason.
- Each surface of each line is held by an example, or is listed under
  "Not covered" with its reason.
- The issue you grill, or the hand-off when there is no issue, holds
  each decision of the owner in the owner's words, and each "Not covered" item another open issue owns is on that issue.
- The hand-off ends with the sentence that `hyp status G` prints the
  runner's Start prompt.
- Every sentence you wrote for the owner passes the check of
  [voice.md](voice.md).

## Resources

- [run-rules.md](run-rules.md): the run part. Give it to the runner of the Goal.
- [voice.md](voice.md): the voice of every sentence the owner reads. The
  hyp-rethinking skill writes its pages in it too.
- [re-grill.md](re-grill.md): the re-grill, at a stop for the owner, and the
  steps after a land.
- [model.md](model.md): drafting the Goal's model and asking about its
  variants.
- [examples.md](examples.md): the examples of each line, from the owner's
  choice of readings to the place.
- [probe-writers.md](probe-writers.md): handing an example the generic Probe
  cannot run to a Probe writer.
- [rethink-issue.md](rethink-issue.md): a rethink page and its issue, and the
  holder of each item.
- The hyp-statechart skill, beside this one: the model, its variants and its
  chart, with the statechart tool.
- [scripts/draw_issue.py](scripts/draw_issue.py) `PAGE.json ...` and
  [scripts/check_holders.py](scripts/check_holders.py) `BODY.md`: used as
  [rethink-issue.md](rethink-issue.md) says. Each also exits 2 when a file
  cannot be read, and `check_holders.py` when `hyp` cannot run. Both use the
  Python 3 standard library only. Tests:
  `python3 -m unittest discover -s scripts/tests`.
- [probe/run](probe/run): the generic Probe, a POSIX `sh` script. hyp runs it
  on macOS and Linux; `hyp try` exercises it, so it has no test of its own.
