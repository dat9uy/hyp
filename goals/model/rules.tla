-------------------------------- MODULE rules -------------------------------
\* The rules of one Goal, held in the clone's store. The grill drafts the
\* Goal's model in the draft's specs/ folder, beside the examples. The add,
\* or the owner's place, reads the draft one time and keeps the model in the
\* store with the example set, with the Goal's id in each source tag. hyp
\* status G prints each rule with the words of the Goal line it names. The
\* guard Spec reads the model in the store, not goals/G/specs/ in the
\* commit. The land writes the model from the store into the record,
\* goals/G/specs/. The loop part, loop.tla, fixes H0 and the states of
\* belief; this part reads the Goal's state as one value.
\*
\* keeps: the repository keeps a loop part, goals/model/loop.cfg. A draft
\* holds "none" (no specs/ folder), "loop" (every rule of H0's loop part and
\* the Goal's own change), "loopKept" (as "loop", and a variant config for
\* the kept rule the build adds), or "noLoop" (a model with a loop rule
\* missing). A place whose draft holds no specs/ folder keeps the model the
\* store holds.

EXTENDS Naturals

\* AddDropsModel: the add and the place keep the examples and not specs/.
\* PlaceKeepsOld: the place keeps the examples, and the store keeps the
\* add's model.
\* PlaceDropsModel: a place whose draft holds no specs/ folder removes the
\* model from the store.
\* PlaceholderKept: the store keeps the source tags as G-XXXXXX.
\* RulesOnlyWhenSelected: hyp status G prints the rules only while the Goal
\* is selected, as it lists the kept change today.
\* SpecReadsCommit: the guard Spec reads goals/G/specs/ in the commit.
\* SpecSkipsKept: the guard Spec reads the store, and no longer checks the
\* kept rules the build adds.
\* LandWritesNoModel: the land writes the examples and the events, and no
\* specs/.
\* NoLoopCheck: the add and the place take a model with a loop rule missing.
\* NoModelTaken: in a repository that keeps a loop part, the add takes a
\* draft with no specs/ folder, and the Goal is selected with no model.
\* WholeKeptCheck: the add and the place refuse a model that does not check
\* every rule of the whole kept model, so a loop copy plus change is refused.
\* NoModelNeedsSpec: in a repository with no kept model, a Goal with no
\* model is selected only on a commit that holds goals/G/specs/.
\* KeptListDropped: hyp status G of a selected Goal no longer lists the kept
\* steps and rules its commit adds.
CONSTANTS AddDropsModel, PlaceKeepsOld, PlaceDropsModel, PlaceholderKept,
          RulesOnlyWhenSelected, SpecReadsCommit, SpecSkipsKept,
          LandWritesNoModel, NoLoopCheck, NoModelTaken, WholeKeptCheck,
          NoModelNeedsSpec, KeptListDropped

VARIABLES keeps, stage, carried, store, tag, refusedDraft, commitSpec, kept,
          held, record, seen, drafted

vars == <<keeps, stage, carried, store, tag, refusedDraft, commitSpec, kept, held, record, seen, drafted>>

Drafts == {"none", "loop", "loopKept", "noLoop"}

NoSeen == [rules |-> "none", keptList |-> FALSE]

HasModel(m) == m # "none"
NamesKept(m) == m = "loopKept"

\* The add or the place refuses draft d, the store holding model m. A
\* repository with no kept model takes any draft.
RefusesIn(kp, d, m) ==
    kp /\ \/ (d = "noLoop" /\ ~NoLoopCheck)
             \/ (d = "none" /\ ~HasModel(m) /\ ~NoModelTaken)
             \/ (WholeKeptCheck /\ d \in {"loop", "loopKept"})

Refuses(d, m) == RefusesIn(keeps, d, m)

\* The model the store keeps after the place of draft d over model m.
AfterPlace(d, m) ==
    IF AddDropsModel THEN "none"
    ELSE IF d = "none" THEN (IF PlaceDropsModel THEN "none" ELSE m)
    ELSE IF PlaceKeepsOld /\ HasModel(m) THEN m
    ELSE d

\* The model a correct place keeps: the draft's, or the store's when the
\* draft holds no specs/ folder.
WantPlace(d, m) == IF d = "none" THEN m ELSE d

TagOf(m) == IF ~HasModel(m) THEN "none"
            ELSE IF PlaceholderKept THEN "placeholder" ELSE "id"

\* The guard Spec on a commit met on every line. cs: the commit holds
\* goals/G/specs/. k: the commit adds a rule to the kept model.
SpecHolds(cs, k) ==
    IF SpecReadsCommit THEN cs /\ (~k \/ NamesKept(store))
    ELSE IF HasModel(store) THEN SpecSkipsKept \/ ~k \/ NamesKept(store)
    ELSE IF keeps THEN NoModelTaken /\ ~k
    ELSE ~k /\ (~NoModelNeedsSpec \/ cs)

Init ==
    /\ keeps = FALSE
    /\ drafted = FALSE
    /\ stage = "none"
    /\ carried = "none"
    /\ store = "none"
    /\ tag = "none"
    /\ refusedDraft = "-"
    /\ commitSpec = FALSE
    /\ kept = FALSE
    /\ held = FALSE
    /\ record = "none"
    /\ seen = NoSeen

