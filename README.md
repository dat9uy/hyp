# hyp

Write examples of done before the work starts. A change stays a guess until a build meets every one.

hyp is the command-line tool for a hyp store: a folder of facts about what you want and what each build did. You add a Goal: what you want, as lines, with examples that test each line. A builder, often an AI coding agent, offers builds. hyp runs your examples on each build and stores every verdict. You land a build only when it meets every example.

## Why hyp exists

When an AI coding agent makes a change, the agent decides alone when the work is done. It says "done" after a check that it chose. Often that check passes on the old code too, so it shows nothing about the change.

What the work teaches is lost too. You see a wrong result, and then you know what you want. That lesson stays in a chat, and the next session starts without it.

hyp takes the word "done" from the agent and gives it to your examples. It keeps each verdict, and each act of yours, in the store.

## The rules hyp follows

- **You state what must be true before any build.** A Goal has one to ten lines. A `gap` line is false on the starting build, H0, and a build must make it true. A `keep` line is true on H0, and a build must keep it true.
- **An example counts only if it can fail.** hyp runs each new example on H0 first. It refuses a gap example when H0 meets any of its checks, and a keep example when H0 fails any of its checks.
- **A verdict is a fixed compare.** Each check of an example gets its own verdict on the output. Nobody reads the output to decide.
- **One check, on one build, by one judge, gives one verdict.** hyp stores it for good. A second, different verdict for the same three is refused.
- **hyp calculates every state.** A Goal's state comes from its stored verdicts. No command sets a state.
- **Only you change the want.** Only the owner adds, places, withdraws, lands and closes. A builder runs builds.
- **hyp writes no git state.** It may read the bytes of a commit, and nothing more.

## A Goal's states

```mermaid
flowchart LR
  A(["absent"]) -- "owner: add" --> N(["open,<br/>no candidate"])
  N -- "run: a build meets<br/>every example" --> C(["open,<br/>has a candidate"])
  C -- "run: a failed verdict<br/>on the only candidate" --> N
  C -- "owner: place<br/>new examples" --> N
  N -- "owner: withdraw<br/>makes a candidate" --> C
  C -- "owner: land" --> L(["landed"])
  N -- "owner: close" --> X(["closed"])
  C -- "owner: close" --> X
```

A candidate is a build other than H0 that is met on every check of every example the Goal holds, with no failed verdict from any judge. `hyp spec` shows every state, move, guard and rule, as the code acts on them.

## An example

An example is one text file. This one tests the line "the greeting says hi":

```text
-- words --
After a name is set, greet says hi to that name.
-- do --
sh greet set Ann
-- look --
sh greet
-- see --
hi, Ann
-- never see --
debug
```

- `-- words --`: what the example shows, in your words.
- `-- input/PATH --`: a file to add to the build before the run. An example may have several.
- `-- point: PATH --`: at most one. It names one of your acts, and the run then finds the store right after that act at PATH.
- `-- do --`: at most one. Each line is a step that hyp runs with `/bin/sh -c` in a fresh copy of the build's files, with the inputs added.
- `-- look --`: exactly one, of one line. hyp runs it after the steps, in the same folder.
- `-- see --`: a text that the output must hold as whole words. A word is a run of letters, digits, `_` and `-`, so `hi` is not in `hi-fi`.
- `-- never see --`: a text that the output must not hold as whole words.
- `-- see only --`: the whole output.

The output is the reply of each call of the look, then a row `exit N` with its exit code. A step that exits 0 adds nothing. A step that exits other than 0 adds its rows and its `exit N` first. Each check gets its own verdict, named by the hash of the do + look pair and the hash of the check. The words stay out of both hashes, so new words keep each verdict.

`hyp try` shows a row for each check, and the output under each failed row. It shows a draft with no check as an `unchecked` row, with its output. An add or a place refuses an example with no check. An examples folder holds one folder for each line: `line-1/greeting-says-hi.txtar`.

## How a Goal runs

```sh
hyp init ~/.hyp             # once: make a new store, with no event in it
export HYP_STORE=~/.hyp     # the store; hyp has no default store

# 1. Write the examples into ex/, then see each verdict on H0. try writes nothing.
hyp try ex H0

# 2. Rehearse: make the same add with HYP_STORE set to a scratch store that no
#    one keeps, which hyp init makes, and read its status. See "Before the add" below. Add at your
#    yes to a want. Place more examples before the land.

# 3. Add the Goal. hyp runs the examples on H0 and keeps H0's bytes. The add
#    takes no name: it names the Goal by the proquint of the first 4 bytes of
#    the sha256 of its add event, with the name empty, and shows that name in
#    its add row, such as "added nutoz-vitih". NAME below is that name.
HYP_ACTOR=owner hyp add --base H0 --words "Say hi." \
  --line "gap: the greeting says hi" --examples ex

# 4. A builder offers a build, a folder or a commit, and runs it.
HYP_ACTOR=bot hyp run NAME b1

# 5. Status shows the state, every event, and each act it allows as a command.
hyp status NAME             # state: open has a candidate

# 6. Land the candidate. The land runs nothing, and it keeps the build's bytes.
HYP_ACTOR=owner hyp land NAME b1
```

When you see a gap in a candidate, you have two ways on:

- **The gap falls under a line of the Goal.** Place a new example that tests it. No build is a candidate again until a run meets it.
- **The gap needs a new line.** Lines are fixed at the add. Land the candidate, then add a new Goal with `--base` on the landed build.

### Before the add

When you say yes to a want, an agent drafts a coarse Goal at once. It holds your words, a line for each part you accepted, and an example for each line. A part that H0 already does is a keep line. You add it at once, so the want waits in your store, and `hyp status` lists it.

