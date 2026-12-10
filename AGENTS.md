# Working on hyp

hyp v3 is on `main`. Its kernel landed on 2026-12-04 as the Goal `kernel`, in the owner's store `~/.hyp`.

## Each change is a Goal

- A change to what hyp-cli replies or does starts as a Goal. hyp-cli is `hyp` and the rehearsal's program, `skills/hyp-goal-rehearsal/scripts/rehearse.py`. The owner adds the Goal to `~/.hyp`, with its words, lines and examples.
- The Goal is the authority for its work. Read it with `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp status NAME`, and read one example with `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp show ID`. `HYP_ACTOR=RUNNER hyp spec` shows the machine that the code acts on. Where a plan, a page or an issue differs from these, the Goal and `HYP_ACTOR=RUNNER hyp spec` win.
- Judge with a hyp that the store knows. The `judge:` row of `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp status` names it as `hyp=H`: the hyp of the last owner call. `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp get H ./DIR` gives back its binary as `DIR/hyp`. The `when:` row names only the hyp that reads, which can be one that no owner call names. hyp refuses a run by such a hyp, such as one built from your branch or from `main` after a land.
- Every call of hyp names its actor, a read too: hyp refuses a call with no `HYP_ACTOR`. RUNNER stands for your own actor name, never `owner`.
- Run a build with the run row that status shows, with your own actor name, never `owner`.
- A run stores each verdict for good. A failed verdict keeps that build from being a candidate. So run only a build that you mean to offer, or the build B of step 2.
- A build is named by the hash of all its files. So a commit that `main` gains after your run makes the merge another build, and hyp refuses a land of that merge.
- Your work is done when you ran your last commit, and one pull request holds that build. Status then shows `state: open has a candidate` and, under `allowed:`, the land row of your build, or a failed result of your build.
- The owner merges the pull request only when GitHub shows it up to date with `main`. Then the owner lands the merge commit by its hash, because a merge on GitHub does not move local `main`.
- Before the merge, the owner may place each pick and each hit as an example under its line. After a place, or when `main` moved, the owner starts the same request again. That second round keeps the branch and the pull request.
- Only the owner adds, places, withdraws, lands and closes. hyp refuses these acts by any other actor.

## Run a Goal with `/goal`

The owner starts each round in a fresh session, in any checkout of this repository, with this one request. Only `NAME` changes. The owner makes no worktree and no branch: step 1 makes them.

```text
/goal Build the open hyp Goal NAME by the steps of "Run a Goal with /goal" in AGENTS.md, with your own actor name. Each end comes after your last push and your run of that commit, and this conversation then shows the output of `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp status NAME` and the URL of the one open pull request from feat/goal-NAME to main. The goal is met when that status shows `state: open has a candidate` and, under `allowed:`, the land row that names `build=H` of the build you ran. The goal is impossible when that status shows a failed result of the build you ran: the pull request then names each failed check. Run your last commit before you stop at turn 80.
```

Each step uses what the steps before it made.

1. **Start from `origin`.** Run `git fetch origin`. Make a new worktree with `git worktree add --detach PATH origin/main`, at a path under `.claude/worktrees/` that does not exist yet. Work and run each command there. Never build on local `main`, on a local branch, or in a worktree that you did not make.
2. **Read the Goal.** Before any change, run the first command under "Build and test". In this step, `hyp` is the `./hyp` that it writes. Read `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp status NAME`, each example with `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp show ID`, and `HYP_ACTOR=RUNNER hyp spec`. Get the judge with `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp get H ./judge`. H is the `hyp=H` of the `judge:` row of that status, never of the `when:` row. Get each example into its own new folder with `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp get ID ./ex-ID`. Git ignores these folders. Use `./judge/hyp` for each later read. The `last land:` row of that status names B: the build of the newest land after NAME's add, or H0 when no land follows the add. When a land follows the add and NAME has no result on B, get it with `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp get B ./last-land`. Run `./last-land` with the run row of status. Its verdicts show which checks the last land already meets.
3. **A second round.** When `origin/feat/goal-NAME` exists, its pull request is open. Run `git checkout --detach origin/feat/goal-NAME`, then `git merge origin/main`. Read the pull request body first: it names the actor, the build and each variant. Use that actor name, and open no second pull request.
4. **Try before you run.** Try each folder with `HYP_ACTOR=RUNNER ./judge/hyp try ./ex-ID BUILD`. While you work, BUILD may be the worktree folder. A try writes nothing, so a failed try costs nothing. The examples it shows as failed are your plan. Ask the owner nothing. Do not change an example, or bend the build around it. A check that you cannot meet stays failed, and you still run your commit, as step 5 says.
5. **Run the commit that you push.** Run a commit, never the worktree folder: the folder also holds the files that git ignores, such as `./hyp`, and they make it another build. Commit, and push with `git push origin HEAD:refs/heads/feat/goal-NAME`. Show the try of every example of NAME on that commit, and show that the commands under "Build and test" pass. Then run that commit, such as `HEAD`, with the run row that status shows. Push no commit after your last run.
6. **Variants.** Run `HYP_ACTOR=RUNNER hyp spec` on B and on your build. Make B's hyp outside the folder of B, so that the folder stays build B. For each row of your build's reply that B's reply lacks or words otherwise, make one variant in a temp folder outside the worktree. A variant is a copy of your build with one source change, at the place that writes that row. The change gives the row another state, act, exit code or shape, and changes nothing else. Its `HYP_ACTOR=RUNNER hyp spec` reply must then differ from your build's in that one row only. Make no variant of a row that holds none of these. Give another shape only to a row that the code reads to write reply rows. Try each example on each variant the same way, and run none, because a variant is never a candidate. A variant that fails a check is pinned. For each variant met on every example, compare its try of each example with your build's, apart from hashes and Goal names. The first call whose rows move is the call of that variant. When no call moves, no example reaches its row. In a second round, make each earlier variant again from your new build.
7. **The pull request.** In the first round, open one pull request with `gh pr create --head feat/goal-NAME --base main`. In a second round, rewrite its body for the new build. Log each choice of mechanics in the body. Name each variant s1, s2 and so on. Give its row of `HYP_ACTOR=RUNNER hyp spec` as your build replies it and as the variant replies it, then the source change. Under each pinned variant, name the example whose check fails on it. List each variant whose row no example reaches. Number each other variant as a choice: 1, 2, 3. Under its row, give its call: the `$ COMMAND` row whose reply rows move. Then give its first moved row and the line of its example. Give its draft example as a fenced `txtar` block with no check: the `do` and the look of that example. Give the try output of your build, of the variant and of B, as the try showed it. The owner picks the output they want at merge, and the pick becomes the draft's check. When your run failed a check, number it as a choice too, after the variants. Give its example's key and its check. Then give the try output of your build and of B for that example, as the try showed it.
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
- Commits use the conventional format (`feat:`, `fix:`, `docs:` and so on). Commits and pull request bodies carry no AI trailers, such as a `Co-Authored-By` line or a "Generated with" line.
- Write "Part of #N", never a closing keyword, next to an issue that stays open.
