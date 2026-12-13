# hyp

Write examples of done before the work starts. A change stays a guess until a build meets every one.

hyp is a command-line tool that keeps what you want and what each build did. You add a Goal: what you want, as lines, with examples that test each line. A runner, often an AI coding agent, offers builds. hyp runs your examples on each build, stores each run, and shows the state of each check. You land a build only when it meets every example.

## Why hyp exists

When an AI coding agent makes a change, the agent decides alone when the work is done. It says "done" after a check that it chose. Often that check passes on the old code too, so it shows nothing about the change.

What the work teaches is lost too. You see a wrong result, and then you know what you want. That lesson stays in a chat, and the next session starts without it.

hyp takes the word "done" from the agent and gives it to your examples. It keeps each run of your examples, and each act of yours, in the store, and each read computes the state of each check from those runs.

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

- **An app is its log, its machine and its representations.** The log keeps the app's events, in order. A representation, such as a command line, replies to a call. "Store" is a word of hyp-cli, not of the model.
- **The machine has two parts.** Its acts come before the log: they say which calls an actor can make and what a call can take in. Its fold comes after the log: it calculates state, guards and offers from events, and writes nothing back. A change of the acts changes only later calls. A change of the fold reads the same log in a new way.
- **A program is one version of an app's machine.** Each kept event and each state row names its program. Two programs can calculate two states from one log.
- **The machine calculates one state for each subject that events name.** A move joins two states of one subject.
- **The actor gives the log of a call.** The log up to one call is a log, and the fold reads it the same way.
- **What a call writes outside the log is part of its reply.** A later call takes it only as what an actor gave.
- **The app gives each kept event one name.** A later call names an earlier event only by that name.
- **The parts make one loop.** An actor takes an offer as a call of an act. The call keeps events in the log. The fold calculates state from the log, and the state gives the next offers.

```mermaid
flowchart LR
  O["offer"] -- "an actor takes it" --> C["call of an act"]
  C -- "keeps" --> E["events in the log"]
  E -- "the fold calculates" --> S["state"]
  S -- "gives" --> O
```

- **An app has a functional core and an imperative shell.** The core returns the events and the reply of a call as values. The shell then writes the events, writes the reply, and exits.
- **An act is an ability, and a call produces.** An act with no call produces nothing. A call of an act gives a reply, and it can write events.
- **A refused call stores nothing.** Its reply shows each block. A refusal that must be kept is an event of its app.
- **A result that can differ between two runs is stored at its first run.** The app keeps that event for good.
- **An act that keeps no event shows that its input can be produced again.** What its call took in comes again from what the app keeps. Some of it cannot come again, such as who called or the clock. The act keeps that part, or names its loss in words.
- **An app states its own words through its own calls.** `hyp spec` is the first instance. No terms file holds them.

### Actors and their instructions

- **An actor's instructions are no part of the app.** A skill or a prompt tells an actor what to do. What the actor makes enters the app only as the content of a call. The app keeps that content as given.
- **An instruction has two readers.** An agent reads it when it acts. The owner reads it to know what to do. Both are actors, so an instruction outside the app is normal.
- **An instruction holds no fact of its app.** Each fact that an actor needs is a row of a reply.
- **Each call that an actor may make is an offer of the app.** Each call that it may not make is a guard. An instruction names an offer by its act, and the app spells the call.
- **An instruction keeps the actor's name.** The app cannot prove a name, so the instruction gives it, as "never `owner`" in [AGENTS.md](AGENTS.md).
- **Work that must give two actors the same result is a call of the app.** No instruction spells it.
- **Text that a later call or another actor reads is a view or an event of the app.** An actor carries it as given.

So an instruction holds five things: the actor's name, one entry call, the names of acts and rows as the app states them, the order of the calls, and how to make the content of a call. When a build changes the app, the instruction stays true, or it names an act or a row that the app no longer states. The gate of this repository checks both.

### The kinds

The model has one list of kinds, the same in every app. Each app states them in the reply of a read: hyp-cli states each one in a `kind` row of `hyp spec`, in these words. A test of this repository compares this table with those rows.

