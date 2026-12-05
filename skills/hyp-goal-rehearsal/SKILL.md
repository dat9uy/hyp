---
name: hyp-goal-rehearsal
description: "Rehearse the owner's add of a hyp Goal before it enters the owner's store. A trial build prints the output first. Switched builds, each a copy with one line changed, either keep every line or break one. One rule cuts each check from real output: what the trial build and every keeping build print, and a breaking build does not. A scratch store that no one keeps shows each land line. Pages show the owner each choice, with its consequence, and each line's checks to edit. Use when an agent drafts a hyp Goal's words, lines and examples with the owner, before the add, or when the owner asks to rehearse an add, to find what the examples do not separate, or for output choices to pick from. Not for the /goal builder of an added Goal, which AGENTS.md guides and which never loads this skill. Not for rethinking a concept, which hyp-rethinking owns."
metadata:
  version: 0.4.0
---

# Goal rehearsal

The owner and a drafting agent write a Goal: its words, lines and examples. Before the
owner's add, the agent rehearses that add. The owner then sees what the examples do not
decide, while a change still costs nothing. The bar: each thing the owner reads is a line
that hyp printed, and no agent text decides an output.

The source is `README.md`, "Before the add". This skill ends where the `/goal` request in
`AGENTS.md` begins. Do not repeat that request here.

## When to use

- The owner and an agent draft a new Goal, before the add.
- The owner asks to rehearse an add, or to see what the examples do not separate.
- The owner asks for output choices to pick from.
- Not for: the `/goal` builder of an added Goal. It never loads this skill.
- Not for: a concept that feels wrong. Use `hyp-rethinking`.

## Rules the owner set

Each rule is the owner's, 2026-12-05.

- **The owner decides what an output shows.** Never pick between two outputs. Show both
  real outputs, plus H0's, and ask.
- **One rule cuts each check, and the owner may edit it.** You write only how to look (`do`,
  `look`), never what to see. `rehearse.py cut` picks each check from real output. The owner
  reads the checks and may edit or remove any of them. Owner: "agree with your
  recommendation, 2 and 3 together", and "2. accept" on a computed cut in place of a hand
  cut.
- **Switched builds never run in the owner's store.** They run only at a `hyp try`, or in
  a scratch store that no one keeps (pinned-row-Q2). Only reads name `~/.hyp`: `hyp
  status`, `show`, `log` and `get`, as AGENTS.md does. No act names it. `--store
  ~/.hyp` only copies it, and the acts go to the copy.
- **A row counts as pinned when a check fails on H0 or on a switched build**
  (pinned-row-Q1). In a Goal on hyp, a do + look pair's shape names its state, command or
  move row. A switched build pins each rule row and guard check (pinned-row-L9,
  example-check-Q7).
- **"No choice found" proves nothing.** It never reaches the owner as evidence. Name that
  switched build, and say that the search proves nothing.
- **The app's own tests never count for a Goal line.** They are the builder's check before
  any run.
- **Words.** Never call a build "wrong" or "right". Say "switched build", a copy with one
  line changed, and "choice": one input with the outputs of two builds. "Pair" means only
  the do + look pair, as `pair=H` prints it. Do not use "demo".

## What a check is, and what reaches the owner

Three rules. Each came from a page that the owner could not correct, 2026-12-05.

- **A. A check holds both sides.** A check belongs to a line when it fails on a build that
  breaks the line, and holds on every build that keeps it. A check that holds a value no
  line decides, such as a hash, fails on a keeping build: the cut masks that value.
- **B. Ask at the level of the want.** For a value that a function derives, such as a
  hash, ask about its inputs, never about two values. Owner, on two hash values: "If you
  want me to decide between two way of implementing hashes, you need to ask me what's being
  input to the function. If you just output two hashes, how could I decide?"
- **C. Ask only with a consequence.** A choice reaches the owner only with what a reader or
  a later act does differently, shown by a run. Owner, on three choices with none: "I see
  the different, but I don't know why this choice matters?" A choice with no consequence
  found goes to the builder, who lists it in the pull request, as the `/goal` request says.

## The trial build

A trial build is a throwaway copy of the app, changed until it prints what the Goal
wants. You write it before the add, for three reasons:

- Each check is real output. With no build that prints it, a check is text that someone
  imagined.
