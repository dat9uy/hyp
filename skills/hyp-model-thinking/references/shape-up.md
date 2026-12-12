# Shape Up

Shape Up is a way to organize product work in fixed periods of time. Ryan Singer
wrote it at Basecamp. Before any work starts, a few senior people state a problem,
outline a solution, and set how much time the problem is worth. The people with the
last word then say yes to that time. The team that does the work owns the whole
result. It finds the parts by doing the work, and drops what the time does not
allow. Work that does not finish in its time stops by default. Singer later split
the first step in two: one step states the problem and its outcome, and the next
works out how it can be made.

Sources: https://basecamp.com/shapeup,
https://www.ryansinger.co/pitfalls-when-adopting-shape-up/ and
https://www.ryansinger.co/three-what-abouts/

The book aims at one risk: work that never ends. It says that it is not about the
risk of making the wrong thing. A Bayes reading uses it for two jobs: the stop, and
how much of the prior the owner states. Specification by example keeps the other
slots.

Its words are not the lens's. In the book, "baseline" is what people do today
without the change. The lens uses the word for the version on which a check fails.
The two are close, but they do different jobs. Other words of the book, such as
"build" and "candidate", mean other things in an app. This page uses them only in
quotes.

## How it fills the slots

| Slot | What Shape Up gives |
|---|---|
| **Prior** | The owner says yes to a problem and to how much it is worth, before any work. The problem is one story of how today fails, with the cases that are out. The outline of a solution is no part of the yes. An actor works it out, and real outputs show it. In a discovery the outline stays loose, because the work must learn what is wanted. |
| **Evidence** | The story of how today fails is a case that fails on the baseline. One small working part, finished early, shows that the case can pass. A part that teaches nothing moves no belief. |
| **Update** | The book lets each worker mark their own part on a scale from unknown to done. The lens keeps such a mark only as an event: what an actor said. A state of the work comes from checks on real candidates. |
| **Miss** | Work that the workers find on the way, and requests that come after a change ships, are raw ideas. None of them is a want. An idea that matters comes back with a reason, and the owner weighs it again. |
| **Stop** | A fixed end, named when the owner says yes. At the end the loop stops by default, and only an act of the owner goes on. Time passes for every try, so no try goes around it. A loop that hits its end shows that the prior was wrong. The next loop starts from a rethought problem, not from more time. |

## Rules taken from it

- **The owner says yes to a problem and its worth, not to a solution.** What the
  owner wants solved is the prior. How it is made is evidence, and the owner
  decides from real outputs.
- **A stop fires by default.** Name it when the owner says yes. To go past it is a
  new act of the owner, never the choice of the actor that works.
- **A loop that hits its stop shows a fault of the prior.** Rethink the problem. Do
  not extend the loop.
- **A count is a stop only when every try goes through it.** A fixed end in time is such a
  count. A count of what the app records is not.
- **Drop work that no word of the owner asks for.** That narrows no word. No actor
  drops a case that the words name: it goes to the owner, or the loop stops.
- **Parts are found by real work, not planned.** The owner states the whole. The
  actor that does the work finds the parts, and they stay parts of that whole.
- **Progress is what a real candidate shows, never what an actor feels.**
- **No list of ideas is a yes.** Each actor may keep notes. Only an act of the owner
  says yes, and an idea is weighed again each time it comes back.

## Where it stops fitting

- The book is about ending work, not about wanting the right thing. It gives no
  check that a result is what the owner meant. Specification by example fills that
  part.
- Its "good enough" is the workers' own comparison with today. In the lens that
  comparison is a fact: each case fails on the baseline and passes on the
  candidate. What the fact means stays the owner's.
- Its workers decide what is a must-have, and may drop a use case to fit the time.
  In the lens no actor narrows the owner's words.
- Its progress chart and its test for more time rest on how the workers feel about
  the work. Neither may change a state.
- Senior people outline the solution by foresight before the yes. When an agent
  writes the outline and the owner approves it, the owner approves foresight. Keep
  the owner's part to the problem and its worth.
- Its rhythm is for people: a rest between periods, and time free of
  interruptions. An actor that is a program needs neither.
- A fixed end caps time. When the actors are programs, time is cheap. It caps the
  owner's wait, not the owner's attention.

## The event

A consult asked how one statement of the owner becomes units of work. One statement
had become several small ones, one case each, and agents wrote each of them. The
owner found that the split did more harm than good. Each unit felt like a small fix,
and no unit showed the whole. The book gives the split that the owner then chose.
The owner fixes the problem and its worth. The actors find the parts by doing the
work, and the parts stay inside that problem. The book also names a stop: work that
misses its end stops by default, and does not grow into more units.