| Kind | What it is in the model |
|---|---|
| actor | a party that takes acts |
| act | an ability that an actor can take, with the moves that a call of it can take |
| call | one act, taken one time by one actor, with its arguments |
| offer | an act that the app offers to one actor |
| guard | a condition that blocks a call |
| rule | a statement that the app keeps true |
| event | what the app's program cannot compute: what an actor gave in a call, or what the app observed from the world |
| log | the events that the app keeps, in order |
| state | what the machine calculates from events, the log's or the call's own |
| move | a path from one state to a state, the same state or another; acts share it; an accepted call takes one move of its act, and a refused call takes none |
| kind | the name of one of these kinds |

Each row of `hyp spec` starts with the kind that it fills, and so does each row of every other reply. So `hyp spec` is the map from each kind to hyp-cli's words, and no other file holds it.

### Two implementations of the model

- **hyp-cli** is the app in this repository. It implements the model. It also measures builds: a runner builds an app under its Goals, and hyp-cli measures each build. Its words are Goal, line, example, check, build, run, judge and land. They are no words of the model.
- **A Goal on any app lives in a hyp-cli store.** "A Goal on X" is a Goal that measures builds of app X. The Goal is events of hyp-cli's log, and the log of app X holds no Goal.
- **hyp-rethinking** is a second implementation of the model. It helps the owner rethink one concept and decide its items on pages. Its prototype is the skill [skills/hyp-rethinking](skills/hyp-rethinking): pages and Python scripts. It keeps a log of its own. It takes none of hyp-cli's words, and it never writes the hyp-cli store. A Goal on hyp-rethinking lives in a hyp-cli store, as each Goal does.
- **The rehearsal is in hyp-cli's scope.** It turns an item of a hyp-rethinking page into a Goal. A page is scratch that ends at the rehearsal.

## A tour of hyp-cli

This page states no fact of hyp-cli. hyp states each one in a reply, and this tour shows where to read it. It uses hyp-cli's words.

### Start

hyp needs Go 1.27.3 or later to build, and `/bin/sh` to run examples. It needs git only to read a commit as a build.

```sh
git clone https://github.com/dat9uy/hyp && cd hyp
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o hyp ./cmd/hyp
HYP_ACTOR=owner ./hyp version
HYP_ACTOR=owner ./hyp spec
HYP_ACTOR=owner ./hyp init ./store
HYP_STORE=$PWD/store HYP_ACTOR=owner ./hyp status
```

These are the only calls that this page spells. The reply of `hyp status` ends with its `offer` rows, and each row under `offer allowed:` gives a call that hyp offers you now, spelled in full after the act's name. Take an offer, put your own values where it holds a word in capitals, and call `hyp status` again to see the next offers.

### Read the machine

`hyp spec` replies with the machine, one clause to a row. Each row starts with its kind:

- The `actor` rows say who takes which act. The `act` rows give each act's checks, what it writes and its moves. The `call` rows give each usage.
- The `offer` rows give the acts of each state. The `state` and `move` rows give each state and each path between states.
- The `guard` rows give each block, with its exit code. The `rule` rows are the rules that hyp keeps true, such as rule `types`: each check of a gap example fails on H0.
- The `event` and `log` rows say what the store keeps. The last `rule` rows give each exit code and the shape of each reply row. `hyp spec --exact` gives each shape exactly.

### A Goal

A Goal is what you want, as lines, with examples that test each line. Rules `goals`, `types`, `candidates` and `stable` say what a Goal holds and when a build is a candidate. A Goal moves through its states by acts:

1. You write examples, and take the `try` offer on H0. A try writes nothing.
2. You rehearse the add, as "Before the add" says.
3. You take the `add` offer. hyp runs the examples on H0, and the add row names the Goal.
4. A runner, often an AI coding agent, takes the `run` offer with a build.
5. Your `hyp status NAME` shows the state of each check. When a build meets every check, it offers its `land`.
6. You take the `land` offer, or the `close` offer.

When you see a gap in a candidate, you have two ways on:

- **The gap falls under a line of the Goal.** Take the `place` offer with a new example that tests it. No build is a candidate again until a run meets it.
- **The gap needs a new line.** Lines are fixed at the add. Land the candidate, then add a new Goal on the landed build.

[AGENTS.md](AGENTS.md) is the instruction of a runner that builds a Goal of this repository with `/goal`.

### An example

An example is one text file. This one tests the line "the greeting says hi". A test of this repository reads it with hyp's own reader:

