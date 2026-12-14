---
name: hyp-model-thinking
description: "The model as a design philosophy, for two jobs. Read a design: map each thing of it onto a word of the model, find the signs that it left the model, and read its loop as prior, evidence, update, miss and stop. Consult the owner: restate the problem in the model's words with no mechanism, weigh each tension at full strength, ground the answer in the owner's decisions and fetched sources, give each check as an edit of a copy of the model with its calls run, and list the decisions it confirms, sharpens or reverses. Use before a new concept, act, word or list of cases enters a design; when an option lists things outside the machine; when an instruction grows to carry work; when a design proposes a check, a test or a mechanism; when the owner asks for the model lens or the Bayes lens, asks a design question or raises a tension. Not for statistics."
metadata:
  version: 5.0.0
---

# Model thinking

The model is the prior. Its words are the names that the model declares, and each
machine declares its own names on the model. A name that neither declares is no word
of the model. Read each name where it is declared, and copy none. The owner's
decisions sharpen this prior.

So a design question starts from the model's words, not from the current design,
one implementation of it, or a new idea. Map each thing of the problem onto a word
of the model. A new concept is the last answer, and the owner's decision.

The lens holds the philosophy only. It names no command, flag, file, id or word of
one implementation. An implementation is one way to carry out the model, and the
lens must hold for each one. Read an implementation for facts, never for the frame.

It has two jobs:

- **Read a design.** Each thing that no word of the model fits, and each sign
  below, is a break: a place where the design can fool itself or its owner.
- **Consult the owner** on a design question or a tension. The answer is an update
  of the prior: what the evidence confirms, sharpens or reverses, and what it
  cannot settle.

The lens is qualitative. It computes no probability and never claims one.

## When to use

- A design adds a concept, an act, a word or a list of cases.
- An option lists things that live outside the machine.
- An instruction grows to carry work that an actor must do.
- A design proposes a check, a test or a mechanism.
- The owner asks for the model lens or the Bayes lens, asks a design question, or
  raises a tension.
- Not for: statistics; a plain definition of a loose word (answer it from the
  model text).

## Map first

1. List each thing of the problem: each noun, each part, each piece of work that
   an actor does.
2. Give each one a line of the map: the thing, the word of the model or of its
   machine, and why. Use each word in the sense that its place gives it.
3. For a thing that no word fits, look in each of these places at once:
   - **The machine already does it**, in another place. A second copy drifts from the
     first, and it is often weaker.
   - **It is an instruction of an actor.** The model text says what an
     instruction holds. What the actor makes enters the machine only as the content
     of a call.
   - **It is what a call is given, or the world that a call observes**, such as
     the time, a file or another log.
   - **It is work that must give two actors the same result.** Then it is a call
     that the machine lacks, never prose.
4. Only a thing that fits none of these is a new concept. Give it to the owner as
   an open question, with the four places that it does not fit.
5. A word keeps the sense that its place gives it. A word that has come to hold
   two senses gets that sense back, and the other sense gets another word.
6. A plain word that does the job of a word of the model hides that word. Count it
   as that word, and use the word of the model.
7. A thing that no declared name carries is a gap. Say that it is not declared, and
   name what is missing. Never define it in plain words: a definition made with an
   undeclared word hides the gap that it was meant to fill.

## The model holds for its own work

The model judges the work on the model as a machine judges a call. That work is
each text that an agent writes: a reply, a definition, a proposal, a memory, a note
or a comment in a source. Each rule of the model is a rule of that text:

- **A name that is not declared stops the text**, as it stops a call.
- **Every rule holds for the text at once**, as every guard judges a call. None
  comes first, and a text that breaks two rules names both.
- **Only an edit enters the model.** A name, a check, a test or a mechanism enters
  only by an edit of a copy of the model or of a machine, with calls run on that
  copy on one real case. The owner's merge keeps it, as only an accepted call that
  its act keeps becomes an event. A name written in a reply is not declared.
- **A text that uses a name the model lacks declares nothing.** It shows a gap, as
  a log that holds an act that the machine lacks is refused.
- **A proposal shows its calls**, with the output that they gave, as an accepted
  call shows what its machine outputs.
- **A definition is built only from declared names** and from definitions given
  before it. When one is hard to build, the model has a gap, the definition is not
  built strictly, or both. Say which, and name the missing piece.
- Name each part that no call can decide, such as whether two sentences say the
  same. It stays the owner's reading.

These rules are read by a reader, and no machine runs them. Each one is a guard
that no machine has yet.

## Signs that a design left the model

| Sign | What it shows |
|---|---|
| An option lists things outside the machine, such as tools of the platform | The concept lives outside the model. Find its word; the list then has nothing to list |
| An agent's reading decides how far a word reaches | The place that gives the word decides it, or the owner does; never the reading |
| A mechanism copies what the machine already does, weaker | Use what the machine does |
| An instruction grows to carry work, or a sentence joins it after each fault | A call or a guard that the machine lacks. More prose is the cost of that gap |
| A sentence of an instruction says what a reply of the machine says | The sentence is needless. Remove it |
| A change is in place, and the instruction it should replace stays | The machine does not give all of it. Name each call that is still missing |
| Faults are found one at a time, by the owner | All guards judge a call at once, and its reply shows each guard that blocks it. Check every case at once |
| A name collides with a word of the model or of a machine | A hidden link. Reuse that word, or use another |
| A check is given in prose, or in names that are not declared | Give it as an edit of a copy of the model, with its calls run, in declared names |
| A new word is defined in plain words | A gap, hidden by the definition. Say that the word is not declared |
| A word is taken from a comment, a note or a memory | That text declares nothing. Find where the name is declared, or name the gap |

