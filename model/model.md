# The hyp model

The model is `shared.dl`, in [Soufflé](https://souffle-lang.github.io/) Datalog. It holds what every machine shares: how a call is judged, whether it is kept, what it gives, and the I/O of the log and of the call.

A machine is a Soufflé source that includes `shared.dl`. `machines/tally.dl` is one. Each relation's `.input` or `.output` is declared where the relation is declared: the log's and the call's in `shared.dl`, a machine's own in the machine.

## Calling a machine

A call is one evaluation of the machine by Soufflé 2.5:

```
souffle -M LOG=<log folder> -I model -F <call folder> -D <output folder> <machine.dl>
```

- `<log folder>` holds the log: `event.facts` and `arg.facts`. Give it as an absolute path. A new log is the folder with both files empty.
- `<call folder>` holds `word.facts`: the words of the call, one a line, as `place<TAB>word`. Place 0 is the actor, 1 the act, and 2 on are its arguments. A call with no words gives the offers.
- `<output folder>` receives one file for each relation that the machine outputs, other than the log. The log after the call is written back to `<log folder>`.

```
$ printf '0\towner\n1\tunmark\n2\tmore\n' > call/word.facts
$ souffle -M LOG=$PWD/tally -I model -F call -D out machines/tally.dl
$ cat out/refuses.csv
empty
malformed
```

Soufflé exits 0 when it evaluated the call, accepted or not, and another code when the machine or its log could not be read.

## Reading `shared.dl`

- Its words are Soufflé's: relation, fact, clause and type. The model's words are the names of its relations.
- A clause's body names what its head is made from.
- An event is an accepted call, as it came: its actor, its act and its arguments. The log keeps the calls of each act that the machine `keeps`.
- What an event means is derived by clauses. The log holds no other fact.
- The model ends at its relations. The `.input` and `.output` directives say where each one is read from and written to.
- A call gives the facts of each relation that its machine outputs (`.output`), on the log that the call was judged on. Each clause of a machine's output holds only when the call is `accepted()`.
- Each name must be declared. A name that is not declared stops the call.

## What the model only names

- **Actor**: the party that makes a call. A call carries its name as given, and no call can prove it.
- **The log**: a folder given by the actor that calls. Each event carries its number. A log belongs to one machine; a log that holds an act the machine lacks is refused by `unread`.

## What no call checks

- Two calls at the same time on one log: each reads the log before the other writes it, so one of the two events is lost.
- A word that holds a tab: Soufflé reads only the part before the tab.

## What no call decides

These stay the owner's reading:

- whether what a call gives is what the owner wants;
- what thing of the world an act stands for;
- whether a name that a merge brings to `main` was read. The owner's merge is the close.
