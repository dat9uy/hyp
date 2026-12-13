# The coarse add

Read this for `add`, or when the owner says yes to a want. It makes one add that the owner
runs at once. Keep the Goal coarse: examples come in later by place, but lines are fixed
at the add. Get the judge first, as `SKILL.md` says.

## The trial build

A trial build is a throwaway copy of the app, changed until it replies as the Goal wants.
You write it before the add, for three reasons:

- Each check is a real row, not text that someone imagined.
- It shows that each check can be met. Otherwise only the unwatched `/goal` run would find
  that the Goal is impossible.
- Its switched builds find what the examples do not decide, while the owner can still
  pick.

It is never a candidate, and never runs in the owner's store. The `/goal` builder never
sees it. Only its output counts. Keep it in the scratch folder, with its source and the
patch that makes it from H0.

## Steps

1. **Draft the words and lines with the owner.** Take the words from what the owner said
   yes to. Write one line for each part the owner accepted, and cite the decision. A part
   that H0 lacks is a gap line; a part that H0 already does is a guard line. Sort each
   fact of a part, not only the part. A part with a fact that H0 lacks and a fact that H0
   shows becomes two lines, a gap line and a guard line, before the first probe. The owner
   keeps or edits each line. Then write one probe for each line with the `probe` offer,
   `--key line-N/NAME` and one `--input PATH=FILE` for each file it takes, or with
   `rehearse.py probe --look` when it needs `do` steps: its inputs, its `do` steps and one `look`, and no check. A `do`
   step sets up a state, such as an add before a status. A probe needs no `do` when its
   `look` alone shows the line. The `look` makes one call for each part of the line. It
   shows each thing the line names: an exit code, a refusal, two hashes that must be
   equal. Give each probe `--words`: what it shows, in the owner's words. For each "each"
   or "every" word of a line, or a word like them, write one more probe: its relation
   example. Its look makes one call for each input of the fixed list, such as `$ greet
   Ann` and `$ greet Bo`. When a reply of the app names the members of the relation, take
   the list from that reply. A member that you leave out, as a state that holds other
   states, makes the words leave an output open. Make a keeping build that covers it, as
   step 2 says. When the choice shows no consequence, name the member under "Not covered"
   in your message. The owner then sees the narrower list before the add. A relation word
   on a gap line can name members that H0 already meets. Each such member needs a guard
   line. Write that guard line before the first probe, such as "Each other row keeps the
   kind that H0 gives it." It needs no probe of its own: step 4 cuts its checks from the
   relation example. Before the add, read each of those members against the words of each
   line. A member that breaks them is no guard check: it is an output that the gap line
   changes, so make the trial build change it.

   A line can add members to a set that a reply of the app lists, such as a read that
   becomes an act. Find each row that lists members of that set, such as with a grep
   of the trial build's spec for an old member. A row that lists only the old members is
   an output that the words leave open. An example is an offer row that names only the
   acts that write. Make a keeping build that lists the new members there too.

   With a want item, first run `python3
   ~/.claude/skills/hyp-rethinking/scripts/check_chain.py plans/visuals --want WANT-ID`.
   For merged wants, run it once for each want, and join their texts into the Goal's
   words, in the order that section 11 lists the wants.
   It shows the want, its parts, and each item they rest on. Under `named by`, it shows
   each other item that names the want, from any page. The want's text gives the Goal's
   words. Write one line for each part, and cite the ids in its `rests_on`. The look of
   its probe makes the call that the part names. Read each `named by` item and each later
   want of section 11. No line may take an output that a later want owns. A part that
   rests on an item not tagged Owner said becomes a choice at step 5, with `build` under
   that reading. A case that no part names goes under "Not covered" in your message, not
   into a new line.

   "Not covered" is a claim that a run decides. It holds only an output whose keeping
   build `rehearse.py choice` counts at 0, or that no one source change gives. Give that
   count, or that reason, beside each row. An output with a count above 0 is a choice.

   A build can change what hyp replies on the store that it runs on, such as how a new
   hyp reads the events that an older hyp wrote. That reply is an output that the words
   leave open. Give it a line, a choice, or a row of "Not covered" with its count or
   reason. Do not call it harmless in your message: the `/goal` builder reads only the
   Goal, so a decision that only your message holds does not reach the build.

   When `plans/spikes/WANT-ID/` existed before this rehearsal, an earlier rehearsal of
   this want left it. Keep its probes, its list file, its patch and its saved tries.
   Change only what the want, the owner or this skill changed since that rehearsal.

   When the want item has `needs`, first write one guard line for each want it needs, as
   `SKILL.md`, "A need is a guard line", says. Its probe's look makes a call whose reply
   holds only the rows of that want that this Goal uses. Try it on H0. When H0 lacks those
   rows, its base does not hold that want yet. Stop and show the try: the add waits until
   the head of `landing` holds them.