## The loop as Bayes reads it

Bayes gives the questions, not the arithmetic. A check passes, fails or does not
run.

| Slot | Question | Healthy when |
|---|---|---|
| **Prior** | What is given before any check, and by whom? | The model and the owner's decisions, in text that the owner can read and map onto the model. Small when the owner knows little, larger when the owner knows much |
| **Evidence** | Can each check give both answers? | The version before the change shows that the check can fail, and a real version with the change shows that it can pass |
| **Update** | How does one result change the state? | The fold calculates the state from the events of a log. No agent argues a state |
| **Miss** | What does the evidence not test? | A real output that no check decides. The owner decides between real outputs. Only an event that the owner gave adds to the prior |
| **Stop** | What ends the loop? | A short list, named before the loop starts: the guards, the offers and the owner's calls |

A slot with no part of the system to name is a break. A slot that only fills with
a new invented object is also a break: report it, do not invent the object.

## Principles

Each principle removes a failure that the owner rejected.
`references/session-lessons.md` gives what happened behind each.

- **A check that gives one answer whatever the truth is teaches nothing.**
- **Use what exists to show both answers.** The version before the change shows
  the fail, and the first real version with the change that passes shows the pass.
  Invent no third thing.
- **The same check on the same bytes teaches nothing new.** Its answer stays.
- **One case, one answer.** Never average an unstable case into a ratio.
- **No ranking between rivals.** Read each one against what the owner asked for.
- **Evidence never creates the prior.** A case that an agent writes on its own
  idea of "correct" is an event that the agent gave. It stays the agent's, also
  after the owner approves it.
- **A comparison must not share the reasoning that it compares.**
- **Find the hidden translation.** Between what the owner said and the output of
  a comparison, name who turns what the owner said into something that runs, and
  what makes it trusted. See `references/specification-by-example.md`.
- **The output of a comparison is a fact; what it means is the owner's.**
- **One slot, one concept.**
- **The owner decides better from consequences.** Keep the prior small. Add detail
  as a decision between real outputs, never as approval of an agent's foresight.
- **Grow the evidence toward what the owner said; never narrow what the owner said
  alone.** A part of it that no check can reach is split, or goes to the owner as
  a question.

## Consult the owner

A consult answers one question or tension with a lean that the owner can test. Its
shape is in `references/consult-shape.md`; read it before you write one.

- **Restate the problem in the model's words, with no mechanism.** Say what must
  be true, for whom, and why each obvious answer fails. Name no part, field or
  flag of the current design. A word of the model is no mechanism.
- **Take the owner's frame first**, and test it. Swap in no frame of your own.
- **Weigh each tension at full strength.** Say plainly whether it holds, and in
  which sense. Test a relayed tension too.
- **Dissolve before you choose.** When a question asks "A or B?", look for one word
  that does two jobs, and split it.
- **Ground in the model, the owner's decisions and established work**, never in
  the current design. Cite each decision in the owner's text, where the owner gave
  it. Fetch each outside source, and mark each that you cite from memory.
- **Prefer an answer that the model or the owner already gave.** Add no new
  concept when a word of the model carries the answer.
- **Give each check as an edit and its calls**, as "The model holds for its own
  work" says, with both halves: nothing is lost, and nothing leaks. Name the variant that
  fails each check.
- **Account for every decision the answer touches.** List what it confirms,
  sharpens and reverses. Reverse nothing silently.
- **End with a lean, not a decision**: one framing, what to avoid, when it stops
  being right, the assumptions, and one to three questions with defaults.

## How to work

1. Name the concept or the question, and what happened that points at it. When
   nothing happened, say so: the reading is then foresight.
2. Read the owner's decisions on it, and any earlier page or report.
3. Map first. Then run the signs and the slots against the map.
4. **Read a design:** each thing that no word fits, each sign and each empty slot
   is a break, with its evidence and the part that it touches.
5. **Consult:** apply the consulting principles, in the shape of
   `references/consult-shape.md`.
6. Give the result to the owner, or to the skill that loaded this lens. The owner
   decides; the reading or the consult records no decision.

## Done when

- The map gives each thing of the problem a word of the model or of its machine, in
  the sense of its place, or names it as an open question with the four places
  that it does not fit.
- No new concept, act or word is proposed while a declared name carries it.
- Each proposed check is given as an edit of a copy of the model with its calls
  run, in declared names only.
- A reading: each sign that fires and each empty slot is a break that cites what
  happened, or is marked foresight. The hidden translation is named.
- A consult: the problem is given in the model's words with no mechanism; each
  tension has a plain answer; each claim cites the model, an owner decision or a
  fetched source; each check has both halves; confirms, sharpens and reverses are
  listed; the lean names its limits and one to three questions with defaults.

## Resources

- `references/consult-shape.md`: the sections of a consult, in order.
- `references/session-lessons.md`: what happened behind each principle and each
  consulting principle. Open it when a reason is unclear or disputed.
- `references/model-lessons.md`: what happened behind "Map first", "The model
  holds for its own work" and the signs. Open it when one of them is disputed.
- `references/specification-by-example.md`: how an outside practice fills the
  prior, evidence, update and miss slots. Open it when a design turns what the
  owner said into checks.
- `references/shape-up.md`: how a fixed stop ends a loop, and how much of the prior
  the owner gives. Open it when a design names what ends a loop, or what the owner
  says yes to before any work.
