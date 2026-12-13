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
   that H0 lacks is a gap line, and a part that H0 already does is a keep line. Sort each
   fact of a part, not only the part, before the first draft. A part with a fact that H0
   lacks and a fact that H0 shows becomes two lines: a gap line and a keep line. The owner
   keeps or edits each line.

   Then write one draft for each line, as `SKILL.md`, "What a draft is", says. Its calls
   make one call for each part of the line. They show each thing the line names: an exit
   code, a refusal, two hashes that must be equal. For each "each" or "every" word of a
   line, or a word like them, write one more draft: its relation example. It makes one
   call for each input of the fixed list, such as `./greet Ann` and `./greet Bo`. When a
   reply of the app names the members of the relation, take the list from that reply. A
   member that you leave out, as a state that holds other states, makes the words leave
   an output open. Make a keeping build that covers it, as step 3 says. When the choice
   shows no consequence, name the member under "Not covered" in your message. The owner
   then sees the narrower list before the add.

   A relation word on a gap line can name members that H0 already meets. Each such member
   needs a keep line. Write that keep line before the first draft, such as "Each other row
   keeps the kind that H0 gives it." Its draft is the relation example again, under the
   key of the keep line. A switched build of H0 that changes one member gives its checks,
   as step 3 says. Before the add, read each of those members against the words of each
   line. A member that breaks them is no keep check: it is an output that the gap line
   changes, so make the trial build change it.

   A line can add members to a set that a reply of the app lists, such as a read that
   becomes an act. Find each row that lists members of that set, such as with a grep
   of the trial build's spec for an old member. A row that lists only the old members is
   an output that the words leave open. An example is an offer row that names only the
   acts that write. Make a keeping build that lists the new members there too.

   With a want item, first run `python3
   ~/.claude/skills/hyp-rethinking/scripts/check_chain.py plans/visuals --want WANT-ID`.
   For merged wants, run it once for each want. Join their texts into the Goal's
   words, in the order that section 11 lists the wants.
   It shows the want, its parts, and each item they rest on. Under `named by`, it shows
   each other item that names the want, from any page. The want's text gives the Goal's
   words. Write one line for each part, and cite the ids in its `rests_on`. The calls of
   its draft make the call that the part names. Read each `named by` item and each later
   want of section 11. No line may take an output that a later want owns. Each item that
   a part rests on, of any tag, is a reading that the builder may change. When another
   reading gives another output, that output is a choice at step 5, with `build` under
   the item's reading. A case that no part names goes under "Not covered" in your
   message, not into a new line.

   "Not covered" is a claim that a run decides. It holds only two kinds of output. One
   kind is an output whose keeping build has no row that differs from `build`'s on the
   picks page, apart from hashes and Goal names. The other is an output that no one source
   change gives. Give that fact beside each
   row. An output with a row that differs is a choice.

   A build can change what hyp replies on the store that it runs on. An example is how a
   new hyp reads the events that an older hyp wrote. That reply is an output that the words
   leave open. Give it a line, a choice, or a row of "Not covered" with its fact. Do not
   call it harmless in your message. The `/goal` builder reads only the Goal, so a
   decision that only your message holds does not reach the build.

   When `plans/spikes/WANT-ID/` existed before this rehearsal, an earlier rehearsal of
   this want left it. Keep its drafts, its list file, its patch and its saved tries.
   Change only what the want, the owner or this skill changed since that rehearsal.

   When the want item has `needs`, first write one keep line for each want it needs, as
   `SKILL.md`, "A need is a keep line", says. The calls of its draft make a call whose
   reply holds only the rows of that want that this Goal uses. Try it on H0. When H0
   lacks those rows, its base does not hold that want yet. Stop and show the try: the add
   waits until the head of `landing` holds them.