\* The owner adds the Goal: with --draft it is open at once and the add
\* carries the draft's specs/ folder; with no draft it is written. kp is
\* whether the repository the add runs in keeps a loop part; the add is the
\* first act of hyp, so the model chooses it here and has one start case.
\* command: hyp add goal
Add ==
    \E withDraft \in BOOLEAN, d \in Drafts, kp \in BOOLEAN :
        /\ stage = "none" /\ refusedDraft = "-"
        /\ keeps' = kp
        /\ IF ~withDraft
           THEN /\ d = "none"
                /\ stage' = "written"
                /\ UNCHANGED <<carried, store, tag, refusedDraft>>
           ELSE IF RefusesIn(kp, d, "none")
           THEN /\ refusedDraft' = d
                /\ UNCHANGED <<stage, carried, store, tag>>
           ELSE /\ stage' = "open"
                /\ carried' = d
                /\ store' = IF AddDropsModel THEN "none" ELSE d
                /\ tag' = TagOf(store')
                /\ UNCHANGED refusedDraft
        /\ seen' = NoSeen
        /\ UNCHANGED <<commitSpec, kept, held, record, drafted>>

\* The owner places the whole set from a draft: the place that opens a
\* written Goal, or a place on an open Goal, such as after a held-back run.
\* command: hyp place
Place ==
    \E d \in Drafts :
        /\ stage \in {"written", "open"} /\ refusedDraft = "-"
        /\ IF Refuses(d, store)
           THEN /\ refusedDraft' = d
                /\ UNCHANGED <<stage, carried, store, tag, held>>
           ELSE /\ stage' = "open"
                /\ carried' = WantPlace(d, store)
                /\ store' = AfterPlace(d, store)
                /\ tag' = TagOf(store')
                /\ held' = FALSE
                /\ UNCHANGED refusedDraft
        /\ seen' = NoSeen
        /\ UNCHANGED <<keeps, commitSpec, kept, record, drafted>>

\* The runner runs a commit met on every line. The Goal is selected when the
\* guard Spec holds; otherwise hyp status lists the commit as held back.
\* command: hyp run
Run ==
    \E cs \in BOOLEAN, k \in BOOLEAN :
        /\ stage = "open" /\ ~held
        /\ commitSpec' = cs
        /\ kept' = k
        /\ IF SpecHolds(cs, k)
           THEN stage' = "selected" /\ UNCHANGED held
           ELSE held' = TRUE /\ UNCHANGED stage
        /\ seen' = NoSeen
        /\ UNCHANGED <<keeps, carried, store, tag, refusedDraft, record, drafted>>

\* The owner lands the selected commit and writes the record.
\* command: hyp land
Land ==
    /\ stage = "selected"
    /\ stage' = "ended"
    /\ record' = IF LandWritesNoModel \/ ~HasModel(store) THEN "none" ELSE store
    /\ seen' = NoSeen
    /\ UNCHANGED <<keeps, carried, store, tag, refusedDraft, commitSpec, kept, held, drafted>>

\* What hyp status G prints of the Goal's rules in its state.
RulesPrint(st, m) ==
    IF st = "written" THEN "no model yet"
    ELSE IF ~HasModel(m) THEN "no model"
    ELSE IF RulesOnlyWhenSelected /\ st # "selected" THEN "nothing"
    ELSE "rules"

\* hyp status G: a read. It prints the Goal's rules with their lines, and of
\* a selected Goal the kept change of its commit.
\* command: hyp status
Status ==
    /\ stage # "none"
    /\ seen' = [rules |-> RulesPrint(stage, store),
                keptList |-> stage = "selected" /\ kept /\ ~KeptListDropped]
    /\ UNCHANGED <<keeps, stage, carried, store, tag, refusedDraft, commitSpec, kept, held, record, drafted>>

\* hyp draft path: a read. It prints the folder of a draft.
\* command: hyp draft
Draft ==
    /\ drafted' = ~drafted
    /\ UNCHANGED <<keeps, stage, carried, store, tag, refusedDraft, commitSpec, kept, held, record, seen>>

Next == Add \/ Place \/ Run \/ Land \/ Status \/ Draft

Spec == Init /\ [][Next]_vars

\* The store keeps the model of the last draft the add or the place read,
\* or keeps its model when that draft holds no specs/ folder.
\* source: G-GK1TE2:line-1
StoreKeepsDraft == store = carried

\* source: G-GK1TE2:line-1
TagNamesGoal == HasModel(store) => tag = "id"

\* source: G-GK1TE2:line-2
StatusPrintsRules ==
    seen.rules # "none" =>
        seen.rules = IF stage = "written" THEN "no model yet"
                     ELSE IF HasModel(store) THEN "rules" ELSE "no model"

\* The select reads the model in the store: a commit is selected when the
\* store model names each kept rule the build adds, whether or not the
\* commit holds goals/G/specs/.
\* source: G-GK1TE2:line-3, G-GK1TE2:line-4
SpecReadsStore ==
    stage = "selected" => ~kept \/ NamesKept(store)

\* source: G-GK1TE2:line-4, G-GK1TE2:line-10
HeldOnlyForKept ==
    held => \/ (kept /\ ~NamesKept(store))
            \/ (keeps /\ ~HasModel(store))

\* source: G-GK1TE2:line-5
RecordHoldsModel == stage = "ended" /\ HasModel(store) => record = store

\* source: G-GK1TE2:line-9
LoopInModel == keeps /\ stage \in {"open", "selected", "ended"} =>
                   store \in {"loop", "loopKept"}

\* A loop copy plus the Goal's change is never refused for the other parts
\* of the kept model.
\* source: G-GK1TE2:line-9
LoopCopyTaken == refusedDraft \notin {"loop", "loopKept"}

\* source: G-GK1TE2:line-8
KeptChangeListed ==
    seen.rules # "none" /\ stage = "selected" /\ kept => seen.keptList

=============================================================================