2. **Write a trial build** when no build replies as the Goal wants yet. Try each probe on
   it and on H0 with the `try` offer. Save the reply of each try in the scratch folder,
   such as with `| tee try1.out`. Keep the trial build so that one saved file makes it
   again from a fresh copy of H0, such as `diff -ruN h0 trial > trial.patch` and
   `patch -p1`. A reset, and each fold of picks, then starts from H0. Stop at the first
   failed change: a compile of a half-changed copy shows nothing. With an earlier
   rehearsal's folder, make the trial build again from the current H0 with its saved
   patch. A hunk that does not apply is a failed change. The owner's earlier picks stand,
   because the patch holds them. Show the owner each reply that differs from that
   rehearsal's saved try. Ask the owner nothing else yet. When the words leave an output
   open, such as which rows a line covers, the trial build takes one output, and step 5
   shows the others as one choice.

   Then find the open Goals that this Goal touches. The entry call with no NAME names
   each open Goal. Make the entry call with each NAME, and take its `get` offer of each
   example. Take the `try` offer with each one on H0 and on the trial build.
   Another state of a check on the trial build, or another row apart from hashes and Goal names,
   shows a reply that both Goals change. Compare the rows too, because a gap example can
   fail on both builds. Also read each open Goal's lines for a reply that this Goal's
   lines change.
3. **Make switched builds.** A switched build is a copy with exactly one source change.
   Write each one into one list file, and make them all with the `switch` offer as
   `switch --list FILE`. Its `dir` must be a new folder. There are three kinds:
   - A breaking build of a gap line is optional, because H0 is the breaking build there.
     Make one only for a part whose call H0 replies to alike, such as an exit code that
     H0 also writes. It goes under `break`, as a copy of the trial build, with its line and
     its part.
   - A guard line needs two kinds of switched build. Its breaking builds go under `break`,
     as copies of the trial build, one for each part of the line. A relation word on a
     guard line gets one breaking build for each input of its list. One switched build of
     H0 goes under `h0_break`, for the cut and the scratch. A guard check must fail on it,
     or nothing shows that the check can fail.
   - The guard line of a relation's members needs only the switched build of H0, at one
     member that the relation example calls. Its guard checks hold all the rows of each
     call, so a breaking build of each member adds nothing.
   - A keeping build keeps every line and replies otherwise. It is a variant of a row, as
     `SKILL.md` says, or another output that the words leave open, or that a decision item
     or the owner names. Make the variants after the add, as `references/visualize.md`
     says. Make the other outputs before the add, as step 5 says. Before its choice, read
     each row that it changes against the words of each line and the items they rest on.
     A row that an Owner said item or a reply excludes makes it a breaking build: move it
     to `break`. A row that only your reading of a word excludes stays a choice. For
     example, a line says that each move goes from a state to a state. A move row that
     names no state then breaks that line.

   A part is free for the builder when its line gives the rule and leaves the shape to the
   builder. Write no breaking build for it, because a check written from your reading only
   tests your reading. List it under `free`, with why. The checks page shows it, so the
   owner can cut its words out of a check. List a part with no check yet under `unchecked`.
