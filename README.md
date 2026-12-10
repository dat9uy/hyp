# hyp

Write examples of done before the work starts. A change stays a guess until a build meets every one.

hyp is a command-line tool that keeps what you want and what each build did. You add a Goal: what you want, as lines, with examples that test each line. A runner, often an AI coding agent, offers builds. hyp runs your examples on each build and stores every verdict. You land a build only when it meets every example.

## Why hyp exists

When an AI coding agent makes a change, the agent decides alone when the work is done. It says "done" after a check that it chose. Often that check passes on the old code too, so it shows nothing about the change.

What the work teaches is lost too. You see a wrong result, and then you know what you want. That lesson stays in a chat, and the next session starts without it.

hyp takes the word "done" from the agent and gives it to your examples. It keeps each verdict, and each act of yours, in the store.

## The hyp model

The hyp model is a specification. An app implements it, as PostgreSQL implements SQL. hyp-cli, the `hyp` command, is one implementation. hyp-rethinking is a second one. The model names no word of any one app.

Two relations link the parts. Keep them apart:

- **Implements.** An app implements the model. Its own words fill the model's kinds. hyp-cli's store implements the model's log, and hyp-cli's commands implement the model's acts.
- **Measures.** hyp-cli also measures builds of any app, itself included. This is hyp-cli's role as the harness. It is no relation of the model.

```mermaid
flowchart TB
  M["the hyp model:<br/>a specification"]
  C["hyp-cli"]
  R["hyp-rethinking"]
  B["builds of any app"]
  C -- implements --> M
  R -- implements --> M
  C -- "measures, as the harness" --> B
```

A sentence that crosses the two layers names both: "the store of hyp-cli implements the log of the model". A word of one layer never stands alone in a rule of the other.

### What an app is

- **An app is its log, its machine and its representations.** The log keeps the app's events, in order. The machine calculates state from the log. A representation, such as a command line, replies to a call. "Store" is a word of hyp-cli, not of the model.
- **An app has a functional core and an imperative shell.** The core returns the events and the reply of a call as values. The shell then writes the events, writes the reply, and exits.
- **An actor's instructions are no part of the app.** A skill or a prompt tells an actor what to do. What the actor makes enters the app only as the content of a call. The app keeps that content as given.
- **An act is an ability, and a call produces.** An act with no call produces nothing. A call of an act gives a reply, and it can write events.
- **A refused call stores nothing.** Its reply shows each block. A refusal that must be kept is an event of its app.
- **A result that can differ between two runs is stored at its first run.** The app keeps that event for good.
- **An app states its own words through its own commands.** `hyp spec` is the first instance. No terms file holds them.

### The kinds

The model has one list of kinds, the same in every app. Each app shows its own words under these kinds, in the reply of a read. The third column reads today's `hyp spec`. The reply of `hyp spec` is the map from each kind to hyp-cli's word, and no other file holds it.

| Kind | What it is in the model | What implements it in hyp-cli |
|---|---|---|
| actor | a party that takes acts | `HYP_ACTOR`: the owner, or a runner |
| act | an ability that an actor can take | the `command` rows of add, place, withdraw, run, take, land and close |
| call | one act, taken one time, with its arguments | one `hyp` command line |
| offer | an act that the app offers to one actor | each row under `allowed:` in `hyp status` |
| guard | a condition that blocks a call | the `guard` rows |
| rule | a statement that the app keeps true | the `rule` rows |
| event | what the app's program cannot compute: what an actor gave in a call, or what the app observed from the world. A value that a program computes from events is no event | the `event` rows |
| log | the events of an app, in order | the events of a store. The read `hyp log` shows only the owner calls, so it is a view, not the log |
| state | what the machine calculates from the log | the `state` rows |
| move | an act from one state to the states it can lead to | the `move` rows |
| view | the rows that a read replies with | the `prints` rows in the replies of `status`, `log`, `show` and `spec` |
| reply | what one call gives back, with its exit code | the `exit` rows |
| trace | the reply of one call: the call, its move, and each event it wrote or each block | the `prints` row of each event that an act wrote |
| kind | the name of one of these kinds | the first word of each `hyp spec` row |

