-------------------------------- MODULE loop --------------------------------
\* The loop part of the kept model: the states of belief of one Goal and its
\* H0, which every other part of the kept model reads. One Goal, one H0.
\* The owner states the prior: the Goal's lines against H0. An example counts
\* only when it gives its line's verdict on H0. One candidate met on every
\* line within three Hypotheses is selected, and the land is the owner's
\* snapshot of that evidence on that commit.
\*
\* A Goal in work lives in hyp's store, the clone's trace, not in git. The
\* open reads the default tip, origin/HEAD, and records it as H0. New commits
\* on the default branch change neither H0 nor the state. The land reads the
\* tip again: each example must still give its line's verdict there, and the
\* build must join the tip with no conflict. A refused land is the stop
\* "land refused"; the owner opens the Goal again on that tip, or closes it.
\* The land writes the files of goals/G/; the owner commits and pushes them.
\*
\* States and their beliefs:
\*   written   the prior is stated; no example shows yet that it can fail.
\*   open      every example gives its line's verdict on H0: the prior can
\*             be tested.
\*   selected  one candidate is met on every line: the evidence names one
\*             build. Its stop "land refused" waits for the owner.
\*   ended     a land is the owner's snapshot of this evidence on this
\*             commit; a close ends the Goal with no snapshot.
\*
\* The default tip is "t0", then "t1" and "t2" as other work reaches the
\* default branch. A run's commit stands on H0 ("h0"), or holds a
\* default-branch commit newer than H0 ("newer"). Both count toward the
\* budget; only the land refuses a newer one.
\*
\* A refusal changes no variable, so it is no step here; each print is the
\* step's print in the view.

EXTENDS Naturals, FiniteSets

\* OpenOnDisagreeing: the add or the place opens the Goal with an example
\* that does not give its line's verdict on H0.
\* SelectOnSomeLines: a row with a Result that is not met on every example
\* is a candidate.
\* NoBudget: a fourth Hypothesis runs and can be selected.
\* RunMovesH0: a run on newer code records that code as the Goal's H0.
\* LandOffSelect: the land carries a row that is not met on every example.
\* HeadNamesStale: the head of hyp spec names a state the machine does not
\* have.
\* StatesAfterEvents: hyp spec prints the event kinds before the states.
\* AddWritesGit: the add writes the Goal's files into git, as a record PR.
\* H0AtAdd: H0 is the tip at the add, not at the open.
\* NewerCountsNothing: a run on newer code is marked and counts nothing, as
\* Same base did.
\* LandAcceptsNewer: the land takes a commit that holds newer default code.
\* LandSkipsTip: the land checks nothing on the tip.
\* LandStopsAtConflict: a land refused on a conflict runs no example on the
\* tip, so its entry holds no verdict.
\* ReopenOnWrongVerdict: the owner's open again takes a tip where an example
\* gives another verdict.
\* ReopenKeepsRows: the open again keeps the rows and the budget of the old H0.
\* LandWritesAnyHead: the land writes goals/G/ in a worktree whose HEAD is
\* not the landed commit.
\* LandCommits: the land writes a commit itself.
\* PruneInWork: prune removes an open or a selected Goal.
\* PruneUnnamed: prune removes a written Goal, or a land not yet pushed,
\* that the owner did not name.
CONSTANTS OpenOnDisagreeing, SelectOnSomeLines, NoBudget, RunMovesH0,
          LandOffSelect, HeadNamesStale, StatesAfterEvents, AddWritesGit,
          H0AtAdd, NewerCountsNothing, LandAcceptsNewer, LandSkipsTip,
          LandStopsAtConflict, ReopenOnWrongVerdict, ReopenKeepsRows,
          LandWritesAnyHead, LandCommits, PruneInWork, PruneUnnamed

