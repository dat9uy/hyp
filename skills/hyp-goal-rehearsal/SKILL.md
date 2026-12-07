---
name: hyp-goal-rehearsal
description: "Draft a coarse hyp Goal at the owner's yes to a want, and rehearse its add so the owner adds it at once; then rehearse each place of more examples before its land. A trial build prints the output first. Switched builds, each a copy with one line changed, either keep every line or break one. One rule cuts each check from real output: what the trial build and every keeping build print, and a breaking build does not. A scratch store that no one keeps shows each land line. Pages show the owner each choice, with its consequence, and each line's checks to edit. Use when the owner says yes to a want or gives the id of a want item from a rethink page, when an agent drafts a hyp Goal's words, lines and examples before the add, drafts examples to place on an open Goal before its land, or when the owner asks to rehearse an add, to find what the examples do not separate, or for output choices to pick from. Not for the /goal builder of an added Goal, which AGENTS.md guides and which never loads this skill. Not for rethinking a concept, which hyp-rethinking owns."
argument-hint: "[add [WANT-ID] | visualize #N | place #N 1=build 2=s2 3=\"words\"]"
metadata:
  version: 0.12.0
---

# Goal rehearsal

The owner says yes to a want. A drafting agent writes a coarse Goal, rehearses its add,
and the owner adds it at once. The drafting goes on in the owner's store: each pick and
each hit becomes a placed example. The bar: each thing the owner reads is a line that hyp
printed, and no agent text decides an output.

The source is `README.md`, "Before the add" and "Before the land". This skill ends where
the `/goal` request in `AGENTS.md` begins. Do not repeat that request here. It is not for
the `/goal` builder, which never loads it, or for a concept that feels wrong.

## Select a flow

The text after the skill name selects one flow. Read that flow's file in `references/`,
and only it.

| What the owner gives | Flow | Read |
|---|---|---|
| `add`, `add WANT-ID`, or a yes to a want in this conversation | The coarse add | `add.md` |
| `visualize #N`, or a request for output choices | The picks page | `visualize.md` |
| `place #N PICKS`, picks in words, a hit, or a finer case | The place | `place.md` |
| `place #N` with no picks | The picks page, then ask | `visualize.md` |

- `#N` is a `/goal` pull request. Its Goal is NAME of the branch `feat/goal-NAME`. With no
  `#N`, the flow works on the Goal that this conversation drafts, and on its trial build.
- Each pick is `N=WHAT`. N is the number of a choice on the picks page. WHAT is `build`,
  the name of a switched build such as `s2`, or the owner's own words in quotes. Each is
  a name that the page shows. Keep each pick as the owner typed it.
- `WANT-ID` names a want item in section 11 of a rethink page's data file, under
  `plans/visuals/`. That item is the owner's yes. Read it, its parts and each item they
  rest on from the data files, never from a drawn page.
- `add` with no want in this conversation: ask the owner which want, in plain text.
- Any other request: take the flow that ends where the owner wants. A rehearsal of an add
  is `add`, and a question on what the examples do not separate is `visualize`.

## Every flow

- **Work in a scratch folder**, such as `plans/spikes/NAME/`. `scripts/rehearse.py` runs
  each mechanical step; its header lists each command. Show the owner the lines it
  prints, never a summary of them.
- **Get the judge first.** Build a hyp from `main` with the first command under "Build and
  test" in `AGENTS.md`. Run `HYP_STORE=~/.hyp hyp log` with it. When it prints an owner
  act, take that act's `hyp=H`, never one from a `past` line. Then run
  `HYP_STORE=~/.hyp hyp get H ./judge`. When `hyp log` prints `when: no acts`, with only
  `past` lines under it, this hyp reads no act of the store. The hyp you built is then the
  judge: copy it to `./judge/hyp`. Every step runs `./judge/hyp`, and the owner's acts use
  that same binary.
- **The rules below hold in every flow.**

## Rules the owner set

Each rule below is the owner's. Do not drop or weaken one.

- **At the owner's yes, a coarse add.** A want that the owner accepts enters the store at
  once, as an ordinary Goal with few lines. A want that waits in a page, a memory or a
  folder gets lost. A want item of a rethink page is the one exception: it waits until
  each want it needs has landed, and the chain check of `hyp-rethinking` lists it on each
  run. Drafting then refines the Goal by place and withdraw. Lines are fixed
  at the add, so a line that must change needs a new Goal.
- **The owner decides what an output shows.** Never pick between two outputs. Show both
  real outputs, plus H0's, and ask.
- **One rule cuts each check, and the owner may edit it.** You write only how to look (`do`,
  `look`), never what to see. `rehearse.py cut` picks each check from real output. The owner
  reads the checks and may edit or remove any of them.
- **Switched builds never run in the owner's store.** They run only at a `hyp try`, or in
  a scratch store that no one keeps. Only reads name `~/.hyp`: `status`, `show`, `log`
  and `get`. `--store ~/.hyp` only copies it, and the acts go to the copy.
- **A row counts as pinned when a check fails on H0 or on a switched build.** In a Goal
  on hyp, a do + look pair's shape names its state, command or move row. A switched build
  pins each rule row and guard check.
- **"No choice found" proves nothing.** It never reaches the owner as evidence. Name that
  switched build, and say that the search proves nothing.
