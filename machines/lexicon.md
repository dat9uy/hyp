# The words of lexicon

This text gives the words of the machine lexicon. Lexicon keeps all words: one log for the model's words, and one log for the words of each machine, its own included. This text is a view of lexicon's log of its own words.

That log starts with the model's words, as observed from their log. `model/model.md` shows them, and this text copies none of them. Lexicon's own words and sentences come after them, in order.

An agent gave each word and each sentence of this text. The owner reads them next.

## How to read it

- The model's words keep the sense that `model/model.md` gives them.
- Each row of the table makes one word of lexicon. Its sense uses only the model's words, the words above it, world words and plain English. "Made from" names each of those words.
- A row whose "Made from" names world word gives a world word.
- The rows come in this order: a world word, what a call keeps, the model log, the acts, the closer, the view, and the guards.
- The sentences after the table use only the model's words, the words of the table and plain English.

## The words of lexicon

| # | Word | What it is | Made from |
|---|---|---|---|
| 1 | **folder** | a place on a computer that holds bytes under names, and other folders | world word |
| 2 | **sentence** | text in a log of words that has no name and says one fact. A call keeps each sentence as an event, as it came, as it keeps a word | log, word, call, event |
| 3 | **section** | a title that a call gives with a sentence. A view gives the sentences of one section together, in the order of their log | sentence, call, view, log |
| 4 | **made from** | the words that the text of a word or a sentence uses, as the actor that gives it names them | word, sentence, actor |
| 5 | **model log** | the log in which lexicon keeps the model's words. Its name is `model` | log, word |
| 6 | **propose** | an act. Its call gives one or more words and sentences, in order: each word with its name, its text and its made from, and each sentence with its text, its made from and its section. It keeps each one as an event, as it came | act, call, word, sentence, made from, section, event |
| 7 | **withdraw** | an act. Its call names the events of one or more words or sentences that a propose kept. It keeps an event that names each of them. The log then no longer holds those words and sentences | act, call, event, word, sentence, propose, log |
| 8 | **endorse** | an act. Its call names the events of one or more words or sentences that a propose of another actor kept. It keeps an event that names each of them | act, call, event, word, sentence, propose, actor |
| 9 | **close** | an act. Its call keeps one event, which names each word and sentence that its log holds at that event | act, call, event, word, sentence, log |
| 10 | **adopt** | an act. Its call works on the log of a machine's words. It observes the model log, and keeps one event that holds the words that the last close of the model log names, as observed | act, call, log, machine, word, model log, close, event |
| 11 | **closer** | the actor of the first close of a log | actor, close, log |
| 12 | **list** | an act whose calls keep nothing. Its call replies the words of its log. In the log of a machine's words, the model's words come first, as the log's last adopt holds them. Then come each word and sentence that a propose of the log kept, in order, each with its event, its actor, its program, its made from, and the events that endorse or withdraw it. Then come the log's closer and its last close | act, call, reply, word, log, machine, adopt, sentence, propose, event, actor, program, made from, endorse, withdraw, closer, close |
| 13 | **malformed** | a guard: the call lacks a part that its act takes in, or holds a part that its act does not take in | guard, call, act |
| 14 | **other machine** | a guard: the log of the call holds an event whose program is a program of another machine | guard, log, call, event, program, machine |
| 15 | **wrong log** | a guard: a call of adopt works on the model log, or a call of propose works on the log of a machine's words while that log has no adopt | guard, call, adopt, model log, propose, log, machine, word |
| 16 | **unmade** | a guard: after the call, a word or a sentence that its log holds would be made from a word that the log does not hold, or from a later word of the log that is not a word of the model. Only the first call on an empty model log may give words that are made from each other | guard, call, word, sentence, log, made from, model log |
| 17 | **taken name** | a guard: after the call, its log would hold two words with one name | guard, call, log, word |
| 18 | **not held** | a guard: the call names an event that is no word or sentence that a propose of its log kept and that the log still holds | guard, call, event, word, sentence, propose, log |
| 19 | **needless** | a guard: the actor of a call of endorse gave the word or sentence that the call names, or has endorsed it already | guard, actor, call, endorse, word, sentence |
| 20 | **not the closer** | a guard: the log of the call has a closer, and the call's actor is another actor | guard, log, call, closer, actor |
| 21 | **unused** | a guard: a word that a propose of the log kept, and that the log holds, is in the made from of no word and no sentence that the log holds | guard, word, propose, log, made from, sentence |
| 22 | **unendorsed** | a guard: a word or a sentence that a propose of the log kept, and that the log holds, was given by an actor other than the call's actor, and the call's actor has not endorsed it | guard, word, sentence, propose, log, actor, call, endorse |
| 23 | **nothing to close** | a guard: no call of propose, withdraw or adopt came after the last close of the log, or the log has no such call | guard, call, propose, withdraw, adopt, close, log |
| 24 | **nothing to adopt** | a guard: the model log has no close, or none after the one that the log's last adopt observed | guard, model log, close, log, adopt |

## Calls and logs

- Each call of lexicon takes in a folder, the name of its log and the name of its actor, as the actor gives them. Lexicon keeps its logs in that folder, and reads nothing else of the computer.
- Lexicon keeps the model's words in the model log. It keeps the words of each machine in a log that has that machine's name. Its own words are in the log named `lexicon`.
- The call that keeps an event names it by its number in its log, from 1.
- Each accepted call of lexicon changes the state of one subject: the words and sentences that its log keeps.
- Each reply of lexicon ends with the offers of its actor on its log.

## Acts and their guards

- A call of propose can be blocked by malformed, other machine, wrong log, unmade and taken name.
- A call of withdraw can be blocked by malformed, other machine, not held and unmade.
- A call of endorse can be blocked by malformed, other machine, not held, needless and not the closer.
- A call of close can be blocked by malformed, other machine, not the closer, unused, unendorsed and nothing to close.
- A call of adopt can be blocked by malformed, other machine, wrong log, unmade, taken name and nothing to adopt.
- A call of list can be blocked by malformed and other machine.
- When unused blocks a close, the word that it names has two offers: withdraw it, or propose a sentence that is made from it.
- When unendorsed blocks a close, the word or sentence that it names has two offers for the call's actor: endorse it, or withdraw it.

## The model's sentences in lexicon's acts

- The model's sentences under "Words" name four calls on a log of words. Lexicon gives them as propose, withdraw, endorse and close.
- A call of adopt makes the log of a machine's words start with the model's words, as observed from the model log.
- A call of list on the log named `lexicon` is lexicon's reply of its own words.

## What no call decides

- No call of lexicon decides whether the made from of a word or a sentence names each word that its text uses, and only those. It stays the closer's reading.
- No call decides whether a plain word in a text does the job of a word. It stays the closer's reading.