2. **Write a trial build** when no build replies as the Goal wants yet. Take the `try`
   offer with the folder of the drafts, on it and on H0, with the build call as `--build`. Save
   the reply of each try in the scratch folder. Keep the trial build so that one saved
   file makes it again from a fresh copy of H0, such as `diff -ruN h0 trial > trial.patch`
   and `patch -p1`. A reset, and each fold of picks, then starts from H0. Stop at the
   first failed change: a compile of a half-changed copy shows nothing. With an earlier
   rehearsal's folder, make the trial build again from the current H0 with its saved
   patch. A hunk that does not apply is a failed change. The owner's earlier picks stand,
   because the patch holds them. Show the owner each reply that differs from that
   rehearsal's saved try. Ask the owner nothing else yet. When the words leave an output
   open, such as which rows a line covers, the trial build takes one output. Step 5
   shows the others as one choice.

   Then find the open Goals that this Goal touches. The entry call with no NAME names
   each open Goal. Make the entry call with each NAME, and take its `get` offer of each
   example. Take the `try` offer with each one on H0 and on the trial build, with that
   Goal's build call as `--build`. Another state of a check on the trial build, or another
   row apart from hashes and Goal names, shows a reply that both Goals change. Compare the
   rows too, because a gap example can fail on both builds. Also read each open Goal's
   lines for a reply that this Goal's lines change.
3. **Make switched builds.** A switched build is a copy with exactly one source change.
   Write each one into one list file, and make them all with the `switch` offer as
   `switch --list FILE`, as `SKILL.md`, "Resources", says. There are three kinds:
   - A breaking build of a gap line is optional, because H0 is the breaking build there.
     Make one only for a part whose call H0 replies to alike, such as an exit code that
     H0 also writes. It goes under `break`, as a copy of the trial build, with its line.
   - A keep line needs a switched build whose rows differ, by rule rehearse/1. Its
     breaking builds go under `break`, as copies of the trial build, one for each part of
     the line. A relation word on a keep line gets one breaking build for each input of
     its list. One switched build of H0 goes under `h0_break`. A keep check must fail on
     it, or nothing shows that the check can fail.
   - The keep line of a relation's members needs only the switched build of H0, at one
     member that the relation example calls. Its checks hold all the rows of each call
     that it changes, so a breaking build of each member adds nothing.
   - A keeping build keeps every line and replies otherwise. It is a variant of a row, as
     `SKILL.md` says. It can also be another output that the words leave open, or that a
     decision item or the owner names. Make the variants after the add, as `references/visualize.md`
     says. Make the other outputs before the add, as step 5 says. Before its choice, read
     each row that it changes against the words of each line and the items they rest on.
     A row that a reply or the words of a line exclude makes it a breaking build: move it
     to `break`. A row that only your reading of a word excludes stays a choice. For
     example, a line says that each move goes from a state to a state. A move row that
     names no state then breaks that line.

   A part is free for the builder when its line gives the rule and leaves the shape to the
   builder. Make no breaking build for it, because a check written from your reading only
   tests your reading. Name it in your message, with why, so the owner can cut its words
   out of a check. Name there too each part with no check yet.
4. **Rehearse the add with the `rehearse` offer.** Take it from the root of the app's
   repository, with H0 as `--base` and a commit hash. From a subfolder, hyp reads only
   that subfolder of a commit, so H0 is another build. Give it the build call as
   `--build`, and the words and lines of the add. Give it the folder of the drafts as
   `--examples`, the trial build as BUILD, each switched build as SWITCHED, and `--page`. It tries, cuts, gives
   each build its part and adds the Goal in a scratch store, by rules rehearse/1 to
   rehearse/7 of `hyp spec`. Each `state stop` row of its reply is a stop:
   - `stop keep`: the build is an output that the words leave open. Give it a choice at
     step 5, or move it to `break` and grow the draft until a check fails on it.
   - `stop lines`: the build breaks more than one line. Show the row, as `SKILL.md` says.
   - `stop no-check`: grow the draft of that line until it gets a check.
   - `stop base-refuses`: H0 refuses that call of the draft, before its last call, as a
     command it lacks, so the draft gets no check. Set up its state with calls that H0
     takes.
   - `stop no-call`: the line names that call, and no check of the line holds its call
     row. Grow the draft of that line with the call until a check holds it. Give
     `--program PATH` when the app's program is not hyp.
   - `stop refused` and `stop lands`: show the row, as `SKILL.md` says.
   - `stop keep` and `stop lands` on one build: it is a choice at step 5.

   The `state part` rows name the line that each build breaks. The rehearse does not read
   the `line` of a `break` entry, so check each `state part` row against it. A `break`
   build with `state part build=H: keeps` is one that no call of the drafts reaches. Grow
   the draft until a call shows its change, such as with a call that shows an exit code.
   Never drop a breaking build to make the rehearse pass.

   Outside a relation example, a call that H0 replies to alike gets no check on a gap
   line. When the owner wants a part of that call pinned, give it a breaking build of a
   keep line, from step 3.

   Its `state cut` rows are the checks. Its `offer add:` row is the add command of step 6.
   Its `state page:` rows are the checks page and the picks page. Rehearse again into a
   new folder after each change.
