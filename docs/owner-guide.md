# Owner guide

You are the owner of a Goal when you add it. This guide tells you how to use the two skills and the flow of a Goal: first the hyp-grill skill, then the run, then you land, close or re-grill. Read the [README](../README.md) first: it says what a Goal, a line, an example and a Hypothesis are. [glossary.md](glossary.md) defines each word. The rules are in the binary: `hyp spec` prints every state, act and guard, and `hyp status G --role owner` prints the acts you may take now.

## What you decide

hyp gives four decisions to you, and to no agent:

- **What must be true.** The Goal's words and lines, against the base commit H0, are the only wants that the agents work toward.
- **Which build you want.** When two builds meet every line, only you select.
- **When the Goal ends.** You land it at a stop, or you close it at any time.
- **What merges.** hyp writes nothing to GitHub. You merge each PR yourself.

You read examples and their outputs, not code. You read code only at the merge, where you can reject how the build works.

## The flow

```mermaid
stateDiagram-v2
  [*] --> written: you add the Goal
  [*] --> open: you add the Goal with its examples
  written --> open: you place the examples
  open --> selected: the runs show one candidate, or you select
  selected --> open: you unselect, and the grill re-grills
  open --> ended: you land at a stop, or close
  selected --> ended: you land, or close
  written --> ended: you close
  ended --> [*]
```

### 1. The grill: the hyp-grill skill

A real event, such as a refusal or a run you flag, starts the work. A fact an agent found is a finding (`hyp finding add`) from the moment it is found. An issue tracks the process toward a want: the event, your decisions and the split into Goals. It closes when the last Goal that holds a want of it has landed. Start a session with the [hyp-grill](../skills/hyp-grill/SKILL.md) skill and give it the issue, or the findings when there is no issue.

- The grill asks you only what you want to be true, never how to build it. Each question gives options. Each option has a label and a description of what the runner then builds. You answer with a label.
- The grill drafts the `hyp add goal` command with your actor. You run it yourself:

  ```bash
  export HYP_ACTOR=<your actor> HYP_ROLE=owner
  hyp add goal --words "<one sentence>" \
    --line "gap:<what the build must make true>" \
    --line "guard:<what the build must keep true>"
  ```

- The grill writes the examples and runs each one on H0. Each example must agree with its line there: a gap example fails on H0, and a guard example is met on H0. When the change moves through states, the grill also writes a model and its chart with the [hyp-statechart](../skills/hyp-statechart/SKILL.md) skill. When two builds meet every example and print different things in one case, the grill shows you the case and what each build prints. You choose the output you want.
- The grill writes the examples in a named draft in the clone's trace (`hyp draft path NAME` prints its folder), outside every commit, and tries each one there. You add the Goal with `--draft NAME`: hyp reads the default tip `origin/HEAD` as H0, reads the draft once, runs each example on H0, keeps the bytes it read in the clone's store, and the Goal is open. hyp writes no file of the checkout and no git state: a Goal in work lives in the clone's store. The grill's hand-off lists your decisions and a part "Not covered": each want that no example checks. No runner gets a "Not covered" item as a task.
- Nothing reaches git until the land. The runner's worktrees of this clone read the Goal and its examples from the clone's store.

### 2. The run

`hyp status G` prints the runner's Start prompt of an open Goal, ready to copy. Start a runner session and give it that prompt, and nothing else. The prompt names no issue: the issue of the Goal closed when you added the Goal. The runner follows the run rules of the hyp-grill skill.

- Each build that the runner offers is a Hypothesis. The budget is three Hypotheses after H0.
- The runner's runs stay in its clone's trace: the runner commits no event. With one candidate, a build that meets every line and passes the guard Spec on the Goal's model, `hyp status G` shows the Goal selected on it and prints the PR body: the Goal's words, each line, each example's words, each chart of the model, and the selected commit and row. It holds no result of an example: every example is met on that commit.
- With two candidates, only you select.

hyp stops the run and waits for you at a stop:

- **Selected.** Read the PR body, then read the code of the selected commit for its direction. When the build changes the kept model, `hyp status G` lists each changed step by its command and each changed rule with the words of the line it names; the grill turns each into a case you see as outputs. To see what an example prints on that commit, run `hyp try G LINE/EXAMPLE --commit C`.
- **Two candidates.** Two builds meet every line. `hyp status G --role owner` prints the outputs of each build and a `hyp select` line for each one. Select the build you want, or place an example the grill writes that fails the other.
- **Budget used.** Three Hypotheses ran and none meets every line. `hyp status G --role owner` prints the outputs table. A cell shows only the start of the first line: open `outputs/<hash>` in the trace of the clone that ran it to read every byte.

### 3. You land, close or re-grill

- **Land.** `hyp land G COMMIT` ends a selected Goal on that commit. Run it in the worktree whose HEAD is that commit, after `git fetch origin`. The land carries the evidence: the commit, H0, its tree, its row and each example's verdict there. When your clone holds no Result of an example on that commit, the land runs it first, and it lands only when every example is met. It is the one act that reads the default branch's history: it refuses a commit that lacks H0 or holds default-branch code newer than H0, and when the default tip is newer than H0, it runs every example there and merges the build into it in a temporary object folder. An example that does not give its line's verdict on the tip, or a conflict, stops the Goal at land refused: `hyp open G` opens it again on that tip with a new budget, when every example gives its line's verdict there. A land that passes writes the Goal's record, `goals/<G>/`, into the worktree and commits nothing. You commit it, and one land PR holds the build and the record. `hyp land G` with no commit ends the Goal at Two candidates or Budget used. The landed Goal is a snapshot of your decision, and a later Goal can cite it with `--from G`.
- **Close.** `hyp close G` ends a Goal that you will not go on with, at any stop or none. The closed Goal keeps its rows and verdicts, and a later Goal can cite it with `--from G`, as it cites a landed one.
- **Re-grill.** When your review finds a gap in a selected Goal, run `hyp unselect G COMMIT`. The unselect names the commit you reject: no clone shows the Goal selected on its row again. The Goal is open again, each Hypothesis and verdict stays, and the budget starts again. Start a hyp-grill session on the Goal. The grill writes an example on an existing line, you place it, and the runner runs again. At Budget used, the grill can also re-grill an example: a new version only adds a floor or a ceiling, and it gives the runner three new Hypotheses.

A gap that needs a new line is a new Goal. Land or close this Goal, then add a new Goal with `--from G`. An ended Goal takes no write.

`--from G` cites only an ended Goal. No rule of a Goal reads a second Goal in work: a Goal that needs another Goal's change is added after that Goal lands, on the default tip that holds it.

## What you read

`hyp status G --role owner` prints the state block of one Goal:

- **The first line**: the Goal, its state and the Hypotheses used. H0 is not counted.
- **`stop:`**: the stop, the act that caused it and when, or `none`.
- **`waits:`**: `grill` while the Goal is written, `owner` at a stop, else `none`.
- **`owner may:`**: each act that you may take now, as a command line ready to run.
- **`landed:`** or **`closed:`**: on an ended Goal, which end it was, by whom and when.
- **`refused at replay:`**: a merged log broke a rule. hyp skips that event and keeps it in the log. A run that another clone wrote before your end and that reached your log after it is listed here, so the ended Goal shows the same rows in every clone.

`hyp show <actor>` prints what hyp printed to that actor, byte for byte. Use it to read what the runner saw.
