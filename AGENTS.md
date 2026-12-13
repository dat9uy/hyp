# Working on hyp

This file is the instruction of an actor who changes hyp. It holds steps, names and one entry call. It holds no fact of hyp: each fact is a row of a reply of hyp. `hyp spec` replies with the machine, and `hyp status` replies with a Goal and each call that it offers you. Where this file seems to differ from a reply of hyp, the reply wins.

## Names

- **NAME** is the Goal that you build. The owner gives it.
- **The landing** is each Goal that is open in the store. Only one landing is open at a time. Each of its Goals merges into the branch `landing`, and the landing merges into `main` at its end.
- **RUNNER** is your own actor name. Pick one name and keep it for the Goal. It is never `owner`.
- **The entry call** is `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp status NAME`. It is the one call that this file spells.
- **An offer** is an `offer` row under `offer allowed:` in the reply of the entry call. "Take the `try` offer" means: copy the call after `offer try:`, put your own values where it holds a word in capitals, and run it.
- **hyp** is the `./hyp` that the first command under "Build and test" writes in step 2, until you have `./judge/hyp`. Then use `./judge/hyp` in each offer.

## Each change is a Goal

- A change to what hyp-cli replies or does starts as a Goal. hyp-cli is the program `hyp`. The owner adds the Goal to `~/.hyp`.
- A change to an instruction, such as this file, a skill or `README.md`, is no Goal. It is a plain pull request that passes "Build and test".
- Your build owns each instruction that it makes false or needless. A sentence is needless when a reply of your build now states it, as a row of `hyp spec` or of an offer. Remove it in the same build. Before your last commit, search every `*.md` file for each name that your build adds, renames or removes: an act, a row, a guard, a rule or a flag. Make each one true in the same build. A remainder is only an act that you may not take, such as an owner act.

## Run a Goal with `/goal`

The owner starts each round in a fresh session, in any checkout of this repository, with this request. Only `NAME` changes.

```text
/goal Build the open hyp Goal NAME by AGENTS.md, with your own actor name. Stop after your last push and your run of that commit, when this conversation shows the reply of `HYP_STORE=~/.hyp HYP_ACTOR=RUNNER hyp status NAME` and the URL of the one open pull request from feat/goal-NAME to landing. The goal is met when that reply offers the land of the build you ran. It is impossible when that reply shows a check that failed on the build you ran. Run your last commit before you stop at turn 80.
```

Each step uses what the steps before it made.

1. **Start from `origin`.** Run `git fetch origin`. When `origin/landing` does not exist, make it from `main` with `git push origin origin/main:refs/heads/landing`, and fetch again. Make a new worktree with `git worktree add --detach PATH origin/landing`, at a path under `.claude/worktrees/` that does not exist yet. Work and run each command there. Then run `git merge origin/main`. Never build on local `main`, on a local branch, or in a worktree that you did not make.
2. **Read the Goal.** Run the first command under "Build and test". Make the entry call, and keep its reply.
   - Take the `spec` offer. Take the `show` offer and the `get` offer of each example. Git ignores each `./ex-ID` folder that a `get` writes.
   - Keep the hyp of the head of `origin/landing`: copy `./hyp` to `./judge/hyp` before you change the code. That head holds each Goal of the landing that merged, and no Goal of the landing has landed. Each read computes the state of each check by its own hyp, and a run by any hyp gives the same steps (rule `stable`).
   - The `state last-land:` row names B. When B is not H0 and the Goal has no run on B, call `get` with B into `./last-land`, and take the `run` offer with `./last-land`. The states of its checks show which checks the last land already meets.
