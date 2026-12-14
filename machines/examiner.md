# The words of examiner

This text gives the words of the machine examiner. Examiner runs examples on a program, and gives pass or fail for each example. It treats every machine alike, itself included. Each row and each sentence below is what examiner's log of words will keep, once an actor gives it.

That log will start with the model's words, as observed from their log. `model/model.md` gives them, and this text does not repeat them.

## How to read it

- The model's words keep the sense that `model/model.md` gives them.
- Each row of the table makes one word of examiner. Its text uses only the model's words, the words above it and plain English. "Made from" names each of those words that the text uses.
- When a word is a sort of a word of the model, its text starts with that word: a world word, an act, a state or a guard.
- The sentences after the table use only the model's words, the words of the table and plain English.

## The words of examiner

| # | Word | What it is | Made from |
|---|---|---|---|
| 1 | **folder** | a world word: a place on a computer that contains bytes under names, and other folders | world word |
| 2 | **file** | a world word: bytes under a name, in a folder | world word, folder |
| 3 | **process** | a world word: one start of a file on a computer, and what it does until it ends | world word, file |
| 4 | **setting** | a world word: a name with a value that a process is given when it starts, such as PATH or HOME | world word, process |
| 5 | **standard input** | a world word: the stream from which a process reads the bytes that its start gives it | world word, process |
| 6 | **standard output** | a world word: the stream to which a process writes bytes for the one that started it | world word, process |
| 7 | **standard error** | a world word: a second stream to which a process writes bytes, apart from its standard output | world word, process, standard output |
| 8 | **exit code** | a world word: the number that a process gives when it ends | world word, process |
| 9 | **digest** | a world word: a value that names the files of a folder, wherever the folder is. It is the SHA-256 of these bytes, in lowercase hex: for each file, in the order of the bytes of its name, its name from the folder, a zero byte, 1 if it can be started or else 0, a zero byte, its length in bytes as a decimal number, a zero byte, and its bytes | world word, file, folder |
| 10 | **example** | a name, the files that the folder of its processes contains before they start, and calls of a machine in order. Each file comes with its name, its bytes, and whether it can be started. For each call, the example gives the arguments and the standard input of a process, and the reply that the call must give: an exit code, a standard output and a standard error | file, folder, process, call, machine, standard input, reply, exit code, standard output, standard error |
| 11 | **expected reply** | the reply that an example gives for one of its calls | reply, example, call |
| 12 | **placeholder** | a mark in an expected reply that stands for the name of a program | expected reply, program |
| 13 | **pose** | an act. Its call gives one example. It keeps the example as an event, as it came, and replies the number of that event | act, call, example, event, reply |
| 14 | **run** | an act. Its call names the events of one or more examples that a pose kept, and gives a program: its folder, the file in it to start, and its name. It copies that folder to a new folder, and observes the digest of the copy; when no folder is at that place, the copy is empty. For each example, it makes one more new folder and puts the example's files in it. For each call of the example, in order, it starts the file of the copy as a process, in that folder, with the call's arguments and standard input, and with no setting. It observes the exit code, the standard output and the standard error of each process. It keeps what it was given, the digest, and each reply that it observed, as events, as they came. It replies the state that it gives each example, and each call whose reply differs from its expected reply, with both replies | act, call, event, example, pose, program, folder, file, digest, process, standard input, setting, exit code, standard output, standard error, reply, state, expected reply |
| 15 | **pass** | a state: the state that a run gives an example on a program when each call of the example gave its expected reply, byte for byte, once the run has put the program's name in the place of each placeholder | state, run, example, program, call, expected reply, placeholder |
| 16 | **fail** | a state: the state that a run gives an example on a program when it does not give pass. A file that does not start, or that is not there, gives fail | state, run, example, program, pass, file |
| 17 | **report** | an act whose calls keep nothing. Its call replies each example of its log, with its event and its actor. Then it replies each run, with its event, the program of that event, the name and digest of the program that it started, and the state that it gave each example. For each fail, it also replies each call whose reply differs from its expected reply, with both replies. Last, it replies the state of each program that a run started | act, call, reply, example, log, event, actor, run, program, digest, state, fail, expected reply |
| 18 | **glossary** | an act whose calls keep nothing. Its call replies the words that its program holds: the model's words, and then the words of its machine | act, call, reply, word, program, machine |
| 19 | **malformed** | a guard: the call lacks a part that its act takes in, or has a part that its act does not take in | guard, call, act |
| 20 | **foreign** | a guard: the log of the call keeps an event whose program is a program of another machine | guard, log, call, event, program, machine |
| 21 | **taken** | a guard: the log of the call keeps an example with the name of the example that the call gives | guard, log, call, example |
| 22 | **unknown** | a guard: the call names an event that is no example of its log | guard, call, event, example, log |

## Calls and logs

- Each call of examiner takes in a folder, the name of its log and the name of its actor, as the actor gives them. Examiner keeps its logs in that folder.
- Examiner keeps the examples of each machine, and their runs, in a log that has that machine's name.
- Only a call of run reads more of the computer: the folder of its program, and the folders that it makes.
- The call that keeps an event gives it its number in its log, from 1. A later call names the event by that number.
- A run keeps the digest of its program, and not its files. Its reply says that the files are not kept.
- Each reply of examiner ends with the offers of its actor on its log.

## Moves

- An accepted call of pose changes the state of one subject: its example. It adds the example to its log.
- An accepted call of run changes the state of one subject: its program, named by its digest and the file that it starts. It adds the state that it gives each example to the state of that program.
- In the state of a program, an example that runs tried on it has pass when each of those runs gave pass, and fail when one of them gave fail.

## Acts and their guards

- A call of pose can be blocked by malformed, foreign and taken.
- A call of run can be blocked by malformed, foreign and unknown.
- A call of report can be blocked by malformed and foreign.
- A call of glossary can be blocked by malformed.

## Every machine alike

- No word of examiner names a machine, or a tool that one machine uses.
- An example has calls of a machine as an actor gave them. Examiner keeps them as they came, and does not read them as its own words.
- A reply that has what a process gave quotes its bytes as they came.
- Examiner runs its own examples as it runs the examples of each machine.

## What no call decides

- No call decides whether an expected reply is right. A run decides only whether a process gave it.
- A run gives each process the arguments and the standard input of its call, the files of its example, and no setting. No call of examiner observes what else a process reads of the computer, such as the time or another file.
