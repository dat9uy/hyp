# The coarse add

Read this for `add`, or when the owner says yes to a want. It makes one add that the owner
runs at once. Keep the Goal coarse: examples come in later by place, but lines are fixed
at the add. Get the judge first, as `SKILL.md` says. Its rules hold here.

## The trial build

A trial build is a throwaway copy of the app, changed until it prints what the Goal
wants. You write it before the add, for three reasons:

- Each check is real output, not text that someone imagined.
- It shows that each check can be met. Otherwise only the unwatched `/goal` run would find
  that the Goal is impossible.
- Its switched builds find what the examples do not decide, while the owner can still
  pick. The `/goal` request says "Ask the owner nothing".

It is never a candidate, and never runs in the owner's store. The `/goal` builder never
sees it. Only its output counts. Keep it in the scratch folder, with its source.

## Steps

1. **Draft the words and lines with the owner.** Take the words from what the owner said
   yes to. Write one line for each part the owner accepted, and cite the decision. A part
   that H0 lacks is a gap line; a part that H0 already does is a guard line. The owner
   keeps or edits each line. Then write one probe for each line with `rehearse.py probe DIR
   --key line-N/NAME`: its inputs, its `do` steps and one `look`, and no check. A `do` step
   sets up a state, such as an add before a status. The `look` prints each thing the line
   names: an exit code, a refusal, two hashes that must be equal. It prints them in the
   app's own lines, as `SKILL.md` says. A probe needs no `do` when its `look` shows the
   line alone. Give each probe `--words`: what it shows, in the owner's words. For each
   "each" or "every" word of a line, or a word like them, write one more probe: its
   relation example. Its look runs the fixed list, and prints the app's own lines for each
   input, such as `hi, Ann` and `hi, Bo`.

   With a want item, the want's text gives the Goal's words. Write one line for each part,
   and cite the ids in its `rests_on`. Read the whole data file and each page it names,
   the later wants too. No line may take an output that a later want owns. Show the
   owner each part that rests on an item not tagged Owner said, with the trial build's
   output under that reading. A case that no part names goes under "Not covered" in the
   reply, not into a new line.

   When the want item has `needs`, first write one probe for each want it needs. Its look
   prints a line that only that want made. Try it on H0. When H0 does not print the line,
   stop and show the try: that want has not landed.
2. **Write a trial build** when no build prints the wanted output yet. Try each probe on
   it and on H0 with `rehearse.py try`.
3. **Make switched builds.** A switched build is a copy with exactly one line changed. Write
   each one into one list file, and make them all with `rehearse.py switch --list FILE`.
   Its `old` is a whole line, or a part that the file holds only once. There are two kinds,
   and the add needs only the breaking builds:
   - A keeping build changes a place where the trial build prints by chance: a word, an
     order, a value. It keeps every line. Each one is a choice for the picks page, or free
     for the builder when no run shows a consequence of it. Make keeping builds after the
     add.
   - A breaking build changes one part of one line, as the line's words state it. Make
     one for each part of each line, and name the part. In a Goal on hyp, a rule row or a
     guard check is such a part. A relation word is a part too. Make one breaking build
     for each input of its list, which breaks that input alone, such as a build that
     greets all but Bo. The cut keeps a check for each input that a breaking build
     breaks, so the relation stays as wide as its list. List a part with no breaking
     build yet under `unchecked`: it has no check.
   - A part is free for the builder when its line gives the rule and leaves the shape to
     the builder. It gets no breaking build, because a check written from your reading
     only tests your reading. List it under `free`, with why.
   - A guard line needs two kinds of switched build. Its breaking builds go under `break`,
     as copies of the trial build, so that the cut finds its checks. One switched build of
     H0 goes under `h0_break`, for the scratch. A guard check must fail on it, or nothing
     shows that the check can fail.
4. **Cut the checks.** `rehearse.py cut --list FILE`, with `--guard line-N` for each guard
   line, tries each probe on every build, and applies "A check holds both sides" of
   `SKILL.md` on whole words, as a `see` holds. It writes the probes, each check as a
   `see`, then tries them on every build again. So a long list runs for minutes. Give it
   `--jobs N`, and run it in the background. It names each breaking build that no check
   fails on, and why:
   - "its output is the same as the trial build's": the probe does not look where the build
     changes. Change the probe's look, for example to print an exit code.
   - "no output line holds what it changes": the change hides in a masked value or in an
     order. Make the look show it, for example number each hash by its first appearance.

   `no check: KEY is left out` means another probe fails on each breaking build. For a
   relation example, add the breaking builds of its relation word, from step 3. Never drop
   a breaking build to make the cut pass. Repeat until it prints `mismatches: none` and
   names no such build.
5. **Rehearse the add in a scratch store.** Run it from the root of the app's repository,
   with the base as a commit hash. From a subfolder, hyp reads only that subfolder of a
   commit, so H0 is another build. `rehearse.py scratch --list FILE` adds the Goal in a new
   store as `owner`, runs the trial build and each switched build, reads status, and
   deletes the store. When an example has a point, give `--store ~/.hyp`. The scratch
   store then starts as a copy, and its reads print a `past` line for each act the judge
   skips. An add by a hyp that no owner act names needs `--new-hyp`, unless it is the
   store's first act. Give `scratch` the same flags as the owner's add.
6. **Give the owner the add command.** The scratch prints the Goal's name that its add line
   printed. The name holds only for the exact add: the same words, lines, examples, base,
   hyp and flags. Give the owner `HYP_STORE=~/.hyp HYP_ACTOR=owner ./judge/hyp add` with
   the scratch's arguments, its examples in a folder that stays, and each check as hyp
   printed it. The owner makes the add in `~/.hyp` at once. You never make it.

After the add, the Goal is open. Its choices go to `references/visualize.md`, and its
picks, hits and finer examples to `references/place.md`.

## Done when

- The last `rehearse.py cut` printed `mismatches: none`, and named no breaking build that
  no check fails on.
- Each part of each line has a breaking build. Otherwise the reply lists it as free for
  the builder or not checked.
- The last `rehearse.py scratch` ran from the repository root, printed no refusal, and
  printed one land line: the trial build's.
- Each guard line has a switched build of H0 that a guard example fails, or the owner saw
  both outputs.
- Each relation word of a line, such as "each" or "every", has a relation example and a
  breaking build for each input. Otherwise the reply lists it as not checked.
- With a want item: each line cites its part's ids, and each probe of a needed want was
  met on H0.
- The reply gives the owner one add command, with the base as a commit hash and the name
  that the scratch printed.
