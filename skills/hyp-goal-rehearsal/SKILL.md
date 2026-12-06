---
name: hyp-goal-rehearsal
description: "Draft a coarse hyp Goal at the owner's yes to a want, and rehearse its add so the owner adds it at once; then rehearse each place of more examples before its land. A trial build prints the output first. Switched builds, each a copy with one line changed, either keep every line or break one. One rule cuts each check from real output: what the trial build and every keeping build print, and a breaking build does not. A scratch store that no one keeps shows each land line. Pages show the owner each choice, with its consequence, and each line's checks to edit. Use when the owner says yes to a want, when an agent drafts a hyp Goal's words, lines and examples before the add, drafts examples to place on an open Goal before its land, or when the owner asks to rehearse an add, to find what the examples do not separate, or for output choices to pick from. Not for the /goal builder of an added Goal, which AGENTS.md guides and which never loads this skill. Not for rethinking a concept, which hyp-rethinking owns."
metadata:
  version: 0.7.0
---

# Goal rehearsal

The owner says yes to a want. A drafting agent writes a coarse Goal, rehearses its add,
and the owner adds it at once. The drafting goes on in the owner's store: each pick and
each hit becomes a placed example. The bar: each thing the owner reads is a line that hyp
printed, and no agent text decides an output.

The source is `README.md`, "Before the add" and "Before the land". This skill ends where
the `/goal` request in `AGENTS.md` begins. Do not repeat that request here.

## When to use

- The owner says yes to a want. Draft its coarse add now, with steps 1 to 6.
- An agent drafts examples to place on an open Goal before its land. Each is a pick, also
  one from a `/goal` pull request, a hit, or a finer case of a line. See "Before a place".
- The owner asks to rehearse an add or a place, to see what the examples do not separate,
  or for output choices to pick from.
- Not for: the `/goal` builder, which never loads it, or a concept that feels wrong.

## Rules the owner set

Each rule is the owner's, 2026-12-05, unless it names another date.

- **At the owner's yes, a coarse add.** A want that the owner accepts enters the store at
  once, as an ordinary Goal with few lines. It does not wait in a page, a memory or a
  folder: five accepted wants were missed that way. Owner, 2026-12-06: "agree with Upstream
  direction". Drafting then refines it by place and withdraw. Owner: "keep place and
  withdraw". Lines are fixed at the add, so a line that must change needs a new Goal.
- **The owner decides what an output shows.** Never pick between two outputs. Show both
  real outputs, plus H0's, and ask.
- **One rule cuts each check, and the owner may edit it.** You write only how to look (`do`,
  `look`), never what to see. `rehearse.py cut` picks each check from real output. The owner
  reads the checks and may edit or remove any of them. Owner: "agree with your
  recommendation, 2 and 3 together", and "2. accept" on a computed cut.
- **Switched builds never run in the owner's store.** They run only at a `hyp try`, or in
  a scratch store that no one keeps (pinned-row-Q2). Only reads name `~/.hyp`: `status`,
  `show`, `log` and `get`. `--store ~/.hyp` only copies it, and the acts go to the copy.
- **A row counts as pinned when a check fails on H0 or on a switched build**
  (pinned-row-Q1). In a Goal on hyp, a do + look pair's shape names its state, command or
  move row. A switched build pins each rule row and guard check (pinned-row-L9,
  example-check-Q7).
- **"No choice found" proves nothing.** It never reaches the owner as evidence. Name that
  switched build, and say that the search proves nothing.
- **The app's own tests never count for a Goal line.** They are the builder's check.
- **Each "each" or "every" word of a line gets a relation example**, and so does a word
  like them, such as "any". Write it at the rehearsal, before any build, so the builder
  does not pick its own test. Its look runs a fixed list of inputs and prints whether the
  relation holds, for example how many checks share one hash. A relation is only as wide
  as its list. Owner, on where a line's "every" word is tried: "agree with your lean",
  which was examples written at the rehearsal.
- **Each pick and each hit becomes a placed example before the land.** A hit is an input
  where a relation breaks on a build. Rehearse the place when the owner picks, so the owner
  places it then. See "Before a place". Owner, on Goal 1: "go with route P". No reviewer
  reads the code in a normal Goal run: a defect that no example catches comes back as a
  new Goal.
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
wants. You write it before the coarse add, for three reasons:

