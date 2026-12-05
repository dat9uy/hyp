# Working on hyp

hyp v3 is on `main`. Its kernel landed on 2026-12-04 as the Goal `kernel`, in the owner's store `~/.hyp`.

## Each change is a Goal

- A change to what hyp prints or does starts as a Goal. The owner adds it to `~/.hyp`, with its words, lines and examples.
- The Goal is the authority for its work. Read it with `HYP_STORE=~/.hyp hyp status NAME`, and read one example with `hyp show ID`. `hyp spec` prints the machine that the code acts on. Where a plan, a page or an issue differs from these, the Goal and `hyp spec` win.
- Judge with a hyp that the store knows. Status prints its hash as `hyp=H`, and `hyp get H ./DIR` gives back its binary as `DIR/hyp`. hyp refuses a run by a hyp that no owner act names, such as one built from your branch.
- Run a build with the ready line that status prints: `HYP_STORE=~/.hyp HYP_ACTOR=NAME hyp run GOAL BUILD`. Use your own actor name, never `owner`.
- A run stores each verdict for good. A failed verdict keeps that build from being a candidate, so run a build that you mean to offer.
- Your work is done when status prints `state: open has a candidate` and a land line for your build. Then open one pull request. The owner merges it, then lands `main`.
- Only the owner adds, places, withdraws, lands and closes. hyp refuses these acts by any other actor.

## Run a Goal with `/goal`

The owner starts each build in a fresh session, from a worktree of `main`, with this one request. Only `NAME` changes.

```text
/goal Build the open hyp Goal NAME as AGENTS.md says, on a branch from main, with your own actor name. Read AGENTS.md, then `HYP_STORE=~/.hyp hyp status NAME`, each example with `hyp show ID`, and `hyp spec`. Judge only with the hyp that status names, from `hyp get H ./judge`. Fetch each example into its own new folder with `hyp get ID ./ex-ID`, and try each folder with `./judge/hyp try ./ex-ID BUILD`. Before any `hyp run`, show that these tries print met for every example of NAME on your build, and that the commands under "Build and test" in AGENTS.md pass. Ask the owner nothing. Log each choice of mechanics in the pull request body. After the tries print met, make one switched build for each line your build changes from H0 that an example depends on: a copy with that one line changed. Try each the same way, and run none. For each switched build met on every example, search generated inputs for one where its output differs from your build's. List each such choice in the pull request body: the input, the try output of your build, of the switched build and of H0, and the one-line change. A search that finds no choice proves nothing: name that switched build, and say so. The goal is met when this conversation shows, after your last commit, the output of `HYP_STORE=~/.hyp hyp status NAME` with `state: open has a candidate` and a land line for the build you ran, and the URL of one open pull request to main. The goal is impossible when an example seems wrong or cannot be met as written: then run nothing, name the example and the reason, and stop. Stop after 80 turns.
```

- Try before you run. A try writes nothing, so a failed try costs nothing. The examples it prints as failed are your plan.
- When an example seems wrong, stop and name it. Do not change the example, or bend the build around it.
- A switched build is never a candidate, so never run one. Its choices go to the owner, who picks the output they want at merge.

## What this repository holds

- `cmd/hyp` and `internal/`: the kernel. `internal/kernel` holds the store, the acts and the machine. `internal/example` reads examples and gives verdicts. `internal/files` reads the bytes of a build.
- `bootstrap/`: the examples and the gate of the first Goal, `kernel`. They are its record, so do not edit them. The store holds the same examples.
- `skills/hyp-bayes-thinking` and `skills/hyp-rethinking`: design lenses that the owner uses. A builder does not load them.
- `skills/hyp-goal-rehearsal`: the rehearsal of an add. The agent who drafts a Goal with the owner loads it before the add. A `/goal` builder does not load it.
- `plans/`: local plans, pages and reports. Git ignores this folder.
- The `v2` branch holds hyp v2, a different model. Take no rule from it.

## Build and test

```bash
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o hyp ./cmd/hyp
go vet ./...
go test ./... -count=1
```

There is no CI. These commands and the Goal's status are the gate. Git ignores the binary `./hyp`. Name a binary that you keep by its sha256.

## Rules

- The owner decides product questions: what an output shows. A choice that no output shows is the builder's: make it, and log it in the pull request.
- hyp writes no git state in any repository. It may read the bytes of a commit.
- Commits use the conventional format (`feat:`, `fix:`, `docs:` and so on) and carry no AI trailers.
- Write "Part of #N", never a closing keyword, next to an issue that stays open.
