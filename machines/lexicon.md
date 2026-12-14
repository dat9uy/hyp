# The words of lexicon

This text gives the words of the machine lexicon. Lexicon keeps all words: one log for the model's words, and one log for the words of each machine, its own included. Each row and each sentence below is what lexicon's log of its own words will keep, once an actor gives it.

That log will start with the model's words, as observed from their log. `model/model.md` gives them, and this text does not repeat them.

## How to read it

- The model's words keep the sense that `model/model.md` gives them.
- Each row of the table makes one word of lexicon. Its text uses only the model's words, the words above it and plain English. "Made from" names each of those words that the text uses.
- When a word is a sort of a word of the model, its text starts with that word: a world word, an act or a guard.
- The sentences after the table use only the model's words, the words of the table and plain English.

## The words of lexicon

| # | Word | What it is | Made from |
|---|---|---|---|
| 1 | **folder** | a world word: a place on a computer that contains bytes under names, and other folders | world word |
| 2 | **sentence** | text in a log of words that has no name. A call keeps each sentence as an event, as it came, as it keeps a word | log, word, call, event |
| 3 | **section** | a title that a call gives with a sentence. A view gives the sentences of one section together, in the order of their log | sentence, call, view, log |
| 4 | **made from** | the words that the text of a word or a sentence uses, as the actor that gives it names them | word, sentence, actor |
| 5 | **model log** | the log in which lexicon keeps the model's words. Its name is `model` | log, word |
| 6 | **propose** | an act. Its call gives one or more words and sentences, in order: each word with its name, its text and its made from, and each sentence with its text, its made from and its section. It keeps each one as an event, as it came, and replies the number of each event. On an empty model log, the call also gives the name of an actor, which it keeps as an event | act, call, word, sentence, made from, section, event, reply, model log, actor |
| 7 | **withdraw** | an act. Its call names the events of one or more words or sentences that a propose kept. It keeps one event that names each of them, and replies its number | act, call, event, word, sentence, propose, reply |
| 8 | **held** | the state of a word or a sentence in its log while a propose has kept it and no event of a withdraw names it | state, word, sentence, log, propose, event, withdraw |
| 9 | **endorse** | an act. Its call names the events of one or more held words or sentences. It keeps one event that names each of them, and replies its number | act, call, event, held, word, sentence, reply |
| 10 | **close** | an act. Its call keeps one event, which names each word and sentence that is held in its log at that event. It replies the number of that event | act, call, event, word, sentence, held, log, reply |
| 11 | **adopt** | an act. Its call works on the log of a machine's words. When the log has no adopt yet, the call also gives the name of an actor, which it keeps as an event. It observes the model log, and keeps one event with the words that the last close of the model log names, as observed. When the model log has no close, that event has no words. The call replies the number of that event, and the number of the close that it observed | act, call, log, machine, word, actor, event, model log, close, reply |
| 12 | **closer** | the actor whose name the first call on a log gives: a propose on an empty model log, or the first adopt on the log of a machine's words | actor, call, log, propose, model log, adopt, machine, word |
| 13 | **list** | an act whose calls keep nothing. Its call replies the words of its log. In the log of a machine's words, the words that the last adopt kept come first. Then come each word and sentence that a propose of the log kept, in order. Each comes with its event, its actor, its program, its made from, its section, the events that endorse or withdraw it, and whether the last close of the log names it. Then come the log's closer and its last close | act, call, reply, word, log, machine, adopt, sentence, propose, event, actor, program, made from, section, endorse, withdraw, close, closer |
| 14 | **malformed** | a guard: the call lacks a part that its act takes in, or has a part that its act does not take in | guard, call, act |
| 15 | **foreign** | a guard: the log of the call keeps an event whose program is a program of another machine | guard, log, call, event, program, machine |
| 16 | **misplaced** | a guard: a call of adopt works on the model log, or a call of propose works on the log of a machine's words while that log has no adopt | guard, call, adopt, model log, propose, log, machine, word |
| 17 | **unmade** | a guard: after the call, a held word or sentence of its log would be made from a word that is neither held in the log nor kept by its last adopt, or from a held word that comes after it in the log | guard, call, held, word, sentence, log, made from, adopt |
| 18 | **hidden** | a guard: the text of a word or a sentence that the call gives has the name of a word that is held in the log, or kept by its last adopt, or given by the same call, and its made from does not name that word. It also blocks the call when that made from names a word whose name the text does not have. A name counts alone, or with the ending s, es, d, ed or ing, or with a last y as ies, or with a last e dropped before ing. A longer name counts before a shorter name inside it. The text of a word may have its own name. No text that the first call on an empty model log gives is read | guard, word, sentence, call, held, log, adopt, made from, model log |
| 19 | **duplicate** | a guard: after the call, two words of its log would have one name, among the held words and the words that its last adopt kept | guard, call, word, log, held, adopt |
| 20 | **unheld** | a guard: the call names an event that is no held word or sentence of its log | guard, call, event, held, word, sentence, log |
| 21 | **outsider** | a guard: the call's actor is not the closer of its log | guard, call, actor, closer, log |
| 22 | **unused** | a guard: a held word of the log is in the made from of no held word and no held sentence of the log | guard, held, word, log, made from, sentence |
| 23 | **unendorsed** | a guard: a held word or sentence of the log has an event whose actor is not the call's actor, and no event of an endorse by the call's actor names that event | guard, held, word, sentence, log, event, actor, call, endorse |

