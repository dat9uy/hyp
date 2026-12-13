# Working on hyp

hyp v4 is in its bootstrap. `main` holds no code yet. The model and the words of each app are written before any example, and the examples before any code.

- A session that starts the bootstrap reads its handoff, `plans/handoffs/hyp-v4-bootstrap-20261214.md`. Git ignores `plans/`, so the handoff is on the owner's machine only.
- The branch `v3` holds hyp v3, `v2` holds v2, and the tag `v1` holds v1. A builder of v4 reads none of them.
- `skills/hyp-model-thinking` is the owner's design lens. Its words "want", "example" and "choice" are v3's, and they wait for the v4 model text.

## Rules

- Commits use the conventional format (`feat:`, `fix:`, `docs:` and so on). Commits and pull request bodies carry no AI trailers, such as a `Co-Authored-By` line or a "Generated with" line.
- Write "Part of #N", never a closing keyword, next to an issue that stays open.
