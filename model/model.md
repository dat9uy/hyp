# The hyp model

The model is two files:

- `shared.dl`, in [Soufflé](https://souffle-lang.github.io/) Datalog. It holds what every machine shares: how a call is judged, whether it is kept, and what it shows.
- `run.sh`, the shell. It is the only part with an order, and it decides nothing.

A machine is a Soufflé source that includes `shared.dl`. `machines/tally.dl` is one.

## Calling a machine

```
model/run.sh <machine.dl> <log file> <actor> <act> [argument...]
```

```
$ model/run.sh machines/tally.dl tally owner unmark more
refuses empty
refuses malformed
offer count
offer mark
```

It needs Soufflé 2.5. It prints each fact of each relation that the call's evaluation outputs, as the relation's name and the fact's columns. Then it prints the facts of a second evaluation, on the log after the call and with no call, which give the offers. Exit 0 means `accepted`, 1 that it was not, and 2 that a word of the call holds a tab or a newline, or that the machine or its log could not be read.

## Reading `shared.dl`

- Its words are Soufflé's: relation, fact, clause and type. The model's words are the names of its relations.
- A clause's body names what its head is made from.
- An event is an accepted call, as it came: its actor, its act and its arguments. The log keeps the calls of each act that the machine `keeps`.
- What an event means is derived by clauses. The log holds no other fact.
- The model ends at its relations: the `.input` relations that a call is given, and the `.output` relations that it gives. How a log is stored and how the facts are printed is how `run.sh` runs a machine, and no clause depends on it.
- An accepted call shows the facts of each relation that its machine outputs (`.output`), on the log that the call was judged on. Each clause of such a relation holds only when the call is `accepted()`.
- Each name must be declared. A name that is not declared stops the call.

## What the model only names

- **Actor**: the party that makes a call. A call carries its name as given, and no call can prove it.
- **The log**: a file of lines, one for each event, given by the actor that calls. Only the shell appends to it. Line n is event n, so a line taken out renumbers each later event. A log belongs to one machine; a log that holds an act the machine lacks is refused by `unread`.

## What no call decides

These stay the owner's reading:

- whether a reply is the one the owner wants;
- what thing of the world an act stands for;
- whether a name that a merge brings to `main` was read. The owner's merge is the close.
