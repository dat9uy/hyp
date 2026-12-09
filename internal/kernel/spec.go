package kernel

import (
	"fmt"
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
		{"add", "owner", []string{"Owner acts", "Clone", "Known hyp", "Form", "Builds", "Name", "Lines", "Kind"}, "keeps H0; writes add and result events",
			"hyp add --base BUILD --words TEXT --line KIND:TEXT [--line KIND:TEXT]... --examples DIR [--after ID]... [--new-hyp]", cmdAdd},
		{"place", "owner", []string{"Owner acts", "Clone", "Known hyp", "Form", "Name", "Not ended", "Goal lines", "Adds only", "Goal kind"}, "writes place and result events",
			"hyp place NAME --examples DIR [--after ID]... [--new-hyp]", cmdPlace},
		{"withdraw", "owner", []string{"Owner acts", "Clone", "Known hyp", "Name", "Key", "Not ended", "Goal lines"}, "writes a withdraw event",
			"hyp withdraw NAME line-N/KEY --why TEXT [--after ID]... [--new-hyp]", cmdWithdraw},
		{"run", "any actor", []string{"Builds", "Known hyp", "Ids", "Name", "Not ended", "Stable", "Point"}, "writes result events",
			"hyp run NAME BUILD", cmdRun},
		{"take", "any actor", []string{"Store", "Known hyp", "Stable"}, "copies from another store each result that an open Goal here holds; writes result events",
			"hyp take DIR", cmdTake},
		{"land", "owner", []string{"Builds", "Owner acts", "Clone", "Known hyp", "Name", "Not ended", "Met"}, "runs nothing; keeps the build; writes a land event",
			"hyp land NAME BUILD [--after ID]... [--new-hyp]", cmdLand},
		{"close", "owner", []string{"Owner acts", "Clone", "Known hyp", "Name", "Not ended"}, "writes a close event",
			"hyp close NAME --why TEXT [--after ID]... [--new-hyp]", cmdClose},
		{"try", "a read", nil, "runs draft examples on a build; prints one line for each check, and the output under each failed line; prints an unchecked line and the output under it for a draft with no check; writes nothing",
			"hyp try DIR BUILD", cmdTry},
		{"status", "a read", nil, "checks Name when given; prints when, then every Goal or one Goal with its state, examples and events, then the acts that status allows",
			"hyp status [NAME] [--when ID]", cmdStatus},
		{"log", "a read", nil, "prints when, then each owner act in order, with its tail",
			"hyp log [--when ID]", cmdLog},
		{"show", "a read", nil, "prints when, then one event or one example by its id, and an owner act's tail",
			"hyp show ID [--when ID]", cmdShow},
		{"get", "a read", nil, "writes a kept build, a kept hyp or an example, named by its hash, into a new folder; prints nothing",
			"hyp get HASH ./DIR", cmdGet},
		{"clone", "a read", nil, "copies the store into a new folder, as a clone that takes runs only; prints nothing",
			"hyp clone ./DIR", cmdClone},
		{"init", "a read", nil, "makes a new store in a new folder, and writes no event in it; prints nothing; reads no store",
			"hyp init ./DIR", cmdInit},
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

// guard is one guard: its name, the exit code of its blocks, and what it
// blocks. Spec prints these rows, and a refused call prints its blocks in
// their order.
type guard struct {
	Name   string
	Exit   int
	Blocks string
}

var guards = []guard{
	{"Arguments", 2, "blocks a call whose command, arguments or flags fit no usage line of help"},
	{"Store set", 2, "blocks a call that reads a store when HYP_STORE is not set, since hyp has no default store"},
	{"Actor set", 2, "blocks an act when HYP_ACTOR is not set"},
	{"Store", 2, "blocks a call whose HYP_STORE, or the DIR of a take, holds no store, which hyp init ./DIR makes"},
	{"Form", 2, "blocks a call whose examples folder is no folder, or holds a file other than line-N/KEY.txtar, an example that breaks rule form, or in an add or a place an example with no check"},
	{"Builds", 2, "blocks a call whose BUILD folder holds no file or a file that is not regular, whose BUILD names no folder or commit and has no kept form, or whose BUILD names a folder and a commit with other files"},
	{"New folder", 2, "blocks a get, clone or init whose ./DIR exists"},
	{"Owner acts", 2, "blocks an add, place, withdraw, land or close by a runner, in every state"},
	{"Lines", 2, "blocks an add with no gap line, over 10 lines, a line with no example, or an example of a line it lacks"},
	{"Kind", 2, "blocks an add where a check of a gap example is met on its base, or a check of a guard example fails on it"},
	{"Clone", 1, "blocks an add, place, withdraw, land or close in a clone, in every state"},
	{"Known hyp", 1, "blocks an act by a hyp that no earlier owner act names, unless the act is the store's first or an owner act with --new-hyp"},
	{"Ids", 1, "blocks a call whose ID, HASH, BUILD, --after ID, --when ID or point names nothing the store holds, or names more than one"},
	{"Name", 1, "blocks an add whose Goal name a Goal has, open or ended, and every other act, and status NAME, on a name no Goal has"},
	{"Key", 1, "blocks a withdraw of a key that the Goal does not hold"},
	{"Not ended", 1, "blocks a place, withdraw, run, land or close in landed or closed"},
	{"Goal lines", 1, "blocks a place of an example of a line the Goal lacks, and a withdraw that empties a line"},
	{"Goal kind", 1, "blocks a place where a check of a new gap example is met on the Goal's H0, or a check of a new guard example fails on it"},
	{"Adds only", 1, "blocks a place that changes an example the Goal holds, or that places a withdrawn example again"},
	{"Stable", 1, "blocks a run or a take that gives a second verdict for one check, build and judge"},
	{"Met", 1, "blocks a land on a build that has no verdict, or a failed verdict by any judge, on a check of an example the Goal holds"},
	{"Point", 1, "blocks a call whose example names a point that lacks a file in the store"},
	{"Nothing new", 1, "blocks a place, run or take that would write no event"},
	{"Move", 1, "blocks an act whose state after, from the fold, is not in the To list of its act and its From state"},
}

// The states of a Goal.
const (
	stAbsent  = "absent"
	stOpen    = "open"
	stOpenNo  = "open no candidate"
	stOpenHas = "open has a candidate"
	stLanded  = "landed"
	stClosed  = "closed"
)

var events = [][2]string{
	{"add", "the Goal's name, words, lines, H0 and examples, its tail and its hyp hash"},
	{"place", "the examples a place adds, its tail and its hyp hash"},
	{"withdraw", "the example a withdraw takes out, why, its tail and its hyp hash"},
	{"result", "one verdict of one check on one build by one judge; it names its do + look pair and its check by hash"},
	{"land", "the build a Goal landed on, its tail and its hyp hash"},
	{"close", "why the owner closed a Goal, its tail and its hyp hash"},
}

var states = [][2]string{
	{stAbsent, "the store holds no Goal of that name"},
	{stOpen, "an add names the Goal, and no land or close does; it holds the two states below, and status shows one of them"},
	{stOpenNo, "in open, no build is a candidate"},
	{stOpenHas, "in open, one or more builds are candidates"},
	{stLanded, "the owner landed a candidate"},
	{stClosed, "the owner closed the Goal"},
}

// Move is one edge of the machine: an act from a state to a state. A From
// state of open holds the two states below it. The acts check their state
// after against this table, status offers its acts from it, the tests walk
// it, and spec prints it.
type Move struct {
	Name string
	Act  string
	From string
	To   string
}

// Moves is the machine's table of edges.
var Moves = []Move{
	{"add", "add", stAbsent, stOpenNo},
	{"place-to-none", "place", stOpen, stOpenNo},
	{"place-to-has", "place", stOpenHas, stOpenHas},
	{"withdraw-to-has", "withdraw", stOpen, stOpenHas},
	{"withdraw-to-none", "withdraw", stOpenNo, stOpenNo},
	{"run-to-has", "run", stOpen, stOpenHas},
	{"run-to-none", "run", stOpen, stOpenNo},
	{"take-to-has", "take", stOpen, stOpenHas},
	{"take-to-none", "take", stOpen, stOpenNo},
	{"land", "land", stOpenHas, stLanded},
	{"close", "close", stOpen, stClosed},
}

// holdsState tells whether state from is s, or the parent state that
// holds s.
func holdsState(from, s string) bool {
	return from == s || (from == stOpen && (s == stOpenNo || s == stOpenHas))
}

// toList gives the To list of an act and its From state: the To state of
// each move row of that act from that state, or from the state that holds
// it, in the order of the state rows.
func toList(act, from string) []string {
	to := map[string]bool{}
	for _, m := range Moves {
		if m.Act == act && holdsState(m.From, from) {
			to[m.To] = true
		}
	}
	var out []string
	for _, s := range states {
		if to[s[0]] {
			out = append(out, s[0])
		}
	}
	return out
}

var exits = [][2]string{
	{"0", "done"},
	{"1", "refused, when each block of the call is by a guard row with exit 1, a block that some store would not give"},
	{"2", "refused, when a block of the call is by a guard row with exit 2, a block that every store gives"},
	{"3", "the environment failed: sh or git missing; a store file hyp cannot write, read or decode; or two adds of one name"},
}

var rules = [][2]string{
	{"print", "hyp prints only hashes, counts, its own words and the texts it was given, as given; never a clock value, a random value or a path it made"},
	{"calls", "a call names a command that help prints; it gives the arguments and flags of that command's usage line"},
	{"store", "the folder HYP_STORE names holds events, lists, kept builds and kept hyps; a command that reads the store needs HYP_STORE, and hyp has no default store; HYP_STORE, and the DIR of a take, name a store that hyp made, and hyp init ./DIR makes one; no file changes; take and clone carry results between stores"},
	{"builds", "a build is a folder, a kept build or a commit, named by the hash of its files and their modes; a folder build holds one file or more, and each is a regular file; a BUILD names one set of files: a folder and a commit of one name must hold the same files; only a BUILD of the form build=HASH names a kept build, in try, run and add --base, and no folder or commit is taken in that form"},
	{"examples", "each check gets its own verdict on the output; a see holds when its text is in the output as whole words, a never see when it is not, and a see only when the output is its text and one newline"},
	{"words", "a word is a run of letters, digits, _ and -"},
	{"output", "a do step that exits 0 adds nothing to the output; a do step that exits other than 0 adds its lines and exit N; the look adds its lines and exit N last"},
	{"form", "an examples folder holds only files line-N/KEY.txtar; an example has one words section, inputs, at most one point, at most one do, one look of one line, and its checks: see, never see and see only; some output could meet it; an add or a place refuses an example with no check"},
	{"hashes", "a pair hash names the inputs, the point, the do and the look; a check hash names the check's kind and text; the words stay out of both"},
	{"names", "an add takes no name; it names its Goal by the proquint of the first 4 bytes of the sha256 of its add event, with the name empty; that name must be one no Goal has, open or ended; the add line prints it; every other act, and status NAME, needs a Goal of that name"},
	{"goals", "a Goal has one gap line or more, and at most 10 lines; each line holds an example, and each example names a line of its Goal"},
	{"kinds", "each check of a gap example fails on H0; each check of a guard example is met on H0"},
	{"keys", "a withdraw names a key that its Goal holds"},
	{"adds", "a place only adds: it changes no example that its Goal holds, and places no withdrawn example again"},
	{"candidates", "a candidate is a build other than H0 with a met verdict on every check of every example the Goal holds, and no failed verdict on any; a land takes a candidate"},
	{"stable", "a check gets one verdict on one build by one judge"},
	{"ends", "a landed or closed Goal is ended; an ended Goal takes no place, withdraw, run, land or close"},
	{"actors", "HYP_ACTOR names the actor; the name owner is the owner, and any other name is a runner; only the owner adds, places, withdraws, lands and closes"},
	{"clones", "a clone takes runs only"},
	{"moves", "the move rows of an act from a state, or from the state that holds it, name each state the act can lead to; the state after is in the To list of its act and its From state"},
	{"writes", "an act writes one event or more; a call whose act would write none is refused"},
	{"hyps", "each act is by a hyp that an earlier owner act names; the first act of a store, and an owner act with --new-hyp, may name a new hyp"},
	{"folders", "get, clone and init each write a new folder, and never into a folder that exists"},
	{"refused", "a call that a guard blocks is refused; it prints a row for each block, and after each the row of the rule it breaks; a block of exit 2 starts hyp:, and a block of exit 1 starts refused:; a refused act writes no event"},
	{"tails", "an owner act may name earlier events as its tail, with --after ID once for each; show and log print the tail"},
	{"ids", "an id is the hash of an event file, or an example hash; hyp prints 12 digits and takes any start that names one thing"},
	{"lines", "one event prints as one line in every read; an act prints the line of each event it wrote, and nothing else"},
	{"points", "an example may name an owner act as its point; its run then finds the store right after that act at the point's path"},
	{"when", "a read filters the events, computes the state, then filters the lines; --when ID keeps only the events of that act's list"},
	{"kept", "the store keeps H0 at each add, the landed build at each land, and the hyp of each owner act; get gives each one back"},
	{"ready", "each ready line names its store as HYP_STORE=S, as given; in a clone, status offers only the acts of a runner"},
	{"skip", "hyp skips each owner act that it cannot read, with every act of that act's Goal; a read prints one past line for each act it skips, even when it is refused, and a skip alone exits 0; a skipped act is gone for every read and act"},
}

// The line forms. The printing functions fill these in.
const (
	fmtAdd       = "add ID: added NAME with H0 build=H hyp=H"
	fmtPlace     = "place ID: placed N in NAME hyp=H"
	fmtWithdraw  = "withdraw ID: withdrew line-N/KEY from NAME hyp=H"
	fmtResult    = "result ID: met NAME line-N/KEY pair=H check=H build=H judge=H: CHECK"
	fmtLand      = "land ID: landed NAME on build=H hyp=H"
	fmtClose     = "close ID: closed NAME hyp=H"
	fmtTail      = "tail: LINE"
	fmtExample   = "example ID: NAME line-N/KEY"
	fmtDraft     = "met draft line-N/KEY pair=H check=H build=H judge=H: CHECK"
	fmtUnchecked = "unchecked draft line-N/KEY pair=H build=H judge=H"
	fmtOutput    = "output: LINE"
	fmtReady     = "HYP_STORE=S HYP_ACTOR=ACTOR hyp ARGS # -> STATES"
)

var prints = [][2]string{
	{"add", fmtAdd},
	{"place", fmtPlace},
	{"withdraw", fmtWithdraw},
	{"result", fmtResult + "; when failed, failed in place of met"},
	{"land", fmtLand},
	{"close", fmtClose},
	{"tail", fmtTail + ", indented under an owner act in show and log, once for each event its tail names"},
	{"example", fmtExample + ", indented under examples: in status, once for each key the Goal holds; in show, once for each key that holds the example, then the example's bytes"},
	{"draft", fmtDraft + ", once for each check; when failed, failed in place of met"},
	{"unchecked", fmtUnchecked + ", for a draft with no check"},
	{"output", fmtOutput + ", indented under a failed or unchecked draft, once for each line of its output"},
	{"ready", fmtReady + ", indented under allowed:, once for each act that status offers, with each state its act can lead to from the state; a land row names its build=H before the arrow"},
	{"when", "when: ID + N results, hyp=H; with --when, when: ID, hyp=H; on a store with no act, when: no acts, hyp=H"},
	{"past", "past ID: hyp=H: FILE is absent, or past ID: hyp=H: FILE does not decode, after the other lines of a read, each on a line of its own"},
}

// Spec is the text hyp spec prints. Each row holds one clause: a text of
// clauses split by "; " gives one row for each, named NAME/N.
func Spec() string {
	var b strings.Builder
	line := func(kind, name, text string) {
		parts := strings.Split(text, "; ")
		if len(parts) == 1 {
			b.WriteString(kind + " " + name + ": " + text + "\n")
			return
		}
		for i, p := range parts {
			b.WriteString(fmt.Sprintf("%s %s/%d: %s\n", kind, name, i+1, p))
		}
	}
	for _, c := range commands {
		text := c.Who
		if len(c.Checks) > 0 {
			text += "; checks " + strings.Join(c.Checks, ", ")
		}
		line("command", c.Name, text+"; "+c.Does)
	}
	for _, g := range guards {
		line("guard", g.Name, fmt.Sprintf("%s, with exit %d", g.Blocks, g.Exit))
	}
	for _, e := range events {
		line("event", e[0], e[1])
	}
	for _, s := range states {
		line("state", s[0], s[1])
	}
	for _, m := range Moves {
		line("move", m.Name, m.Act+" from "+m.From+" to "+m.To)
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