\* tip is the default tip the clone last fetched; addTip the tip at the add;
\* openedOn the tip the open read. met is the base the meeting Hypothesis ran
\* on, or "none"; fails[b] counts the failing Hypotheses run on base b, and
\* rowsOn is the set of H0s those rows ran on. landed is "met", "failed" or
\* "none"; landTip and landClean are what the land read on the tip. refused
\* is the refused-land entry: the tip, the verdict check ("agrees",
\* "differs", or "none" when not run) and the conflict check. agreesOn is
\* the set of tips where every example gives its line's verdict. files is
\* where the goals/G/ files are: "none", "onLanded" (a worktree on the landed
\* commit), "onOther", or "git" (in git before any land). pushed: the owner
\* pushed the land's files. hypCommit: hyp wrote a commit. gone: prune
\* removed the Goal's trace; named: the owner named the Goal at the prune.
VARIABLES seen, drafted, added, h0, addTip, openedOn, tip, placed, met, fails, landed, closed, spec, refused, agreesOn, files, pushed, hypCommit, gone, named, rowsOn, landTip, landClean

vars == <<seen, drafted, added, h0, addTip, openedOn, tip, placed, met, fails, landed, closed, spec, refused, agreesOn, files, pushed, hypCommit, gone, named, rowsOn, landTip, landClean>>

Ex == {"e1", "bad"}
Tips == {"t0", "t1", "t2"}
Bases == {"h0", "newer"}
States == {"written", "open", "selected", "ended"}
NoRefusal == [tip |-> "none", verdict |-> "none", conflict |-> "none"]

Agrees(e) == e # "bad"
NextTip(t) == IF t = "t0" THEN "t1" ELSE "t2"

\* Kind: every example of S gives its line's verdict on the tip t.
Kind(S, t) == OpenOnDisagreeing \/ (t \in agreesOn /\ \A e \in S : Agrees(e))

