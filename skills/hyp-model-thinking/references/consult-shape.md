# The shape of a consult

A consult is a report the owner reads once, top to bottom, and then decides
from. Each section below exists because the owner needs it to decide; drop
none, and add no section that is not here. Write plain, short sentences: one
claim per sentence, the owner's words over coined ones.

## The sections, in order

1. **Header.** One line: advisory only, what was read (with the version or
   commit), and that nothing was changed.
2. **TL;DR.** Three bullets at most: the answer, the tension it settles, and
   what changes and what stays. A reader who stops here has the lean.
3. **The core problem, with no mechanism.** What must be true, for whom. Why
   each obvious answer fails: give each horn in one bullet. End with the
   problem as one bold question that names no part of the current design.
4. **The answer.** Split any word that does two jobs, and give each part its
   own answer, often as a small table: part, what it does, how it relates to
   the other part. Show the order of the parts when it is a loop and not a
   line. Name the established work whose form this is, from a fetched source.
5. **Each tension, by name.** One subsection per tension the owner raised.
   Open with a plain verdict ("it holds", "it holds in one sense", "it does
   not hold"). Then the reason, the sense in which it holds, what it rules
   out, and a correction of any relayed reading of it.
6. **One plain picture.** An everyday object in which each part of the answer
   has a match, such as a lab notebook: the questions decide which experiments
   run, the notebook keeps the raw readings and not the conclusions, and a
   quick look at the set-up is not written down. Skip it when no picture maps
   every part.
7. **The rule, as checks.** When several candidate rules answer the question,
   give a table: candidate, verdict, and which side of one rule it is. State
   the rule in halves, each with the check a run could make. Typical halves:
   nothing is lost (what a later answer depends on is kept, as given, not as
   digested) and nothing leaks (no later answer depends on what is not kept).
8. **Side findings.** Each one verified in the source and cited at the place
   where it is true or false. Keep them few and short.
9. **Decisions it confirms, sharpens or reverses.** Three lists, each item
   with its id. Under "reverses", say "no item that you decided" when that is
   true, and name each choice that was never the owner's.
10. **Checks a run could make.** Numbered. Each check names the variant or the
    case that fails it.
11. **Recommendation.** One framing, in three to five sentences. What to avoid,
    with the reason for each. When it stops being right, as concrete
    conditions in both directions: what it would miss, and what it would cost
    the owner. Then one to three questions, each with "my default" and what
    would flip it.
12. **Assumptions.** Each with high, medium or low confidence, and what changes
    if it is wrong. The last item lists the sources fetched in this run, the
    ones cited from memory, and the ones that did not load.
13. **Sources.** The fetched URLs.

## Before you send it

Read the draft against the consulting rules in SKILL.md. The commonest misses:
a problem statement that names a part of the design, a reversed decision given
as a cost and not as a question, and a source cited from memory with no mark.
`session-lessons.md`, "Consulting lessons", gives the event behind each.