- Each check is real output, not text that someone imagined.
- It shows that each check can be met. Otherwise only the unwatched `/goal` run would find
  that the Goal is impossible.
- Its switched builds find what the examples do not decide, while the owner can still
  pick. The `/goal` request says "Ask the owner nothing".

It is never a candidate, and never runs in the owner's store. The `/goal` builder never
sees it. Only its output counts. Keep it in the scratch folder, with its source.

## Steps

Work in a scratch folder, such as `plans/spikes/NAME/`. `scripts/rehearse.py` runs each
mechanical step; its header lists each command. Show the owner the lines it prints, never
a summary of them. A step marked **Not yet run on a real Goal** comes from `README.md` and
a toy run only: follow it, and report what it did.

### At the owner's yes: the coarse add

Steps 1 to 6 make one add for the owner to run at once. Keep it coarse: examples come in
later by place, but lines are fixed at the add.

1. **Get the judge.** Build a hyp from `main` with the first command under "Build and
   test" in `AGENTS.md`. Run `HYP_STORE=~/.hyp hyp log` with it. When it prints an owner
   act, take that act's `hyp=H`, never one from a `past` line. Then run
   `HYP_STORE=~/.hyp hyp get H ./judge`. When `hyp log` prints `when: no acts`, with only
   `past` lines under it, this hyp reads no act of the store. The hyp you built is then the
   judge: copy it to `./judge/hyp`. The owner adds with that same binary. Every step runs
   `./judge/hyp`. An add by a hyp that no owner act names needs `--new-hyp`, unless it is
   the store's first act. Give `scratch` the same flags as the owner's add.
2. **Draft the words and lines with the owner.** Take the words from what the owner said
   yes to. Write one line for each part the owner accepted, and cite the decision. A part
   that H0 lacks is a gap line; a part that H0 already does is a guard line. The owner
   keeps or edits each line. Then write one probe for each line with `rehearse.py probe DIR
   --key line-N/NAME`: its inputs, its `do` steps and one `look`, and no check. A `do` step
   sets up a state, such as an add before a status. The `look` prints each thing the line
   names: an exit code, a refusal, two hashes that must be equal. A probe needs no `do`
   when its `look` shows the line alone. Give each probe `--words`: what it shows, in the
   owner's words. For each "each" or "every" word of a line, or a word like them, write
   one more probe: its relation example. Its look runs the fixed list and prints one line
   that counts where the relation holds, such as `names greeted: 3 of 3`.
3. **Write a trial build** when no build prints the wanted output yet. Try each probe on
   it and on H0 with `rehearse.py try`.
4. **Make switched builds.** A switched build is a copy with exactly one line changed. Write
   each one into one list file, and make them all with `rehearse.py switch --list FILE`.
   Its `old` is a whole line, or a part that the file holds only once. There are two kinds,
   and the coarse add needs only the breaking builds:
   - A keeping build changes a place where the trial build prints by chance: a word, an
     order, a value. It keeps every line. Each one is a choice for step 7, or free for the
     builder under rule C. Make keeping builds after the add.
   - A breaking build changes one part of one line, as the line's words state it. Make
     one for each part of each line, and name the part. In a Goal on hyp, a rule row or a
     guard check is such a part. A relation word is a part too: its breaking build keeps
     one input and breaks the rest, such as a build that greets only Ann. List a part with
     no breaking build yet under `unchecked`: it has no check.
   - A part is free for the builder when its line gives the rule and leaves the shape to
     the builder. It gets no breaking build, because a check written from your reading
     only tests your reading. List it under `free`, with why. Owner, on Goal 1's spec
     rows: "for the 'free for the builder', yes, become a case".
   - Not yet run on a real Goal: make one switched build of H0 for each guard line, under
     `h0_break`. A guard check must fail on it, or nothing shows that the check can fail.