\* The Hypotheses that count toward the budget and the select.
Counts(b) == b = "h0" \/ ~NewerCountsNothing
MetCounts == met # "none" /\ Counts(met)
FailsCounted == fails["h0"] + (IF NewerCountsNothing THEN 0 ELSE fails["newer"])
FailsRun == fails["h0"] + fails["newer"]
Counted == (IF MetCounts THEN 1 ELSE 0) + FailsCounted
RunsRun == (IF met # "none" THEN 1 ELSE 0) + FailsRun

NCandidates == (IF MetCounts THEN 1 ELSE 0)
               + (IF SelectOnSomeLines THEN FailsCounted ELSE 0)

ended == landed # "none" \/ closed

LoopState ==
    IF ~added THEN "none"
    ELSE IF ended THEN "ended"
    ELSE IF placed = {} THEN "written"
    ELSE IF NCandidates = 1 THEN "selected"
    ELSE "open"

Selected == IF LoopState # "selected" THEN "none"
            ELSE IF MetCounts THEN "met" ELSE "failed"

\* The stop of the selected state, calculated from the refused-land entry.
Stop == IF LoopState = "selected" /\ refused # NoRefusal THEN "land refused"
        ELSE "none"

Init ==
    /\ added = FALSE
    /\ h0 = "none"
    /\ addTip = "none"
    /\ openedOn = "none"
    /\ tip = "t0"
    /\ placed = {}
    /\ met = "none"
    /\ fails = [b \in Bases |-> 0]
    /\ landed = "none"
    /\ closed = FALSE
    /\ spec = [head |-> {}, first |-> "none"]
    /\ refused = NoRefusal
    /\ agreesOn = {"t0"}
    /\ files = "none"
    /\ pushed = FALSE
    /\ hypCommit = FALSE
    /\ gone = FALSE
    /\ named = FALSE
    /\ rowsOn = {}
    /\ landTip = "none"
    /\ landClean = FALSE
    /\ seen = "none"
    /\ drafted = FALSE

\* Work of another Goal reaches the default branch, and the clone fetches it.
\* No act of hyp takes this step, and it changes nothing of this Goal.
TipMoves0 ==
    /\ tip # "t2"
    /\ tip' = NextTip(tip)
    /\ \E ag \in BOOLEAN :
           agreesOn' = IF ag THEN agreesOn \cup {NextTip(tip)} ELSE agreesOn
    /\ UNCHANGED <<added, h0, addTip, openedOn, placed, met, fails, landed,
                       closed, spec, refused, files, pushed, hypCommit,
                       gone, named, rowsOn, landTip, landClean>>

\* The owner adds the Goal, with its examples or with none. With examples,
\* the add is the open, and H0 is the tip it reads.
LoopAdd0 ==
    \E S \in {{}, {"e1"}, {"e1", "bad"}} :
        /\ ~added
        /\ S = {} \/ Kind(S, tip)
        /\ added' = TRUE
        /\ addTip' = tip
        /\ h0' = IF S = {} THEN "none" ELSE tip
        /\ openedOn' = IF S = {} THEN "none" ELSE tip
        /\ placed' = S
        /\ files' = IF AddWritesGit THEN "git" ELSE files
        /\ UNCHANGED <<tip, met, fails, landed, closed, spec, refused, agreesOn,
                       pushed, hypCommit, gone, named, rowsOn, landTip,
                       landClean>>

\* The H0 the open records.
OpenH0 == IF H0AtAdd THEN addTip ELSE tip

\* The owner places the examples of a written Goal: the open. The guard
\* Kind reads each example on the H0 the open records.
LoopPlace0 ==
    \E S \in {{"e1"}, {"e1", "bad"}} :
        /\ LoopState = "written" /\ ~gone
        /\ Kind(S, OpenH0)
        /\ placed' = S
        /\ h0' = OpenH0
        /\ openedOn' = tip
        /\ files' = IF AddWritesGit THEN "git" ELSE files
        /\ UNCHANGED <<added, addTip, tip, met, fails, landed, closed, spec,
                       refused, agreesOn, pushed, hypCommit, gone, named, rowsOn,
                       landTip, landClean>>

\* The runner runs a Hypothesis on a commit on H0, or on one that holds
\* newer default code. The guard Budget refuses a fourth Hypothesis.
LoopRun0 ==
    \E ok \in BOOLEAN, b \in Bases :
        /\ LoopState = "open" /\ ~gone
        /\ NoBudget \/ Counted < 3
        /\ IF ok THEN met = "none" ELSE FailsRun < 3
        /\ met' = IF ok THEN b ELSE met
        /\ fails' = IF ok THEN fails ELSE [fails EXCEPT ![b] = @ + 1]
        /\ h0' = IF RunMovesH0 /\ b = "newer" THEN tip ELSE h0
        /\ rowsOn' = rowsOn \cup {h0'}
        /\ UNCHANGED <<added, addTip, openedOn, tip, placed, landed, closed, spec,
                       refused, agreesOn, files, pushed, hypCommit, gone, named,
                       landTip, landClean>>

\* What the land finds on the tip: each example's verdict, and a conflict.
TipAgrees == tip \in agreesOn
TipConflicts(c) == tip # h0 /\ c

\* The owner lands the selected row. It refuses a commit that holds newer
\* default code. It reads the tip: each example there, and the build merged
\* into it with merge-tree, written to no object store of the host. A wrong
\* verdict or a conflict writes the refused-land entry with both checks.
\* Otherwise the land writes goals/G/ into the worktree, whose HEAD must be
\* the landed commit.
LoopLand0 ==
    \E r \in {"met", "failed"}, c \in BOOLEAN, onLanded \in BOOLEAN :
        /\ LoopState \in {"open", "selected"} /\ ~gone
        /\ IF LandOffSelect THEN (r = "met" /\ met # "none") \/ (r = "failed" /\ FailsRun > 0)
           ELSE r = Selected
        /\ LandAcceptsNewer \/ r # "met" \/ met = "h0"
        /\ onLanded \/ LandWritesAnyHead
        /\ IF ~LandSkipsTip /\ (~TipAgrees \/ TipConflicts(c))
           THEN /\ refused' = [tip |-> tip,
                               verdict |-> IF LandStopsAtConflict /\ TipConflicts(c) THEN "none"
                                           ELSE IF TipAgrees THEN "agrees" ELSE "differs",
                               conflict |-> IF TipConflicts(c) THEN "yes" ELSE "no"]
                /\ UNCHANGED <<landed, files, hypCommit, landTip, landClean>>
           ELSE /\ landed' = r
                /\ files' = IF onLanded THEN "onLanded" ELSE "onOther"
                /\ hypCommit' = LandCommits
                /\ refused' = NoRefusal
                /\ landTip' = tip
                /\ landClean' = ~TipConflicts(c)
        /\ UNCHANGED <<added, h0, addTip, openedOn, tip, placed, met, fails, closed,
                       spec, agreesOn, pushed, gone, named, rowsOn>>

