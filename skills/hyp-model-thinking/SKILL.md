---
name: hyp-model-thinking
description: "The model as a design philosophy, for two jobs. Read a design: map each thing of it onto a declared name, build each missing concept as a clause from the fewest declared names, find the signs that it left the model, and read its loop as prior, evidence, update, miss and stop. Consult the owner: restate the problem in declared names with no mechanism, weigh each tension at full strength, ground the answer in the owner's decisions and fetched sources, give each check as an edit of a copy of the model with its calls run, and list the decisions it confirms, sharpens or reverses. Use before a new concept, act, name or list of cases enters a design; when a concept must be defined; when an option lists things outside the machine; when an instruction grows to carry work; when a design proposes a check, a test or a mechanism; when the owner asks for the model lens or the Bayes lens, asks a design question or raises a tension. Not for statistics."
metadata:
  version: 5.0.0
---

# Model thinking

The model is the prior. It is written as declarations and clauses. Each word of the
model is a name that it declares, and each clause says what its head is built from:
its body. Each machine declares its own names on the model. A name that neither
declares is no word of the model. The owner's decisions sharpen this prior.

So a design question starts from declared names, not from the current design, one
program of it, or a new idea. A new concept is built from declared names by a
clause, with as few of them as it can. A concept that no clause can build is the
last answer, and the owner's decision.

The lens holds the philosophy only. It uses the words of the model's language
(relation, type, clause, head, body, input, output) and the names that the model
declares. It names no file, command, flag or id, and no part of one program. A
program is one way to carry out a machine, and the lens must hold for each one.
Read a program for facts, never for the frame.

It has two jobs:

- **Read a design.** Each thing that no declared name carries and no build gives,
  and each sign below, is a break: a place where the design can fool itself or its
  owner.
- **Consult the owner** on a design question or a tension. The answer is an update
  of the prior: what the evidence confirms, sharpens or reverses, and what it
  cannot settle.

The lens is qualitative. It computes no probability and never claims one.

## When to use

- A design adds a concept, an act, a name or a list of cases.
- A concept must be defined, for a machine, for the model, or for the owner.
- An option lists things that live outside the machine.
- An instruction grows to carry work that an actor must do.
- A design proposes a check, a test or a mechanism.
- The owner asks for the model lens or the Bayes lens, asks a design question, or
  raises a tension.
- Not for: statistics.

## Map, then build

List each thing of the problem: each noun, each part, each piece of work that an
actor does. Give each one a line of the map: the thing, the declared name that
carries it, and why. Use each name in the sense that its declaration gives it. A
thing that no declared name carries is built.

## Build a concept

A concept is built by a clause. Its head is the new name. Its body names the
declared names it is built from. Building is the same for a concept of a machine,
of the model, and of a text given to the owner. A build holds when all of these
hold at once:

- **Each name in the body is declared.** A name in the body that is not declared
  is built first, in the same way, until every body names only declared names.
  A build that cannot reach declared names stops at that name.
- **The body is the smallest.** Of the bodies that give the same head, keep the
  one with the fewest names. A name that the body can drop, with the head the same
  on every log, goes. A concept that needs a larger body than its sense asks for
  is often two concepts: split it, and build each.
- **What a clause derives is never kept.** An event is an accepted call, as it
  came. What it means is derived by clauses. A concept that a clause can build from
  the log is never kept as an event, and is never given as an input.
- **The build is proven.** The clause is written into a copy of the model or of a
  machine, and calls run on that copy on one real case: one where the head holds,
  and one where it does not.

From the model itself:

```
accepted() :- call(_, _), !refuses(_).
offer(s) :- act(a, s, _), !blocked(a, _).
```

`accepted` is built from two declared names, `call` and `refuses`, and no log
keeps it. `offer` is built from `act` and `blocked`. Neither adds an input. In
contrast, "a program is a command that prints rows" has "command" in its body. No
declaration gives "command" and no clause builds it, so the build stops there, and
"program" is a gap.

### Where a build stops

When no clause of declared names gives a concept, look in each of these places
at once:

- **The machine already has it**, under another name. Use that name. A second
  build drifts from the first, and it is often weaker.
- **It is what a call is given, or the world that a call observes**, such as the
  actor, the time, a file or another log. Then it is an input, or a name that the
  model only names. No clause can prove it.
- **It is an instruction of an actor.** What the actor makes enters the machine
  only as the arguments of a call.
- **It is work that must give two actors the same result.** Then it is an act or a
  guard that the machine lacks, never prose.
- **None of these:** a gap. Say that it is not declared, name the name where the
  build stopped, and give it to the owner as an open question, with each place
  above that it does not fit. Never define it in plain words. A definition in an
  undeclared word only moves the gap.

### Names keep their sense

- A name keeps the sense that its declaration gives it. A name that has come to
  hold two senses gets its sense back, and the other sense gets a new name, built
  in the same way.
- A plain word that does the job of a declared name hides that name. Count it as
  that name, and use the name.

## The model judges the work on the model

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
- **A definition is a build.** "Build a concept" gives what it must hold.
- Name each part that no call can decide, such as whether two sentences say the
  same. It stays the owner's reading.

These rules are read by a reader, and no machine runs them. Each one is a guard
that no machine has yet.

## Signs that a design left the model

