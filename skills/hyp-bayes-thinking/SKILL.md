---
name: hyp-bayes-thinking
description: "Bayes as a design philosophy, for two jobs. Read a design: the prior the owner states, evidence that can give both answers, an update that is derived and not argued, what the evidence misses, and what stops the loop. Consult the owner: restate the problem with no mechanism, weigh each tension at full strength, ground the answer in the owner's decisions and fetched sources, turn it into checks, and list the decisions it confirms, sharpens or reverses. Use when designing or reviewing how a system checks, measures, reruns or improves its own work; when the owner asks for a Bayes lens, or asks a design question or raises a tension about such a system; or inside hyp-rethinking to find breaks and requirements. Not for statistics, and not for three approaches to one concept, which hyp-rethinking owns."
metadata:
  version: 2.0.0
---

# Bayes thinking

The owner is the person who decides what a system must do. The owner's stated
decisions are the prior. Everything an agent brings is evidence, and evidence
counts only when it could have given the other answer. An update is derived
from the prior and the evidence, never argued from the current design. This
skill applies that philosophy to two jobs:

- **Read a design** of a system that loops on itself: an agent that runs
  experiments, a review that feeds its own instrument, a build that tests its
  own changes. Each slot that is empty or broken is a break: a place where the
  loop can fool itself.
- **Consult the owner** on a design question or a tension. The answer is an
  update of the owner's prior: it says what the evidence confirms, sharpens or
  reverses, and what it cannot settle.

The lens is qualitative. It computes no probability and never claims one.
Bayes supplies the questions, not the arithmetic.

## When to use

- The owner asks for a Bayes lens, the Bayes philosophy, or "test it with Bayes".
- A design decides when a check runs, reruns, counts or stops counting, or adds
  a reviewer, a retry, a threshold, a score, a budget or a new type of case.
- The owner asks a design question ("which is the origin, A or B?"), raises a
  tension, or asks an advisor to weigh one: use "Consult the owner".
- Inside `hyp-rethinking`: use the slots to derive breaks (its step 3) and the
  requirements (its step 5). The lens adds no fourth approach.
- Not for: statistics or sample-size math; three approaches to one concept
  (`hyp-rethinking`); a plain definition of a loose word (answer it directly).

## The five slots

Map the concept onto these slots. Each slot names a part of the system, the
person or process that fills it, and the event that shows it.

| Slot | Question | Healthy when |
|---|---|---|
| **Prior** | What is stated before any run, and by whom? | The owner states it, in words and concrete examples the owner can read. Its size matches what the owner knows: a small prior to discover, a large one to build. |
| **Evidence** | Can each check give both answers? What shows each one? | A baseline shows the check can fail before the run; a real candidate shows it can pass during the run. An example states the pass before any run. |
| **Update** | How does one result change the state? | The state is derived from stored results by a rule. A verdict comes from a fixed comparison the system owns, not from code or prose an agent wrote. |
| **Miss** | What does the evidence not test, and who looks? | A miss shows as a real output the examples do not decide. An agent may show it and ask. Only the owner's act adds a want. |
| **Stop** | What ends the loop? | A short, mechanical list, named before the loop runs: wait for the owner, done, or no honest next step. A count of tries is a stop only when every try goes through the count. |

A slot with no part of the system to name is a break. A slot that only fills
with a new invented object is also a break: report it, do not invent the object.

## Design rules

Each rule removes a failure the owner rejected. `references/session-lessons.md`
gives the event behind each.

- **A check that gives one answer whatever the truth is teaches nothing**: one
  that passes on everything, and one that fails on everything.
- **Use what exists to show both answers.** The baseline shows the fail; the
  first real candidate that passes shows the pass. Do not invent a third thing,
  such as a hand-made sample, to make the pair look symmetric.
- **The same check on the same bytes teaches nothing new.** Keep the verdict of
  each unchanged case. A new version is new evidence only for its new cases.
- **One case, one verdict.** A case that gives two verdicts on the same bytes is
  unstable: sharpen it or drop it. Never average it into a ratio.
- **No ranking between rivals.** Read each claim against what the owner asked
  for, and nothing else.
- **The size of the prior is a choice about knowledge.** A small prior suits a
  discovery; much stated detail means the work is a build. What a discovery
  learns, once written down, is the next prior.
- **A loop needs a stop that Bayes does not give.** Name the stops before the
  loop runs. When tries outside a count are free, the count stops nothing.
