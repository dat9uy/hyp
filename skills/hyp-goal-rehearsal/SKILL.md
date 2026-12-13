---
name: hyp-goal-rehearsal
description: "Draft a coarse hyp Goal at the owner's yes to a want, and rehearse its add with hyp's own offers, so the owner adds it at once; then rehearse each place of more examples before its land. A trial build gives the wanted replies first. H0 is the breaking build of each gap line: the cut keeps one check for each call whose reply rows differ on H0. A keep line takes its checks from a switched build. The rehearse offer adds the Goal in a scratch store, names the line that each build breaks, and writes the checks page and the picks page. Use when the owner says yes to a want or gives a want item's id from a rethink page, when an agent drafts a hyp Goal's words, lines and examples before the add, drafts examples to place on an open Goal before its land, or when the owner asks to rehearse an add, to find what the examples do not separate, or for output choices to pick from. Not for the /goal builder, which AGENTS.md guides. Not for rethinking a concept, which hyp-rethinking owns."
argument-hint: "[add [WANT-ID] | visualize #N | place #N line-1/KEY-1=build line-2/KEY-1=s2 line-3/KEY-2=\"words\"]"
metadata:
  version: 1.1.0
---

# Goal rehearsal

The owner says yes to a want. A drafting agent writes a coarse Goal, rehearses its add,
and the owner adds it at once. The drafting goes on in the owner's store: each pick and
each hit becomes a placed example. The bar: each thing the owner reads is a row of a hyp
reply, and no agent text decides an output.

The source is `README.md`, "Before the add" and "Before the land". This skill ends where
the `/goal` request in `AGENTS.md` begins. Each step is an offer of hyp, so the skill
holds no program of its own.

## Select a flow

The text after the skill name selects one flow. Read that flow's file in `references/`.
Read another flow's file only for a step that the first file names.

| What the owner gives | Flow | Read |
|---|---|---|
| `add`, `add WANT-ID...`, or a yes to a want in this conversation | The coarse add | `add.md` |
| `visualize #N`, or a request for output choices | The picks page | `visualize.md` |
| `place #N PICKS`, picks in words, a hit, or a finer case | The place | `place.md` |
| `place #N` with no picks | The picks page, then ask | `visualize.md` |

- `#N` is a `/goal` pull request. Its Goal is NAME of the branch `feat/goal-NAME`. With no
  `#N`, the flow works on the Goal that this conversation drafts, and on its trial build.
- Each pick is `KEY-N=WHAT`. `KEY-N` names one choice on the picks page: call N of the
  draft KEY, as the page names its group. WHAT is `build`, the name of a switched build
  such as `s2`, or the owner's own words in quotes. Keep each pick as the owner typed it.
  H0 and the last land are never a pick, because a check of a gap line must fail on them.
- `WANT-ID` names a want item in section 11 of a rethink page's data file, under
  `plans/visuals/`. That item is the owner's yes. Read it, its parts, each item they
  rest on and each item that names it from the data files, never from a drawn page.
  With several ids, each is a want item, and the scratch folder takes the first id.
- `add` with no want in this conversation: ask the owner which want, in plain text.
- Any other request: take the flow that ends where the owner wants. A rehearsal of an add
  is `add`, and a question on what the examples do not separate is `visualize`.

## Every flow

- **Work in a scratch folder:** `plans/spikes/WANT-ID/` for a want item, otherwise
  `plans/spikes/NAME/`. A later rehearsal of the same want reuses its folder, as step 1 of
  `references/add.md` says. The `get`, `probe`, `switch`, `cut` and `rehearse` offers
  refuse a folder that exists, by guard `New folder`. So remove an earlier folder before
  you make it again. Save the reply of each offer in the scratch folder, such as with
  `| tee try1.out`. Show the owner each output as it stands, never a summary of it.
- **The entry call** is `HYP_STORE=~/.hyp HYP_ACTOR=rehearsal hyp status`, or with NAME
  after `status`. It is the one call that this skill spells. Each other call is an offer
  under `offer allowed:` in its reply, after the act's name. Take the offer, and put your
  own values where it holds a word in capitals. You are the actor `rehearsal`, and you
  take only the offers of reads in `~/.hyp`. When the owner lets you act for them, you
  take owner calls as `owner`, as "The owner's delegate" of `AGENTS.md` says. In this
  skill, you add when no stop under "It blocks the add" holds, and you place each pick
  that the owner made. The place of a hit, each withdraw and each close stay the owner's.