4. **Cut the checks and rehearse the add with the `rehearse` offer.** Take it from the
   root of the app's repository, with H0 as `--base` and a commit hash. Give it each probe
   folder, the trial build as BUILD and each switched build as SWITCHED. It tries, cuts,
   gives each build its part and adds the Goal in a scratch store, by rules rehearse/1 to
   rehearse/7 of `hyp spec`. Each `state stop` row of its reply is a stop:
   - `stop keep`: the build is an output that the words leave open. Give it a choice at
     step 5, or move it to `break` and grow the probe until a check fails on it.
   - `stop lines`: the build breaks more than one line. Show the row, as `SKILL.md` says
     for `failed outside its line:`.
   - `stop no-check`: grow the probe of that line until it gets a check.
   - `stop base-refuses`: H0 refuses that call of the draft, before its last call, as a
     command it lacks, so the draft gets no check. Set up its state with calls that H0
     takes.
   - `stop no-call`: the line names that call, and no check of the line reads its reply.
     Grow the probe of that line with the call until a check holds its call row. Give
     `--program PATH` when the app's program is not hyp.
   - `stop refused` and `stop lands`: show the row, as `SKILL.md` says.
   - `stop keep` and `stop lands` on one build: it is a choice at step 5.

   The `state part` rows name the line that each build breaks. The `line` of a `break`
   entry is not read here, so check each `state part` row against it.

   Its `state cut` rows are the checks, and its `state add` row is the add command of
   step 7. With `--page`, its `state page` rows are the checks page and the picks page.
   Cut again into a new folder after each change.

   The offer does not carry three cases: an example with a point, a guard line, and a
   relation example whose members H0 already meets in part. For them, use the program's
   cut below and the scratch of step 6.

   **The program's cut.** Run `rehearse.py cut --list FILE`, with `--guard line-N` for each
   guard line. It tries each probe on every build, and splits each reply at its
   `$ COMMAND` rows.
   - On a gap line, each call whose rows differ on H0 gets one check, by rules cut/1 to
     cut/4 of `hyp spec`.
   - A breaking build of a gap line that no such check fails on gets the fewest more checks
     that fail on it.
   - On a guard line, the cut keeps the fewest checks that fail on every breaking build.
   - Each check holds on the trial build and on each keeping build, on whole words, as a
     `see` holds.
   - Give `--relation line-N/KEY=line-M` for each relation example line-N/KEY whose
     members H0 already meets in part. line-M is their guard line from step 1. Each call
     of that example that H0 replies to alike becomes a guard check of line-M: its
     `$ COMMAND` row and all its rows. The cut writes them to the probe line-M/KEY. The
     list file does not give this flag, so give it beside `--list`.

   A long list runs for minutes. Give it `--jobs N`, and run it in the background. It
   names each line and each breaking build that no check fails on, and why:
   - `no call of its probes replies otherwise on H0`: no call of the look reaches the gap.
     Make the call that the line names.
   - `a guard line takes its checks from its --break builds`: add the guard line's breaking
     builds, from step 3.
   - `its output is the same as the trial build's`: the probe does not look where the build
     changes. Change the probe's look, for example to show an exit code.
   - `no output row holds what it changes`: the change hides in a masked value or in an
     order. Make the look show it, for example number each hash by its first appearance.
     It can also mean that H0 writes the changed row alike: that fact belongs on a guard
     line.
   - `KEY: no check for CALL: WHY`: a keeping build replies to CALL otherwise. No start of
     the check holds on it and fails on H0. A keeping build that changes a part the line
     names is a breaking build. Move it to `break`.

   Outside a relation example, a call that H0 replies to alike gets no check. When the
   owner wants a part of that call pinned, add a breaking build for it, from step 3. `no
   check: KEY is left out` means that KEY needs no check. Never drop a breaking build to
   make the cut pass. Repeat until the cut gives `mismatches: none` and names no such line
   or build.
5. **Show the picks that the checks hold.** A check can hold rows that the owner picks,
   such as the words of a row or the name of a command. It can also hold the rows that a
   line covers. Show such rows on the picks page before the scratch add. Make one keeping
   build for each other output that the words leave open, or that a decision item or the
   owner names. Give each keeping build of one question to the same `choice`. When none is
   named, give `choice` no `--switched`. Give no `--of`: it names only an earlier pick
   that a choice follows from. Capture each with `rehearse.py choice`, and write the page
   with `rehearse.py page` and no `--pr`, as `references/visualize.md` says. The owner
   picks as `N=build`, `N=s2` or `N="words"`. Fold the pick into the patch of the trial
   build, and make it again from H0. In the list file, take out the entry of a picked
   switched build. Move each build of the choice with another output than the pick to
   `break`. Give it the line of its draft and the part that the pick decides. Under
   `keep`, the cut would drop the picked rows from each check. Remove the list's `dir` and
   run `switch --list` again, since each switched build is a copy. Then cut again.

   With the `rehearse` offer, fold the pick the same way. Copy the choice's draft into a
   probe folder, with its key set to the line of the choice and its build call taken out.
   For a pick of a switched build or of words, change the trial build first. Take the offer
   again with the same other builds. Each build with another output than the pick must then
   get `breaks line-N` in its `state part` row.