3. **A second round.** When `origin/feat/goal-NAME` exists, this is a second round. Run `git checkout --detach origin/feat/goal-NAME`, then `git merge origin/landing` and `git merge origin/main`. Read the body of the last pull request from that branch first: it names the actor, the build and each variant. Use that actor name. That pull request is open, or it is merged into `landing` already, as at the end of a landing. Step 7 says what each case needs.
4. **Try before you run.** Take the `try` offer with each `./ex-ID` folder and your build. While you work, your build may be the worktree folder. A try writes nothing. The examples that it shows as failed are your plan. Ask the owner nothing. Do not change an example, or bend the build around it. A check that you cannot meet stays failed, and you still run your commit, as step 5 says.
5. **Run the commit that you push.** Run a commit, never the worktree folder: the folder also holds the files that git ignores, such as `./hyp`, and they make it another build (rule `builds`). Commit, and push with `git push origin HEAD:refs/heads/feat/goal-NAME`. Show the try of every example on that commit, and show that the commands under "Build and test" pass. Then take the `run` offer with that commit, such as `HEAD`. The steps of a run stay for good (rule `stable`), so run only a build that you mean to offer, or B. Push no commit after your last run.
6. **Variants.** Take the `variants` offer with the build that you ran. For each row of the `spec` reply that it replies as your build replies it, make one variant in a temp folder outside the worktree. A variant is a copy of your build with one source change, at the place that writes that row. The change gives the row another state, act, exit code or shape, and changes nothing else. Its `spec` reply must then differ from your build's in that one row only. Make no variant of a row that holds none of these. Give another shape only to a row that the code reads to write reply rows. Take the `try` offer with each example on each variant, and run none, because a variant is never a candidate. A variant that fails a check is pinned. For the variants met on every example, take the `choice` offer with each example folder, the build that you ran and those variants. The first call whose rows it replies for a variant is the call of that variant. When it replies no row for a variant, no example reaches its row. In a second round, make each earlier variant again from your new build.
7. **The pull request.** When the branch has no open pull request, open one with `gh pr create --head feat/goal-NAME --base landing`. In a second round, its body names the merged pull request before it. When the pull request is still open, rewrite its body for the new build. Log each choice of mechanics in the body. Name each variant s1, s2 and so on. Give its row of the `spec` reply as your build replies it and as the variant replies it, then the source change. Under each pinned variant, name the example whose check fails on it. List each variant whose row no example reaches. Number each other variant as a choice: 1, 2, 3. Under its row, give its call: the `$ COMMAND` row whose reply rows differ. Then give its first row that differs and the line of its example. Give its draft example as a fenced `txtar` block with no check: the inputs and the calls of that example. Give the try output of your build, of the variant and of B, as the try showed it. The owner picks the output they want at the end of the landing, and the pick becomes the draft's check. When your run failed a check, number it as a choice too, after the variants. Give its example's key and its check. Then give the try output of your build and of B for that example, as the try showed it.
8. **Leave nothing behind.** Make the entry call once more, and show its reply and the pull request URL. In the same turn, remove each worktree that you made with `git worktree remove PATH`, from the repository root. Git refuses one that holds a change you did not commit: commit it, or name it.

Your work is done when you ran your last commit, and one pull request holds that build. The reply of the entry call then offers the land of your build, or shows a check that failed on it.

## The end of a landing

These are the owner's steps, not the builder's. The owner's delegate takes them as "The owner's delegate" says.

- The owner merges the pull request of each Goal into `landing`, when GitHub shows it up to date with `landing`. The Goal stays open: no Goal of a landing lands before the landing ends.
- The landing closes when each open Goal has a candidate. No Goal is added after that, until the land. The owner then takes the `run` offer of each open Goal with the head of `landing`, so the last build runs on each Goal.
- The picks of the landing wait for its end, on one picks page. The owner places each pick and each hit as an example under its line, on its Goal. After a place, the owner takes the `run` offer of that Goal with the head of `landing`. When that run fails a check, the owner starts the request of that Goal again. That second round keeps the branch. Its pull request is merged already, so the builder opens a new one from that branch to `landing`.
- The owner then opens one pull request from `landing` to `main`, and merges it only when GitHub shows it up to date with `main`. Then the merge commit holds the files of the head of `landing`, so it is the build that ran (rule `builds`). When `main` moved, merge it into `landing` first, and take the `run` offer of each Goal with the new head again. Then the owner takes the `land` offer of each Goal of the landing with the merge commit's hash, because a merge on GitHub does not move local `main`. The owner takes it with the hyp-cli program that replied the offer, and builds the merged hyp-cli program only after the lands, so a build of hyp-cli never judges its own land. The land refuses a merge commit that is another build than the head of `landing` that ran. Show that refusal to the owner as a new want: a read of whether `main` gives the last land. After the lands, the owner deletes the branch with `git push origin --delete landing`, so the next landing starts from `main`.

## The owner's delegate