5. **Cut the checks.** `rehearse.py cut --list FILE`, with `--guard line-N` for each guard
   line, tries each probe on every build, and applies rule A on whole words, as a `see`
   holds. It writes the probes, each check as a `see`, then tries them on every build
   again. It names each breaking build that no check fails on, and why:
   - "its output is the same as the trial build's": the probe does not look where the build
     changes. Change the probe's look, for example to print an exit code.
   - "no output line holds what it changes": the change hides in a masked value or in an
     order. Make the look show it, for example number each hash by its first appearance.
   `no check: KEY is left out` means another probe fails on each breaking build. For a
   relation example, add the breaking build of its relation word, from step 4.
   Never drop a breaking build to make the cut pass. Repeat until it prints `mismatches:
   none` and names no such build.
6. **Rehearse the add in a scratch store.** Run it from the root of the app's repository,
   with the base as a commit hash. From a subfolder, hyp reads only that subfolder of a
   commit, so H0 is another build. `rehearse.py scratch --list FILE` adds the Goal in a new
   store as `owner`, runs the trial build and each switched build, reads status, and
   deletes the store. When an example has a point, give `--store ~/.hyp`: the scratch
   store starts as a copy, and its reads print a `past` line for each act the judge skips.
   It prints the Goal's name by the owner's rule: blank the name in the add event, take its
   sha256, and spell its first 4 bytes as a proquint. Owner, on the move-37 naming report:
   "agree with your proposal on the goal name". `--name` is only a placeholder. The name
   holds only for the exact add: the same words, lines, examples, base, hyp and flags. Give
   the owner `HYP_STORE=~/.hyp HYP_ACTOR=owner ./judge/hyp add NAME` with the scratch's
   arguments, its examples in a folder that stays, and each check as hyp printed it. The
   owner makes the add in `~/.hyp` at once. You never make it.

### After the add: drafting by place

The Goal is open in the owner's store: read it with the hyp that its add names. Each pick
becomes an example by "Before a place".

7. **Capture each choice, and show the page.** Make the keeping builds of step 4 first. A
   choice is a keeping build whose consequence a run shows (rule C), asked at the level of
   rule B. `rehearse.py choice` tries one probe on the trial build, the switched build and
   H0. Then `rehearse.py page` writes the picks page. The page holds no pick and no lean.
   A row of verdicts heads each choice, and a mark shows each line and word that differs
   between A and B.
8. **Record each answer.** Not yet run on a real Goal. `rehearse.py pick CHOICE.json --words
   TEXT` keeps the owner's answer in the owner's words. Write the page again to show it. A
   picked keeping build becomes a breaking build of its line. Then rehearse its place.
9. **Fold the picks into the trial build.** Change it so that it prints every pick, and keep
   the old one beside it. Run `switch --list` again, since each switched build is a copy of
   the trial build. Then cut again.
10. **Show the consequences of the picks.** A pick can reach outputs that no choice showed.
    Look in each command that prints the same kind of line, and at each two picks that touch
    one output. Read a temp copy of `~/.hyp` with the trial build. When the owner states a
    rule with a pick, try every command against it, `get` and `show` too. Owner, on a skip:
    "if you 'skip', you need to skip in both 'store' level and 'query' level". On Goal 1,
    the add's name check still saw the skipped acts, and `get` still gave back their builds
    and hyps. Before you ask, check two things. When the pick's own words already say the
    output, record it under that pick. When an owner decision already answers it, cite that
    decision. Ask only what neither decides. Owner, on such a question: "why do you need to
    ask me, is there anything I don't see yet?"
11. **Show the checks page.** `rehearse.py checks-page` writes it from the cut's report and
    the list file: each line's checks as hyp printed them, the breaking builds each one
    fails on, each part free for the builder or not checked, and the owner's answers. The
    owner edits or removes checks there. A placed example cannot change: an edited check is
    a new example to place, and the old one is withdrawn.

When the owner changes the method, write the page again at once, in the new method. Owner,
on a page that kept the old method: "shouldn't you rewrite the HTML, instead of just put
wrong scope question?"

## Before a place

Goal 1's place of four examples ran these steps once, by hand.

1. Write each example from one pick, one hit, or a finer case of a coarse line, with the
   owner's words. Write its look with `rehearse.py probe --key`. Cut its checks: a build
   that prints the pick is `--trial`, and one that does not is a `--break` of its line.
   Not yet run on a real Goal: a pick from a `/goal` pull request names one of its
   choices. Start from that choice's draft in the body, under the line it names. When the
   body gives only prose or no line, write the draft, and name the line you chose. The
   candidate is `git archive` of the head commit: a try of it must print the PR's build.
   Each switched build is that commit with the choice's change. Make a change of more than
   one line by hand, and give it to `cut` as `--break line-N=DIR`.