- **Evidence never creates the prior.** A case an agent writes on its own idea
  of "correct" stays the agent's, also after the owner approves it. Only the
  owner adds a want; an agent may ask.
- **The judge must not share the reasoning it judges.** Name what the judge and
  the candidate share; a shared source is a break.
- **Find the hidden translation.** Between the owner's words and a verdict,
  someone turns words into something a machine runs. Name who writes it and
  what makes it trusted. A healthy translation is plain data that the owner can
  read and map to the rule it checks. See
  `references/specification-by-example.md`.
- **A verdict is a fact; what it means is the owner's.** No agent judges what a
  verdict means, and the owner never judges code.
- **One slot, one concept.** One stored thing that fills two slots, such as the
  owner's want and an agent's attack in one table, mixes prior and evidence.
- **The owner decides better from consequences.** Keep the up-front prior small.
  Add detail when a real output shows a gap, as a choice between concrete
  outputs, never as approval of an agent's foresight.

## Consult the owner

A consult answers one question or tension with a lean the owner can test. The
reply shape is in `references/consult-shape.md`; read it before writing one.

- **Restate the problem with no mechanism.** Say what must be true, for whom,
  and why each obvious answer fails. Name no part, field or word of the current
  design in it. A problem stated in the design's own terms already assumes the
  answer.
- **Take the owner's frame first.** When the owner states a frame or corrects
  one, answer under it ("under your frame, ...") and test it. Swap in no frame
  of your own unseen.
- **Weigh each tension at full strength.** Say plainly whether it holds, in which
  sense, and what it rules out. When someone relayed the tension, test the relay
  as well, and correct it where it is wrong.
- **Dissolve before you choose.** When a question asks "A or B?", look for one
  word that does two jobs. Split it, and answer each part ("the origin of
  what?"). A word that has come to hold two senses is retired, not defended.
- **Ground in decisions and in established work, never in the current design.**
  Cite each owner decision by its own id. Fetch each outside source and quote
  it. Mark each source cited from memory and each that did not load; rest no
  claim on either.
- **Prefer an answer the owner already gave.** Search the decided items first.
  When several candidate rules answer the question, test whether they are one
  rule seen from two sides. Add no new concept, place or term when an existing
  one carries the answer. Borrow no outside label that collides with a word of
  the system.
- **Turn each rule into checks a run could make.** Give both halves: nothing is
  lost, and nothing leaks. Name the variant that fails each check, so the check
  can give both answers.
- **Account for every decision the answer touches.** List what it confirms,
  sharpens and reverses. Reverse nothing silently. A change to words that the
  owner chose is a question, even when it only sharpens them. Say when a choice
  was never the owner's, such as a builder's pick.
- **Verify side findings in the source.** Cite the place each one is true or
  false, and keep each one short.
- **End with a lean, not a decision.** Give one framing, what to avoid, when it
  stops being right, the assumptions with a confidence each, and one to three
  questions. Each question carries a default and what would flip it.

## How to work

1. Name the concept or the question, and the event that points at it. With no
   event, say so: the reading is then foresight, and each break is marked so.
2. Read the owner's decided items on it, and any earlier page or report.
3. **Read a design:** fill the five slots from the system's docs, code and
   records, citing each, including who turns the owner's words into checks.
   Run the design rules against them; each failure is a break with its
   evidence and the part it touches. Say where the analogy stops, such as "no
   probability is computed; a check passes, fails or does not run".
4. **Consult:** apply the consulting rules, and write the reply in the shape of
   `references/consult-shape.md`.
5. Give the result to the owner, or to the skill that loaded this lens. The
   owner decides; the reading or the consult records no decision.

## Done when

- A reading: every slot names a part of the system or is a break; every break
  cites an event or is marked foresight; no break is answered by a new term or
  object; the hidden translation is named; the reading says where the analogy
  stops.
- A consult: the problem is stated with no mechanism; each tension has a plain
  verdict; each claim cites an owner decision, a fetched source or the system's
  source, and memory citations are marked; each rule has checks for both
  halves; confirms, sharpens and reverses are listed; the lean names its
  limits, assumptions and one to three questions with defaults.

## Resources

- `references/consult-shape.md`: the sections of a consult, the order and what
  each holds. Read before writing a consult.
- `references/session-lessons.md`: the event behind each rule. Open it when a
  rule's reason is unclear or disputed.
- `references/specification-by-example.md`: how concrete examples fill the
  Prior, Evidence, Update and Miss slots. Open it when a design must turn the
  owner's words into checks, or a reading finds the hidden translation.
