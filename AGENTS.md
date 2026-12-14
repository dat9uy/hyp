# Working on hyp

hyp v4 is in its bootstrap. The model is written in Soufflé Datalog, and each machine is a Soufflé source on it.

- A session of the bootstrap reads the handoff that the owner names, in `plans/handoffs/`. Git ignores `plans/`, so the handoffs are on the owner's computer only.
- The model is `model/shared.dl`, with its shell `model/run.sh`. `model/model.md` tells how to call a machine, and keeps only what no clause can say.
- Each machine is a source in `machines/` that includes `model/shared.dl`, such as `machines/tally.dl`. `machines/examiner.md` still gives examiner's words in prose, before its source.
- Call a machine with `model/run.sh`. It needs Soufflé 2.5.
- The branch `v3` holds hyp v3, `v2` holds v2, and the tag `v1` holds v1. A builder of v4 reads none of them.
- `skills/hyp-model-thinking` is the owner's design lens. The local agent `hyp-kongming` gives counsel through it.

## The model holds for its own work

hyp's own work is made of machines on `model/shared.dl`. This holds for each check, test or mechanism that an agent proposes, for a machine and for the model itself. Give a proposal in this order:

1. **The source.** What the machine declares and what its clauses give: its acts and guards, `blocks`, `keeps`, and the relations that it outputs.
2. **The calls.** Calls through `model/run.sh`, in order, on one real case, with the replies that they gave when they ran.

Prove each proposal by making it. Edit a copy of `model/shared.dl`, `model/run.sh` or a machine, and run the calls on that copy. A proposal that no such edit can make shows a gap of the model, of the proposal, or both: name which, as for a definition.

- Work that a reader must carry out from prose is an act or a guard that a machine lacks. Name it, and do not write the prose.
- Name each part that no call can decide, such as whether two sentences say the same. It stays the owner's reading.
- Use only the names that `model/shared.dl` and a machine declare. A plain word that does the job of a declared name hides that name. Use the name.
- A proposal, a default or a question to the owner uses only names that are already declared. Declare a name first, then use it.
- Each definition given to the owner is made only from names that `model/shared.dl` and a machine declare, and from definitions given before it. Define each other word that it uses first, in the same way. For example, "a pin is a question asked of a try, with the answer seen" needs "try", "question" and "answer" defined before it.
- When a definition is hard to build from declared names, the model has a gap, the definition is not built strictly, or both. Say which, and name the missing piece, before using the definition.

## Rules

- Commits use the conventional format (`feat:`, `fix:`, `docs:` and so on). Commits and pull request bodies carry no AI trailers, such as a `Co-Authored-By` line or a "Generated with" line.
- Write "Part of #N", never a closing keyword, next to an issue that stays open.
