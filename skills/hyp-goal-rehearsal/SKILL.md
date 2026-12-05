---
name: hyp-goal-rehearsal
description: "Rehearse the owner's add of a hyp Goal before it enters the owner's store. A trial build prints the output first. Switched builds, each a copy with one line changed, show what the examples do not decide. A scratch store that no one keeps shows each land line. A picks page shows each choice of real hyp try outputs, with H0's, for the owner to pick from. Use when an agent drafts a hyp Goal's words, lines and examples with the owner, before the add, or when the owner asks to rehearse an add, to find what the examples do not separate, or for output choices to pick from. Not for the /goal builder of an added Goal, which AGENTS.md guides and which never loads this skill. Not for rethinking a concept, which hyp-rethinking owns."
metadata:
  version: 0.3.2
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
- **The owner cuts each check from real output.** You write only how to look (`do`,
  `look`), never what to see. In the form of today's judge, that is `input/PATH` and `run`.
- **Switched builds never run in the owner's store.** They run only at a `hyp try`, or in
  a scratch store that no one keeps (pinned-row-Q2). Only reads name `~/.hyp`: `hyp
  status`, `show`, `log` and `get`, as AGENTS.md does. No act names it.
- **A row counts as pinned when a check fails on H0 or on a switched build**
  (pinned-row-Q1). In a Goal on hyp, a do + look pair's shape names its state, command or
  move row. A switched build pins each rule row and guard check (pinned-row-L9, example-check-Q7).
- **"No choice found" proves nothing.** It never reaches the owner as evidence. Name that
  switched build, and say that the search proves nothing.
- **The app's own tests never count for a Goal line.** They are the builder's check before
  any run.
- **Words.** Never call a build "wrong" or "right". Say "switched build", a copy with one
  line changed, and "choice": one input with the outputs of two builds. "Pair" means only
  the do + look pair, as `pair=H` prints it. Do not use "demo".

## The trial build

A trial build is a throwaway copy of the app, changed until it prints what the Goal
wants. You write it before the add, for three reasons:

- The owner cuts each check from real output. With no build that prints it, a check is
  text that someone imagined.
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
Follow it, and report what it did.

1. **Get the judge.** `HYP_STORE=~/.hyp hyp log` prints each owner act with `hyp=H`. Take
   the latest H, and run `HYP_STORE=~/.hyp hyp get H ./judge`. Every step runs `./judge/hyp`.
2. **Draft probes with the owner.** Not yet run on a real Goal. Write the words and lines
   with the owner. For each example, `rehearse.py probe DIR` writes how to look into its own
   folder, with the check `(probe)`. No output equals it, so a try prints each whole output.
3. **Write a trial build** when no build prints the wanted output yet. Try each probe on
   it and on H0 with `rehearse.py try`. The owner cuts each check from those lines. Put each
   cut check in place of `(probe)`, in `ex/line-N/KEY.txtar`.
4. **Make switched builds.** `rehearse.py switch` copies a build and changes exactly one line.
   Its `--old` is that whole line, as the file holds it.
   - Make one switched build of the trial build for each open output question. Such a
     question is a place where the trial build prints by chance: a word, a place, a boundary.
   - In a Goal on hyp, make one for each rule row and guard check that the trial build changes.
   - Not yet run on a real Goal: make one switched build of H0 for each guard line. A guard
     check must fail on it, or nothing shows that the check can fail.
   - Try each one with `rehearse.py try --judge ./judge/hyp --examples ex H0 TRIAL SWITCHED...`.
     A switched build that fails an example is decided by it.
5. **Rehearse the add in a scratch store.** Not yet run on a real Goal. `rehearse.py
   scratch` adds the Goal in a new store as `owner`, since only the owner adds. It runs the
   trial build and each switched build, then reads status. It deletes the store at the end.
   Each example needs an owner-cut check first: Kind refuses a probe on a guard line.
6. **Search for an input that separates.** Not yet run on a real Goal. Do it for each land
   line other than the trial build's. Write inputs into a folder, one file each, from any
   generator of the app. `rehearse.py search` writes the first probe whose output differs.
7. **Capture each choice, and show the page.** `rehearse.py choice` tries one probe on the trial
   build, the switched build and H0. Give it the question's probe, or the folder that
   `search` wrote. Then `rehearse.py page` writes the picks page. Publish it, or open it for
   the owner. The page holds no pick and no lean. A row of verdicts heads each choice, and a
   mark shows each line and word that differs between A and B. When a note states a rule,
   give `choice` a folder with one example per output: the page then shows a table of
   their verdicts.