| Sign | What it shows |
|---|---|
| An option lists things outside the machine, such as tools of the platform | The concept lives outside the model. Find its name; the list then has nothing to list |
| An agent's reading decides how far a name reaches | Its declaration decides it, or the owner does; never the reading |
| A mechanism copies what the machine already does, weaker | Use what the machine does |
| An instruction grows to carry work, or a sentence joins it after each fault | An act or a guard that the machine lacks. More prose is the cost of that gap |
| A sentence of an instruction says what the machine outputs | The sentence is needless. Remove it |
| A change is in place, and the instruction it should replace stays | The machine does not give all of it. Name each call that is still missing |
| Faults are found one at a time, by the owner | All guards judge a call at once, and the call shows each guard that blocks it. Check every case at once |
| A name collides with a declared name | A hidden link. Use the declared name, or another name |
| A check is given in prose, or in names that are not declared | Give it as an edit of a copy of the model, with its calls run, in declared names |
| A new word is defined in plain words | A gap, hidden by the definition. Say where its build stops |
| A word is taken from a comment, a note or a memory | That text declares nothing. Find the declaration, or name the gap |
| A concept is kept as an event, or given as an input, while a clause can derive it | Two stores of one fact drift. Derive it |
| A build names more than its head needs, or a name that no call uses stays declared | The body is not the smallest. Cut the name |

## The loop as Bayes reads it

Bayes gives the questions, not the arithmetic. A check passes, fails or does not
run.

| Slot | Question | Healthy when |
|---|---|---|
| **Prior** | What is given before any check, and by whom? | The model and the owner's decisions, in declared names that the owner can read. Small when the owner knows little, larger when the owner knows much |
| **Evidence** | Can each check give both answers? | The version before the change shows that the check can fail, and a real version with the change shows that it can pass |
| **Update** | How does one result change the state? | Clauses derive the state from the events of a log. No agent argues a state |
| **Miss** | What does the evidence not test? | A real output that no check decides. Where two events differ, a machine shows it and ranks neither. What the difference means is the owner's reading |
| **Stop** | What ends the loop? | A short list, named before the loop starts: the guards, the offers and the owner's calls |

A slot with no declared name to fill it is a break. A slot that only fills with a
new invented object is also a break: report it, do not invent the object.

## Principles

Each principle removes a failure that the owner rejected.
`references/session-lessons.md` gives what happened behind each.

- **A check that gives one answer whatever the truth is teaches nothing.**
- **Use what exists to show both answers.** The version before the change shows
  the fail, and the first real version with the change that passes shows the pass.
  Invent no third thing.
- **The same check on the same bytes teaches nothing new.** Its answer stays.
- **One case, one answer.** Never average an unstable case into a ratio.
- **No event outranks another.** Each event stays its actor's. A machine shows
  where two events differ, and ranks neither. The point is consistency, not who
  is more credible.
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

- **Restate the problem in declared names, with no mechanism.** Say what must be
  true, for whom, and why each obvious answer fails. Name no part, field or flag of
  the current design. A declared name is no mechanism.
- **Take the owner's frame first**, and test it. Swap in no frame of your own.
- **Weigh each tension at full strength.** Say plainly whether it holds, and in
  which sense. Test a relayed tension too.
- **Dissolve before you choose.** When a question asks "A or B?", look for one name
  that does two jobs, and split it.
- **Ground in the model, the owner's decisions and established work**, never in
  the current design. Cite each decision in the owner's text, where the owner gave
  it. Fetch each outside source, and mark each that you cite from memory.
- **Prefer an answer that the model or the owner already gave.** Add no concept
  while a declared name carries it. Build each new one with the smallest body.
- **Give each check as an edit and its calls**, as "The model judges the work on
  the model" says, with both halves: nothing is lost, and nothing leaks. Name the
  variant that fails each check.
- **Account for every decision the answer touches.** List what it confirms,
  sharpens and reverses. Reverse nothing silently.
- **End with a lean, not a decision**: one framing, what to avoid, when it stops
  being right, the assumptions, and one to three questions with defaults.

## How to work

- Name the concept or the question, and what happened that points at it. When
  nothing happened, say so: the reading is then foresight.
- Read the owner's decisions on it, and any earlier page or report.
- Map, then build. Run the signs and the slots against the map and the builds.
- **Read a design:** each thing that no name carries and no build gives, each sign
  and each empty slot is a break, with its evidence and the part that it touches.
- **Consult:** apply the consulting principles, in the shape of
  `references/consult-shape.md`.
- Give the result to the owner, or to the skill that loaded this lens. The owner
  decides; the reading or the consult records no decision.

## Done when

- The map gives each thing of the problem a declared name, in the sense of its
  declaration, or a build.
- Each build is a clause whose body names only declared names, is the smallest
  body that gives its head, and ran on a copy with calls where it holds and where
  it does not. A build that stops names the place where it stops, as an open
  question.
- No concept is kept or given as an input while a clause can derive it.
- Each proposed check is given as an edit of a copy of the model with its calls
  run, in declared names only.
- A reading: each sign that fires and each empty slot is a break that cites what
  happened, or is marked foresight. The hidden translation is named.
- A consult: the problem is given in declared names with no mechanism; each
  tension has a plain answer; each claim cites the model, an owner decision or a
  fetched source; each check has both halves; confirms, sharpens and reverses are
  listed; the lean names its limits and one to three questions with defaults.

## Resources

- `references/consult-shape.md`: the sections of a consult, in order.
- `references/session-lessons.md`: what happened behind each principle and each
  consulting principle. Open it when a reason is unclear or disputed.
- `references/model-lessons.md`: what happened behind "Build a concept", "The
  model judges the work on the model" and the signs. Open it when one of them is
  disputed.
- `references/specification-by-example.md`: how an outside practice fills the
  prior, evidence, update and miss slots. Open it when a design turns what the
  owner said into checks.
- `references/shape-up.md`: how a fixed stop ends a loop, and how much of the prior
  the owner gives. Open it when a design names what ends a loop, or what the owner
  says yes to before any work.