- **Get the judge first.** Build a hyp from the head of the branch `landing` of
  `AGENTS.md`, or from `main` when that branch does not exist yet. Use the first command
  under "Build and test", and copy it to `./judge/hyp`. That head is also the base of the
  new Goal. Every step runs `./judge/hyp`, and the owner's acts use that same binary.
- **After a land, in a Goal on hyp.** The landed build can make a new hyp. Take the `log`
  offer, and find the last land among its owner calls, apart from the reply rows
  `past-absent` and `past-bad`. A later act, such as a close, does not hide it. Call `get`
  with its `build=B` into `./landed`. In that folder, run the first command under "Build
  and test" with `-o ../judge/hyp`, so that the folder stays build B. This hyp is the
  judge.

## Rules the owner set

Each rule below is the owner's. Do not drop or weaken one.

- **At the owner's yes, a coarse add.** A want that the owner accepts enters the store at
  once, as an ordinary Goal with few lines. A want that waits in a page, a memory or a
  folder gets lost. Drafting then refines the Goal by place and withdraw. Lines are fixed
  at the add, so a line that must change needs a new Goal.
- **An add joins the open landing.** The landing is each Goal that is open in the store,
  and its base is the head of `landing`. With no Goal open, the base is `main`. The
  landing closes when each open Goal has a candidate, and no add is made until its land.
  A Goal that breaks what the store holds is the last add of its landing.
- **A need is a keep line.** Each want that a want item needs becomes a keep line of its
  Goal. Its check holds only the rows of the needed want that the Goal uses. Guard `Line type`
  then refuses the add on a base that lacks them, so the add waits until the head of
  `landing` holds them.
- **The owner decides what an output shows.** Never pick between two outputs. A question
  whose options differ in a reply goes on the picks page, never into chat. Its choice
  shows the output of `build`, of a switched build for each other option, and of H0 or
  the last land. Before the add, a check of the trial can already hold one option's
  rows. The checks page then shows that option, as step 5 of `references/add.md` says.
  So such a question waits until the trial build exists. In chat, ask only which want
  to rehearse, and show only a stop of "When to stop and show the owner".
- **The trial grows toward the words.** At the add, each thing that a line names has a
  check of that line. That check fails on a build that lacks the thing. Never narrow the
  words of a line alone. Where the trial stops short, one shown fact decides:
  - A later want owns the output, as `named by` of the chain read shows. Leave it there.
  - No reply of the app can show the word. The word leaves the line, for the builder.
  - No Owner said item or reply fixes how far a word reaches, such as what counts as a
    mask. The part may also rest on an item that is not Owner said. Its reach is then a
    choice at step 5 of `references/add.md`, never your reading.
  - Otherwise, grow the trial. When growth does not end, the rest goes to a later Goal of
    the want, as the next rule says.
- **You split a want into Goals, or merge wants, not the owner.** A want is not a Goal,
  and a split or a merge is technical. A split makes Goals of the same want, never a new
  want. The want keeps its words, its parts and the owner's yes.
  Split before the add when a part rests on what another part of the same want makes, as
  `hyp-rethinking`, "When a want splits", says. Rehearse the earlier Goal, and name the
  split in your message. Size alone is no reason: a want with many lines gets one coarse
  add. A change that breaks what the store holds is the one split that makes a new want,
  because a new store starts.
  Merge wants into one Goal as `hyp-rethinking`, "When wants merge", says: each part of
  each merged want becomes one line. Name the merge in your message.
- **One rule cuts each check, and the owner may edit it.** You write only the calls of a
  draft, never what to see. The cut cuts each check from real replies. The owner reads
  the checks and may edit or remove any of them.
- **H0 is the breaking build of each gap line**, as rule cut/3 of `hyp spec` cuts it.
  Breaking builds of the trial build are optional there. A keep line takes its checks
  from a switched build whose rows differ, as rule rehearse/1 says. That build is a breaking
  build of the trial build, or a switched build of H0.
- **No member of a relation is left out in silence.** A relation example on a gap line
  can hold calls that H0 replies to alike. Each such call is a member that H0 already
  meets, and the gap line cuts no check of it. Give those members a keep line, with a
  switched build of H0 that changes one of them. The owner reads each of their checks on
  the checks page before the add. A member whose rows break the words of a line is a hit,
  not a keep check.
- **Switched builds never run in the owner's store.** They run only in a try, a cut, a
  choice, or a scratch store that no one keeps.
- **A row counts as pinned when a check fails on H0 or on a switched build.** In a Goal
  on hyp, the calls of an example name the state, command or move row that it pins. On a
  gap line, H0 pins each rule row that it lacks. A switched build of H0 pins each keep
  check.