5. **Show the picks that the checks hold.** A check can hold rows that the owner picks,
   such as the words, the name or the shape of a row. It can also
   hold the rows that a line covers. The checks page shows each check as the cut wrote
   it. The picks page shows each draft on BUILD, on each SWITCHED that keeps, and on H0,
   by rule row-page/4. Make one keeping build for each other output that the words leave
   open, or that a decision item or the owner names. Give it to the rehearse as SWITCHED.
   Its `state part` row then says which kind of output it gives:
   - `breaks line-N`: a check of that line holds the rows that it changes. The trial's
     output is then the check, and the picks page does not show this build. Name the
     build in your message, with the check that it fails. The owner picks `build`, or
     gives own words for that call.
   - `keeps`, with a `stop keep` row: no check holds the rows that it changes. The picks
     page shows it beside `build` and H0, and the owner picks among them.

   The owner picks as `KEY-N=build`, `KEY-N=s2` or `KEY-N="words"`.

   Fold each pick into the patch of the trial build, and make it again from H0. In the
   list file, take out the entry of a picked switched build. Move each build of the
   choice with another output than the pick to `break`, with the line of its draft.
   Remove the list's `dir`, and take the `switch` offer as `switch --list FILE` again,
   since each switched build is a copy. Then rehearse again. Each build with another
   output than the pick must then get `breaks line-N` in its `state part` row.
6. **Give the owner the add command.** The rehearse reply gives the Goal's name in its
   `state scratch:` row, and the add in its `offer add:` row. The entry call with no NAME
   offers `add` to the owner. Write that offer into `add.sh` in the scratch folder as
   OFFER, with `"$D/judge/hyp"` for `hyp`. Give it the arguments of the `offer add:` row,
   with the examples that the rehearse cut, in a folder that stays. The script starts at
   the repository root, as step 4 says. Name it by its absolute path in your message,
   because the owner's shell may stand in another folder.

   Show the owner the checks page of the `state page:` rows. It shows each check under
   its line and its draft, and each build that the check fails on. The owner reads each
   one, and may edit or remove it, before the add. Under the lines, it shows each
   landed example whose rows the trial changes, with each row that no line names. The
   owner reads those rows too: each one is a change to a landed Goal.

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

- Each draft keeps "What a draft is, and what reaches the owner" of `SKILL.md`. Check
  every draft at once, before you show the owner any.
- The last rehearse reply holds no `state stop` row, or the owner saw each one. It holds
  no `state stop lands` row for a build of a choice that the owner picked, apart from a
  choice with no row that differs.
- Each gap line has a check for each call that its parts name. Each part of a keep line
  has a breaking build. Otherwise your message names the part as free for the builder.
  No part that a line names stays without a check, as `SKILL.md`, "The trial grows
  toward the words", says.
- The last rehearse ran from the repository root, and its scratch gave one `state lands`
  row: the trial build's. Otherwise the owner saw each `state stop` row before the add.
- Each keep line has a switched build of H0 that one of its checks fails, or the owner saw
  both outputs.
- Each relation word of a line, such as "each" or "every", has a relation example with one
  call for each input. On a keep line, each input has a breaking build too. A member that
  a reply of the app names can be left out of the list. Each such member is a choice on
  the picks page or a row of "Not covered".
- Each relation example whose members H0 already meets in part has a keep line for those
  members. A switched build of H0 fails one of their checks, and the checks page names
  that build under the check. The owner saw those checks on the checks page before the
  add.
- Each row of "Not covered" gives its fact: no row that differs, or no one source change.
- With a want item: each line cites its part's ids, and each want it needs has a keep
  line whose draft was met on H0.
- Each pick that the checks hold reached the owner on the picks page before the add. No
  question whose options differ in a reply reached the owner in chat.
- Your message names `add.sh` by its absolute path.
- Your message names each reply that this Goal and an open Goal both change, with the try
  or the line that shows it. Otherwise it says that no try and no line shows one.
- Your message gives the owner one add command, with the base as a commit hash and the
  name that the scratch gave.
