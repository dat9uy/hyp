---- MODULE walk ----
\* G-M8Y94H: the statechart tool predicts each example's verdict at any
\* state count, and a walk takes a step for a command that runs the commit's
\* own build. A reader is the statechart tool, hyp status G or hyp finding
\* list; each reads an example's command against a kept step tagged
\* "command: hyp spec", and the tool also reads a model of few (at most 500),
\* many or huge (100,000 or more) states.
EXTENDS Naturals

CONSTANTS
    NoWalkAboveBudget,  \* the tool walks no model above the chart budget (H0)
    ChartAboveBudget,   \* the tool draws the whole chart above the budget too
    NoChart,            \* the tool walks every model and draws no chart at all
    PrefixOnly,         \* a command takes a step only by the tag's words (H0)
    StatusOnly,         \* hyp status and finding list read the own build; the tool does not
    AnyWords,           \* a command takes a step when the tag's words are anywhere in it
    WalkBounded,        \* the tool walks a model above the budget only below 100,000 states
    RelativeOnly        \* go run names its program only by a relative path, not by go.mod

VARIABLES states, cmd, ran, chart, walked, step, finding
vars == <<states, cmd, ran, chart, walked, step, finding>>

\* The commands an example's run section can run.
Cmds == {"hyp spec", "go run ./cmd/hyp spec", "go run . spec", "bin/hyp spec", "echo hyp spec", "tool inc"}
\* The commands that run the commit's own build of hyp, for hyp spec, in a
\* repository whose go.mod names the module example.com/hyp.
OwnBuild == {"go run ./cmd/hyp spec", "go run . spec", "bin/hyp spec"}
\* The commands that start with a tag's words.
Prefix == {"hyp spec", "tool inc"}

\* Whether reader who gives command c its step.
Takes(c, who) ==
    \/ c \in Prefix
    \/ c \in OwnBuild /\ ~PrefixOnly /\ ~(StatusOnly /\ who = "tool")
       /\ ~(RelativeOnly /\ c = "go run . spec")
    \/ AnyWords /\ c = "echo hyp spec"

TypeOK ==
    /\ states \in {"few", "many", "huge"}
    /\ cmd \in Cmds
    /\ ran \in {"none", "tool", "status", "finding"}
    /\ chart \in BOOLEAN
    /\ walked \in BOOLEAN
    /\ step \in BOOLEAN
    /\ finding \in BOOLEAN

Init ==
    /\ states = "few"
    /\ cmd = "hyp spec"
    /\ ran = "none"
    /\ chart = FALSE
    /\ walked = FALSE
    /\ step = FALSE
    /\ finding = FALSE

\* The owner adds a test Goal whose example runs the command c.
\* command: hyp add goal
AddGoal ==
    /\ ran = "none"
    /\ \E c \in Cmds \ {"tool inc"}: cmd' = c
    /\ UNCHANGED <<states, ran, chart, walked, step, finding>>

\* A finding names that example.
\* command: hyp finding add
FindingAdd ==
    /\ ran = "none"
    /\ ~finding
    /\ finding' = TRUE
    /\ UNCHANGED <<states, cmd, ran, chart, walked, step>>

\* The statechart tool checks a model of few (at most 500), many or huge states,
\* whose test Goal's example runs c, and writes report.md and goal.md.
\* command: statechart
ToolRun ==
    /\ ran = "none"
    /\ \E n \in {"few", "many", "huge"}, c \in {"go run ./cmd/hyp spec", "tool inc"}:
        /\ states' = n
        /\ cmd' = c
        /\ chart' = (~NoChart /\ (n = "few" \/ ChartAboveBudget))
        /\ walked' = (n = "few" \/ (~NoWalkAboveBudget /\ ~(WalkBounded /\ n = "huge")))
        /\ step' = Takes(c, "tool")
    /\ ran' = "tool"
    /\ UNCHANGED finding

\* hyp status G prints the walk of the example.
\* command: hyp status
StatusWalk ==
    /\ ran = "none"
    /\ ran' = "status"
    /\ step' = Takes(cmd, "status")
    /\ UNCHANGED <<states, cmd, chart, walked, finding>>

\* hyp finding list prints the walk of the example the finding names.
\* command: hyp finding list
FindingListWalk ==
    /\ ran = "none"
    /\ finding
    /\ ran' = "finding"
    /\ step' = Takes(cmd, "status")
    /\ UNCHANGED <<states, cmd, chart, walked, finding>>

Next == AddGoal \/ FindingAdd \/ ToolRun \/ StatusWalk \/ FindingListWalk

Spec == Init /\ [][Next]_vars

\* source: G-M8Y94H:line-1
WalksAtAnyCount == ran = "tool" => walked

\* source: G-M8Y94H:line-1
NoChartAboveBudget == ran = "tool" /\ states /= "few" => ~chart

\* source: G-M8Y94H:line-2
OwnBuildTakesStep == ran /= "none" /\ cmd \in OwnBuild => step

\* source: G-M8Y94H:line-3
ChartBelowBudget == ran = "tool" /\ states = "few" => chart /\ walked

\* source: G-M8Y94H:line-4
PrefixKeepsStep ==
    ran /= "none" => /\ (cmd \in Prefix => step)
                     /\ (cmd = "echo hyp spec" => ~step)
====