2. Try each example on H0. A gap example must fail there, and a guard example must be met.
3. Try each one on the candidate. Show the owner each line that hyp prints.
4. When one fails on the candidate, try it on a copy of the candidate with the fix. This
   shows that the example can be met. The builder writes the real fix.
5. Copy `~/.hyp` to a temp folder COPY. Run
   `HYP_STORE=COPY HYP_ACTOR=owner ./judge/hyp place NAME --examples DIR`. Never copy the
   place line that status prints: it names `~/.hyp`. Show the place line or the refusal,
   then the status of the copy.
6. Not yet run on a real Goal: when a placed example replaces a coarse example, withdraw
   the coarse one on the same copy, after the place:
   `HYP_STORE=COPY HYP_ACTOR=owner ./judge/hyp withdraw NAME line-N/KEY --why TEXT`. hyp
   refuses a withdraw that empties a line, so the place comes first.
7. Only the owner places and withdraws in `~/.hyp`. Status then reads `open no candidate`
   until the owner starts the `/goal` request again, and the builder runs the new examples.

When a line must change, the owner closes the Goal and adds a new one with `--after` the
old add. `rehearse.py scratch` has no `--after`: rehearse that add by hand on a copy.

## When to stop and show the owner

- The scratch add is refused. Show the refusal line as hyp prints it.
- A land line names a switched build. Show its choice on the page. When the search finds no
  input, name that switched build and say that the search proves nothing.
- A switched build of H0 fails no guard example. Try that example's probe on H0 and on the
  switched build, and show both outputs.
- A choice has a consequence, or a pick reaches an output that no choice showed. Show it.
- The owner says the page does not show what its note says. That is a fault in the page.
  Fix it: mark what differs, or add one example per output. Do not answer with more words.
  Owner, on a note about a hyphen: "I don't see how the output you said on the HTML page
  reflect what you say. I see B just output additional line compare to A".

## Done when

At the coarse add:

- The last `rehearse.py cut` printed `mismatches: none`, and named no breaking build that
  no check fails on.
- Each part of each line has a breaking build, or the checks page or the reply lists it as
  free for the builder or not checked.
- The last `rehearse.py scratch` ran from the repository root, printed no refusal, and
  printed one land line: the trial build's.
- Each guard line has a switched build of H0 that a guard example fails, or the owner saw
  both outputs.
- Each "each" or "every" word of a line, or a word like them, has a relation example, or
  the reply lists it as not checked.
- The reply gives the owner one add command, with the base as a commit hash and the name
  that the scratch printed.

Before the land:

- Each land line of a keeping build has a choice on the page, or a search named as proving
  nothing. Each choice and consequence has the owner's pick, in the owner's words, or
  waits on the page.
- Before a place: each example failed or was met on H0 as its kind says, and the place on
  the copy printed no refusal. So did each withdraw of a coarse example that it replaces.

Always:

- No command wrote to `~/.hyp`.
- The reply gives the pages, the last scratch summary, each step marked "Not yet run on a
  real Goal" that ran, and what was not verified.

## Voice

Write each sentence the owner reads in ASD-STE100 Simplified Technical English: one main
clause, 25 words or fewer. Keep hyp's words exactly as `hyp spec` prints them.

## Resources

- `scripts/rehearse.py`: one command per mechanical step; Python 3 standard library, macOS
  and Linux. Its header gives each usage line, the list file's form (its `dir` must be a
  new folder) and each exit code. No HYP_ variable of your environment reaches the judge.
- `probe`, `search` and `cut` write the judge's example form. When that form changes, `try`
  refuses a probe with `unknown section`, and the script must change with it.
- `cut --store DIR` and `scratch --store DIR` work on a temp copy of DIR, and never write
  DIR. `switch --list FILE` makes again each build that an earlier `switch --list` made.
- Tests: `python3 -m unittest discover -s scripts/tests`, from the skill folder (Go needed).