`hyp spec` names its rows by hyp-cli's own words today: `command`, `guard`, `event`, `state`, `move`, `exit`, `rule` and `prints`. The reply of a hyp-cli act shows no move row.

### Two implementations of the model

- **hyp-cli** is the app in this repository. It implements the model. It also measures builds: a runner builds an app under its Goals, and hyp-cli measures each build. Its words are Goal, line, example, build, run, verdict, judge and land. They are no words of the model. "Want" is a word of hyp-cli too: in hyp-cli a want has one form, a Goal.
- **A Goal on any app lives in a hyp-cli store.** "A Goal on X" is a Goal that measures builds of app X. The Goal is events of hyp-cli's log, and the log of app X holds no Goal.
- **hyp-rethinking** is a second implementation of the model. It helps the owner rethink one concept and decide its items on pages. Its prototype is the skill [skills/hyp-rethinking](skills/hyp-rethinking): pages and Python scripts. It keeps a log of its own. It takes none of hyp-cli's words, and it never writes the hyp-cli store. A Goal on hyp-rethinking lives in a hyp-cli store, as each Goal does.
- **The rehearsal is in hyp-cli's scope.** It turns an item of a hyp-rethinking page into a Goal. A page is scratch that ends at the rehearsal.

## hyp-cli

hyp-cli implements the hyp model, and this section uses hyp-cli's words. hyp is the command of hyp-cli. A hyp is one binary of it. The words below are the words of `hyp spec`, which shows the machine as the code acts on it. When this page differs from `hyp spec`, `hyp spec` wins.

### The rules hyp follows

- **You state what must be true before any build.** A Goal has one gap line or more, and at most 10 lines. A `gap` line is false on the starting build, H0, and a build must make it true. A `keep` line is true on H0, and a build must keep it true.
- **An example counts only if it can fail.** Guard `Kind` blocks an add where a check of a gap example is met on H0. It also blocks an add where a check of a keep example fails on H0. Guard `Goal kind` does the same at a place, on the Goal's last land.
- **A verdict is a fixed compare.** Each check of an example gets its own verdict on the output. Nobody reads the output to decide.
- **A check gets one verdict on one build by one judge.** The judge is the hyp that runs and compares. hyp stores the verdict for good. Guard `Stable` blocks a second verdict for the same check, build and judge.
- **A description counts only when hyp runs the build.** hyp compares the rows of the build's replies. A model that nothing runs can drift from the code, and nothing fails.
- **hyp calculates every state.** A Goal's state comes from its stored events. No command sets a state.
- **Only the owner changes the want.** Only the owner adds, places, withdraws, lands and closes. A runner runs builds.
- **hyp writes no git state.** It may read the bytes of a commit, and nothing more.

### A Goal's states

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

A candidate is a build other than H0 with a met verdict on every check of every example the Goal holds. It has no failed verdict on any check. A land takes a candidate. The `move` rows of `hyp spec` give every move.

### An example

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
- `-- point: PATH --`: at most one. It names one owner call. The run then finds the store right after that call at PATH.
- `-- do --`: at most one. Each line is a step that hyp runs with `/bin/sh -c` in a fresh copy of the build's files, with the inputs added.
- `-- look --`: exactly one, of one row. hyp runs it after the steps, in the same folder.
- `-- see --`: a text that the output must hold as whole words. A word is a run of letters, digits, `_` and `-`, so `hi` is not in `hi-fi`.
- `-- never see --`: a text that the output must not hold as whole words.
- `-- see only --`: the whole output.

The output is the rows of the look, then a row `exit N` with its exit code. A do step that exits 0 adds nothing. A do step that exits other than 0 adds its rows and its `exit N` first. Each check gets its own verdict, named by the hash of the do + look pair and the hash of the check. The words stay out of both hashes, so new words keep each verdict.

`hyp try` shows a row for each check, and the output under each failed row. It shows a draft with no check as an `unchecked` row, with its output. An add or a place refuses an example with no check. An examples folder holds only files `line-N/KEY.txtar`, such as `line-1/greeting-says-hi.txtar`.

