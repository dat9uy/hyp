# The hyp model

The model as hyp v3 stated it. The v4 model text starts from this text.

| Kind | What it is in the model |
|---|---|
| actor | a party that takes acts |
| act | an ability that an actor can take, with the moves that a call of it can take |
| call | one act, taken one time by one actor, with its arguments |
| offer | an act that the app offers to one actor |
| guard | a condition that blocks a call |
| rule | a statement that the app keeps true |
| event | what the app's program cannot compute: what an actor gave in a call, or what the app observed from the world |
| log | the events that the app keeps, in order |
| state | what the machine calculates from events, the log's or the call's own |
| move | a path from one state to a state, the same state or another; acts share it; an accepted call takes one move of its act, and a refused call takes none |
| kind | the name of one of these kinds |

What an app is:

- An app is its log, its machine and its representations. The log keeps the app's events, in order. A representation, such as a command line, replies to a call.
- The machine has two parts. Its acts come before the log: they say which calls an actor can make and what a call can take in. Its fold comes after the log: it calculates state, guards and offers from events, and writes nothing back. A change of the acts changes only later calls. A change of the fold reads the same log in a new way.
- A program is one version of an app's machine. Each kept event and each state row names its program. Two programs can calculate two states from one log.
- The machine calculates one state for each subject that events name. A move joins two states of one subject.
- The actor gives the log of a call. The log up to one call is a log, and the fold reads it the same way.
- What a call writes outside the log is part of its reply. A later call takes it only as what an actor gave.
- The app gives each kept event one name. A later call names an earlier event only by that name.
- The parts make one loop. An actor takes an offer as a call of an act. The call keeps events in the log. The fold calculates state from the log, and the state gives the next offers.
- An app has a functional core and an imperative shell. The core returns the events and the reply of a call as values. The shell then writes the events, writes the reply, and exits.
- An act is an ability, and a call produces. An act with no call produces nothing. A call of an act gives a reply, and it can write events.
- A refused call stores nothing. Its reply shows each block. A refusal that must be kept is an event of its app.
- A result that can differ between two runs is stored at its first run. The app keeps that event for good.
- An act that keeps no event shows that its input can be produced again. What its call took in comes again from what the app keeps. Some of it cannot come again, such as who called or the clock. The act keeps that part, or names its loss in words.
- An app states its own words through its own calls.

Actors and their instructions:

- An actor's instructions are no part of the app. What the actor makes enters the app only as the content of a call. The app keeps that content as given.
- An instruction has two readers. An agent reads it when it acts. The owner reads it to know what to do.
- An instruction holds no fact of its app. Each fact that an actor needs is a row of a reply.
- Each call that an actor may make is an offer of the app. Each call that it may not make is a guard. An instruction names an offer by its act, and the app spells the call.
- An instruction keeps the actor's name. The app cannot prove a name, so the instruction gives it.
- Work that must give two actors the same result is a call of the app. No instruction spells it.
- Text that a later call or another actor reads is a view or an event of the app.