- When no build gives the reply you want yet, an agent writes a trial build. You cut each check from its replies.
- A look writes `$ COMMAND` before each call. H0 is the breaking build of each gap line. The cut keeps one check for each call whose reply rows differ on H0.
- The agent may make more switched builds: copies of the trial build, each with one source change. A gap line needs none of them.
- It makes one switched build of H0 for each keep line. A keep check must fail on it, or nothing shows that the check can fail.
- In a scratch store, the agent adds the Goal and runs the trial build and each switched build. The rehearsal shows the name that the add gives the Goal.

### Before the land

The drafting goes on in your store, by place and withdraw. A rehearsal shows what your examples do not decide.

- A variant is a switched build whose `hyp spec` differs from the trial build's in one row. The agent makes one for each row that the trial build adds or words otherwise than H0.
- A variant can keep every line and give another reply. Its land row names a build your examples do not separate.
- For such a variant, the agent compares the replies of your examples on both builds. It shows you the first call whose rows move, as `hyp try` shows them.
- The agent names each variant by its row first, as both builds reply it. Beside the row, the page names each example whose check names that row. Then it gives that call: the `$ COMMAND` row whose reply rows move. Then it gives the first moved row, and the source change.
- When no call of your examples moves, no example reaches that row. The pull request lists it.
- You pick the reply you want, and a check cut from it becomes an example. You place it, and withdraw each coarse example that it replaces.
- Lines are fixed at the add. When a line must change, close the Goal, and add the new one with `--after` the old add.

Switched builds run only at a try or in a scratch store, never in your store. The app's own tests never count for a Goal line: they are the builder's check before any run.

The skill `skills/hyp-goal-rehearsal` runs these steps with one script. It writes a page of the choices you pick from. Each shows a row as two builds reply it, then one call's replies on both builds and on H0.

Each owner call may name, with `--after ID`, the earlier events that taught it. `hyp log` shows your calls in order, each with the events it names.

hyp v3 itself landed this way on 2026-12-04, as the Goal `kernel`. It has 10 gap lines and 56 examples, in [bootstrap/examples](bootstrap/examples). They use the form before `do`, `look` and the checks, so hyp now cannot read them. hyp skips each owner call that it cannot read, with every call of that call's Goal, and each read shows one `past` row for each call it skips.

## Commands

| Command | Who | What it does |
|---|---|---|
| `add` | owner | adds a Goal with its words, lines, H0 and examples |
| `place` | owner | adds new examples to an open Goal |
| `withdraw` | owner | takes one example out of a Goal for good, with a reason |
| `run` | anyone | runs a Goal's examples on a build, and stores each new verdict |
| `take` | anyone | copies results from another store, such as a clone, into this one |
| `land` | owner | ends a Goal on a candidate, and keeps its bytes |
| `close` | owner | ends a Goal with no land, with a reason |
| `try` | a read | runs draft examples on a build, and shows each verdict; writes nothing |
| `status` | a read | shows every Goal, or one Goal with its state, events and allowed acts |
| `log` | a read | shows each owner call in order, with the events it names |
| `show` | a read | shows one event, or one example, by its id |
| `get` | a read | writes a kept build, a kept hyp or an example into a new folder |
| `clone` | a read | copies the store into a new folder that takes runs only |
| `spec` | a read | shows the machine that the code acts on |
| `help` | a read | shows one usage row for each command |
| `version` | a read | shows the hash of this hyp |

`HYP_ACTOR` names who acts: the name `owner` is the owner, and any other name is a builder. hyp exits 0 when done, 1 when it refuses an act, 2 for bad arguments, and 3 when the environment fails.

## Get started

hyp needs Go 1.27.3 or later to build, and `/bin/sh` to run examples. It needs git only to read a commit as a build.

```sh
git clone https://github.com/dat9uy/hyp && cd hyp
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o hyp ./cmd/hyp
./hyp version    # hyp H, where H starts the sha256 of this binary
./hyp help
```

A store knows each hyp that one of your acts used. The first act in a new store needs nothing more. When you act with a new hyp in a store that has acts, add `--new-hyp`.

## Read next

- `hyp spec`: the machine, as the code acts on it. When a page differs from it, `hyp spec` wins.
- [bootstrap/examples](bootstrap/examples): the 56 examples of the kernel.
- [AGENTS.md](AGENTS.md): how hyp is changed, and how to build and test it.

## Status

hyp v3 is experimental. One author builds and tests it. Its kernel landed on 2026-12-04, and a Claude Code session built it. `hyp version` shows a hash, not a version number.

hyp v2 used a different model. Its code, docs and records are kept on the `v2` branch. hyp v1 is kept at the `v1` tag.

## Credit

hyp starts from the work of others:

- **[Specification by Example](https://www.manning.com/books/specification-by-example)**, the book by Gojko Adzic (Manning, 2011). The people who want a change agree on concrete examples before the build, and the examples become the tests. hyp keeps the examples as plain text that the owner reads. It adds one rule: each example must fail on H0 before it counts.
- **[`show-me-your-work`](https://github.com/cursor/plugins/blob/ae5650febf4320793844c12c4adaa937f417f8da/harness/pstack/claude-code/skills/show-me-your-work/SKILL.md)**, a skill of Cursor's pstack. It keeps an append-only decision log. In the hyp store, no file changes after it is written. hyp adds that it calculates every state from the store, so no summary is needed.
- **Bayes.** The prior is stated before the evidence, evidence counts only if it could give either answer, and the update follows a rule. In hyp, H0 and the lines are the prior, and H0 shows that each example can fail. A fixed compare gives each verdict. hyp calculates no probability: a verdict is `met` or `failed`.