```text
-- words --
After a name is set, greet says hi to that name.
-- calls --
./greet set Ann
./greet
-- see --
$ ./greet
hi, Ann
-- never see --
debug
```

Rules `form`, `examples`, `words`, `output` and `hashes` say how hyp reads an example, runs it and gives the state of each check.

The `calls` section holds one call a row, run with no shell. Each call runs the one program of the example, `./greet` here: the program of its first call. It is an input of the example or a file that the build call made, and guard `Program` blocks each other call. A `do` or a `look` section is the old form, and rule `form` refuses it. hyp writes the `$` row and the `exit N` of each call itself, and a check names a varying value, such as a hash, by its place in the output, as `ID1`. A later call row may name that place too, and gets its value; guard `Places` blocks a place that no earlier reply holds. Rules `no-shell` and `by-place` say how. An add may give one build call, which makes the program of each build, and rule `build-call` says where it runs. A try shows each check of a draft, and a draft with no check as an `unchecked` row with its whole output.

### Before the add

When you say yes to a want, an agent drafts a coarse Goal at once. It holds your words, a line for each part you accepted, and an example for each line. A part that H0 already does is a keep line. You add it at once, so the want waits in your store, and `hyp status` lists it.

- **The agent writes only how to look.** It writes the calls, never what to see. One rule cuts each check from real replies, and you may edit any check.
- **A trial build gives the replies you want first.** When no build gives them yet, the agent writes one.
- **H0 is the breaking build of each gap line.** hyp writes `$ COMMAND` before the rows of each call. The cut keeps a `see` for each call whose reply rows differ on H0, and a `never see` of the rows of H0 that the trial build does not write.
- **A switched build of H0 shows that a keep check can fail.** A switched build is a copy of a build with one source change. The agent makes one of H0 for each keep line.
- **A scratch store shows each land row.** The agent adds the Goal there, and runs the trial build and each switched build. The rehearsal shows the name that the add gives the Goal.
- **A new Goal takes the head of the open landing as its base.** The landing is each Goal that is open in your store, and its branch is `landing`. With no Goal open, the base is `main`.
- **A need is a keep line.** When a Goal rests on what another Goal makes, a keep line holds the rows that it uses. Guard `Line type` refuses the add on a base that lacks them.

### Before the land

The drafting goes on in your store, by place and withdraw. A rehearsal shows what your examples do not decide.

- **A variant changes one row of `hyp spec`.** It is a switched build whose `hyp spec` differs from the trial build's in one row. The agent makes one for each row that the trial build adds or words otherwise than the last land. With no land after the add, H0 takes its place.
- **A variant can keep every line and give another reply.** Its land row names a build that your examples do not separate. The agent then compares the replies of your examples on both builds.
- **A choice starts at its row.** A page names each variant by its row, as both builds reply it. Then it gives the first call whose rows differ, the first row that differs, and the source change.
- **A row that no call moves is no choice.** No example reaches that row. The pull request lists it.
- **You pick the reply you want.** A check cut from it becomes an example. You place it, and withdraw each coarse example that it replaces.
- **A line that must change needs a new Goal.** Close the Goal, and add the new one after the old add.
- **The picks of a landing wait for its end.** The landing closes when each open Goal has a candidate, and no Goal is added until the land. You then pick on one page, place each pick on its Goal, and land each Goal on one build.

Switched builds run only at a try or in a scratch store, never in your store. The app's own tests never count for a Goal line: they are the runner's check before any run. The skill [skills/hyp-goal-rehearsal](skills/hyp-goal-rehearsal) makes these calls, and writes a page of the choices that you pick from.

### The store

The store of hyp-cli implements the log of the model: its `events` folder is that log. The `log` rows of `hyp spec` say what else it keeps, and rules `store`, `kept`, `actors`, `clones` and `skip` say how hyp reads and writes it.

## hyp and TanStack Oracles

