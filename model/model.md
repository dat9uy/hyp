# The hyp model

The model is two files:

- `shared.dl`, in [Soufflé](https://souffle-lang.github.io/) Datalog. It holds what every machine shares: how a call is judged, what it keeps, and what it replies.
- `run.sh`, the shell. It is the only part with an order, and it decides nothing.

A machine is a Soufflé source that includes `shared.dl`. `machines/tally.dl` is one.

## Calling a machine

```
model/run.sh <machine.dl> <program> <log file> <actor> <act> [argument...]
```

```
$ model/run.sh machines/tally.dl tally@1 tally owner unmark more
refused unmark
guard empty
guard malformed
offer count
offer mark
```

It needs Soufflé 2.5. Exit 0 means accepted, 1 refused, and 2 that the machine or its log could not be read.

## Reading `shared.dl`

- Its words are Soufflé's: relation, fact, clause and type. The model's words are the names of its relations.
- A clause's body names what its head is made from.
- An accepted call shows the facts of each relation that its machine outputs (`.output`), on the log that the call was judged on.
- Each name must be declared. A name that is not declared stops the call.

## What the model only names

- **Actor**: the party that makes a call. A call carries its name as given, and no call can prove it.
- **The log file and the program's name**: the shell gives them.

## What no call decides

These stay the owner's reading:

- whether a reply is the one the owner wants;
- what thing of the world an act stands for;
- whether a name that a merge brings to `main` was read. The owner's merge is the close.
