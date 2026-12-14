# Working on hyp

hyp v4 is in its bootstrap. `main` holds no code yet. The model and the words of each machine are written before any example, and the examples before any code.

- A session of the bootstrap reads the handoff that the owner names, in `plans/handoffs/`. Git ignores `plans/`, so the handoffs are on the owner's computer only.
- The model text is `model/model.md`. It gives three kinds, act, call and event, and makes every other word of the model from them, in order.
- The words of each machine are in `machines/`, one file for each machine. Each file is a view of that machine's log of words.
- The branch `v3` holds hyp v3, `v2` holds v2, and the tag `v1` holds v1. A builder of v4 reads none of them.
- `skills/hyp-model-thinking` is the owner's design lens. The local agent `hyp-kongming` gives counsel through it.

## The model holds for its own work

hyp's own work is made of the same three kinds as its machines. This holds for each check, test or mechanism that an agent proposes: for a machine, for the model text, and for the words themselves. Give a proposal in this order:

1. **Events.** What a call keeps, as it came: what its actor gave, or what the call observed.
2. **Acts.** For each act: what its call takes in, the guards that block the call, the events that the call keeps, and its reply.
3. **Calls.** The calls in order, on one real case, with what each one keeps and replies.

- Work that a reader must carry out from prose is a call or a guard that a machine lacks. Name that act, and do not write the prose.
- Name each part that no call can decide, such as whether two sentences say the same. It stays the owner's reading.
- Use only the words that the model text makes, and the words that a machine gives through its calls. A plain word that does the job of a model word hides that word. Use the model word.
- A proposal, a default or a question to the owner uses only words that are already made. Make a word first, then use it.

## Rules

- Commits use the conventional format (`feat:`, `fix:`, `docs:` and so on). Commits and pull request bodies carry no AI trailers, such as a `Co-Authored-By` line or a "Generated with" line.
- Write "Part of #N", never a closing keyword, next to an issue that stays open.
