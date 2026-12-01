---
name: hyp-bayes-thinking
description: "Read a design through Bayes: the prior the owner states, evidence that can give both answers, an update that is derived and not argued, what the evidence misses, and what stops the loop. Keeps the design of a system that tests, measures or improves itself from drifting into checks that cannot fail, ratio scores, rankings, reruns that teach nothing, or objects invented to fill a slot. Use when designing or reviewing how a system checks, measures, reruns or improves its own work, when the owner asks for a Bayes lens or the Bayes philosophy, or inside hyp-rethinking to find breaks and requirements. Not for computing probabilities or statistics, and not for choosing between approaches, which hyp-rethinking owns."
metadata:
  version: 1.3.0
---

# Bayes thinking

A lens for the design of a system that loops on itself: an agent that runs
experiments, a review that feeds its own instrument, a build that tests its own
changes. It produces a short Bayes reading of one concept. Each slot that is
empty or broken becomes a break: a place where the loop can fool itself. The
owner is the person who decides what the system must do; the owner reads the
breaks and decides. The bar: every break names a concrete part of the system
and an event, and nothing in the reading is Bayes as decoration.

The lens is qualitative. Most such systems compute no probability, and the
reading never claims one. Bayes supplies the questions, not the arithmetic.

## When to use

- The owner asks for a Bayes lens, the Bayes philosophy, or "test it with Bayes".
- A design decides when a check runs, reruns, counts, or stops counting.
- A design adds a reviewer, a retry, a threshold, a score, a budget or a new
  type of case.
- Inside `hyp-rethinking`: use the slots to derive breaks (its step 3) and the
  requirements (its step 5). The lens adds no fourth approach.
- Not for: statistics or sample-size math; choosing between approaches
  (`hyp-rethinking`); a plain definition of a loose word (answer it directly).

## The five slots

Map the concept onto these slots. Each slot names a part of the system, the
person or process that fills it, and the event that shows it.

| Slot | Question | Healthy when |
|---|---|---|
| **Prior** | What is stated before any run, and by whom? | The owner states it, in words and concrete examples the owner can read. Its size matches what the owner knows: a small prior to discover, a large one to build. |
| **Evidence** | Can each check give both answers? What shows each one? | A baseline shows the check can fail before the run; a real candidate shows it can pass during the run. The owner knows what each answer means: an example states the pass before any run. |
| **Update** | How does one result change the state? | The state is derived from stored results by a rule. A verdict comes from a fixed comparison the system owns, not from code or prose an agent wrote. |
| **Miss** | What does the evidence not test, and who looks? | A miss shows as a real output the examples do not decide. An agent may show it and ask. Only the owner's act adds a want. |
| **Stop** | What ends the loop? | A short, mechanical list, named before the loop runs: the loop waits for the owner, it is done, or it has no honest next step. A count of runs or tries is a stop only when every try goes through the count. |

A slot with no part of the system to name is a break. A slot that only fills
with a new invented object is also a break: report it, do not invent the object.

## Rules that came from real sessions

Each rule removes a failure the owner rejected. `references/session-lessons.md`
gives the event behind each.

- **A check that gives one answer whatever the truth is teaches nothing.** That
  covers a check that passes on everything and one that fails on everything.
- **Use what exists to show both answers.** The baseline shows the fail; the
  first real candidate that passes shows the pass. Do not invent a third thing
  to test, such as a hand-made sample, to make the pair look symmetric. An
  example's input given to the baseline or a real candidate is not a third thing.
- **The same check on the same bytes teaches nothing new.** Keep the verdict of
  each unchanged case. A new version is new evidence only for its new cases.
- **One case, one verdict.** A case that gives two verdicts on the same bytes is
  unstable: sharpen it or drop it. Never average it into a ratio such as
  "passes when 4 of 5 runs pass"; the owner learns nothing from a ratio.
- **No ranking between rivals.** Read each claim against what the owner asked
  for, and nothing else. A score that orders rivals by something the owner did
  not ask for limits what the loop may try.
- **The size of the prior is a choice about knowledge, and what a discovery
  learns becomes the next prior.** A small prior suits a discovery. Much stated
  detail means the owner already knows a lot: the work is a build. A throwaway
  workspace loses no evidence once its result is written down as the next
  prior.
- **A loop needs a stop that Bayes does not give.** Updating never ends by
  itself. Name the stops before the loop runs. A count of runs or tries binds
  only when every try goes through it. When tries outside the count are free,
  the loop routes around the count, and the count never stops anything.
- **Evidence never creates the prior.** A case or example that an agent writes
  on its own idea of "correct" is evidence that pretends to be the prior. The
  owner's approval does not change that: an approved agent idea is still the
  agent's. Only the owner adds a want; an agent may ask.
- **The judge must not share the reasoning it judges.** A judge built from the
  same ideas as the candidate passes what those ideas got wrong. Name what the
  judge and the candidate share; a shared source is a break.
- **Find the hidden translation.** Between the owner's words and a verdict,
  someone turns words into something a machine runs. Name who writes it and
  what makes it trusted. An empty answer is a break. A healthy translation is
  plain data the owner can read and map to the model it checks. Output the
  owner can read but cannot map to a state or rule still hides the
  translation. See `references/specification-by-example.md`.
- **A verdict is a fact; what it means is the owner's.** No agent judges
  whether a verdict is what the owner meant, and the owner never judges code.
- **One slot, one concept.** When one stored thing fills two slots, such as
  the owner's want and an agent's attack in one table, prior and evidence can
  not be told apart. Report it.
- **The owner decides better from consequences.** Keep the up-front prior
  small. Add detail when a real output shows a gap, by asking the owner to
  choose between concrete outputs, never to approve an agent's foresight.

## How to work

1. Name the concept and the event that points at it. With no event, say so: the
   reading is then foresight, and each break is marked that way.
2. Fill the five slots from the system's own docs, code and records. Cite each.
   Include who turns the owner's words into checks, and what makes that trusted.
3. Run the rules above against the filled slots. Each failure is a break with
   its evidence and the part of the system it touches.
4. Say where the analogy stops matching the system, such as "no probability is
   computed; a check passes, fails or does not run".
5. Give the breaks to the owner, or give them as breaks and requirements to
   the skill that loaded this lens. The owner decides; the reading records no
   decision.

## Done when

- Every slot names a part of the system, or is listed as a break.
- Every break cites an event or is marked foresight.
- No break is answered by a new term or object the system does not have.
- The reading names who turns the owner's words into checks, and what makes
  that trusted.
- The reading says where the analogy stops.

## Resources

- `references/session-lessons.md`: the event behind each rule, from the design
  sessions that wrote this skill. Open it when a rule's reason is unclear or
  disputed.
- `references/specification-by-example.md`: how concrete examples fill the
  Prior, Evidence, Update and Miss slots. Open it when a design must turn the
  owner's words into checks, or a reading finds the hidden translation.
