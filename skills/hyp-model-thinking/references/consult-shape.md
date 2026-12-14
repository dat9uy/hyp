# The shape of a consult

A consult is a report the owner reads once, top to bottom, and then decides
from. Each section below exists because the owner needs it to decide; drop
none, and add no section that is not here. Write plain, short sentences: one
claim per sentence, and what the owner said over coined terms.

## The sections, in order

1. **Header.** One line: advisory only, what was read (with the version or
   commit), and that nothing was changed.
2. **TL;DR.** Three bullets at most: the answer, the tension it settles, and
   what changes and what stays. A reader who stops here has the lean.
3. **The core problem, with no mechanism.** What must be true, for whom. Why
   each obvious answer fails: give each horn in one bullet. End with the
   problem as one bold question that names no part of the current design.
4. **The answer.** Split any name that does two jobs, and give each part its
   own answer. Give each new concept as its clause, with the smallest body of
   declared names, run on a copy, often as a small table: part, what it does, how it relates to
   the other part. Show the order of the parts when it is a loop and not a
   line. Name the established work whose form this is, from a fetched source.
5. **Each tension, by name.** One subsection per tension the owner raised.
   Open with a plain answer ("it holds", "it holds in one sense", "it does
   not hold"). Then the reason, the sense in which it holds, what it
   excludes, and a correction of any relayed reading of it.
6. **One plain picture.** An everyday object in which each part of the answer
   has a match, such as a lab notebook: the questions decide which experiments
   run, the notebook keeps the raw readings and not the conclusions, and a
   quick look at the set-up is not written down. Skip it when no picture maps
   every part.
7. **What must hold, as checks.** When several rival answers compete, give a
   table: each answer, its plain sense, and which half it serves. Give what
   must hold in halves. Typical halves: nothing is lost (what a later answer
   depends on is kept, as it came, not as digested) and nothing leaks (no later
   answer depends on what is not kept).
8. **Side findings.** Each one verified in the source and cited at the place
   where it is true or false. Keep them few and short.
9. **Decisions it confirms, sharpens or reverses.** Three lists, each item
   cited in the owner's text. Under "reverses", say "no item that you decided"
   when that is true, and name each decision that was never the owner's.
10. **Checks a call could make.** Numbered. Give each one as an edit of a copy
    of the model, and its calls run on one real case, with the output they gave. Each
    check names the variant or the case that fails it, and each part that no
    call can decide.
11. **Recommendation.** One framing, in three to five sentences. What to avoid,
    with the reason for each. When it stops being right, as concrete
    conditions in both directions: what it would miss, and what it would cost
    the owner. Then one to three questions, each with "my default" and what
    would flip it. A question and its default use only names that are declared.
12. **Assumptions.** Each with high, medium or low confidence, and what changes
    if it is wrong. The last item lists the sources fetched in this run, the
    ones cited from memory, and the ones that did not load.
13. **Sources.** The fetched URLs.

## Before you send it

Read the draft against the consulting principles in SKILL.md. The commonest
misses: a problem statement that names a part of the design, a reversed decision
given as a cost and not as a question, a source cited from memory with no mark,
and a check given in prose. `session-lessons.md`, "Consulting lessons", gives
what happened behind each.