### How a Goal runs

```sh
HYP_ACTOR=owner hyp init ./store # once: make a new store, with no event in it
export HYP_STORE=$PWD/store # the store; hyp has no default store

# 1. Write the examples into ex/, then see each verdict on H0. try writes nothing.
HYP_ACTOR=owner hyp try ex H0

# 2. Rehearse the add in a scratch store, which hyp init makes and no one keeps.
#    See "Before the add" below.

# 3. Add the Goal. hyp runs the examples on H0 and keeps H0's bytes. The add
#    takes no name. It names the Goal by the proquint of the first 4 bytes of
#    the sha256 of its add event, and its add row shows that name. NAME below
#    is that name.
HYP_ACTOR=owner hyp add --base H0 --words "Say hi." \
  --line "gap: the greeting says hi" --examples ex

# 4. A runner offers a build, a folder or a commit, and runs it.
HYP_ACTOR=bot hyp run NAME b1

# 5. Status shows the state, every event, and each act it allows as a command.
HYP_ACTOR=owner hyp status NAME # state: open has a candidate

# 6. Land the candidate. The land runs nothing, and it keeps the build's bytes.
HYP_ACTOR=owner hyp land NAME b1
```

When you see a gap in a candidate, you have two ways on:

- **The gap falls under a line of the Goal.** Place a new example that tests it. No build is a candidate again until a run meets it.
- **The gap needs a new line.** Lines are fixed at the add. Land the candidate, then add a new Goal with `--base` on the landed build.

[AGENTS.md](AGENTS.md) gives the steps of a runner that builds a Goal of this repository with `/goal`.

### Before the add

When you say yes to a want, an agent drafts a coarse Goal at once. It holds your words, a line for each part you accepted, and an example for each line. A part that H0 already does is a keep line. You add it at once, so the want waits in your store, and `hyp status` lists it.

- **The agent writes only how to look.** It writes the `do` and the `look`, never what to see. One rule cuts each check from real replies, and you may edit any check.
- **A trial build gives the replies you want first.** When no build gives them yet, the agent writes one.
- **H0 is the breaking build of each gap line.** A look writes `$ COMMAND` before each call. The cut keeps one check for each call whose reply rows differ on H0.
- **A switched build of H0 shows that a keep check can fail.** A switched build is a copy of a build with one source change. The agent makes one of H0 for each keep line.
- **A scratch store shows each land row.** The agent adds the Goal there, and runs the trial build and each switched build. The rehearsal shows the name that the add gives the Goal.

### Before the land

The drafting goes on in your store, by place and withdraw. A rehearsal shows what your examples do not decide.

- **A variant changes one row of `hyp spec`.** It is a switched build whose `hyp spec` differs from the trial build's in one row. The agent makes one for each row that the trial build adds or words otherwise than the last land. With no land after the add, H0 takes its place.
- **A variant can keep every line and give another reply.** Its land row names a build that your examples do not separate. The agent then compares the replies of your examples on both builds.
- **A choice starts at its row.** A page names each variant by its row, as both builds reply it. Then it gives the first call whose rows move, the first moved row, and the source change.
- **A row that no call moves is no choice.** No example reaches that row. The pull request lists it.
- **You pick the reply you want.** A check cut from it becomes an example. You place it, and withdraw each coarse example that it replaces.
- **A line that must change needs a new Goal.** Close the Goal, and add the new one with `--after` the old add.

Switched builds run only at a try or in a scratch store, never in your store. The app's own tests never count for a Goal line: they are the runner's check before any run. The skill [skills/hyp-goal-rehearsal](skills/hyp-goal-rehearsal) runs these steps, and writes a page of the choices that you pick from.

### Commands

