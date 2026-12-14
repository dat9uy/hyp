# The hyp model

This text gives the hyp model. It has three kinds: act, call and event. It makes every other word from them, in order. This text is a view of the log that keeps the model's words. Each machine makes its words from them.

## How to read it

- The **kinds** are act, call and event. They are given together, and their rows name each other.
- The table after the kinds makes each other word of the model, in order. A word's sense uses only the kinds, the words above it, and plain English.
- A plain word keeps its plain sense, and never does the job of a word of the model.
- The sentences after the table use only the kinds, the words of the table, and plain English.

## The kinds

| Kind | What it is |
|---|---|
| act | an ability: what a call of it takes in, the events that the call can keep, and what it gives back |
| call | one act, taken one time, with its arguments; it can observe what lies outside it, and it can keep events |
| event | one thing that a call keeps, as it came: what the call was given, or what it observed |

## The words made from the kinds

| # | Word | What it is | Made from |
|---|---|---|---|
| 1 | **actor** | the party that makes a call. The model cannot define it: a call carries its name, as given, and no call can prove that name | call |
| 2 | **log** | the events that calls keep, in the order of their calls. Each call works on one log, which its actor gives. A log keeps the events of one call at a time | call, event, actor |
| 3 | **world** | all that a call can observe besides its arguments and its own log, such as the time, a file, the output of a tool, or another log | call, log |
| 4 | **word** | a term with one sense. One place gives its sense, before any actor uses it | actor |
| 5 | **world word** | a word that names a thing of the world. The model cannot define such a thing; it can only name it. Actor is the model's own world word | word, world, actor |
| 6 | **state** | what is calculated from events: those of a log, or those of one call | event, log, call |
| 7 | **subject** | a thing that events name. The state of a log has one part for each subject | event, state, log |
| 8 | **guard** | a condition on a call and the state of its log, that blocks the call | call, state, log |
| 9 | **refused**, **accepted** | a call that a guard blocks is refused; a call that no guard blocks is accepted | call, guard |
| 10 | **move** | a pair of states of one subject: its state before one accepted call, and its state after it | state, subject, accepted, call |
| 11 | **offer** | an act that one actor can take next on one log, because no guard would block the call | act, actor, log, guard, call |
| 12 | **fold** | the calculation that reads the events of a log, in order, and gives its state, its guards and its offers | event, log, state, guard, offer |
| 13 | **machine** | a set of acts, with one fold, under one name | act, fold |
| 14 | **program** | one version of a machine | machine |
| 15 | **reply** | what a call gives back to its actor | call, actor |
| 16 | **row** | one part of a reply, that says one fact | reply |
| 17 | **view** | the reply of a call that keeps nothing | reply, call |
| 18 | **core** | the part of a program that calculates, as values, the events that a call keeps and its reply | program, event, call, reply |
| 19 | **shell** | the part of a program that keeps the events that the core calculated, gives the reply, and ends | program, event, core, reply |
| 20 | **crossing** | a sentence that links a word of one machine to a word of another machine | word, machine |
| 21 | **instruction** | text that an actor reads to make calls of a machine | actor, call, machine |

## Calls and logs

- A call reads only its own log and what it observes. An accepted call keeps events only in its own log.
- Each log belongs to one machine. A guard blocks a call when its log holds an event of another machine.
- Each event that the guards, the offers or the state of a call depend on is in the log of that call.
- One machine can work on many logs. Each log is a history of its own. No state of one log depends on another log.
- The log up to one call is a log, and the fold reads it the same way.

## Calls and events

- A refused call keeps nothing. Its reply shows each guard that blocks it. A refusal that must be kept is kept as an event of an accepted call.
- An accepted call takes one move. It changes the state of one subject only: the subject of its move. Its events can name other subjects, and their states stay the same.
- An act says which moves its calls can take. Two acts can share a move.
- An act is an ability, and a call produces. An act with no call produces nothing.
- The call that keeps an event gives it one name. A later call names an earlier event only by that name.
- Each kept event names its program and its actor. So the log says who gave what.
- Each row that shows a state names its program.
- A kept event never changes, and no call removes it.
- What a call writes outside its log is part of its reply. A later call takes it only as what an actor gave.
- A result that can differ when it is calculated again, such as the output of a tool or the time, is part of the world. The call that first observes it keeps it as an event. Later calls read that event.
- A call that keeps nothing takes in only what can come again: its log and its arguments.
- A call that takes in what cannot come again, such as who made it or the time, keeps that part as an event, or its reply says that the part is lost.

## The program

- A change of the acts changes only later calls. A change of the fold reads the same log in a new way.
- Two programs can calculate two states from one log.
- A machine keeps its name when its acts or its fold change. Each program names its machine.
- The shell observes the world that a call needs, before the core calculates. The core reads only the call, its log, and what the shell observed.
- The core returns its events and its reply as values. The shell then keeps the events, gives the reply, and ends.

## The loop

- An actor takes an offer as a call. The call keeps events in its log. The fold calculates state from the log, and the state gives the next offers.
- A machine holds the loop from a call to the next offers. The world closes it: an actor reads the reply and makes the next call.

## Words

- The model's words are the kinds and the words of the table. Their log is the one place that gives their sense.
- Each word is an event. A call gives one or more words, each with its name and its text, and keeps each one as an event, as it came. Sentences are given and kept the same way.
- A guard blocks a call that gives a word whose text uses a word that the log does not hold yet. A guard blocks a call that gives a second word with a name that the log holds. The kinds come in one call, and their texts may name each other.
- A call can withdraw a word. It keeps an event that names the event of that word. A guard blocks that call while a later word or a sentence uses that word.
- A call that closes the words is refused while a word is used by no sentence and no later word. Each such word has two offers: withdraw it, or give a sentence that uses it.
- A call that closes the words is also refused while a word was given by an actor other than the actor of that call, and that actor has not endorsed it. Each such word has two offers: endorse it, or withdraw it. A call that endorses a word keeps an event that names the event of that word.
- Only one name may close the words of a log.
- One machine keeps all words. It keeps one log for the model's words, and one log for the words of each machine, itself included. The same guards hold in each log.
- A machine's log of words starts with the model's words, as observed from their log. A reply of a machine gives the model's words, and then its own words, as their logs hold them.
- A word of a machine uses only the model's words, the machine's earlier words, and world words.
- A machine names each world word that it uses, such as a folder, a commit or an exit code.
- No reply of a machine uses a word that only another machine gives.
- A crossing names both machines. A call of the machine that receives it keeps it as an event, as it came. Only a name crosses: an event of one machine reaches another machine only by its name, as what an actor gave.

## Actors and instructions

- An instruction holds only the actor's name, the call to start with, the names that the machine gives, the order of the calls, and how to make the content of a call. Its writer gives it.
- An instruction is no part of a machine. What the actor makes enters the machine only as the content of a call. The call keeps that content as an event, as it came.
- An instruction has two readers. An actor reads it when it makes calls. A person reads it to know what to do.
- An instruction holds no fact of its machine. Each fact that an actor needs is a row of a reply. Each word that an instruction names is a row of a reply of a machine.
- Each act that an actor may take is an offer. Each call that it may not make is blocked by a guard. An instruction names an offer by its act, and a reply of the machine gives the exact call.
- No call can prove a name, so the instruction gives the actor's name. The call carries that name.
- Work that must give two actors the same result is a call of a machine. No instruction spells it out.
- Text that a later call or another actor reads is a view or an event of a machine.
