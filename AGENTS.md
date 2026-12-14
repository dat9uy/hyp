# Working on hyp

hyp v4 is in its bootstrap. Its model is written in Soufflé Datalog, and each machine is a Soufflé source on it.

## Where things are

- `model/shared.dl` is the model: what every machine shares, with the I/O of the log and of the call. A call is one evaluation of a machine by Soufflé 2.5. `model/model.md` tells how to call a machine, and keeps only what no clause can say.
- Each machine is a source in `machines/` that includes `model/shared.dl`, such as `machines/tally.dl`. `machines/examiner.md` still gives examiner's words in prose, before its source.
- A session reads the handoff that the owner names, in `plans/handoffs/`. Git ignores `plans/`, so the handoffs are on the owner's computer only.
- `skills/hyp-model-thinking` is the owner's design lens. The local agent `hyp-kongming` gives counsel through it.
- The branch `v3` holds hyp v3, `v2` holds v2, and the tag `v1` holds v1. A builder of v4 reads none of them.

## The model judges the work on the model

The model says how a machine judges a call. The work on the model is judged the same way. That work is each text that an agent writes: a reply to the owner, a definition, a proposal, a memory, a handoff, or a comment in a source. Read each rule of the model as a rule of that work:

| For a call, the model says | For an agent's text, the same rule says |
|---|---|
| A name that is not declared stops the call. A call that names no act is refused by `malformed`. | A name that `shared.dl` or a machine does not declare, and that `model.md` does not name, stops the text. |
| Every guard is judged, and none comes first (`refuses`). | Every rule of this file holds for each text at once. A text that breaks two rules names both. No rule is a first step. |
| Only an accepted call of an act that the machine `keeps` becomes an event of the log. | Only an edit of a copy of the model, with its calls run, can enter the model, and it enters when the owner merges it. A name written in a reply is not declared. |
| A log that holds an act that the machine lacks is refused by `unread`. | A text that uses a name that the model lacks, such as a comment, a memory or a handoff, is not where that name is declared. It shows a gap. |
| An accepted call shows the facts of each relation that its machine outputs. | A proposal shows the calls that ran on its copy, with the output that they gave. |

This file is held to the same rules. A name in it that the model does not declare is a gap of this file.

## Names

- Use the names that `model/shared.dl` and a machine declare, the names that `model/model.md` lists under "What the model only names", and Soufflé's own words: relation, fact, clause, type, `.input` and `.output`.
- A plain word that does the job of a declared name hides that name. Use the name.
- A thing that no declared name carries is a gap. Say that it is not declared, and name what is missing. Then stop, or declare it by an edit (see "Proof by edit"). Do not define it in plain words. For example, "Program: a command that prints rows" is not a definition. "Command" is not declared, so the sentence hides that "program" has no declaration.
- A definition is made only from declared names and from definitions given before it. For example, "a pin is a question asked of a try, with the answer seen" needs "try", "question" and "answer" before it.
- When a definition is hard to build, the model has a gap, the definition is not built strictly, or both. Say which, and name the missing piece.
- A default, an option or a question to the owner uses only declared names.

## Proof by edit

- A name, a check, a test or a mechanism enters the model only by an edit of a copy of `model/shared.dl` or a machine, with calls run on that copy, as `model/model.md` gives them. A name that no clause can carry goes under "What the model only names" in a copy of `model/model.md`, with the call that carries it.
- A proposal gives that edit, and its calls on one real case, with the output that they gave.
- When no such edit can make a proposal, the model has a gap, the proposal does, or both. Name which.

## What only a reader does

- Each rule of this file is prose. A reader applies it, and no machine checks it, so each one is a guard that no machine has. The same holds for any work that a reader must carry out from prose: name the act or the guard that a machine lacks, and do not write prose to carry it.
- Some parts no call can decide, such as whether two sentences say the same. Name each one. It stays the owner's reading.

## Rules

- Commits use the conventional format (`feat:`, `fix:`, `docs:` and so on). Commits and pull request bodies carry no AI trailers, such as a `Co-Authored-By` line or a "Generated with" line.
- Write "Part of #N", never a closing keyword, next to an issue that stays open.