- **A variant changes one row of the app's spec.** The spec is the reply of a read that
  states the app's rows, such as `hyp spec`. A variant is a switched build whose spec
  differs from `build`'s in one row only. Make one for each row that `build` adds or words
  otherwise than the build of the last land. With no land after the add, H0 takes its
  place. Its change gives that row another state, act, exit code or shape, at the place
  that writes the row. Give another shape only to a row that the code reads to write reply
  rows. A row with none of these gets no variant. No variant changes a rule of the model,
  because such a rule is no row of the app.
- **A variant that no example's call moves is no choice.** List its row as one that no
  example reaches.
- **The app's own tests never count for a Goal line.** They are the builder's check.
- **Each "each" or "every" word of a line gets a relation example**, and so does a word
  like them, such as "any". Write it at the rehearsal, before any build, so the builder
  does not pick its own test. Its calls make one call for each input of a fixed list. A
  call that takes the whole list, such as one rehearse of many drafts, is one call with
  each member. A relation is only as wide as its list. When a reply of the app names the
  members, such as the state rows of `hyp spec`, the list holds each member of that
  reply. A list that you write leaves no member out in silence. A member that you leave
  out is an output that the words leave open. So is a row that lists only the old members
  of a set that a line widens. Show each as step 1 of `references/add.md` says.
- **Each pick and each hit becomes a placed example before the land.** A hit is an input
  where a relation breaks on a build. The Goals of a landing stay open until the landing
  ends, and its picks wait for that end. Rehearse the place when the owner picks, so the
  owner places each pick on its Goal then. No reviewer reads the code in a normal Goal
  run: a defect that no example catches comes back as a new Goal.
- **A variant is named by its row, then by its call**, as `references/visualize.md`,
  "Names", says. A run decides each part of the name.
- **Words.** Never call a build "wrong" or "right". `build` is the build that replies as
  the Goal wants now. With `#N` it is the build of the pull request, which is no candidate
  after a failed run. Otherwise it is the trial build. A switched build is a copy with one
  source change, named such as `s2`. A variant is the switched build of the rule "A
  variant changes one row of the app's spec". A choice is one call of a draft on the
  picks page. It holds the outputs of `build`, of each switched build that answers its
  question otherwise, and of H0 or the last land. The last land is rule last-land/1 of
  `hyp spec`, and the `state last-land:` row of `status NAME` names its build. "After a
  land" puts it in `./landed`, and status holds the states of the Goal's checks on it.
  "Pair" means only what `pair=H` names: the build call, the inputs, the point and the
  calls of an example, by rule hashes/1. Do not use "demo".
- **The words of a reply.** A call is an act or a read. A row ends at a newline. The form
  of a row is its shape. "Line" means only a Goal's line. Do not write `print` for a
  reply.

## What a draft is, and what reaches the owner

- **A draft is an example with no check.** Write it with the `probe` offer: one `--call`
  for each call, one `--input PATH=FILE` for each file, `--key line-N/NAME` and `--words`.
  The words say what it shows, in the owner's words, and state no output. Each probe
  writes a new folder. Copy each draft into one examples folder, as `line-N/KEY.txtar`,
  for a try or a rehearse.
- **A draft's calls show the app's own rows.** The owner can judge a row that the app
  wrote. The owner cannot judge your reading of it. In a Goal on hyp, the app is hyp.
  hyp writes the `$` row of each call, its rows and its exit code, by rule output/1. So a
  draft holds nothing of yours that a try shows: no sentence, and no yes, no or count
  that a script decides.
- **Each call is one row, with no shell**, by rule no-shell. A `|` or a `>` is a plain
  word, so no call pipes or writes to a file. A call that only sets up a state is a call
  too, such as an add before a status. Put it before the calls that read that state.
- **The first call names the one program of the example**, by rule program. It is an
  input, or a file that the build call makes. In a Goal on hyp, the build call makes
  `./hyp`, so each call runs `./hyp`. Give that build call as `--build` to each try, cut,
  choice and rehearse. For another app, give `--program PATH` to the rehearse.
- **A draft runs the same on each machine.** Each call gets only the settings of rule
  call-settings. hyp puts each hash, id and Goal name of the output in place by its
  order, as FILE1, ID1 and NAME1, by rule by-place. A later call names such a value by its
  place, never as a literal hash.
- **An input holds no section row**, such as `-- words --`, because the example form reads
  it as a section. Write another marker in its place, such as `@@ words @@`. Then let an
  early call of the program change it back, such as a call of `./hyp switch`.
