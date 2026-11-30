-------------------------------- MODULE own ---------------------------------
\* Own path at one run and one land of a Goal G, with the store off git. No
\* Goal in work has a folder in git: a goals/X/ folder is the record of a
\* landed Goal X, and only the land writes one. Own path compares the trees of
\* the commit and of H0 by hash, and reads no history and no writer.
\* The run's commit holds "g", the runner's change, and may hold more: "we"
\* is a change to a file of an example folder H0 holds; "ws" is a change to
\* any other file under goals/X/ that H0 holds, such as a spec; "f" is a new
\* file under goals/, outside goals/model/, that the runner wrote; "N" is
\* newer default code the runner merged; "L" is newer default code that
\* brings another Goal's land, a goals/Y/ folder H0 lacks. A run cannot tell
\* "f" from "L" without the history, so the run lets both pass, and the
\* land, which refuses newer default code, refuses "f".

EXTENDS Naturals, FiniteSets

\* NoForeignCheck: the run lets a change to a file H0 holds under goals/ pass.
\* FolderCheckAtRun: the run refuses a new folder under goals/ of no Goal in
\* the store, as before, so a run on newer default code that brings another
\* clone's land is refused at the run.
\* NoFolderCheck: the land lets a new file under goals/ of no Goal pass.
CONSTANTS NoForeignCheck, FolderCheckAtRun, NoFolderCheck

VARIABLES run, result, landResult

vars == <<run, result, landResult>>

Parts == {"we", "ws", "f", "N", "L"}

Commits == {c \in SUBSET (Parts \cup {"g"}) : "g" \in c}

Foreign(c) == "we" \in c \/ "ws" \in c
Newer(c) == "N" \in c \/ "L" \in c
NewFolder(c) == "f" \in c \/ "L" \in c

Init == run = {} /\ result = "none" /\ landResult = "none"

\* command: hyp run
Run(c) ==
    /\ result = "none"
    /\ run' = c
    /\ result' = IF Foreign(c) /\ ~NoForeignCheck THEN "other goal"
                 ELSE IF FolderCheckAtRun /\ NewFolder(c) THEN "no goal"
                 ELSE "recorded"
    /\ UNCHANGED landResult

\* The land of the run's commit. It refuses newer default code, and then
\* reads a new folder under goals/ as the runner's write.
\* command: hyp land
Land ==
    /\ result = "recorded" /\ landResult = "none"
    /\ landResult' = IF Newer(run) THEN "newer"
                     ELSE IF "f" \in run /\ ~NoFolderCheck THEN "no goal"
                     ELSE "landed"
    /\ UNCHANGED <<run, result>>

Next == (\E c \in Commits : Run(c)) \/ Land

Spec == Init /\ [][Next]_vars

\* source: G-S0XD2F:line-3
ForeignWriteRefused ==
    result = "recorded" => ("we" \notin run /\ "ws" \notin run)

\* A run on newer default code is recorded and spends a Hypothesis, also
\* when it brings another Goal's land: no run reads the history.
\* source: G-S0XD2F:line-3
NewerRunRecorded ==
    (run # {} /\ ~Foreign(run)) => result = "recorded"

\* source: hyp spec, guard Own path
NoGoalFolderRefused ==
    landResult = "landed" => "f" \notin run

=============================================================================