- It shows that each check can be met. A check that no build meets makes the Goal
  impossible, and only the unwatched `/goal` run would find that.
- Its switched builds find what the examples do not decide, while the owner can still
  pick. The `/goal` request says "Ask the owner nothing".

It is never a candidate, and it never runs in the owner's store. The `/goal` builder
never sees it and writes its own code. Its code is thrown away: only its output counts.
Keep it in the scratch folder, with its source.

## Steps

Work in a scratch folder, such as `plans/spikes/NAME/`. `scripts/rehearse.py` runs each
mechanical step, and its header lists each command. Each step uses what the steps before it
made. Show the owner the lines it prints, never a summary of them.

A step marked **Not yet run on a real Goal** comes from `README.md` and a toy run only.
Follow it, and report what it did. Goal 1 of hyp v3 ran each other step once.

1. **Get the judge.** `HYP_STORE=~/.hyp hyp log` prints each owner act with `hyp=H`. Take
   the latest H, and run `HYP_STORE=~/.hyp hyp get H ./judge`. Every step runs
   `./judge/hyp`.
2. **Draft the words and lines with the owner.** Write each line from an owner decision,
   and cite it. The owner keeps or edits each one. Then write one probe for each line with
   `rehearse.py probe`: how to look, with the check `(probe)`. No output equals it, so a
   try prints each whole output. A probe looks at each thing its line names: an exit code,
   a refusal, two hashes that must be equal.
3. **Write a trial build** when no build prints the wanted output yet. Try each probe on
   it and on H0 with `rehearse.py try`.
4. **Make switched builds.** A switched build is a copy with exactly one line changed. Write
   each one into one list file, and make them all with `rehearse.py switch --list FILE`.
   Its `old` is a whole line, or a part that the file holds only once. There are two kinds:
   - A keeping build changes a place where the trial build prints by chance: a word, an
     order, a value. It keeps every line. Each one is a choice for step 7, or free for the
     builder under rule C.
   - A breaking build changes one part of one line, as the line's words state it. Make
     one for each part of each line, and name the part. In a Goal on hyp, a rule row or a
     guard check is such a part. List a part with no breaking build yet under
     `unchecked`: it has no check.
   - A part is free for the builder when its line gives the rule and leaves the shape to
     the builder. It gets no breaking build, because a check written from your reading
     only tests your reading. List it under `free`, with why. Owner, on Goal 1's spec
     rows: "for the 'free for the builder', yes, become a case".
   - Not yet run on a real Goal: make one switched build of H0 for each guard line, under
     `h0_break`. A guard check must fail on it, or nothing shows that the check can fail.
5. **Cut the checks.** `rehearse.py cut --list FILE` tries each probe on every build, and
   applies rule A. It writes the probes with their checks, then tries them on every build
   again. It names each breaking build that no check fails on, and why:
   - "its output is the same as the trial build's": the probe does not look where the build
     changes. Change the probe's look, for example to print an exit code.
   - "no output line holds what it changes": the change hides in a masked value or in an
     order. Make the look show it, for example number each hash by its first appearance.
   Never drop a breaking build to make the cut pass. Repeat until it prints `mismatches:
   none` and names no such build.
6. **Rehearse the add in a scratch store.** `rehearse.py scratch --list FILE` adds the Goal
   in a new store as `owner`, since only the owner adds. It runs the trial build and each
   switched build, then reads status. It deletes the store at the end. When an example has a
   point, give `--store ~/.hyp`: the scratch store starts as a copy. It also prints the
   Goal's name, by the owner's rule: blank the name in the add event, take its sha256, and
   spell its first 4 bytes as a proquint. The name holds only for that exact add, on the
   same store, base and hyp. So rehearse with the base that the owner adds from, as a
   commit hash, and give that name to the owner to type at the add. Owner, on the move-37
   naming report: "agree with your proposal on the goal name".
7. **Capture each choice, and show the page.** A choice is a keeping build whose
   consequence a run shows (rule C), asked at the level of rule B. `rehearse.py choice`
   tries one probe on the trial build, the switched build and H0. Then `rehearse.py page`
   writes the picks page. The page holds no pick and no lean. A row of verdicts heads each
   choice, and a mark shows each line and word that differs between A and B.
8. **Record each answer.** Not yet run on a real Goal. `rehearse.py pick CHOICE.json --words
   TEXT` keeps the owner's answer in the owner's words. Write the page again, so that its
   "Your pick" line shows the answer. A picked keeping build becomes a breaking build of its
   line.
