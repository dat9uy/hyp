# Specification by example

Specification by example is a practice in which the people who ask for a change
and the people who make it agree on concrete examples first. Each example is an
input and the outcome a person would see. The examples then run as the tests.
Gojko Adzic's book *Specification by Example* (Manning, 2011) names the
practice. Ward Cunningham's Fit, the Framework for Integrated Test (about
2002), ran tables of examples that customers wrote; developers wrote the
fixtures that connect a table to the software.

Sources: https://www.manning.com/books/specification-by-example and
https://en.wikipedia.org/wiki/Framework_for_integrated_test

Its words are not the lens's. "Example" is the practice's word, and the model
does not declare it. After this part, the page says "case".

A Bayes reading uses it for one job: to keep the step from what the owner said
to the output of a comparison honest. That step is a translation. When an agent
writes it as code, part of the prior is a reading that the owner never gave and
cannot check.

## How it fills the slots

| Slot | What specification by example gives |
|---|---|
| **Prior** | The owner's key cases, one for each thing asked for, in plain data. The owner can read each one and map it onto the state or the guard that it checks, so the translation is now part of the prior. |
| **Evidence** | A case run on a real version with the change. The case says what the pass looks like before any run; the version before the change shows the fail. |
| **Update** | A fixed comparison of the actual output with the expected output. The code that runs a case records the output and decides no pass or fail. |
| **Miss** | A real output that no case decides. The owner settles it by deciding between concrete outputs; the decision becomes a new case. |
| **Stop** | Unchanged. |

## Principles taken from it

- **Start from key cases.** One case for each thing the owner asks for is
  enough to start. Ask "What would you do, and what would you see?" and write
  the answer as one case.
- **A case gives an observable outcome.** A fixed comparison must check it,
  such as equals, contains, exit code or a file that exists. For an agent, the
  outcome is usually a plain fact: the command it ran, the file it wrote, the
  text in its last message.
- **A case with no observable outcome is unfinished.** Sharpen the text, or
  move it to a later round of work. Do not hand it to an agent or a model to
  decide, and do not ask the owner to approve every output that varies.
- **Cases grow from real outputs.** When an output falls outside every case, or
  two readings of the text give different outputs, make both and let the owner
  decide. No agent writes a new case on its own idea of "correct".
- **The owner reads cases, never the code that runs them.**

## Where it stops fitting

- A request about quality, such as "the explanation is clear", may have no
  observable outcome. Treat that as a sign that it is not ready to measure.
- Output that varies on every run cannot be an expected output. Give a fact
  about it instead, or the check breaks the principle of one answer per case.
- The cost moves to the owner's first cases. Keep them few; a long list at the
  start makes the owner the bottleneck again.

## What happened

A design session reached this practice after three drafts failed.
`session-lessons.md` gives what happened, in what the owner said.