The owner can say that you act as the owner. You are then the owner's delegate, and you take calls as `owner`. The owner keeps what only the owner states: each want, each pick, and how far a word reaches. The agent who rehearses a Goal writes its words and lines, and the owner reviews them on the checks page and the picks page of the rehearsal. An owner decision is the owner's own words, quoted on a rethink page under `plans/visuals/`. An item of a page, of any tag, states a choice that the builder may change.

Stop for the owner at six things only:

- **A choice.** Two builds give other replies, and the examples do not decide between them.
- **The reach of a word.** No owner decision and no reply says how far a word of a line reaches.
- **A hit.** A relation breaks on a build, at one input.
- **A Goal that no build meets.** The entry call shows a check that failed on the build that the builder ran.
- **A reversal.** A step would undo an owner decision.
- **A new want.** A step needs a want that the owner did not accept.

Each of these waits until the end of the landing, and stops only the act that needs its answer. Then show them all at once: each choice on the picks page, and each other one with the reply rows that show it. Take each other act whose whole content a reply or an owner decision gives:

1. **Rehearse and add** each want that the owner accepted, by `skills/hyp-goal-rehearsal`. Rehearse the next want while a landing waits, and add it as "The end of a landing" lets you.
2. **Start the builder** of each Goal with the request of "Run a Goal with `/goal`". Start it from the root of a checkout of this repository, as a background session: `claude --bg 'REQUEST' --permission-mode auto --name NAME`. The session's own report does not say whether the Goal is met. Wait until `claude agents --json --all` no longer shows it as `busy`, then make the entry call with NAME.
3. **End the landing** by "The end of a landing". Place each pick that the owner made. The place of a hit, each withdraw and each close stay the owner's.
4. **Land on an empty picks page only when the page could hold a choice.** Before the land, take the `variants` offer of each Goal with the build. List each `unnamed` row of the reply. Land when that list and the picks page are both empty. Otherwise the land waits for the owner's read of the list.
5. **Merge a plain pull request** whose content the owner said yes to. Merge it only after the commands under "Build and test" pass on its commit, and GitHub shows it up to date with `main`.

Record each owner call that you take as a Fact item on the rethink page of its want. The log names `owner` for both of you. Stop when no act is left whose whole content a reply or an owner decision gives. Then show what waits.

## What this repository holds

- `cmd/hyp` and `internal/`: the kernel. `internal/kernel` holds the store, the acts and the machine. `internal/example` reads examples and gives the state of each check. `internal/files` reads the bytes of a build.
- `bootstrap/`: the examples and the gate of the first Goal, `kernel`. They are its record, so do not edit them. The store holds the same examples.
- `skills/hyp-model-thinking` and `skills/hyp-rethinking`: design lenses that the owner uses. A builder does not load them.
- `skills/hyp-goal-rehearsal`: the rehearsal of an add or a place. The agent who drafts a Goal with the owner loads it before the add or the place. A `/goal` builder does not load it.
- `plans/`: local plans, pages and reports. Git ignores this folder.
- The `v2` branch holds hyp v2, a different model. Take no rule from it.

## Build and test

```bash
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o hyp ./cmd/hyp
go vet ./...
go test ./... -count=1
```

There is no CI. These commands and the Goal's status are the gate. Run them once, on the commit that you push, and never two runs of them at one time. Git ignores the binary `./hyp`. Name a binary that you keep by its sha256.

The gate also checks this file and `README.md`: each written-out `hyp` call must be an entry call, and each act, row, guard and rule that they name must be in the reply of `hyp spec`.

## Rules

- The owner decides product questions: what an output shows. A choice that no output shows is the builder's: make it, and log it in the pull request.
- Take no fact from a memory, a page or a plan, such as a file under `plans/`. Each fact comes from a reply of hyp, this file or the code. The owner's delegate also takes each owner decision from the rethink pages, as its section says. A choice that no reply of hyp decides is yours: make it, and log it in the pull request.
- hyp writes no git state in any repository. It may read the bytes of a commit.
- Commits use the conventional format (`feat:`, `fix:`, `docs:` and so on). Commits and pull request bodies carry no AI trailers, such as a `Co-Authored-By` line or a "Generated with" line.
- Write "Part of #N", never a closing keyword, next to an issue that stays open.
