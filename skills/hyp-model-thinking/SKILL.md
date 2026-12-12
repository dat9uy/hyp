---
name: hyp-model-thinking
description: "The model as a design philosophy, for two jobs. Read a design: map each thing of it onto a kind of the model that exists, find the signs that it left the model, and read its loop as prior, evidence, update, miss and stop. Consult the owner: restate the problem in the model's kinds with no mechanism, weigh each tension at full strength, ground the answer in the owner's decisions and fetched sources, turn it into checks, and list the decisions it confirms, sharpens or reverses. Use before a new concept, act, term or list of cases enters a design; when a choice lists things outside the app; when an instruction grows to carry work; when the owner asks for the model lens or the Bayes lens, asks a design question or raises a tension; or inside hyp-rethinking to find breaks and requirements. Not for statistics, and not for three approaches to one concept, which hyp-rethinking owns."
metadata:
  version: 3.3.0
---

# Model thinking

The model is the prior. It is one short list of kinds, the same in every app:
actor, act, call, offer, guard, rule, event, log, state, move and kind. Each app
states what each kind is, through its own calls. Read each kind's definition where
the app states the model, and copy none. The owner's decisions sharpen this prior.

So a design question starts from the kinds, not from the current design, its
representation or a new idea. Map each thing of the problem onto a kind. A new
concept is the last answer, and the owner's call.

The lens holds the philosophy only. It names no command, flag, file, rule id or
word of one implementation: an implementation is one representation of the model,
and the lens must hold for each one. Read that representation for facts, never
for the frame.

It has two jobs:

- **Read a design.** Each thing that maps onto no kind, and each sign below, is a
  break: a place where the design can fool itself or its owner.
- **Consult the owner** on a design question or a tension. The answer is an update
  of the prior: what the evidence confirms, sharpens or reverses, and what it
  cannot settle.

The lens is qualitative. It computes no probability and never claims one.

## When to use

- A design adds a concept, an act, a term or a list of cases.
- A choice offers things that live outside the app.
- An instruction grows to carry work that an actor must do.
- The owner asks for the model lens or the Bayes lens, asks a design question, or
  raises a tension.
- Inside `hyp-rethinking`: the map and the slots give its breaks (step 3) and its
  requirements (step 5). The lens adds no fourth approach.
- Not for: statistics; three approaches to one concept (`hyp-rethinking`); a plain
  definition of a loose word (answer it from the kinds).

## Map first

1. List each thing of the problem: each noun, each part, each piece of work that
   an actor does.
2. Give each one a row: the thing, its kind, and why. Use the word that the app
   already states for it, in its own sense.
3. For a thing with no kind, look in these places, in this order:
   - **The app already does it**, in another place. A second copy drifts from the
     first, and it is often weaker.
   - **It is an instruction of an actor.** An instruction is no part of the app.
     It holds only the actor's name, how to enter, the names that the app states,
     the order of the calls, and how to make the content of a call. What the actor
     makes enters the app only as the content of a call.
   - **It is the world**: what the app observes, such as what a call is given.
   - **It is work that must give two actors the same result.** Then it is a call
     that the app lacks, never prose.
4. Only a thing that fits none of these is a new concept. Give it to the owner as
   an open question, with the four places that it does not fit.
5. A word keeps the sense that the app gives it. A word that has come to hold two
   senses gets the app's sense back, and the other sense gets another word.

## Signs that a design left the model

| Sign | What it shows |
|---|---|
| A choice lists things outside the app, such as tools of the platform | The concept lives outside the model. Find its kind; the list then has nothing to list |
| An agent's reading decides how far a word reaches | A rule of the app, or the owner's choice, decides it; never the reading |
| A mechanism copies what the app already does, weaker | Use what the app does |
| An instruction grows to carry work, or a rule is added after each fault | A call or a guard that the app lacks. More prose is the cost of that gap |
| A sentence of an instruction states what the app states | The sentence is needless. Remove it |
| A change lands, and the instruction it should replace stays | The app does not state all of it. Name each call that is still missing |
| Faults are found one at a time, by the owner | The machine judges all at once. Check every case of a rule at once |
| A name collides with a word of the app | A hidden link. Reuse the app's word, or pick another |

## The loop as Bayes reads it

Bayes gives the questions, not the arithmetic. A check passes, fails or does not
run.