\* At the stop "land refused", the owner opens the Goal again on the tip the
\* entry names. The entry's verdicts are the new H0's: no new check runs.
\* The rows and the budget of the old H0 count for nothing.
LoopReopen0 ==
    /\ Stop = "land refused" /\ ~gone
    /\ ReopenOnWrongVerdict \/ refused.verdict = "agrees"
    /\ h0' = refused.tip
    /\ openedOn' = refused.tip
    /\ refused' = NoRefusal
    /\ met' = IF ReopenKeepsRows THEN met ELSE "none"
    /\ fails' = IF ReopenKeepsRows THEN fails ELSE [b \in Bases |-> 0]
    /\ rowsOn' = IF ReopenKeepsRows THEN rowsOn ELSE {}
    /\ UNCHANGED <<added, addTip, tip, placed, landed, closed, spec, agreesOn,
                       files, pushed, hypCommit, gone, named, landTip, landClean>>

\* The owner commits the land's files and pushes them; the land PR follows.
\* No act of hyp takes this step.
OwnerPushes0 ==
    /\ files = "onLanded" /\ ~pushed
    /\ pushed' = TRUE
    /\ UNCHANGED <<added, h0, addTip, openedOn, tip, placed, met, fails, landed,
                       closed, spec, refused, agreesOn, files, hypCommit, gone,
                       named, rowsOn, landTip, landClean>>

LoopClose0 ==
    /\ added /\ ~ended /\ ~gone
    /\ closed' = TRUE
    /\ UNCHANGED <<added, h0, addTip, openedOn, tip, placed, met, fails, landed,
                       spec, refused, agreesOn, files, pushed, hypCommit, gone,
                       named, rowsOn, landTip, landClean>>

