# Working on hyp

hyp v3 is being built from scratch on `main`. Until its first Goal lands, one document is the authority for that build: `plans/handoffs/hyp-v3-kernel-build-20261201.md`. Read it before you change anything. Where this file and the handoff differ, the handoff wins.

## What this repository holds

- `bootstrap/`: the kernel's first examples and the judge that checks them. Do not edit these files. The handoff holds their sha256 values.
- `skills/hyp-bayes-thinking` and `skills/hyp-rethinking`: design lenses that the owner uses. The build does not load them.
- `plans/`: local plans, pages and handoffs. Git ignores this folder.
- The `v2` branch holds hyp v2: its code, docs and records. Read it only where the handoff allows.

## Build and test

```bash
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o hyp ./cmd/hyp
go vet ./...
go test ./... -count=1
```

The handoff gives the commands that run the judge and the checks. There is no CI, so these commands are the gate. Git ignores the binary `./hyp`. Name a binary by its sha256.

## Rules

- The owner decides product questions. A choice that no output shows is the builder's: make it and log it.
- hyp writes no git state in any repository. It may read the bytes of a commit.
- Commits use the conventional format (`feat:`, `fix:`, `docs:` and so on) and carry no AI trailers.
- Write "Part of #N", never a closing keyword, next to an issue that stays open.
