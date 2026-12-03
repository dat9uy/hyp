package kernel

import (
	"strings"
)

// command is one command of hyp. The acts run Checks in this order, and
// spec prints them from this value.
type command struct {
	Name   string
	Who    string // "owner", "any actor" or "a read"
	Checks []string
	Does   string
	Usage  string
	run    func(*K, []string) error
}

// commands lists every command in the order help and spec print them.
// It is filled in init, since the run functions read it.
var commands []*command

func init() {
	commands = []*command{
		{"add", "owner", []string{"Owner acts", "Known hyp", "name", "form", "Lines", "Kind"}, "keeps H0; writes add and result events",
			"hyp add NAME --base BUILD --words TEXT --line KIND:TEXT [--line KIND:TEXT]... --examples DIR [--after ID]... [--new-hyp]", cmdAdd},
		{"place", "owner", []string{"Owner acts", "Known hyp", "name", "Not ended", "form", "Lines", "Adds only", "Kind"}, "writes place and result events",
			"hyp place NAME --examples DIR [--after ID]... [--new-hyp]", cmdPlace},
		{"withdraw", "owner", []string{"Owner acts", "Known hyp", "name", "key", "Not ended", "Lines"}, "writes a withdraw event",
			"hyp withdraw NAME line-N/KEY --why TEXT [--after ID]... [--new-hyp]", cmdWithdraw},
		{"run", "any actor", []string{"Known hyp", "name", "Not ended", "Stable"}, "writes result events",
			"hyp run NAME BUILD", cmdRun},
		{"take", "any actor", []string{"Known hyp", "Stable"}, "copies from another store each result that an open Goal here holds; writes result events",
			"hyp take DIR", cmdTake},
		{"land", "owner", []string{"Owner acts", "Known hyp", "name", "Not ended", "Met"}, "runs nothing; keeps the build; writes a land event",
			"hyp land NAME BUILD [--after ID]... [--new-hyp]", cmdLand},
		{"close", "owner", []string{"Owner acts", "Known hyp", "name", "Not ended"}, "writes a close event",
			"hyp close NAME --why TEXT [--after ID]... [--new-hyp]", cmdClose},
		{"try", "a read", nil, "runs draft examples on a build; prints each verdict, and the output of each failed one; writes nothing",
			"hyp try DIR BUILD", cmdTry},
		{"status", "a read", nil, "checks name when given; prints when, then every Goal, or one Goal with its state, events and allowed acts",
			"hyp status [NAME] [--when ID]", cmdStatus},
		{"log", "a read", nil, "prints when, then each owner act in order, with its tail",
			"hyp log [--when ID]", cmdLog},
		{"show", "a read", nil, "prints when, then one event or one example by its id, and an owner act's tail",
			"hyp show ID [--when ID]", cmdShow},
		{"get", "a read", nil, "writes a kept build, a kept hyp or an example, named by its hash, into a new folder; prints nothing",
			"hyp get HASH ./DIR", cmdGet},
		{"clone", "a read", nil, "copies the store into a new folder, as a clone that takes runs only; prints nothing",
			"hyp clone ./DIR", cmdClone},
		{"spec", "a read", nil, "prints this machine; takes no argument and reads no store",
			"hyp spec", cmdSpec},
		{"help", "a read", nil, "prints one usage line for each command",
			"hyp help", cmdHelp},
		{"version", "a read", nil, "prints the judge hash",
			"hyp version", cmdVersion},
	}
}