6. **Rehearse the add in a scratch store**, after the program's cut. The `rehearse` offer
   did this at step 4. Run it from the root of the app's repository,
   with the base as a commit hash. From a subfolder, hyp reads only that subfolder of a
   commit, so H0 is another build. Run `rehearse.py scratch --list FILE`. When an example
   has a point, give `--store ~/.hyp`. The scratch store then starts as a copy. Give
   `scratch` the same flags as the owner's add. Each `break` entry of the list names its
   line. When its build fails a check of another line, the scratch names that check under
   `failed outside its line:` and exits 1. Stop and show it, as `SKILL.md` says.
7. **Give the owner the add command.** The scratch gives the Goal's name from the reply of
   its add. The entry call with no NAME offers `add` to the owner. Write that offer
   into `add.sh` in the scratch folder as OFFER, with `"$D/judge/hyp"` for `hyp`. Give it
   the scratch's arguments, its examples in a folder that stays, and each check as the cut
   wrote it. The script starts at the repository root,
   as step 6 says. Name it by its absolute path in your message, because the owner's
   shell may stand in another folder.

   After the `rehearse` offer, show the checks page of its `state page` rows. After
   the program's cut, write the checks page with `rehearse.py checks-page`, from
   the cut's report, with the name that the scratch gave. It shows each guard check of a
   relation example under its guard line. Under each check it names each switched build
   of H0 that the check fails on, with its source change, and it marks a check that no
   build fails. The owner reads each one, and may edit or remove it, before the add.

   The script keeps the whole reply in `add-reply.txt`, shows it, and exits with
   hyp's code:
   ```sh
   D=$(cd "$(dirname "$0")" && pwd)
   cd ROOT || exit 3
   OFFER >"$D/add-reply.txt" 2>&1
   s=$?
   cat "$D/add-reply.txt"
   exit $s
   ```
   ROOT is the absolute path of the repository root. The owner makes the add at once.

After the add, the Goal is open. Its choices go to `references/visualize.md`, and its
picks, hits and finer examples to `references/place.md`.

## Done when

- Each look pipes a call only into a mask of a value. No look drops a row with `grep`,
  `head`, `tail` or `sed -n`. Check every look at once, before you show the owner any.
- With the `rehearse` offer, its last reply holds no `state stop` row, or the owner saw
  each one. Its last reply holds no `state stop lands` row for a build of a choice that
  the owner picked, apart from a choice that counted 0 differing rows. With the program's
  cut, it gave `mismatches: none`, and named no line or
  breaking build that no check fails on.
- Each gap line has a check for each call that its parts name. Each part of a guard line
  has a breaking build. Otherwise your message lists the part as free for the builder.
  No part that a line names stays without a check, as `SKILL.md`, "The trial grows
  toward the words", says.
- The last scratch of step 6 ran from the repository root, gave no refusal, and gave
  one land row: the trial build's. It exited 0, or the owner saw each row of its
  `failed outside its line:` block before the add.
- Each guard line has a switched build of H0 that a guard example fails, or the owner saw
  both outputs.
- Each relation word of a line, such as "each" or "every", has a relation example with one
  call for each input. On a guard line, each input has a breaking build too. Each member that a reply of the app names, and
  that the list leaves out, is a choice on the picks page or a row of "Not covered".
- Each relation example whose members H0 already meets in part went to the cut with
  `--relation`. Its guard line has a switched build of H0 that one of its guard checks
  fails, and the checks page names that build under the check. The owner saw those checks
  on the checks page before the add.
- After the program's cut, no check on the checks page is marked "No build fails this check", or your message
  names each such check and says why no one source change breaks it.
- Each row of "Not covered" gives the count of its keeping build, or says that no one
  source change gives its output.
- With a want item: each line cites its part's ids, and each want it needs has a guard
  line whose probe was met on H0.
- Each pick that the checks hold reached the owner on the picks page before the scratch
  add. No question whose options differ in a reply reached the owner in chat.
- Your message names `add.sh` by its absolute path.
- Your message names each reply that this Goal and an open Goal both change, with the try
  or the line that shows it. Otherwise it says that no try and no line shows one.
- Your message gives the owner one add command, with the base as a commit hash and the
  name that the scratch gave.