| Slot | Question | Healthy when |
|---|---|---|
| **Prior** | What is stated before any run, and by whom? | The model and the owner's decisions, in words and examples the owner can read. Small to discover, large to build |
| **Evidence** | Can each check give both answers? | The version before the change shows that the check can fail, and a real version with the change shows that it can pass |
| **Update** | How does one result change the state? | A state is derived by a rule from the events that the log keeps, never argued by an agent |
| **Miss** | What does the evidence not test? | A real output that the examples do not decide shows it, as a choice. Only the owner's act adds a want |
| **Stop** | What ends the loop? | A short list, named before the loop runs: the guards, the offers and the owner's acts |

A slot with no part of the system to name is a break. A slot that only fills with
a new invented object is also a break: report it, do not invent the object.

## Design rules

Each rule removes a failure that the owner rejected. `references/session-lessons.md`
gives the event behind each.

- **A check that gives one answer whatever the truth is teaches nothing.**
- **Use what exists to show both answers.** The version before the change shows
  the fail, and the first real version with the change that passes shows the pass.
  Invent no third thing.
- **The same check on the same bytes teaches nothing new.** Its answer stays.
- **One case, one answer.** Never average an unstable case into a ratio.
- **No ranking between rivals.** Read each one against what the owner asked for.
- **Evidence never creates the prior.** A case that an agent writes on its own
  idea of "correct" stays the agent's. Only the owner adds a want.
- **The judge must not share the reasoning it judges.**
- **Find the hidden translation.** Between the owner's words and the judge's output,
  name who turns words into something that runs, and what makes it trusted. See
  `references/specification-by-example.md`.
- **The judge's output is a fact; what it means is the owner's.**
- **One slot, one concept.**
- **The owner decides better from consequences.** Keep the prior small. Add detail
  as a choice between real outputs, never as approval of an agent's foresight.
- **Grow the evidence toward the words; never narrow the words alone.** A word
  that no check can reach splits the want, or goes to the owner as a question.

## Consult the owner

A consult answers one question or tension with a lean that the owner can test. Its
shape is in `references/consult-shape.md`; read it before you write one.

- **Restate the problem in the model's kinds, with no mechanism.** Say what must
  be true, for whom, and why each obvious answer fails. Name no part, field or
  flag of the current design. A kind of the model is no mechanism.
- **Take the owner's frame first**, and test it. Swap in no frame of your own.
- **Weigh each tension at full strength.** Say plainly whether it holds, and in
  which sense. Test a relayed tension too.
- **Dissolve before you choose.** When a question asks "A or B?", look for one word
  that does two jobs, and split it.
- **Ground in the model, the owner's decisions and established work**, never in
  the current design. Cite each decision by its id. Fetch each outside source, and
  mark each that you cite from memory.
- **Prefer an answer that the model or the owner already gave.** Add no new
  concept when an existing kind carries the answer.
- **Turn each rule into checks a run could make**, with both halves: nothing is
  lost, and nothing leaks. Name the variant that fails each check.
- **Account for every decision the answer touches.** List what it confirms,
  sharpens and reverses. Reverse nothing silently.
- **End with a lean, not a decision**: one framing, what to avoid, when it stops
  being right, the assumptions, and one to three questions with defaults.

## How to work

1. Name the concept or the question, and the event that points at it. With no
   event, say so: the reading is then foresight.
2. Read the owner's decided items on it, and any earlier page or report.
3. Map first. Then run the signs and the slots against the map.
4. **Read a design:** each thing with no kind, each sign and each empty slot is a
   break, with its evidence and the part that it touches.
5. **Consult:** apply the consulting rules, in the shape of
   `references/consult-shape.md`.
6. Give the result to the owner, or to the skill that loaded this lens. The owner
   decides; the reading or the consult records no decision.

## Done when

- The map gives each thing of the problem a kind, by the app's own word, or names
  it as an open question with the four places that it does not fit.
- No new concept, act or term is proposed while an existing kind carries it.
- A reading: each sign that fires and each empty slot is a break that cites an
  event or is marked foresight. The hidden translation is named.
- A consult: the problem is stated in kinds with no mechanism; each tension has a
  plain answer; each claim cites the model, an owner decision or a fetched
  source; each rule has checks for both halves; confirms, sharpens and reverses
  are listed; the lean names its limits and one to three questions with defaults.

## Resources

- `references/consult-shape.md`: the sections of a consult, in order.
- `references/session-lessons.md`: the event behind each rule and sign. Open it
  when a reason is unclear or disputed.
- `references/specification-by-example.md`: how examples fill the prior, evidence,
  update and miss slots. Open it when a design turns the owner's words into checks.
- `references/shape-up.md`: how a fixed stop ends a loop, and how much of the prior
  the owner states. Open it when a design names what ends a loop, or what the owner
  says yes to before any work.
