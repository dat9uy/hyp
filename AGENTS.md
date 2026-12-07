# Working on hyp

hyp v3 is on `main`. Its kernel landed on 2026-12-04 as the Goal `kernel`, in the owner's store `~/.hyp`.

## Each change is a Goal

- A change to what hyp prints or does starts as a Goal. The owner adds it to `~/.hyp`, with its words, lines and examples.
- The Goal is the authority for its work. Read it with `HYP_STORE=~/.hyp hyp status NAME`, and read one example with `hyp show ID`. `hyp spec` prints the machine that the code acts on. Where a plan, a page or an issue differs from these, the Goal and `hyp spec` win.
- Judge with a hyp that the store knows. Status prints its hash as `hyp=H`, and `hyp get H ./DIR` gives back its binary as `DIR/hyp`. hyp refuses a run by a hyp that no owner act names, such as one built from your branch.
- Run a build with the run row that status prints, with your own actor name, never `owner`.
- A run stores each verdict for good. A failed verdict keeps that build from being a candidate, so run a build that you mean to offer.
- A build is named by the hash of all its files. So a commit that `main` gains after your run makes the merge another build, and hyp refuses a land of that merge.
- Your work is done when status prints `state: open has a candidate` and a land row for your build, and one pull request holds that build.
- The owner merges the pull request only when GitHub shows it up to date with `main`. Then the owner lands the merge commit by its hash, because a merge on GitHub does not move local `main`.
- Before the merge, the owner may place each pick and each hit as an example under its line. After a place, or when `main` moved, the owner starts the same request again. That second round keeps the branch and the pull request.
- Only the owner adds, places, withdraws, lands and closes. hyp refuses these acts by any other actor.

## Run a Goal with `/goal`

The owner starts each round in a fresh session, in any checkout of this repository, with this one request. Only `NAME` changes. The owner makes no worktree and no branch: step 1 makes them.

```text
/goal Build the open hyp Goal NAME by the steps of "Run a Goal with /goal" in AGENTS.md, with your own actor name. The goal is met when this conversation shows, after your last push, the output of `HYP_STORE=~/.hyp hyp status NAME` with `state: open has a candidate` and a land row for the build you ran, and the URL of the one open pull request from feat/goal-NAME to main. The goal is impossible when an example seems wrong or cannot be met as written: then run nothing, name the example and the reason, and stop. Stop after 80 turns.
```

Each step uses what the steps before it made.

1. **Start from `origin`.** Run `git fetch origin`. Make a new worktree with `git worktree add --detach PATH origin/main`, at a path under `.claude/worktrees/` that does not exist yet. Work and run each command there. Never build on local `main`, on a local branch, or in a worktree that you did not make.
2. **Read the Goal.** Before any change, run the first command under "Build and test". In this step, `hyp` is the `./hyp` that it writes. Read `HYP_STORE=~/.hyp hyp status NAME`, each example with `hyp show ID`, and `hyp spec`. Get the judge with `hyp get H ./judge`, and each example into its own new folder with `hyp get ID ./ex-ID`. Git ignores these folders. Use `./judge/hyp` for each later read.
3. **A second round.** When `origin/feat/goal-NAME` exists, its pull request is open. Run `git checkout --detach origin/feat/goal-NAME`, then `git merge origin/main`. Read the pull request body first: it names the actor, the build and each switched build. Use that actor name, and open no second pull request.
4. **Try before you run.** Try each folder with `./judge/hyp try ./ex-ID BUILD`. While you work, BUILD may be the worktree folder. A try writes nothing, so a failed try costs nothing. The examples it prints as failed are your plan. Ask the owner nothing. When an example seems wrong, stop and name it. Do not change the example, or bend the build around it.
5. **Run the commit that you push.** Run a commit, never the worktree folder: the folder also holds the files that git ignores, such as `./hyp`, and they make it another build. Commit, and push with `git push origin HEAD:refs/heads/feat/goal-NAME`. Show that the tries print met for every example of NAME on that commit, and that the commands under "Build and test" pass. Then run that commit, such as `HEAD`, with the run row that status prints. Push no commit after your last run.
6. **Switched builds.** For each source change from H0 that an example depends on, make one switched build in a temp folder outside the worktree. It is a copy of your build with one source change at that place. Try each the same way, and run none, because a switched build is never a candidate. For each switched build met on every example, search generated inputs for one where its reply differs from your build's. A search that finds no choice proves nothing: name that switched build, and say so. In a second round, make each earlier switched build again from your new build.
7. **The pull request.** In the first round, open one pull request with `gh pr create --head feat/goal-NAME --base main`. In a second round, rewrite its body for the new build. Log each choice of mechanics in the body. List each choice that a search found. Number the choices 1, 2, 3, and name each switched build s1, s2 and so on. Name each choice by its call first: the `$ COMMAND` row whose reply rows move. Then give its first moved row. Give the line each choice belongs to, and its draft example as a fenced `txtar` block with no check. Its input reaches what the source change moves, so the replies differ in more than a hash or a Goal name. The draft's look writes `$ COMMAND` before each call, then only hyp's own rows and exit codes. It writes no sentence of yours, and no yes, no or count that a script decides. Give the try output of your build, of the switched build and of H0, as the try showed it, and the source change. The owner picks the output they want at merge, and the pick becomes the draft's check.
8. **Leave nothing behind.** Show the status and the pull request URL that the request names. In the same turn, remove each worktree that you made with `git worktree remove PATH`, from the repository root. Git refuses one that holds a change you did not commit: commit it, or name it.

## What this repository holds

- `cmd/hyp` and `internal/`: the kernel. `internal/kernel` holds the store, the acts and the machine. `internal/example` reads examples and gives verdicts. `internal/files` reads the bytes of a build.
- `bootstrap/`: the examples and the gate of the first Goal, `kernel`. They are its record, so do not edit them. The store holds the same examples.
- `skills/hyp-bayes-thinking` and `skills/hyp-rethinking`: design lenses that the owner uses. A builder does not load them.
- `skills/hyp-goal-rehearsal`: the rehearsal of an add or a place. The agent who drafts a Goal with the owner loads it before the add or the place. A `/goal` builder does not load it.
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