| Command | Who | What it does |
|---|---|---|
| `add` | owner | adds a Goal with its words, lines, H0 and examples |
| `place` | owner | adds new examples to an open Goal |
| `withdraw` | owner | takes one example out of a Goal for good, with a reason |
| `run` | any actor | runs a Goal's examples on a build, and stores each new verdict |
| `take` | any actor | copies results from another store, such as a clone, into this one |
| `land` | owner | ends a Goal on a candidate, and keeps its bytes |
| `close` | owner | ends a Goal with no land, with a reason |
| `try` | a read | runs draft examples on a build, and shows each verdict; writes nothing |
| `status` | a read | shows every Goal, or one Goal with its state, H0, last land, examples and events, then the acts it allows |
| `log` | a read | shows each owner call in order, with its tail |
| `show` | a read | shows one event, or one example, by its id |
| `get` | a read | writes a kept build, a kept hyp or an example into a new folder |
| `clone` | a read | copies the store into a new folder, as a clone that takes runs only |
| `init` | a read | makes a new store in a new folder, and writes no event in it |
| `spec` | a read | shows the machine that the code acts on |
| `help` | a read | shows one usage row for each command |
| `version` | a read | shows the judge hash |

hyp exits 0 when done. It exits 1 when each block of a refused call is one that some store would not give. It exits 2 when a block is one that every store gives. It exits 3 when the environment fails.

## The hyp-cli store

A store is a folder that `hyp init ./DIR` makes. `HYP_STORE` names it, and hyp has no default store. The store implements the model's log for hyp-cli: its `events` folder is that log. Its lists, kept builds and kept hyps are hyp-cli's own, with no kind of the model.

- **The store holds four kept folders.** `events` holds the events. `lists` holds one list for each owner call. `builds` holds the kept builds. `hyps` holds the kept hyps. Each file has the name of its hash.
- **No file changes.** hyp only adds files, so each event and each verdict stays for good. A read calculates each state from the events.
- **Each owner call writes a list.** A list names the files present right after that call. `--when ID` makes a read keep only the events of that call's list.
- **The store keeps the bytes that a later run needs.** It keeps H0 at each add, the landed build at each land, and the hyp of each owner call. `hyp get` gives each one back.
- **Each call is by a hyp that an earlier owner call names.** The first call in a store may name a new hyp, and so may an owner call with `--new-hyp`. `hyp status` names the judge: the hyp of the last owner call.
- **`HYP_ACTOR` names the actor of every call, a read too.** The guard `Actor set` refuses a call with no `HYP_ACTOR`. The name `owner` is the owner, and any other name is a runner. No event stores the actor. The guard `Owner acts` refuses an owner act by a runner.
- **A clone takes runs only.** `hyp clone` copies the store, and `hyp take` carries results from a clone back.
- **A read skips each owner call that it cannot read.** It skips every call of that call's Goal with it. It replies with one `past` row for each call it skips, and a skip alone exits 0.

A skipped call has a file that is absent, or a file that the current hyp cannot decode, such as one of an older form. The `past` row names that file.

## hyp and TanStack Oracles

