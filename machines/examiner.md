# The words of examiner

This text gives the words of the machine examiner. Examiner runs examples on a program, and gives pass or fail for each example. It treats every machine alike, itself included. This text is a view of examiner's log of its own words.

That log starts with the model's words, as observed from their log. `model/model.md` shows them, and this text copies none of them. Examiner's own words and sentences come after them, in order.

An agent gave each word and each sentence of this text. The owner reads them next.

## How to read it

- The model's words keep the sense that `model/model.md` gives them.
- Each row of the table makes one word of examiner. Its sense uses only the model's words, the words above it, world words and plain English. "Made from" names each of those words.
- A row whose "Made from" names world word gives a world word.
- The rows come in this order: the world words, the example, the acts with the states that a run gives, and the guards.
- The sentences after the table use only the model's words, the words of the table and plain English.

## The words of examiner

| # | Word | What it is | Made from |
|---|---|---|---|
| 1 | **folder** | a place on a computer that holds bytes under names, and other folders | world word |
| 2 | **file** | bytes under a name, in a folder | world word, folder |
| 3 | **process** | one start of a file on a computer, and what it does until it ends | world word, file |
| 4 | **setting** | a name with a value that a process is given when it starts, such as PATH or HOME | world word, process |
| 5 | **input** | the bytes that a process reads from its standard input | world word, process |
| 6 | **output** | the bytes that a process writes to its standard output | world word, process |
| 7 | **error output** | the bytes that a process writes to its standard error | world word, process |
| 8 | **exit code** | the number that a process gives when it ends | world word, process |
| 9 | **digest** | a value calculated from the names and the bytes of the files in a folder. The same files give the same digest, wherever the folder is | world word, file, folder |
| 10 | **example** | a name, the name of a machine, the files that the folder of its processes holds before they start, and calls of that machine in order. Each file comes with its name, its bytes, and whether it can be started. For each call, the example gives the arguments and the input of a process, and the reply that the call must give: an exit code, an output and an error output | machine, file, folder, process, call, input, reply, exit code, output, error output |
| 11 | **expected reply** | the reply that an example gives for one of its calls | reply, example, call |
| 12 | **slot** | a mark in an expected reply that stands for the name of a program | expected reply, program |
| 13 | **pose** | an act. Its call gives one example, and keeps it as an event, as it came | act, call, example, event |
| 14 | **run** | an act. Its call takes in the names of one or more examples, and a program: its folder, the file in it to start, its name and the name of its machine. It copies that folder to a new folder, and observes the digest of the copy. For each example, it makes one more new folder and puts the example's files in it. For each call of the example, in order, it starts the file of the copy as a process, in that folder, with the call's arguments and input, and with no setting. It observes the exit code, the output and the error output of each process. It keeps the digest and each reply that it observed as events, as they came | act, call, example, program, folder, file, machine, digest, process, input, setting, exit code, output, error output, reply, event |
| 15 | **pass** | the state of an example on a program after a run, when each of its processes gave its expected reply, byte for byte, once the run has put the program's name in place of each slot | state, example, program, run, process, expected reply, slot |
| 16 | **fail** | the state of an example on a program after a run, when it does not pass. A file that does not start gives fail | state, example, program, run, pass, file |
| 17 | **retire** | an act. Its call names an example, and keeps an event that names it. No later run runs that example | act, call, example, event, run |
| 18 | **report** | an act whose calls keep nothing. Its call replies, for its log, each example with its actor and its retire, if it has one. Then it replies each run, with its program's name and digest, and the state of each example that it ran. For an example that fails, it also replies each call whose reply differs from its expected reply, with both replies | act, call, reply, log, example, actor, retire, run, program, digest, state, fail, expected reply |
| 19 | **glossary** | an act whose calls keep nothing. Its call replies the model's words, and then examiner's words, each as its log of words holds it | act, call, reply, word, log |
| 20 | **malformed** | a guard: the call lacks a part that its act takes in, or holds a part that its act does not take in | guard, call, act |
| 21 | **other machine** | a guard: the log of the call holds an event whose program is a program of another machine | guard, log, call, event, program, machine |
| 22 | **same name** | a guard: the log holds an example with the name of the example that the call gives, and has not retired it | guard, log, example, call, retire |
| 23 | **no example** | a guard: the call names an example that its log does not hold, or one that the log has retired | guard, call, example, log, retire |
| 24 | **wrong machine** | a guard: an example that the call names is for a machine other than the program's machine | guard, example, call, machine, program |
| 25 | **no folder** | a guard: no folder is where the call says the program is | guard, folder, call, program |

## Calls and logs

- Each call of examiner takes in a folder, the name of its log and the name of its actor, as the actor gives them. Examiner keeps its logs in that folder.
- Only a call of run reads more of the computer: the program's folder, and the folders that the run makes.
- The call that keeps an event names it by its number in its log, from 1.
- An accepted call of pose or retire changes the state of one subject: its example. An accepted call of run changes the state of one subject: its program, named by its digest.
- A run keeps the digest of its program, and not its files. Its reply says that the files are not kept.
- Each reply of examiner ends with the offers of its actor on its log.

## Acts and their guards

- A call of pose can be blocked by malformed, other machine and same name.
- A call of retire can be blocked by malformed, other machine and no example.
- A call of run can be blocked by malformed, other machine, no example, wrong machine and no folder.
- A call of report can be blocked by malformed and other machine.
- A call of glossary can be blocked by malformed.

## Every machine alike

- No word of examiner names a machine, or a tool that one machine uses.
- A run gives each process only what its example and its program give.
- An example holds calls of a machine as an actor gave them. Examiner keeps them as they came, and does not read them as its own words.
- A reply that holds what a process gave quotes its bytes as they came.
- Examiner runs its own examples as it runs those of any other machine.

## What no call decides

- No call decides whether an expected reply is right. A run decides only whether a process gave it.
