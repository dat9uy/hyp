-------------------------------- MODULE loop --------------------------------
\* The loop part of the kept model: the states of belief of one Goal and its
\* H0, which every other part of the kept model reads. One Goal, one H0.
\* The owner states the prior: the Goal's lines against H0. An example counts
\* only when it gives its line's verdict on H0. One candidate met on every
\* line within three Hypotheses is selected, and the land is the owner's
\* snapshot of that evidence on that commit.
\*
\* States and their beliefs:
\*   written   the prior is stated; no example shows yet that it can fail.
\*   open      every example gives its line's verdict on H0: the prior can
\*             be tested.
\*   selected  one candidate is met on every line: the evidence names one
\*             build.
\*   ended     a land is the owner's snapshot of this evidence on this
\*             commit; a close ends the Goal with no snapshot.
\*
\* Examples: e1 gives its line's verdict on H0; bad does not.
\* Hypotheses: one meets e1 ("met"); three others fail it, and they act the
\* same, so the model counts them by the base they ran on. A fourth
\* Hypothesis runs only past the budget.
\* A run's commit stands on H0, or on code newer than H0, its base. As the
\* guard Same base says today, a Result on a base counts only when every
\* example gives there what it gives on H0 ("same"); on a base where one
\* differs ("differs") it is recorded marked and counts nothing. So each
\* counted Result is evidence about the one H0 the add recorded.
\*
\* A refusal changes no variable, so it is no step here; each print is the
\* step's print in the view. No test compares this module with hyp spec: a
\* Goal that changes a belief changes both, and only the owner's read of its
\* commit sees a miss.

EXTENDS Naturals, FiniteSets

\* OpenOnDisagreeing: the add or the place opens the Goal with an example
\* that does not give its line's verdict on H0.
\* SelectOnSomeLines: a row with a Result that is not met on every example
\* is a candidate.
\* NoBudget: a fourth Hypothesis runs and can be selected.
\* CountsDifferingBase: a Result on a base where an example gives another
\* output than on H0 counts as evidence.
\* RunMovesH0: a run on newer code records that code as the Goal's H0.
\* LandOffSelect: the land carries a row that is not met on every example.
\* HeadNamesStale: the head of hyp spec names a state the machine does not
\* have.
\* StatesAfterEvents: hyp spec prints the event kinds before the states.
CONSTANTS OpenOnDisagreeing, SelectOnSomeLines, NoBudget, CountsDifferingBase,
          RunMovesH0, LandOffSelect, HeadNamesStale, StatesAfterEvents

\* spec is what the last hyp spec printed: the names its head rests on, and
\* the part right after the head; no names and "none" before any read.
\* met is the base the meeting Hypothesis ran on, or "none"; fails[b] counts
\* the failing Hypotheses run on base b; landed is "met", "failed" or "none".
VARIABLES added, h0, placed, met, fails, landed, closed, spec

vars == <<added, h0, placed, met, fails, landed, closed, spec>>
loopVars == <<added, h0, placed, met, fails, landed, closed>>

Ex == {"e1", "bad"}
Bases == {"h0", "same", "differs"}
States == {"written", "open", "selected", "ended"}

Agrees(e) == e # "bad"

\* The Hypotheses that count toward the budget and the select.
Counts(b) == b \in {"h0", "same"} \/ (CountsDifferingBase /\ b = "differs")
MetCounts == met # "none" /\ Counts(met)
FailsCounted == fails["h0"] + fails["same"]
                + (IF CountsDifferingBase THEN fails["differs"] ELSE 0)
FailsRun == fails["h0"] + fails["same"] + fails["differs"]
Counted == (IF MetCounts THEN 1 ELSE 0) + FailsCounted

\* The candidates: the meeting row when it counts; with SelectOnSomeLines,
\* each counted failing row too.
NCandidates == (IF MetCounts THEN 1 ELSE 0)
               + (IF SelectOnSomeLines THEN FailsCounted ELSE 0)

ended == landed # "none" \/ closed

\* The state of the Goal, calculated from its events and Results.
LoopState ==
    IF ~added THEN "none"
    ELSE IF ended THEN "ended"
    ELSE IF placed = {} THEN "written"
    ELSE IF NCandidates = 1 THEN "selected"
    ELSE "open"