- **A draft names no point.** The `probe` offer writes none, and a scratch store holds no
  owner call. Set up each state with calls.
- **A check holds both sides.** A check belongs to a line when it fails on a build that
  breaks the line, and holds on every build that keeps it. On a gap line, H0 is that
  breaking build. A check that holds a value no line decides, such as a hash, fails on a
  keeping build. The cut puts such a value in place, by rule cut/1.
- **Ask at the level of the want.** A question names a call and the rows that a reader
  sees, such as "What does `hyp add` reply to an example with no check?". It names
  no inner part of the code, such as a step or a field. It gives no reason that a row on
  the page does not show. The owner decides what a reader sees, not how the code makes it.
  For a value that a function derives, such as a hash, ask about its inputs, never about
  two values. Two hash values do not show the owner what differs, so the owner cannot pick.
- **Ask only with a consequence.** A choice reaches the owner only with what a reader or
  a later act does differently, shown by a run. Without it, the owner sees the difference
  but not why it matters. Two outputs that differ only in hashes or Goal names show no
  consequence. Each fact that you give with a choice is a row that one build replies with
  and the other does not. A row that both builds reply with is no fact of the choice. For
  a fact with no such row, add a call to the draft that shows one, or leave the fact out.
  A choice with no consequence found goes to the builder.

## When to stop and show the owner

When the owner watches, show each stop below at once. When you act for the owner, the
name in brackets is its kind among the six of "The owner's delegate" in `AGENTS.md`. It
waits until the end of the landing, and stops only the act of its group. A stop with no
name is your own work. Change the drafts until the rehearse reply no longer holds it.
When no change removes it, the add waits, and you show the stop at the end of the landing.

**It blocks the add:**

- The rehearse reply holds a `state stop refused:` row: hyp refused the scratch add. Show
  the row as it stands.
- (The reach of a word.) The read of the want marks a part with `names no call`. Show the
  part, and ask the owner which call shows it, before any draft.
- H0 fails a command under "Build and test" in `AGENTS.md`. The `/goal` builder must show
  that they pass, so the Goal cannot end. Show the failure before the add.
- A new gap example is met on the build of the last land. That land already meets it. Show
  its try on H0 and on that build.
- The rehearse reply holds a `state stop lines` row. A build that breaks one line then
  fails a check of another line. Show the row as it stands, and the checks that the build
  fails on the checks page. A switched build of H0 fails each check of a gap line, as H0
  does. So the row of a switched build of H0 is no stop when each line that it names,
  apart from one keep line, is a gap line.

**It blocks the land, and the add goes on:**

- (A choice.) The rehearse reply holds a `state stop lands` row: a land would take a
  switched build. Show its choice on the picks page.
- (A choice.) A switched build of H0 fails no keep check. Try that draft on H0 and on the
  switched build, and show both outputs.
- (A choice.) A choice has a consequence, or a pick reaches an output that no choice
  showed. Show it.
- (The reach of a word.) A relation example has members that H0 already meets, and the
  owner has not read their keep checks. Show the checks page.

**Only when the owner watches:**

- The owner says the page does not show what you said it shows. That is a fault in the
  drafts. Fix it: add a call that shows it, or one draft for each output. Do not answer
  with more words.

## Done when, in every flow

- The flow's own "Done when" list holds.
- No command wrote to `~/.hyp`.
- Each draft keeps "What a draft is, and what reaches the owner".
- Before a picks page reaches the owner, each choice on it shows a row that differs
  between two builds, apart from hashes and Goal names. You named that row for each
  choice from the `state page:` rows, not from a screenshot of the page.
- Your message to the owner gives the pages, the last rehearse reply as hyp wrote it,
  and what was not verified. It shows each output only as the rows of the try, never as
  your summary of them.

## Voice

Write each sentence the owner reads in ASD-STE100 Simplified Technical English: one main
clause, 25 words or fewer. Keep hyp's words exactly as the reply of `hyp spec` holds them.

## Resources

- **The pages.** The `rehearse` offer with `--page` and the `choice` offer with `--page`
  reply each page as `state page:` rows. Each page starts at its `<!DOCTYPE html>` row.
  Write each page to its own file, such as with
  `sed -n 's/^state page: //p' reply.txt | awk '/^<!DOCTYPE html>/{n++} {print > ("page-" n ".html")}'`.
  After a rehearse, `page-1.html` is the checks page and `page-2.html` is the picks page.
- **The list file.** The `switch` offer as `switch --list FILE` makes each switched build
  of FILE. Rule switch of `hyp spec` gives the form of FILE. The list's `dir` must be a new
  folder, so remove it to make each build again.