[TanStack Oracles](https://github.com/tanstack/oracles) is a JS/TS test framework with a gap-check command line, lint rules and agent skills. The developer decides the laws, and an agent writes the checks. hyp and Oracles share some ideas, and differ on purpose in others.

The two tools use some words with other meanings. This section says "X in Oracles corresponds to Y in hyp", and keeps hyp's words.

### Shared ideas

| In Oracles | Corresponds in hyp to |
|---|---|
| a law, with its statement | a Goal line, `gap` or `keep` |
| RED: the oracle fails on unchanged production | guard `Kind`: each check of a gap example fails on H0 |
| a calibration: a named wrong answer that a law must reject | a switched build of H0 for each keep line, on which a keep check must fail |
| GREEN | a candidate: met on every check of every example |
| `differs`, one exact data compare | a check: `see`, `never see` or `see only` |
| `crashed`: production threw | a do step that exits other than 0 adds its rows and `exit N` to the output |
| a survivor that no history reaches (`unreached`, `not-observed`) | a row that no example reaches, which the pull request lists |
| a distinguishing witness | the first call whose rows move, with the output of each build |
| the developer approves each law | only the owner adds, places, withdraws, lands and closes |

### Deliberate differences

- **Who writes the model.** In Oracles an agent writes an independent model and the check code, and a review checks that the model is independent. hyp has no separate model file. The agent writes only how to look. One rule cuts each check from real replies, and the owner's add makes it the Goal's.
- **A survivor is the owner's choice, not a defect.** In Oracles each surviving mutant is a gap that the agent closes. In hyp a variant that meets every example, and moves a call of an example, is a choice for the owner. hyp never calls a build wrong, and the owner picks the output.
- **Variants come from `hyp spec` rows, not from code operators.** Oracles mutates owned code with operators. A hyp variant changes the one place that writes one row of `hyp spec`.
- **The first result is kept.** In Oracles a test whose result varies judges nothing. In hyp a check gets one verdict on one build by one judge, and guard `Stable` refuses a second, different one.
- **H0 is a gate, not only evidence.** Oracles asks for RED as evidence. hyp refuses each add and place whose gap example is met on H0, or on the last land.
- **No random campaign in a run.** Oracles runs fixed seeds and a random campaign. A random campaign could give two verdicts for one check, build and judge. A seed inside the example bytes is part of the pair hash, so it keeps one verdict.

### One word, two meanings

| Word | In Oracles | In hyp |
|---|---|---|
| oracle | a law and its model | no word; the judge runs and compares |
| gap | owned behaviour that no law judges | a `gap` line: false on H0 |
| check | code that compares a trace with the model | `see`, `never see` or `see only` |
| judge | in its bug-search benchmark, an LLM that classifies repros | the hyp that runs the examples and compares |
| trace | the observations of one history | the reply of one call |
| model | the code that gives the expected result | the hyp model: the specification that each app implements |
| verdict | `pass` or `violation` of one history | `met` or `failed` of one check |

## Get started

hyp needs Go 1.27.3 or later to build, and `/bin/sh` to run examples. It needs git only to read a commit as a build.

```sh
git clone https://github.com/dat9uy/hyp && cd hyp
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o hyp ./cmd/hyp
HYP_ACTOR=owner ./hyp version    # hyp H, where H starts the sha256 of this binary
HYP_ACTOR=owner ./hyp help
HYP_ACTOR=owner ./hyp spec
```

The first act in a new store needs nothing more. When you act with a new hyp in a store that has acts, add `--new-hyp`.

## Read next

- `hyp spec`: the machine, as the code acts on it.
- [AGENTS.md](AGENTS.md): how hyp is changed, how a runner builds a Goal with `/goal`, and how to build and test hyp.
- [bootstrap/examples](bootstrap/examples): the examples of the first Goal, the kernel. They use the form before `do`, `look` and the checks, so the current hyp cannot read them.
- [skills/hyp-goal-rehearsal](skills/hyp-goal-rehearsal): the rehearsal of an add or a place.
- [skills/hyp-rethinking](skills/hyp-rethinking): the prototype of the second implementation.

## Status

hyp v3 is experimental. One author builds and tests it. `hyp version` shows a hash, not a version number.

hyp v2 used a different model. Its code, docs and records are kept on the `v2` branch. hyp v1 is kept at the `v1` tag.

## Credit

hyp starts from the work of others:

- **[Specification by Example](https://www.manning.com/books/specification-by-example)**, the book by Gojko Adzic (Manning, 2011). The people who want a change agree on concrete examples before the build, and the examples become the tests. hyp keeps the examples as plain text that the owner reads. It adds one rule: each example must fail on H0 before it counts.
- **[`show-me-your-work`](https://github.com/cursor/plugins/blob/ae5650febf4320793844c12c4adaa937f417f8da/harness/pstack/claude-code/skills/show-me-your-work/SKILL.md)**, a skill of Cursor's pstack. It keeps an append-only decision log. In the hyp store, no file changes after hyp writes it. hyp adds that it calculates every state from the store, so no summary is necessary.
- **Bayes.** The prior is stated before the evidence, evidence counts only if it could give either answer, and the update follows a rule. In hyp, H0 and the lines are the prior, and H0 shows that each example can fail. A fixed compare gives each verdict. hyp calculates no probability: a verdict is `met` or `failed`.