## Calls and logs

- Each call of lexicon takes in a folder, the name of its log and the name of its actor, as the actor gives them. Lexicon keeps its logs in that folder. Only a call of adopt reads more: the model log in that folder.
- Lexicon keeps the model's words in the model log. It keeps the words of each machine in a log that has that machine's name. Its own words are in the log named `lexicon`.
- The call that keeps an event gives it its number in its log, from 1. A later call names the event by that number.
- Each reply of lexicon ends with the offers of its actor on its log.

## Moves

- Each accepted call of lexicon changes the state of one subject: the words and sentences of its log.
- A call of propose adds held words and sentences. A call of withdraw takes held words and sentences away. A call of endorse adds endorsements of its actor. A call of close adds a close. The first call on a log gives it its closer, and no later call changes it. A call of adopt puts the words that it observed in the place of the words that the last adopt kept.
- A held word or sentence that the last close of its log does not name is not yet one of the words of that log. A call of adopt takes only the words that a close names.

## Acts and their guards

- A call of propose can be blocked by malformed, foreign, misplaced, unmade, hidden and duplicate.
- A call of withdraw can be blocked by malformed, foreign, unheld and unmade.
- A call of endorse can be blocked by malformed, foreign, unheld and outsider.
- A call of close can be blocked by malformed, foreign, outsider, unmade, duplicate, unused and unendorsed.
- A call of adopt can be blocked by malformed, foreign and misplaced. It keeps what it observed also when unmade or duplicate would then block a call of close. Its reply then names each word that they would block.
- A call of list can be blocked by malformed and foreign.
- When unused blocks a close, the word that it names has two offers: withdraw it, or propose a sentence that is made from it.
- When unendorsed blocks a close, the word or sentence that it names has two offers for the call's actor: endorse it, or withdraw it.

## The model's sentences in lexicon's acts

- The model's sentences under "Words" name four calls on a log of words. Lexicon gives them as propose, withdraw, endorse and close.
- A call of adopt makes the log of a machine's words start with the model's words, as observed from the model log.
- A call of list on the log named `lexicon` is lexicon's reply of its own words.

## What no call decides

- No call decides whether a name in a text stands there in its plain sense, or as the word that its made from names. It stays the closer's reading.
- No call decides whether a word has one sense, or whether two words in two logs have one sense. It stays the closer's reading.
- No call decides whether the first call on the model log gives only act, call and event. It stays the closer's reading.