9. **Fold the picks into the trial build.** Change the trial build so that it prints every
   pick. Keep the trial build as it was before, beside it. Then run `switch --list` again:
   each switched build is a copy of the trial build, so each one must change with it. Then
   cut again.
10. **Show the consequences of the picks.** A pick can reach outputs that no choice showed.
    Look in each command that prints the same kind of line as the pick. Look at each two
    picks that touch the same output. Read a temp copy of `~/.hyp` with the trial build's
    `hyp status` and `hyp log`. When the owner states a rule with a pick, try every command
    against that rule, `get` and `show` too. Owner, on a skip: "if you 'skip', you need to
    skip in both 'store' level and 'query' level". On Goal 1, the add's name check still saw
    the skipped acts, and `get` still gave back their builds and hyps. Before you ask, check
    two things. When the pick's own words already say the output, record it under that pick.
    When an owner decision already answers it, cite that decision. Ask only what neither
    decides. Owner, on such a question: "why do you need to ask me, is there anything I
    don't see yet?"
11. **Show the checks page.** `rehearse.py checks-page` writes it from the cut's report and
    the list file. For each line, it shows the words and each check as hyp printed it.
    Under each check, it lists the breaking builds that the check fails on, with their
    change. Then it lists each part that is free for the builder or not checked. It ends
    with the owner's answers and what each one became. The owner edits or removes checks
    there. Then go back to step 6.

When the owner changes the method, write the page again at once, in the new method. Owner,
on a page that kept the old method: "shouldn't you rewrite the HTML, instead of just put
wrong scope question?"

The owner makes the add in `~/.hyp`. You never make it.

## When to stop and show the owner

- The scratch add is refused. Show the refusal line as hyp prints it.
- A land line names a switched build. Show its choice on the page. When the search finds no
  input, name that switched build and say that the search proves nothing.
- A switched build of H0 fails no guard example. Try that example's probe on H0 and on the
  switched build, and show both outputs.
- A choice has a consequence. Show it on the page, with the consequence.
- A pick reaches an output that no choice showed. Show it as a consequence of that pick.
- The owner says the page does not show what its note says. That is a fault in the page,
  not in the owner's reading. Fix the page: mark what differs, or add one example per output
  so the table shows it. Do not answer with more words. Owner, on a note about a hyphen: "I
  don't see how the output you said on the HTML page reflect what you say. I see B just
  output additional line compare to A".

## Done when

- The last `rehearse.py cut` printed `mismatches: none`, and named no breaking build that
  no check fails on.
- Each part of each line has a breaking build, or the checks page lists it as free for the
  builder or not checked.
- The last `rehearse.py scratch` printed no refusal, and one land line: the trial build's.
  Each other land line has a choice on the page, or a search that the reply names as proving
  nothing.
- Each guard line has a switched build of H0 that a guard example fails, or the owner saw
  both outputs.
- Each choice and each consequence has the owner's pick, or waits on the page, in the
  owner's words.
- No command wrote to `~/.hyp`.
- The reply gives the pages and the last scratch summary. It names each step marked "Not
  yet run on a real Goal" that ran, and what was not verified.

## Voice

Write each sentence the owner reads in ASD-STE100 Simplified Technical English. A sentence
has one main clause and 25 words or fewer. Keep hyp's words exactly as `hyp spec` prints
them.

## Resources

- `scripts/rehearse.py`: one command for each mechanical step: `switch`, `probe`, `try`,
  `cut`, `scratch`, `search`, `choice`, `pick`, `page` and `checks-page`. Its header gives
  each usage line, the form of the list file, and each exit code. No HYP_ variable of your
  environment reaches the judge. Python 3 standard library; macOS and Linux.
- `probe` and `cut` write the form of today's judge (`run`, `floor`). When the judge's form
  changes, `try` refuses the probe, and both must change with it.
- `cut --store DIR` and `scratch --store DIR` work on a temp copy of DIR, for an example
  with a point. They never write DIR.
- `switch --list FILE` makes each build again when an earlier `switch --list` made its
  folder. It refuses any other folder that exists.
- Tests: `python3 -m unittest discover -s scripts/tests`, from the skill folder. They build
  hyp from this repo's source and run every command on a toy app. They skip without Go.