[TanStack Oracles](https://github.com/tanstack/oracles) is a JS/TS test framework with a gap-check command line, lint rules and agent skills. The developer decides the laws, and an agent writes the checks. hyp and Oracles share some ideas, and differ on purpose in others.

The two tools use some words with other meanings. This section says "X in Oracles corresponds to Y in hyp", and keeps hyp's words.

### Shared ideas

| In Oracles | Corresponds in hyp to |
|---|---|
| a law, with its statement | a Goal line, `gap` or `keep` |
| RED: the oracle fails on unchanged production | guard `Line type`: each check of a gap example fails on H0 |
| a calibration: a named wrong answer that a law must reject | a switched build of H0 for each keep line, on which a keep check must fail |
| GREEN | a candidate: met on every check of every example |
| `differs`, one exact data compare | a check: `see`, `never see` or `see only` |
| `crashed`: production threw | a call adds its rows and `exit N` to the output |
| a survivor that no history reaches (`unreached`, `not-observed`) | a row that no example reaches, which the pull request lists |
| a distinguishing witness | the first call whose rows differ, with the output of each build |
| the developer approves each law | only the owner adds, places, withdraws, lands and closes |

### Deliberate differences

- **Who writes the model.** In Oracles an agent writes an independent model and the check code, and a review checks that the model is independent. hyp has no separate model file. The agent writes only how to look. One rule cuts each check from real replies, and the owner's add makes it the Goal's.
- **A survivor is the owner's choice, not a defect.** In Oracles each surviving mutant is a gap that the agent closes. In hyp a variant that meets every example, and moves a call of an example, is a choice for the owner. hyp never calls a build wrong, and the owner picks the output.
- **Variants come from `hyp spec` rows, not from code operators.** Oracles mutates owned code with operators. A hyp variant changes the one place that writes one row of `hyp spec`.
- **The first result is kept.** In Oracles a test whose result varies judges nothing. In hyp a pair gets one set of steps on one build, by any hyp, and guard `Stable` refuses a second, different one.
- **H0 is a gate, not only evidence.** Oracles asks for RED as evidence. hyp refuses each add and place whose gap example is met on H0, or on the last land.
- **No random campaign in a run.** Oracles runs fixed seeds and a random campaign. A random campaign could give two sets of steps for one pair, build and hyp. A seed inside the example bytes is part of the pair hash, so each check keeps one state.

### One word, two meanings

| Word | In Oracles | In hyp |
|---|---|---|
| oracle | a law and its model | no word; the judge runs and compares |
| gap | owned behaviour that no law judges | a `gap` line: false on H0 |
| check | code that compares a trace with the model | `see`, `never see` or `see only` |
| judge | in its bug-search benchmark, an LLM that classifies repros | the hyp that runs the examples and compares |
| trace | the observations of one history | no word; the reply of one call |
| model | the code that gives the expected result | the hyp model: the specification that each app implements |
| verdict | `pass` or `violation` of one history | no word; the state of one check: `met` or `failed` |

## Read next

- `hyp spec`: the machine, as the code acts on it.
- `hyp status`: each Goal, and each call that hyp offers you now.
- [AGENTS.md](AGENTS.md): how hyp is changed, how a runner builds a Goal with `/goal`, and how to build and test hyp.
- [bootstrap/examples](bootstrap/examples): the examples of the first Goal, the kernel. They use a form before the calls and the checks, so the current hyp cannot read them.
- [skills/hyp-goal-rehearsal](skills/hyp-goal-rehearsal): the rehearsal of an add or a place.
- [skills/hyp-rethinking](skills/hyp-rethinking): the prototype of the second implementation.

## Status

hyp v3 is experimental. One author builds and tests it. `hyp version` shows a hash, not a version number.

hyp v2 used a different model. Its code, docs and records are kept on the `v2` branch. hyp v1 is kept at the `v1` tag.

## Credit

hyp starts from the work of others:

- **[Specification by Example](https://www.manning.com/books/specification-by-example)**, the book by Gojko Adzic (Manning, 2011). The people who want a change agree on concrete examples before the build, and the examples become the tests. hyp keeps the examples as plain text that the owner reads. It adds one rule: each example must fail on H0 before it counts.
- **[`show-me-your-work`](https://github.com/cursor/plugins/blob/ae5650febf4320793844c12c4adaa937f417f8da/harness/pstack/claude-code/skills/show-me-your-work/SKILL.md)**, a skill of Cursor's pstack. It keeps an append-only decision log. In the hyp store, no file changes after hyp writes it. hyp adds that it calculates every state from the store, so no summary is necessary.
- **Bayes.** The prior is stated before the evidence, evidence counts only if it could give either answer, and the update follows a rule. In hyp, H0 and the lines are the prior, and H0 shows that each example can fail. A fixed compare gives the state of each check. hyp calculates no probability: the state of a check is `met` or `failed`.
