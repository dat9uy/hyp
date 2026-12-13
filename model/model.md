# The hyp model

This text states the hyp model: its kinds, and the sentences that make other things from them. No app owns this text. Each app makes its words from it.

## How to read it

- The kinds come first, as one set. The text of a kind can name another kind.
- After the kinds, each word that the model adds is in **bold** where this text gives its sense. That sense uses only kinds, plain English and the words above it.
- Each other word is plain English, in its plain sense.

## The kinds

| Kind | What it is |
|---|---|
| actor | a party that takes acts |
| act | an ability that an actor can take, with the moves that a call of it can take |
| call | one act, taken one time by one actor on one log, with its arguments |
| offer | an act that the state lets one actor take next |
| guard | a condition that blocks a call |
| rule | a statement that stays true after each call |
| event | what a call cannot calculate: what its actor gave, or what the call observed from the world |
| log | the events that calls keep, in order |
| state | what is calculated from events: those of a log, or a call's own |
| move | a path from one state to a state, the same state or another; acts share it; an accepted call takes one move of its act, and a refused call takes none |
| kind | the name of one of these kinds |

## An app

- The **fold** reads the events of a log, in order. It calculates the state, the guards and the offers. It writes nothing back.
- A **machine** is a set of acts and one fold. The acts come before the log: they say which calls an actor can make, and what a call can take in. The fold comes after the log.
- A change of the acts changes only later calls. A change of the fold reads the same log in a new way.
- A **program** is one version of a machine. Two programs can calculate two states from one log.
- A **reply** is what a call gives back to its actor. A **row** is one part of a reply, and it states one fact.
- A **representation** is a form in which an actor makes calls and gets replies, such as a command line.
- An **app** is a machine and its representations, with the logs that its calls keep.
- A **subject** is a thing that events name. The fold calculates one state for each subject. A move joins two states of one subject.
- An accepted call changes the state of one subject only: the subject of its move. Its events can name other subjects, and their states stay the same.

## Logs

- The actor of a call gives the log that the call works on. A call works on one log.
- A call reads only its own log. An accepted call keeps events only in its own log.
- Each log belongs to one app. Only the calls of that app keep events in it.
- Each event that the guards, the offers or the state of a call depend on is in the log of that call.
- One machine can work on many logs. Each log is a history of its own. No state of one log depends on another log.
- What a call reads from another log, of its own app or of another app, it observes from the world.
- The log up to one call is a log, and the fold reads it the same way.

## Calls and events

- A guard that blocks a call refuses it. A call that no guard blocks is accepted.
- A refused call keeps nothing. Its reply shows each guard that blocks it. A refusal that must be kept is kept as an event of an accepted call.
- An act is an ability, and a call produces. An act with no call produces nothing. A call gives a reply, and it can keep events.
- The app gives each kept event one name. A later call names an earlier event only by that name.
- Each kept event names its program and the actor of its call. It holds what that actor gave, or what the call observed, as it came. So the log says who gave what.
- Each row that shows a state names its program.
- A kept event never changes, and no call removes it.
- What a call writes outside its log is part of its reply. A later call takes it only as what an actor gave.
- A result that can differ when it is calculated again, such as the output of a tool or the time, is observed from the world. The call that first observes it keeps it as an event. Later calls read that event.
- A call that keeps no event takes in only what can come again: its log and its arguments.
- A call that takes in what cannot come again, such as who called or the time, keeps that part as an event, or its reply says that the part is lost.
- A **view** is the reply of a call that keeps no event. It shows state.

## The loop

- The parts make one loop. An actor takes an offer as a call of an act. The call keeps events in its log. The fold calculates state from the log, and the state gives the next offers.
- An app has a functional **core** and an imperative **shell**. The core returns the events and the reply of a call as values. The shell then writes the events, writes the reply, and exits.

## Words

- A **word** is a term with one sense. One place gives its sense, before any actor uses the word.
- The model's words are the kinds and the words in bold in this text. This text is the one place that gives their sense.
- An app states its words through its own calls. The reply gives the model's words as this text gives them, and then each word of the app.
- A **world word** names a thing that an event holds from the world, such as a folder, a commit or an exit code. The model cannot define the world. An app names each world word that it uses.
- A word of an app uses only the model's words, the app's earlier words, and world words.
- No reply of an app uses a word that only another app states.
- A **crossing** is a sentence that links a word of one app to a word of another app. It names both apps. The app that receives it keeps it as given. Only a name crosses: an event of one app reaches another app only by its name, as what an actor gave.

## Actors and instructions

- An **instruction** is text that an actor reads to take part in an app. Its writer states it. It holds only the actor's name, the call to start with, the names that the app states, the order of the calls, and how to make the content of a call.
- An instruction is no part of an app. What the actor makes enters the app only as the content of a call. The app keeps that content as given.
- An instruction has two readers. An actor reads it when it acts. A person reads it to know what to do.
- An instruction holds no fact of its app. Each fact that an actor needs is a row of a reply. Each word that an instruction names is a row of a reply of an app.
- Each call that an actor may make is an offer. Each call that it may not make is blocked by a guard. An instruction names an offer by its act, and a reply of the app gives the exact call.
- The app cannot prove a name, so the instruction gives the actor's name. The call carries that name.
- Work that must give two actors the same result is a call of an app. No instruction spells it out.
- Text that a later call or another actor reads is a view or an event of an app.