8. **Record each answer.** Not yet run on a real Goal. `rehearse.py pick CHOICE.json --words
   TEXT` keeps the owner's answer in the owner's words. Write the page again, so that its
   "Your pick" line shows the answer.
9. **Fold the picks into the trial build.** Ran once, on Goal 1. Change the trial build so
   that it prints every pick, and remove each switch that a pick decides. Try each choice's
   examples on it again. Each output must match its picked switched build, apart from the
   judge hash. Keep the trial build as it was before, beside it.
10. **Show the consequences of the picks.** Ran once, on Goal 1. A pick can reach outputs
    that no choice showed. Look in two places:
    - each command that prints the same kind of line as the pick: a try, run, status,
      show, log or spec line;
    - each two picks that touch the same output, such as two failed checks in one example;
    - the owner's store: copy `~/.hyp` to a temp folder, and read the copy with the trial
      build's `hyp status` and `hyp log`. On Goal 1, the trial build could not decode one
      event of the store, so it showed no Goal and could make no act there.

    Write one example for each, and try it on the folded trial build. An output that no
    choice showed is a consequence. Before you ask, check two things. When the pick's own
    words already say the output, such as "under each failed line" for two failed checks,
    record it under that pick. When an owner decision already answers it, on a rethink page
    or in an accepted later build, cite that decision. Ask only what neither decides.
    Owner, 2026-12-05, on such a question: "why do you need to ask me, is there anything I
    don't see yet?" For each consequence you ask about, make a switched build that prints the other output,
    and capture it with `rehearse.py choice --of "PICK"`. The page shows it under
    "Consequences of your picks". Repeat steps 8 to 10 until no new consequence shows.
11. **Cut, then rehearse again.** Not yet run on a real Goal. The owner cuts a check from
    the picked output. Try it on the trial build, the switched build and H0. Then go back
    to step 5.

The owner makes the add in `~/.hyp`. You never make it.

## When to stop and show the owner

- The scratch add is refused. Show the refusal line as hyp prints it.
- A land line names a switched build. Show its choice on the page. When the search finds no
  input, name that switched build and say that the search proves nothing.
- A switched build of H0 fails no guard example. Try that example's probe on H0 and on the
  switched build, and show both outputs. The owner cuts a check that fails on it.
- An open output question has its choice. Show it on the page.
- A pick reaches an output that no choice showed. Show it as a consequence of that pick.
- The owner says the page does not show what its note says. That is a fault in the page,
  not in the owner's reading. Fix the page: put the example that shows the rule in the
  choice, or add one example per output so the table shows it. Do not answer with more
  words. Owner, 2026-12-05, on a note about a hyphen: "I don't see how the output you said
  on the HTML page reflect what you say. I see B just output additional line compare to A".

## Done when

- The last `rehearse.py scratch` printed no refusal, and one land line: the trial build's.
  Each other land line has a choice on the page, or a search that the reply names as proving nothing.
- Each guard line has a switched build of H0 that a guard example fails, or the owner saw
  both outputs.
- Each consequence that step 10 found has the owner's pick, or waits on the page.
- Each choice on the page holds real `hyp try` lines. Each answer is in a "Your pick" line,
  in the owner's words.
- No command wrote to `~/.hyp`.
- The reply gives the page and the last scratch summary. It names each step marked "Not
  yet run on a real Goal" that ran, and what was not verified.

## Voice

Write each sentence the owner reads in ASD-STE100 Simplified Technical English. A sentence
has one main clause and 25 words or fewer. Keep hyp's words exactly as `hyp spec` prints
them.

## Resources

- `scripts/rehearse.py`: one command for each mechanical step: `switch`, `probe`, `try`,
  `scratch`, `search`, `choice`, `pick` and `page`. Its header gives each usage line and
  exit code. No HYP_ variable of your environment reaches the judge. Python 3 standard
  library; macOS and Linux.
- `probe` writes the form of today's judge (`run`, `floor: equals`). When the judge's form
  changes, `try` refuses the probe, and `probe` must change with it.
- Tests: `python3 -m unittest discover -s scripts/tests`, from the skill folder. They build
  hyp from this repo's source and run every command on a toy app. They skip without Go.