\* Prune removes the trace of a clone gone from its path. It refuses an open
\* or a selected Goal. It removes a written Goal, or a land not yet pushed,
\* only when the owner names it.
LoopPrune0 ==
    \E nm \in BOOLEAN :
        /\ added /\ ~gone
        /\ PruneInWork \/ LoopState \in {"written", "ended"}
        /\ PruneUnnamed \/ nm \/ ~(LoopState = "written" \/ (landed # "none" /\ ~pushed))
        /\ gone' = TRUE
        /\ named' = nm
        /\ UNCHANGED <<added, h0, addTip, openedOn, tip, placed, met, fails, landed,
                       closed, spec, refused, agreesOn, files, pushed, hypCommit,
                       rowsOn, landTip, landClean>>

\* hyp spec: a read. It prints the head, then the states in the life of a
\* Goal, each with its belief, then the other entries.
LoopSpec0 ==
    /\ spec' = [head |-> IF HeadNamesStale THEN States \cup {"waiting"}
                         ELSE States,
                first |-> IF StatesAfterEvents THEN "events" ELSE "states"]
    /\ UNCHANGED <<added, h0, addTip, openedOn, tip, placed, met, fails, landed,
                       closed, refused, agreesOn, files, pushed, hypCommit, gone,
                       named, rowsOn, landTip, landClean>>

\* The reads below change only what they print, held in seen and drafted.
reads == <<seen, drafted>>
work == <<added, h0, addTip, openedOn, tip, placed, met, fails, landed, closed, spec, refused, agreesOn, files, pushed, hypCommit, gone, named, rowsOn, landTip, landClean>>

TipMoves == TipMoves0 /\ UNCHANGED reads

\* command: hyp add goal
LoopAdd == LoopAdd0 /\ UNCHANGED reads

\* command: hyp place
LoopPlace == LoopPlace0 /\ UNCHANGED reads

\* command: hyp run
LoopRun == LoopRun0 /\ UNCHANGED reads

\* command: hyp land
LoopLand == LoopLand0 /\ UNCHANGED reads

\* command: hyp open
LoopReopen == LoopReopen0 /\ UNCHANGED reads

OwnerPushes == OwnerPushes0 /\ UNCHANGED reads

\* command: hyp close
LoopClose == LoopClose0 /\ UNCHANGED reads

\* command: hyp prune
LoopPrune == LoopPrune0 /\ UNCHANGED reads

\* command: hyp spec
LoopSpec == LoopSpec0 /\ UNCHANGED reads

\* hyp status: a read. It prints the Goal's state, its stop and its runs.
\* command: hyp status
LoopStatus ==
    /\ added
    /\ seen' = IF Stop # "none" THEN Stop ELSE LoopState
    /\ UNCHANGED drafted /\ UNCHANGED work

\* hyp draft path: a read. It prints the folder of a draft.
\* command: hyp draft
LoopDraft ==
    /\ ~drafted
    /\ drafted' = TRUE
    /\ UNCHANGED seen /\ UNCHANGED work

Next ==
    \/ TipMoves \/ LoopAdd \/ LoopPlace \/ LoopRun \/ LoopLand \/ LoopReopen
    \/ OwnerPushes \/ LoopClose \/ LoopPrune \/ LoopSpec \/ LoopStatus
    \/ LoopDraft

Spec == Init /\ [][Next]_vars

\* The bound of the chart config only, loop-chart.cfg: one move of the tip,
\* at most one failing Hypothesis on H0 and none on newer code, and no read,
\* draft or prune. The check config sets no bound.
ChartBound == /\ tip # "t2" /\ seen = "none" /\ ~drafted /\ ~gone
              /\ spec.first = "none" /\ fails["newer"] = 0 /\ fails["h0"] <= 1
              /\ ~pushed

\* source: G-S0XD2F:line-9
OpenMeansAgreed == LoopState \in {"open", "selected"} =>
                       h0 \in agreesOn /\ \A e \in placed : Agrees(e)

\* source: G-S0XD2F:line-9
SelectedMetEverywhere == Selected \in {"none", "met"}

\* source: G-S0XD2F:line-9
BudgetThree == RunsRun <= 3 \/ LoopState \notin {"open", "selected"}

\* Evidence is about the one H0 the open read, the tip at that open: no run
\* and no new commit on the default branch moves it.
\* source: G-S0XD2F:line-2, G-S0XD2F:line-3
EvidenceOnOneH0 == h0 = openedOn /\ rowsOn \subseteq {h0}

\* A run on newer code spends a Hypothesis: no rule reads how commits stand.
\* source: G-S0XD2F:line-3
NewerRunCounts == Counted = RunsRun

\* source: G-S0XD2F:line-4
LandIsSnapshot == landed # "none" => landed = "met" /\ met = "h0"

\* source: G-S0XD2F:line-4
LandShowsPriorOnTip == landed # "none" => landTip \in agreesOn /\ landClean

\* The refused-land entry holds both checks, so the open again needs none.
\* source: G-S0XD2F:line-5
RefusalHoldsBoth == refused # NoRefusal => refused.verdict # "none"

\* source: G-S0XD2F:line-1, G-S0XD2F:line-6
NoGitBeforeLand == files \in {"none", "onLanded"}

\* source: G-S0XD2F:line-8
NoHypCommit == ~hypCommit

\* source: G-S0XD2F:line-7
PruneKeepsWork == gone => LoopState \in {"written", "ended"}

\* source: G-S0XD2F:line-7
PruneLosesOnlyNamed ==
    gone /\ (LoopState = "written" \/ (landed # "none" /\ ~pushed)) => named

\* source: G-S0XD2F:line-9
HeadNamesKnown == spec.head \subseteq States

\* source: G-S0XD2F:line-9
StatesFirst == spec.first \in {"none", "states"}

=============================================================================