- **The app's own tests never count for a Goal line.** They are the builder's check.
- **Each "each" or "every" word of a line gets a relation example**, and so does a word
  like them, such as "any". Write it at the rehearsal, before any build, so the builder
  does not pick its own test. Its look runs a fixed list of inputs, and prints the app's
  own lines for each input. A relation is only as wide as its list.
- **Each pick and each hit becomes a placed example before the land.** A hit is an input
  where a relation breaks on a build. Rehearse the place when the owner picks, so the owner
  places it then. No reviewer reads the code in a normal Goal run: a defect that no
  example catches comes back as a new Goal.
- **Words.** Never call a build "wrong" or "right". `build` is the build that prints what
  the Goal wants now. With `#N` it is the candidate of the pull request, and otherwise the
  trial build. A switched build is a copy with one line changed, named such as
  `s2`. A choice is one input, numbered on the picks page, with the outputs of `build`, of
  a switched build and of H0. "Pair" means only the do + look pair, as `pair=H` prints it.
  Do not use "demo".

## What a check is, and what reaches the owner

Four rules decide what a look prints, what a check holds and what the owner sees.

- **A look prints the app's own lines.** The owner can judge a line that the app printed.
  The owner cannot judge your reading of it. In a Goal on hyp, the app is hyp. hyp prints
  all that a look writes, its errors too, and `exit N` for its last command. So print the
  exit code after each command but the last, such as
  `hyp add ...; echo "exit $?"; hyp status`. A look may print a command before it runs
  it, such as `$ hyp add ...`. It prints nothing else of yours: no sentence, and no yes,
  no or count that a script decides. A look sends no output to a file, because hyp then
  cannot print it. A command that only sets up a state goes in `do`. A look may pipe a
  command with `2>&1` into a mask of a value, such as a hash. The rest of the line stays
  as the app printed it. An example names no path outside its own folder, because a
  placed example must run the same on each machine. Make such a path from `$PWD` in a
  `do` step.
- **A check holds both sides.** A check belongs to a line when it fails on a build that
  breaks the line, and holds on every build that keeps it. A check that holds a value no
  line decides, such as a hash, fails on a keeping build: the cut masks that value.
- **Ask at the level of the want.** A question names a command and the line that a reader
  sees, such as "What does `hyp add` print for an example with no check?". It names no
  inner part of the code, such as a step or a field. It gives no reason that a line on the
  page does not show. The owner decides what a reader sees, not how the code makes it. For
  a value that a function derives, such as a hash, ask about its inputs, never about two
  values. Two hash values do not show the owner what differs, so the owner cannot pick.
- **Ask only with a consequence.** A choice reaches the owner only with what a reader or
  a later act does differently, shown by a run. Without it, the owner sees the difference
  but not why it matters. Two outputs that differ only in hashes or Goal names show no
  consequence, because the owner cannot pick between two names. Each fact in a choice's
  note is a line that one build prints and the other does not. A line that both builds
  print is no fact of the choice. For a fact with no such line, add a command to the look
  that prints one, or leave the fact out. A choice with no consequence found goes to the
  builder, who lists it in the pull request, as the `/goal` request says.

## When to stop and show the owner

- The scratch add is refused. Show the refusal line as hyp prints it.
- A land line names a switched build. Show its choice on the page. When the search finds no
  input, name that switched build and say that the search proves nothing.
- A switched build of H0 fails no guard example. Try that example's probe on H0 and on the
  switched build, and show both outputs.
- A choice has a consequence, or a pick reaches an output that no choice showed. Show it.
- The owner says the page does not show what its note says. That is a fault in the page.
  Fix it: mark what differs, or add one example per output. Do not answer with more words.

## Done when, in every flow

- The flow's own "Done when" list holds.
- No command wrote to `~/.hyp`.
- Each look prints only the app's own lines, each command it runs and each exit code. So
  each output line on a page is a line that the app printed.
- Before a picks page reaches the owner, `rehearse.py page` printed a count above 0 for
  each choice on it. You named the line that differs for each choice. You checked this
  from the choice files and the count, not from a screenshot of the page.
- The reply gives the pages, the last scratch summary as `rehearse.py` printed it, and
  what was not verified. It shows each output only as the lines that the try printed,
  never as your summary of them.

## Voice

Write each sentence the owner reads in ASD-STE100 Simplified Technical English: one main
clause, 25 words or fewer. Keep hyp's words exactly as `hyp spec` prints them.

## Resources

- `references/add.md`: the trial build, the switched builds, the cut and the scratch add.
- `references/visualize.md`: the choices and the picks page, from a pull request or from
  the trial build.
- `references/place.md`: the picks, the examples, the place on a copy and the checks page.
- `scripts/rehearse.py`: one command per mechanical step; Python 3 standard library, macOS
  and Linux. Its header gives each usage line, the list file's form (its `dir` must be a
  new folder) and each exit code. No HYP_ variable of your environment reaches the judge.
- `probe`, `search` and `cut` write the judge's example form. When that form changes, `try`
  refuses a probe with `unknown section`, and the script must change with it.
- `probe --input` refuses a file with a line such as `-- words --`, since the example form
  reads it as a section. Put a mark, such as `>`, before each line of the file, and take
  the mark off in a `do` step.
- `cut --store DIR` and `scratch --store DIR` work on a temp copy of DIR, and never write
  DIR. `switch --list FILE` makes again each build that an earlier `switch --list` made.
- Tests: `python3 -m unittest discover -s scripts/tests`, from the skill folder (Go needed).