Selected == IF LoopState # "selected" THEN "none"
            ELSE IF MetCounts THEN "met" ELSE "failed"

Init ==
    /\ added = FALSE
    /\ h0 = "none"
    /\ placed = {}
    /\ met = "none"
    /\ fails = [b \in Bases |-> 0]
    /\ landed = "none"
    /\ closed = FALSE
    /\ spec = [head |-> {}, first |-> "none"]

\* The owner adds the Goal on H0, with its examples or with none. The guard
\* Kind refuses an example that does not give its line's verdict on H0.
\* command: hyp add goal
LoopAdd ==
    \E S \in {{}, {"e1"}, {"e1", "bad"}} :
        /\ ~added
        /\ OpenOnDisagreeing \/ \A e \in S : Agrees(e)
        /\ added' = TRUE
        /\ h0' = "c0"
        /\ placed' = S
        /\ UNCHANGED <<met, fails, landed, closed, spec>>

\* The owner places the examples of a written Goal, under the guard Kind.
\* command: hyp place
LoopPlace ==
    \E S \in {{"e1"}, {"e1", "bad"}} :
        /\ LoopState = "written"
        /\ OpenOnDisagreeing \/ \A e \in S : Agrees(e)
        /\ placed' = S
        /\ UNCHANGED <<added, h0, met, fails, landed, closed, spec>>

\* The runner runs a Hypothesis on a commit on H0 or on a base. The guard
\* Budget refuses a run past three Hypotheses that count.
\* command: hyp run
LoopRun ==
    \E ok \in BOOLEAN, b \in Bases :
        /\ LoopState = "open"
        /\ NoBudget \/ Counted < 3
        /\ IF ok THEN met = "none" ELSE FailsRun < 3
        /\ met' = IF ok THEN b ELSE met
        /\ fails' = IF ok THEN fails ELSE [fails EXCEPT ![b] = @ + 1]
        /\ h0' = IF RunMovesH0 /\ b # "h0" THEN "newer" ELSE h0
        /\ UNCHANGED <<added, placed, landed, closed, spec>>

\* The owner lands the selected row: the snapshot of its evidence.
\* command: hyp land
LoopLand ==
    \E r \in {"met", "failed"} :
        /\ LoopState \in {"open", "selected"}
        /\ IF LandOffSelect THEN (r = "met" /\ met # "none") \/ (r = "failed" /\ FailsRun > 0)
           ELSE r = Selected
        /\ landed' = r
        /\ UNCHANGED <<added, h0, placed, met, fails, closed, spec>>

\* command: hyp close
LoopClose ==
    /\ added /\ ~ended
    /\ closed' = TRUE
    /\ UNCHANGED <<added, h0, placed, met, fails, landed, spec>>

\* hyp spec: a read. It prints the head, then the states in the life of a
\* Goal, each with its belief, then the other entries.
\* command: hyp spec
LoopSpec ==
    /\ spec' = [head |-> IF HeadNamesStale THEN States \cup {"waiting"}
                         ELSE States,
                first |-> IF StatesAfterEvents THEN "events" ELSE "states"]
    /\ UNCHANGED loopVars

Next == LoopAdd \/ LoopPlace \/ LoopRun \/ LoopLand \/ LoopClose \/ LoopSpec

Spec == Init /\ [][Next]_vars

\* source: G-5712NJ:line-2
OpenMeansAgreed == LoopState \in {"open", "selected"} => \A e \in placed : Agrees(e)

\* source: G-5712NJ:line-2
SelectedMetEverywhere == Selected \in {"none", "met"}

\* source: G-5712NJ:line-2
BudgetThree == Counted <= 3

\* source: G-5712NJ:line-1
EvidenceOnOneH0 ==
    /\ h0 \in {"none", "c0"}
    /\ Counted = (IF met \in {"h0", "same"} THEN 1 ELSE 0) + fails["h0"] + fails["same"]

\* source: G-5712NJ:line-1
LandIsSnapshot == landed # "none" => landed = "met" /\ met \in {"h0", "same"}

\* source: G-5712NJ:line-1
HeadNamesKnown == spec.head \subseteq States

\* source: G-5712NJ:line-2
StatesFirst == spec.first \in {"none", "states"}

=============================================================================