func findCommand(name string) *command {
	for _, c := range commands {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// guard is one guard: its name, its function and what it blocks. The acts
// call guards only through this list.
type guard struct {
	Name   string
	Fn     func(*actx) error
	Blocks string
}

var guards []guard

func init() {
	guards = []guard{
		{"Owner acts", guardOwnerActs, "blocks an add, place, withdraw, land or close by a runner, or by anyone in a clone, in every state"},
		{"Known hyp", guardKnownHyp, "blocks an act by a hyp that no earlier owner act names, unless the act is the store's first or an owner act with --new-hyp"},
		{"Lines", guardLines, "blocks an add with no gap line, over 10 lines or a line with no example, an example of a line the Goal lacks, and a withdraw that empties a line"},
		{"Kind", guardKind, "blocks an add or a place where a new gap example is met on H0, or a new guard example fails on H0"},
		{"Adds only", guardAddsOnly, "blocks a place that changes an example the Goal holds, or that places a withdrawn example again"},
		{"Stable", guardStable, "blocks a run or a take that gives a second verdict for one example, build and judge"},
		{"Met", guardMet, "blocks a land on a build that has no verdict, or a failed verdict by any judge, on an example the Goal holds"},
		{"Not ended", guardNotEnded, "blocks a place, withdraw, run, land or close in landed or closed"},
	}
}

// checkFn gives the function of a check that a command names: a guard from
// the guard list, or one of the checks that name no guard.
func checkFn(name string) func(*actx) error {
	for _, g := range guards {
		if g.Name == name {
			return g.Fn
		}
	}
	switch name {
	case "name":
		return checkName
	case "form":
		return checkForm
	case "key":
		return checkKey
	}
	panic("no check " + name)
}

// needsVerdicts names the checks that read the verdicts the act gives.
var needsVerdicts = map[string]bool{"Kind": true, "Stable": true}

// The states of a Goal.
const (
	stAbsent  = "absent"
	stOpenNo  = "open no candidate"
	stOpenHas = "open has a candidate"
	stLanded  = "landed"
	stClosed  = "closed"
)

var events = [][2]string{
	{"add", "the Goal's name, words, lines, H0 and examples, its tail and its hyp hash"},
	{"place", "the examples a place adds, its tail and its hyp hash"},
	{"withdraw", "the example a withdraw takes out, why, its tail and its hyp hash"},
	{"result", "one verdict of one example on one build by one judge"},
	{"land", "the build a Goal landed on, its tail and its hyp hash"},
	{"close", "why the owner closed a Goal, its tail and its hyp hash"},
}

var states = [][2]string{
	{stAbsent, "the store holds no Goal of that name"},
	{stOpenNo, "no build is a candidate; status offers place, withdraw, run and close"},
	{stOpenHas, "one or more builds are candidates; status offers place, withdraw, run, a land for each, and close"},
	{stLanded, "the owner landed a candidate; status offers nothing"},
	{stClosed, "the owner closed the Goal; status offers nothing"},
}

// Move is one edge of the machine. From and To are states, or the words
// "any open state", "any state" and "the same state". The tests walk this
// table, and spec prints it.
type Move struct {
	Name string
	From string
	Act  string
	To   string
	When string
}

// Moves is the machine's table of edges.
var Moves = []Move{
	{"add", stAbsent, "add", stOpenNo, "the owner adds a Goal whose examples pass form, Lines and Kind"},
	{"place-new", "any open state", "place", stOpenNo, "the owner places new examples that pass form, Lines, Adds only and Kind"},
	{"place-nothing-new", "any open state", "place", "the same state", "the owner places only examples the Goal holds"},
	{"withdraw-meets", stOpenNo, "withdraw", stOpenHas, "the owner withdraws an example and a build is then a candidate"},
	{"withdraw-keeps", "any open state", "withdraw", "the same state", "the owner withdraws an example, and the Goal had a candidate or still has none"},
	{"run-meets", "any open state", "run", stOpenHas, "the run gives a new verdict and its build is then a candidate"},
	{"run-fails", "any open state", "run", "the same state", "the run gives a new verdict, its build is then no candidate, and it was not the only one"},
	{"run-blocks", stOpenHas, "run", stOpenNo, "the run gives a new failed verdict to the only candidate"},
	{"run-again", "any open state", "run", "the same state", "the run gives only verdicts the store holds"},
	{"take-meets", "any open state", "take", stOpenHas, "a result the take copies makes a build a candidate"},
	{"take-blocks", stOpenHas, "take", stOpenNo, "the results the take copies leave no candidate"},
	{"take-keeps", "any open state", "take", "the same state", "no build becomes a candidate, and the Goal had none or still has one"},
	{"land", stOpenHas, "land", stLanded, "the owner lands a candidate; the land runs nothing"},
	{"close", "any open state", "close", stClosed, "the owner closes"},
	{"read", "any state", "read", "the same state", "anyone runs try, status, log, show, get, clone, spec, help or version"},
}

var exits = [][2]string{
	{"0", "done"},
	{"1", "refused"},
	{"2", "bad arguments; HYP_STORE or HYP_ACTOR not set when needed; or a BUILD or an ID that names nothing, or an ID that names more than one"},
	{"3", "the environment failed: sh or git missing; a store file hyp cannot write, read or decode; or two adds of one name"},
}

var rules = [][2]string{
	{"print", "hyp prints only hashes, counts, its own words and the texts it was given, as given; never a clock value, a random value or a path it made"},
	{"store", "the folder HYP_STORE names holds events, lists, kept builds and kept hyps; no file changes; take and clone carry results between stores"},
	{"builds", "a build is a folder, a kept build or a commit, named by the hash of its files and their modes"},
	{"examples", "an example is met when every floor and every ceiling holds on its output; CHECK names the first that fails, with its text"},
	{"form", "an example has one words section, one run section, at least one floor and at most one point, and some output could meet it"},
	{"names", "an add needs a name no Goal has, open or ended; every other act, and status NAME, needs a Goal of that name"},
	{"candidates", "a candidate is a build other than H0 with a met verdict on every example the Goal holds, and no failed verdict on any"},
	{"actors", "HYP_ACTOR names the actor; the name owner is the owner, and any other name is a runner"},
	{"refused", "an act that no move allows, or that a guard blocks, is refused; it prints why and writes no event"},
	{"tails", "an owner act may name earlier events as its tail, with --after ID once for each; show and log print the tail"},
	{"ids", "an id is the hash of an event file, or an example hash; hyp prints 12 digits and takes any start that names one thing"},
	{"lines", "one event prints as one line in every read; an act prints the line of each event it wrote, and nothing else"},
	{"points", "an example may name an owner act as its point; its run then finds the store right after that act at the point's path"},
	{"when", "a read filters the events, computes the state, then filters the lines; --when ID keeps only the events of that act's list"},
	{"kept", "the store keeps H0 at each add, the landed build at each land, and the hyp of each owner act; get gives each one back"},
	{"ready", "each ready line names its store as HYP_STORE=S, as given; in a clone, status offers only the run"},
}

// The line forms. The printing functions fill these in.
const (
	fmtAdd      = "add ID: added NAME with H0 build=H hyp=H"
	fmtPlace    = "place ID: placed N in NAME hyp=H"
	fmtWithdraw = "withdraw ID: withdrew line-N/KEY from NAME hyp=H"
	fmtResult   = "result ID: met NAME line-N/KEY example=H build=H judge=H"
	fmtLand     = "land ID: landed NAME on build=H hyp=H"
	fmtClose    = "close ID: closed NAME hyp=H"
	fmtTail     = "tail: LINE"
	fmtExample  = "example ID: NAME line-N/KEY"
	fmtDraft    = "met draft line-N/KEY example=H build=H judge=H"
	fmtOutput   = "output: LINE"
	fmtReady    = "HYP_STORE=S HYP_ACTOR=ACTOR hyp ARGS"
)

var prints = [][2]string{
	{"add", fmtAdd},
	{"place", fmtPlace},
	{"withdraw", fmtWithdraw},
	{"result", fmtResult + "; when failed, failed in place of met, and : CHECK at the end"},
	{"land", fmtLand},
	{"close", fmtClose},
	{"tail", fmtTail + ", indented under an owner act in show and log, once for each event its tail names"},
	{"example", fmtExample + ", once for each key that holds the example, then the example's bytes"},
	{"draft", fmtDraft + "; when failed, failed in place of met, and : CHECK at the end"},
	{"output", fmtOutput + ", indented under a failed draft, once for each line of its output"},
	{"ready", fmtReady + ", indented under allowed:, once for each act that status offers"},
	{"when", "when: ID + N results, hyp=H; with --when, when: ID, hyp=H; on a store with no act, when: no acts, hyp=H"},
	{"past", "past ID: hyp=H: FILE is absent, or past ID: hyp=H: FILE does not decode"},
}

// Spec is the text hyp spec prints.
func Spec() string {
	var b strings.Builder
	line := func(kind, name, text string) { b.WriteString(kind + " " + name + ": " + text + "\n") }
	for _, c := range commands {
		text := c.Who
		if len(c.Checks) > 0 {
			text += "; checks " + strings.Join(c.Checks, ", ")
		}
		line("command", c.Name, text+"; "+c.Does)
	}
	for _, g := range guards {
		line("guard", g.Name, g.Blocks)
	}
	for _, e := range events {
		line("event", e[0], e[1])
	}
	for _, s := range states {
		line("state", s[0], s[1])
	}
	for _, m := range Moves {
		line("move", m.Name, m.From+" -> "+m.To+", when "+m.When)
	}
	for _, e := range exits {
		line("exit", e[0], e[1])
	}
	for _, r := range rules {
		line("rule", r[0], r[1])
	}
	for _, p := range prints {
		line("prints", p[0], p[1])
	}
	return b.String()
}
