package kernel

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/dat9uy/hyp/internal/model"
)

// command is one command of hyp. The acts run Checks in this order, and
// spec prints them from this value.
type command struct {
	Name   string
	Who    string // "owner", "any actor" or "a read", which any actor takes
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
		{"add", "owner", []string{"Owner calls", "Clone", "Form", "Builds", "Name", "Lines", "Line type"}, "keeps H0; writes add and run events",
			"hyp add --base BUILD --words TEXT [--build CALL] --line TYPE:TEXT [--line TYPE:TEXT]... --examples DIR [--after ID]...", cmdAdd},
		{"place", "owner", []string{"Owner calls", "Clone", "Form", "Name", "Not ended", "Goal lines", "Adds only", "Goal line type"}, "writes place and run events",
			"hyp place NAME --examples DIR [--after ID]...", cmdPlace},
		{"withdraw", "owner", []string{"Owner calls", "Clone", "Name", "Key", "Not ended", "Goal lines"}, "writes a withdraw event",
			"hyp withdraw NAME line-N/KEY --why TEXT [--after ID]...", cmdWithdraw},
		{"run", "any actor", []string{"Builds", "Ids", "Name", "Not ended", "Stable", "Point"}, "writes run events",
			"hyp run NAME BUILD", cmdRun},
		{"carry", "any actor", []string{"Store", "Stable"}, "copies from another store each run that an open Goal here holds; writes run events",
			"hyp carry DIR", cmdCarry},
		{"land", "owner", []string{"Builds", "Owner calls", "Clone", "Name", "Not ended", "Met"}, "tries nothing; keeps the build; writes a land event",
			"hyp land NAME BUILD [--after ID]...", cmdLand},
		{"close", "owner", []string{"Owner calls", "Clone", "Name", "Not ended"}, "writes a close event",
			"hyp close NAME --why TEXT [--after ID]...", cmdClose},
		{"switch", "a read", []string{"Builds", "New folder", "Switch"}, "copies BUILD into a new folder with one source change: the one place of --old in --file becomes --new; replies with the switched build and BUILD; with --list FILE, makes each switched build of the list file FILE in the new folder of its dir, one folder for each entry, and replies with each; keeps no event: a later switch of the same BUILD and flags writes the same folder again",
			"hyp switch BUILD ./DIR --file PATH --old TEXT --new TEXT | hyp switch --list FILE", cmdSwitch},
		{"probe", "a read", []string{"Form", "New folder"}, "writes a draft of the list form with no check into a new folder, one row of its calls for each --call, an input of the bytes of FILE at PATH for each --input PATH=FILE, line-1/probe unless --key names another key, with the words probe unless --words gives others; replies with its key and pair; keeps no event: a later probe of the same flags writes the same folder again",
			"hyp probe ./DIR --call TEXT [--call TEXT]... [--input PATH=FILE]... [--words TEXT] [--key line-N/KEY]", cmdProbe},
		{"try", "a read", nil, "tries draft examples on each BUILD, in order, with --build as the build call of each draft; replies with one row for each check, and the output under each failed row; replies with an unchecked row and the output under it for a draft with no check; writes nothing; keeps no event: a later try of the same DIR and BUILD replies again, apart from an output that differs between calls",
			"hyp try DIR BUILD [BUILD]... [--build CALL]", cmdTry},
		{"cut", "a read", []string{"Form", "Builds", "New folder"}, "tries each draft of DIR on BUILD and on H0, as try does with --build, and writes into a new folder each draft that gets a check, with its checks taken out and the checks of the cut in their place; replies with one row for each check it cuts, or a none row for a draft that gets no check; keeps no event: a later cut of the same DIR and builds writes the same folder again, apart from an output that differs between calls",
			"hyp cut DIR BUILD H0 ./DIR [--build CALL]", cmdCut},
		{"scratch", "a read", []string{"Form", "Builds", "Lines", "Line type"}, "adds the Goal by the owner in a new store in a temporary folder, tries each BUILD there, and removes that store; replies with the Goal's name, then a land row for each BUILD that a land would take, and a failed row for each key that another BUILD does not meet; keeps no event: a later scratch of the same flags and builds replies again, apart from an output that differs between calls",
			"hyp scratch --base BUILD --words TEXT [--build CALL] --line TYPE:TEXT [--line TYPE:TEXT]... --examples DIR BUILD [BUILD]...", cmdScratch},
		{"rehearse", "a read", []string{"Form", "Builds", "New folder", "Lines", "Line type"}, "tries each draft of --examples on --base, on BUILD and on each SWITCHED, as try does with --build; cuts the checks into a new folder, as cut does; gives --base, BUILD and each SWITCHED its part from the line types and the states of the checks; adds the Goal in a scratch store, as scratch does with --build, before it writes the new folder, so that the scratch tries each BUILD as given; with HYP_STORE, tries the calls of each example of each landed Goal, with no check, on BUILD and on --base, as variants does with the last land, and marks each row that differs and that no line names, by rule rehearse/5; replies with those rows, then each check, each part, the rows of the scratch, each stop and the add command; with --page, replies after them with the checks page and the picks page; keeps no event: a later rehearse of the same flags and builds writes the same folder again, apart from an output that differs between calls",
			"hyp rehearse ./DIR --base BUILD --words TEXT [--build CALL] [--program PATH] --line TYPE:TEXT [--line TYPE:TEXT]... --examples DIR BUILD [SWITCHED]... [--page]", cmdRehearse},
		{"status", "a read", nil, "guards: Name, when given; replies with when, then every Goal or one Goal with its state, H0, last land, examples, events and the states of the checks that its hyp computes, then the acts that status allows; keeps no event: a later status of the same store, NAME and --when ID replies again",
			"hyp status [NAME] [--when ID]", cmdStatus},
		{"log", "a read", nil, "replies with when, then each owner call in order, with its tail; keeps no event: a later log of the same store and --when ID replies again",
			"hyp log [--when ID]", cmdLog},
		{"show", "a read", nil, "replies with when, then one event or one example by its id, and an owner call's tail, the steps of a run, or the states of the checks that its hyp computes on a withdrawn example; keeps no event: a later show of the same store, ID and --when ID replies again",
			"hyp show ID [--when ID]", cmdShow},
		{"get", "a read", nil, "writes a kept build, a kept hyp or an example, named by its hash, into a new folder; replies with only its request and move rows; keeps no event: a later get of the same store and HASH writes the same folder again",
			"hyp get HASH ./DIR", cmdGet},
		{"clone", "a read", nil, "copies the store into a new folder, as a clone that takes runs only; keeps one event in the clone, its first event, which names the newest call of the store it copies; replies with its request, move and event rows; a later clone of the same store by the same hyp and actor writes the same folder again",
			"hyp clone ./DIR", cmdClone},
		{"init", "a read", nil, "makes a new store in a new folder, and writes no event in it; replies with only its request and move rows; reads no store; keeps no event: a later init writes the same store again",
			"hyp init ./DIR", cmdInit},
		{"spec", "a read", nil, "replies with this machine; with --exact, replies with the exact shape of each row; reads no store; keeps no event: a later spec of the same hyp and --exact replies again",
			"hyp spec [--exact]", cmdSpec},
		{"help", "a read", nil, "replies with one usage row for each command; keeps no event: a later help of the same hyp replies again",
			"hyp help", cmdHelp},
		{"variants", "a read", []string{"Name", "Builds", "Ids", "Spec"}, "replies with when, then the build and the Goal's last land, then each row of hyp spec that differs between them, as each side replies it; marks each row that the build adds or rewords and that no line of the Goal names, by rule rehearse/5, even when a check pins it; then tries the calls of each example of each landed Goal, with no check, on the build and on the last land, and replies each row that differs, with each id in place by its order in that row; marks each such row of a landed example that no line of the Goal names, by rule rehearse/5; keeps no event: a later variants of the same store, NAME and BUILD replies again",
			"hyp variants NAME BUILD", cmdVariants},
		{"choice", "a read", []string{"Name", "Form", "Builds", "Ids", "Point"}, "tries each draft of DIR on BUILD, on each SWITCHED and on the Goal's last land, as try does, with --build in place of the Goal's build call; replies with when, the builds, then each draft with each row of a call that differs from the rows of BUILD, apart from hashes and Goal names, and each call that hyp did not try on a build; with --page, replies with the picks page of those rows; keeps no event: a later choice of the same store, NAME, DIR and builds replies again, apart from an output that differs between calls",
			"hyp choice NAME DIR BUILD [SWITCHED]... [--build CALL] [--page]", cmdChoice},
		{"replay", "a read", []string{"Name", "Builds", "Ids", "Point", "Spec"}, replayRuns() + " with the hyp of BUILD and with the hyp of the Goal's last land, each on a copy of the store right after its newest owner call; replies with when, then the build, the last land and that owner call, then each row of a read that differs between the two sides, apart from the hashes and Goal names of that row; keeps no event: a later replay of the same store, NAME and BUILD replies again",
			"hyp replay NAME BUILD", cmdReplay},
		{"version", "a read", nil, "replies with its own hash; keeps no event: a later version of the same hyp replies again",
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
	{"Arguments", 2, "blocks a call whose command, arguments or flags fit no usage row of help"},
	{"Store set", 2, "blocks a call that reads a store when HYP_STORE is not set, since hyp has no default store"},
	{"Actor set", 2, "blocks a call of an act when HYP_ACTOR is not set"},
	{"Store", 2, "blocks a call whose HYP_STORE, or the DIR of a carry, holds no store, which hyp init ./DIR makes"},
	{"Form", 2, "blocks a call whose examples folder is no folder, or holds a file other than line-N/KEY.txtar, an example that breaks rule form, or in an add or a place an example with no check"},
	{"Builds", 2, "blocks a call whose BUILD folder holds no file or a file that is not regular, whose BUILD names no folder or commit and is not build=HASH, or whose BUILD names a folder and a commit with other files"},
	{"New folder", 2, "blocks a get, clone, init, switch, probe, cut or rehearse whose ./DIR exists, and a switch --list whose dir exists"},
	{"Places", 2, "blocks a call row of an example that has a word NAME1, ID1, FILE1 or the like, which no earlier reply of the same example holds by rule by-place"},
	{"Program", 2, "blocks a call row of an example whose program is not the one program of the example, or whose program is no input and no file that the build call made, by rule program"},
	{"Switch", 2, "blocks a switch whose --file BUILD lacks, whose --old is empty or is --new, or whose --old is not in --file exactly once, and a switch --list with such an entry, a stale entry, which it names"},
	{"Owner calls", 2, "blocks an add, place, withdraw, land or close by a runner, in every state"},
	{"Lines", 2, "blocks an add, a scratch or a rehearse with no gap line, a line with no example, or an example of a line it lacks"},
	{"Line type", 2, "blocks an add or a scratch where a check of a gap example is met on its base, or a check of a keep example fails on it"},
	{"Clone", 1, "blocks an add, place, withdraw, land or close in a store whose log holds a clone event, in every state"},
	{"Ids", 1, "blocks a call whose ID, HASH, BUILD, --after ID, --when ID or point names nothing the store holds, or names more than one"},
	{"Name", 1, "blocks an add whose Goal name a Goal has, open or ended, and every other act, status NAME, variants NAME, choice NAME and replay NAME, on a name no Goal has"},
	{"Key", 1, "blocks a withdraw of a key that the Goal does not hold"},
	{"Not ended", 1, "blocks a place, withdraw, run, land or close in landed or closed"},
	{"Goal lines", 1, "blocks a place of an example of a line the Goal lacks, and a withdraw that empties a line"},
	{"Goal line type", 1, "blocks a place where a check of a new gap example is met on the Goal's last land, or a check of a new keep example fails on it"},
	{"Adds only", 1, "blocks a place that changes an example the Goal holds, or that places a withdrawn example again"},
	{"Stable", 1, "blocks a run or a carry that gives a run of one pair, on one build, with steps other than a run the store holds, by any hyp; after its rule row, the reply holds the run with the other steps and then the run that the call gave, each with its steps"},
	{"Met", 1, "blocks a land on a build where a check of an example the Goal holds has no state, or the state failed, by the states that the hyp of the land computes"},
	{"Point", 1, "blocks a call whose example names a point that lacks a file in the store"},
	{"Spec", 1, "blocks a variants or a replay whose BUILD or last land makes no hyp with the Goal's build call, or holds no hyp when the Goal has none, or a variants whose hyp spec exits other than 0"},
	{"Nothing new", 1, "blocks a place, run or carry that would write no event"},
	{"Move", 1, "blocks a call whose state after, from the fold, is not in the To list of its act and its From state"},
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
	{"add", "the Goal's name, words, build call, lines, H0 and examples, its tail, its hyp hash and its actor"},
	{"place", "the examples a place adds, its tail, its hyp hash and its actor"},
	{"withdraw", "the example a withdraw takes out, why, its tail, its hyp hash and its actor"},
	{"run", "the run of one example on one build: its pair by hash, the exit code and output of each step, the hyp that ran it and its actor; it holds no state of a check"},
	{"result", "one state of one check on one build by one hyp, and its actor, as an earlier hyp wrote it; no act writes it, and a read computes no state from it"},
	{"land", "the build a Goal landed on, its tail, its hyp hash and its actor"},
	{"close", "why the owner closed a Goal, its tail, its hyp hash and its actor"},
	{"clone", "the first event of a clone: the newest call of the store it copies, its hyp hash and its actor"},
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
// it, and spec prints it: one move row for each path, named by its path,
// which acts that take it share, and on each act row the paths of its act.
type Move struct {
	Act  string
	From string
	To   string
}

// Moves is the machine's table of edges. A read leads from each state to
// that same state; its edges follow the acts that write.
var Moves = append([]Move{
	{"add", stAbsent, stOpenNo},
	{"place", stOpen, stOpenNo},
	{"place", stOpenHas, stOpenHas},
	{"withdraw", stOpen, stOpenHas},
	{"withdraw", stOpenNo, stOpenNo},
	{"run", stOpen, stOpenHas},
	{"run", stOpen, stOpenNo},
	{"carry", stOpen, stOpenHas},
	{"carry", stOpen, stOpenNo},
	{"land", stOpenHas, stLanded},
	{"close", stOpen, stClosed},
}, readMoves()...)

// readMoves gives the edges of each read: from each state that status
// shows to that same state.
func readMoves() []Move {
	var out []Move
	for _, c := range []string{"switch", "probe", "try", "cut", "scratch", "rehearse", "status", "log", "show", "get", "clone", "init", "spec", "help", "variants", "choice", "replay", "version"} {
		for _, s := range states {
			if s[0] != stOpen {
				out = append(out, Move{c, s[0], s[0]})
			}
		}
	}
	return out
}

// path names the path of a move: its From state, to, and its To state,
// with each space a dash.
func (m Move) path() string {
	return strings.ReplaceAll(m.From+" to "+m.To, " ", "-")
}

// paths gives the move rows: each path of the table once, in the order
// of its first edge, with the edge that names it.
func paths() []Move {
	seen := map[string]bool{}
	var out []Move
	for _, m := range Moves {
		if !seen[m.path()] {
			seen[m.path()] = true
			out = append(out, m)
		}
	}
	return out
}

// actPaths gives the paths of the moves of one act, in the order of its
// edges.
func actPaths(act string) []string {
	var out []string
	for _, m := range Moves {
		if m.Act == act {
			out = append(out, m.path())
		}
	}
	return out
}

// holdsState tells whether state from is s, or the parent state that
// holds s.
func holdsState(from, s string) bool {
	return from == s || (from == stOpen && (s == stOpenNo || s == stOpenHas))
}

// movePath gives the path of the move of an act from a state to a state:
// the first edge of that act whose From state is from, or holds it, and
// whose To state is to. It gives "" when no edge fits.
func movePath(act, from, to string) string {
	for _, m := range Moves {
		if m.Act == act && holdsState(m.From, from) && m.To == to {
			return m.path()
		}
	}
	return ""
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

// logs says what the store holds: the log of hyp-cli and what it keeps.
var logs = [][2]string{
	{"store", "the folder HYP_STORE names holds events, lists, kept builds and kept hyps"},
	{"kept", "the store keeps H0 at each add, the landed build at each land, and the hyp of each owner call"},
}

var exits = [][2]string{
	{"0", "done"},
	{"1", "refused, when each block of the call is by a guard row with exit 1, a block that some store would not give"},
	{"2", "refused, when a block of the call is by a guard row with exit 2, a block that every store gives"},
	{"3", "the environment failed: git missing; a store file hyp cannot write, read or decode; or two adds of one name"},
}

var rules = [][2]string{
	{"reply", "hyp replies with only hashes, counts, its own words and the texts it was given, as given; never a clock value, a random value or a path it made"},
	{"calls", "a call names a command that help shows; it gives the arguments and flags of that command's usage row"},
	{"store", "a command that reads the store needs HYP_STORE, and hyp has no default store; HYP_STORE, and the DIR of a carry, name a store that hyp made, and hyp init ./DIR makes one; no file changes; carry carries runs between stores, and clone carries runs and results"},
	{"builds", "a build is a folder, a kept build or a commit, named by the hash of its files and their modes; a folder build holds one file or more, and each is a regular file; a BUILD names one set of files: a folder and a commit of one name must hold the same files; only a BUILD that reads build=HASH names a kept build, in try, run, variants, choice, replay and add --base, and no folder or commit is taken as one"},
	{"examples", "each check gets its own state on the output; a see holds when its text is in the output as whole words, a never see when it is not, and a see only when the output is its text and one newline"},
	{"words", "a word is a sequence of letters, digits, _ and -"},
	{"output", "each call adds its $ row, its rows, a row outside for each file it wrote under HOME, under TMPDIR or next to the example's folder, and exit N; the build call of a Goal runs before the inputs, and adds its rows and exit N before the first call only when it exits other than 0"},
	{"form", "an examples folder holds only files line-N/KEY.txtar; an example has one words section, inputs, at most one point, one calls section, and its checks: see, never see and see only; some output could meet it; an add or a place refuses an example with no check"},
	{"hashes", "a pair hash names the build call of its Goal, the inputs, the point and the calls; a check hash names the check's section and text; the words stay out of both"},
	{"names", "an add takes no name; it names its Goal by the proquint of the first 4 bytes of the sha256 of its add event, with the name empty; that name must be one no Goal has, open or ended; the add row shows it; every other act, status NAME, variants NAME, choice NAME and replay NAME need a Goal of that name"},
	{"no-shell", "each row of a calls section is one call, and hyp makes it and a build call with no shell; its words split as sh splits them, with ' and \" and \\, and no other sign is special, so a | or a > is a plain word; each NAME=VALUE word before the first other word sets a variable of the call"},
	{"settings", "a build call of an example gets only PATH, HOME and TMPDIR of the settings of hyp's caller, each one that the caller sets, and the variables of its own NAME=VALUE words"},
	{"call-settings", "a call of an example gets no setting of hyp's caller: it gets the PATH, HOME and TMPDIR that hyp sets, and the variables of its own NAME=VALUE words; that PATH is /usr/bin:/bin, and holds no folder that hyp finds on its caller's PATH; that HOME and that TMPDIR are two new empty folders, one of each for each example"},
	{"program", "the one program of an example is the program of its first call, as ./PATH; each call of the example runs that program; it is an input, which hyp writes as a program, or a file that the build call made: a file that the build call wrote, new or changed"},
	{"by-place", "the checks of an example read its output with each hash of 64 digits, each id of 12 digits and each Goal name in place by its order in that output, as FILE1, ID1 and NAME1, so a check names a varying value by its place and never as a literal hash; a call row takes each of its words that is such a place, a whole word as rule no-shell splits it, as the value of that place in the rows of the earlier calls of the same example, with their $ rows, and its $ row shows the word"},
	{"build-call", "an add may give one build call, which makes the program of each BUILD; hyp makes it in the copy of the build for each example of its Goal, in an add, a place, a run and a choice; a try, a cut, a choice and a rehearse given --build make that call in the copy of each build for each draft, in the same place, and in a choice it takes the place of the Goal's build call"},
	{"goals", "a Goal has one gap line or more; each line holds an example, and each example names a line of its Goal"},
	{"types", "each check of a gap example fails on H0; each check of a keep example is met on H0; a place reads the Goal's last land in place of H0"},
	{"last-land", "the last land of a Goal is the newest land after its add, in the store's order, or H0 with no such land; no act writes an event for it"},
	{"keys", "a withdraw names a key that its Goal holds"},
	{"adds", "a place only adds: it changes no example that its Goal holds, and places no withdrawn example again"},
	{"candidates", "a candidate is a build other than H0 on which every check of every example the Goal holds is met, and none is failed; a land takes a candidate"},
	{"check-states", "a run stores what the steps of each example observed, and no state of a check; each read computes the state of each check from those steps, by its own hyp, and each row of a check's state names that hyp; guard Met reads the states of the checks that the hyp of the land computes"},
	{"stable", "a pair gets one set of steps on one build, by any hyp"},
	{"ends", "a landed or closed Goal is ended; an ended Goal takes no place, withdraw, run, land or close"},
	{"actors", "HYP_ACTOR names the actor; the name owner is the owner, and any other name is a runner; only the owner adds, places, withdraws, lands and closes; each event names the actor of the call that wrote it, and a run that a carry copies names the actor of the carry; ACTOR is none in an event that names no actor"},
	{"clones", "a clone takes runs only"},
	{"moves", "the move rows of an act from a state, or from the state that holds it, name each state the act can lead to; the state after is in the To list of its act and its From state"},
	{"writes", "a call of an act that writes keeps one event or more; a call of an act that writes and would keep none is refused"},
	{"folders", "get, clone, init, switch, probe, cut and rehearse each write a new folder, and never into a folder that exists"},
	{"refused", "a call that a guard blocks is refused; its reply holds its request row, then a row for each block, and after each the row of the rule it breaks; a block row names its guard, and the guard row gives its exit; a refused call writes no event"},
	{"tails", "an owner call may name earlier events as its tail, with --after ID once for each; show and log reply with the tail"},
	{"ids", "an id is the hash of an event file, or an example hash; hyp replies with 12 digits and takes any start that names one thing"},
	{"rows", "one event shows as one row in every read; the reply of a call starts with its request row; the reply of an accepted call then holds the row of each move it took; the reply of an act that writes then holds the row of each event it wrote, and nothing else; each row of a reply starts with the name of a kind row, in the form KIND NAME"},
	{"points", "an example may name an owner call as its point; its run then finds the store right after that call at the point's path"},
	{"when", "a read filters the events, computes the state, then filters the rows; --when ID keeps only the events of that call's list"},
	{"kept", "get gives back each build and hyp that the store keeps"},
	{"ready", "each ready row names its store as HYP_STORE=S, as given; in a clone, status offers only the acts of a runner"},
	{"skip", "hyp skips each owner call that it cannot read, with every call of that call's Goal; a read replies with one past row for each call it skips, even when it is refused, and a skip alone exits 0; a skipped call is gone for every read and act"},
	{"variants", "variants makes the hyp of each side with the Goal's build call, as every other act makes a program, or takes the file hyp of the build when the Goal has none, and reads its spec; a row of spec is its KIND NAME and its TEXT; a row differs when the other side lacks its KIND NAME, or words it otherwise; variants runs each example of a landed Goal on each side as try runs it, with that Goal's build call, and compares the rows of each call by its $ row, as choice compares them, when the build is not the last land; a call that one side lacks differs in each of its rows"},
	{"choice", "choice puts each hash of 64 digits, each id of 12 digits and each Goal name of an output in place by its order in that output, as FILE1, ID1 and NAME1; a call is a row that starts with $ and the rows up to the next such row; the rows before the first such row are a call with no $ row; hyp tried a call on a build when its rows there hold a row that starts with call; a row differs when the build's rows of that call and another build's rows of it do not share it in their longest common sequence"},
	{"switch", "a switch copies the files of BUILD and their modes; it changes the one place of --old in --file, and nothing else; a list file is JSON: {\"trial\": BUILD, \"h0\": BUILD, \"dir\": DIR, \"keep\": [{\"name\", \"file\", \"old\", \"new\"}], \"break\" and \"h0_break\": [{\"name\", \"line\": \"line-N\", \"file\", \"old\", \"new\"}]}, with each path relative to the folder of the list file; each keep and break entry changes trial, and each h0_break entry changes h0, into DIR/NAME; an entry is stale when its file is not a file of its build, or holds its old text in other than one place"},
	{"cut", "cut puts each hash and Goal name of an output in place as choice does, to pair the calls of the two builds and to compare their rows; a call pairs with the call of H0 of the same $ row and count; a check of a cut is a see of the rows of BUILD as it wrote them: the $ row of a call whose rows differ on H0, then its rows up to its last row that the rows of H0 for that call lack; a check that holds on the output of H0 is dropped; a call whose rows of H0 BUILD does not all write also gets a never see after its see: the $ row of H0 for that call, then its rows up to its last row that BUILD does not write; cut runs H0 twice, and each never see ends before the first word that the two runs of H0 write otherwise, with no space or newline at its end; a never see that holds on the output of BUILD or fails on neither output of H0 is dropped; a call that only H0 writes gets its never see after the calls of BUILD"},
	{"scratch", "scratch takes the flags of an add, and refuses as an add does; its store is new, so the add keeps a run on H0 and each run gives the states of the checks that its own hyp computes; a land row names a candidate of that store, and a failed row names a key with a check that is not met on that build, or is failed"},
	{"rehearse", "rehearse cuts a gap line from H0, which it runs twice, as cut does, and a keep line from each SWITCHED whose rows differ, keeping a check that holds on H0, and a keep line gets no never see; when the check of a call of a keep line fails on H0, it takes the rows of that call that the SWITCHED changes alone, from the first to the last, when they hold on H0; it cuts no check from a draft that --base refuses a call of before its last call, as a whole command, by rule calls/1; when the other build refuses the whole command of a call, by rule calls/1, the check of that call keeps only its $ row, its call row and its rows up to the first row that the other build lacks, and each later row that it lacks and that the line names is a check of its own; a line names a row when the word after the row's kind is a word of the line's text; each build that the call names breaks each line with a check that fails on it, and keeps every line when none fails; the commands of the program are those of the help of this hyp, or with --program PATH, the call rows of PATH help on --base after the build call of --build"},
	{"build-settings", "the build call of variants and replay runs with no shell in a new folder that holds the files of the build, and its hyp is the file hyp that it leaves in that folder; it runs the program that the call names by a path, or else the program that hyp finds on the PATH of hyp's caller and nowhere else, so in an example it finds a program only on the PATH of the example's call; it gets only the PATH, HOME and TMPDIR of hyp's caller, each one that the caller sets, and each NAME=VALUE that the call sets before its program, so a file that it writes under that HOME or that TMPDIR stays there, and in an example shows as a row outside; a hyp that they call gets only the PATH, HOME and TMPDIR of hyp's caller, each one that the caller sets, and its HYP_STORE and HYP_ACTOR"},
	{"replay", "replay makes the hyp of each side as variants makes it; each read of a side is made on its own copy of the store, and its rows end with exit N; replay puts each hash of 64 digits, each id of 12 digits and each Goal name of a row in place by its order in that row, as FILE1, ID1 and NAME1; a row differs when the rows of that read on the two sides do not share it in their longest common sequence, so a hash that differs between the two sides makes no row of the same event differ"},
}

// prints holds one row for each shape of reply row. Each shape starts
// with a kind of the model, in the form KIND NAME. The first clause of a
// row is the shape: row fills its slots, and exact gives its pattern. The
// other clauses tell where the row prints.
var prints = [][2]string{
	{"request", "call ACT: HYP_ACTOR=ACTOR hyp ARGS; first in the reply of each call, a refused call too, with its act and each value as hyp-cli took them; ACTOR is none when HYP_ACTOR is not set; a value with a space or another sign of sh is in single quotes"},
	{"move", "move MOVE: NAME; in the reply of an accepted call, after its request row, once for each Goal it moved, with the move it took, in the order of the move rows of spec; status NAME, variants NAME, choice NAME and replay NAME take the move of its Goal's state to that state; NAME is none for a call that names no Goal, with the move absent-to-absent"},
	{"add", "event add ID: added NAME with H0 build=H hyp=H actor=ACTOR"},
	{"place", "event place ID: placed N in NAME hyp=H actor=ACTOR"},
	{"withdraw", "event withdraw ID: withdrew line-N/KEY from NAME hyp=H actor=ACTOR"},
	{"run", "event run ID: ran NAME pair=H build=H hyp=H actor=ACTOR; hyp names the hyp that ran it"},
	{"step", "event step N: exit N; in show of a run and under each run of a Stable block, once for the build call, when there is one, and then for each call, in order, with its exit code"},
	{"result", "event result ID: STATE NAME line-N/KEY pair=H check=H build=H hyp=H actor=ACTOR: CHECK; STATE is met or failed; for a result event of an earlier hyp"},
	{"result-old", "event result ID: STATE NAME line-N/KEY example=H build=H hyp=H actor=ACTOR; for a result event that names its example, not its pair and check"},
	{"land", "event land ID: landed NAME on build=H hyp=H actor=ACTOR"},
	{"close", "event close ID: closed NAME hyp=H actor=ACTOR"},
	{"clone", "event clone ID: cloned at ID hyp=H actor=ACTOR; in clone, after its move row, and in log as the act of its list"},
	{"tail", "event tail: ROW; indented under an owner call in show and log, once for each event its tail names"},
	{"example", "event example ID: NAME line-N/KEY; indented under examples in status, once for each key the Goal holds; in show, once for each key that holds the example, then the example's text"},
	{"text", "event text: ROW; in show of an example, once for each row of its bytes"},
	{"draft", "state STATE draft line-N/KEY pair=H check=H build=H hyp=H: CHECK; once for each check; STATE is met or failed"},
	{"unchecked", "state unchecked draft line-N/KEY pair=H build=H hyp=H; for a draft with no check"},
	{"output", "event output: ROW; indented under a failed or unchecked draft, once for each row of its output, and under a step, once for each row that the step wrote"},
	{"outside", "event outside: PATH; in the output of a call of an example, after its rows, once for each file that the call made or changed under HOME, under TMPDIR or next to the example's folder, as HOME/PATH, TMPDIR/PATH or ../PATH, in byte order"},
	{"switch", "state switch: build=H, from build=H; in switch, with the switched build, then BUILD"},
	{"switch-list", "state switch NAME: build=H, from build=H; in switch with --list, once for each entry of the list, its keep, break and h0_break entries in that order, with its name, its switched build, then the build it changed"},
	{"probe", "state probe: line-N/KEY pair=H; in probe, with the key and the pair of the draft it wrote"},
	{"cut-check", "state cut line-N/KEY check=H: CHECK; in cut and rehearse, once for each check it cuts, in the order of the drafts and their calls"},
	{"cut-none", "state cut line-N/KEY: none; in cut and rehearse, for a draft that gets no check, which it does not write"},
	{"scratch", "state scratch: NAME; in scratch and rehearse, with the name of the Goal it added"},
	{"scratch-land", "state lands build=H; in scratch and rehearse, once for each BUILD, in order, that a land would take"},
	{"scratch-failed", "state failed build=H: line-N/KEY; in scratch and rehearse, once for each key that another BUILD does not meet, in the order of the BUILDs and of the keys"},
	{"check-state", "state STATE NAME line-N/KEY pair=H check=H build=H hyp=H: CHECK; once for each check and build, with the state that the hyp that reads computes from the runs; hyp names the hyp that reads; indented under checks in status, and in show of a withdraw; STATE is met or failed"},
	{"ready", "offer ACT: HYP_STORE=S HYP_ACTOR=ACTOR hyp ARGS # -> STATES; indented under allowed, once for each act but land that status offers, a read too, with each state its act can lead to from the state; a read names the actor of the status call; in the view of one Goal, show and get come once for each example, with its id; in the view of one Goal that has a build call, try names that call as --build CALL"},
	{"ready-land", "offer ACT: HYP_STORE=S HYP_ACTOR=ACTOR hyp ARGS # build=H -> STATES; indented under allowed, once for each candidate when status offers land, with each state land can lead to from the state"},
	{"when", "state when: ID + N runs, hyp=H; N counts the runs that the list of ID does not name"},
	{"when-at", "state when: ID, hyp=H; with --when"},
	{"when-none", "state when: no calls, hyp=H; on a store with no call"},
	{"past-absent", "state past ID: hyp=H: FILE is absent; after the other rows of a read, once for each call it skips"},
	{"past-bad", "state past ID: hyp=H: FILE does not decode; after the other rows of a read, once for each call it skips"},
	{"overview", "state NAME: STATE hyp=H: TEXT; in status, once for each Goal, in each state, with its words, as given"},
	{"no-goals", "state goals: none hyp=H; in status, for a store with no Goal"},
	{"goal", "state goal: NAME hyp=H"},
	{"state", "state state: STATE hyp=H"},
	{"words", "event words: TEXT"},
	{"h0", "event H0: build=H"},
	{"build-call", "event build call: TEXT; in status of one Goal, after H0, when its add gave a build call"},
	{"last-land", "state last-land: build=H, N met, N failed hyp=H; in status of one Goal, after H0, with the states of this Goal's checks on that build, as the hyp that reads computes them"},
	{"line", "event line-N TYPE: TEXT; once for each line of the Goal"},
	{"examples", "event examples:"},
	{"events", "event events:"},
	{"checks", "state checks: hyp=H; in status of one Goal, after its events"},
	{"allowed", "offer allowed:"},
	{"allowed-none", "offer allowed: none; in status, when it offers no act"},
	{"why", "event why: TEXT; in show of a withdraw"},
	{"block", "guard GUARD: TEXT; one for each block, and the guard row gives its exit"},
	{"fault", "event fault: TEXT; for a call that exits 3"},
	{"spec", "KIND NAME: TEXT; once for each row of spec; after each block, with the rule row it breaks"},
	{"exact", "rule exact-NAME: SHAPE; in spec --exact, once for each row shape"},
	{"usage", "call NAME: hyp ARGS; in help, once for each command"},
	{"version", "event version: hyp H"},
	{"variants", "state variants: build=H, last-land=build=H; in variants, after when"},
	{"variants-none", "state variants: none; in variants, when no row differs"},
	{"spec-build", "state build KIND NAME: TEXT; in variants, once for each row of the build's spec that the last land's spec lacks or words otherwise, as the build's hyp replies it"},
	{"spec-last-land", "state last-land KIND NAME: TEXT; in variants, once for each row of the last land's spec that the build's spec lacks or words otherwise, as the last land's hyp replies it, after the build's row of the same KIND NAME"},
	{"unnamed", "state unnamed KIND NAME; in variants, after the rows of each row of the build's spec that the last land's spec lacks or words otherwise, when no line of the Goal names it, by rule rehearse/5; in variants and rehearse, after the rows of a landed example, once for each row of it that differs on either side and that no line of the Goal names, in the order of its first row"},
	{"variants-landed", "state landed NAME line-N/KEY; in variants, after the rows of spec, once for each example of a landed Goal whose rows differ between the build and the last land, in the order of the lands and of its key; in rehearse with HYP_STORE, after the move row, as variants gives it, with BUILD as the build and --base as the last land"},
	{"choice", "state choice: build=H, last-land=build=H; in choice, after when"},
	{"choice-switched", "state switched NAME: build=H; in choice, after the choice row, once for each SWITCHED in order, named by the last part of its path"},
	{"choice-draft", "state draft line-N/KEY; in choice, once for each draft, in the order of its key"},
	{"choice-call", "state call: ROW; in choice, under a draft, once for each call whose rows differ on a build where hyp tried it, with its $ row; in replay, once for each read whose rows differ, with its $ row; in variants and rehearse, under a landed row, once for each call whose rows differ, with its $ row"},
	{"choice-row", "state side NAME: ROW; in choice, after a call row, once for each row of the build that differs, then of each switched build and of the last land, in that order; after a not-tried row, once for each row of that call on that build; NAME is build, a switched name or last-land; in replay, after a call row, once for each row of the build that differs, then of the last land; in variants and rehearse, after a call row, once for each row of the build that differs, then of the last land, with each id in place by its order in that row"},
	{"choice-not-tried", "state not-tried NAME: ROW; in choice, under a draft, once for each build whose rows of a call hold no call row, with its $ row, in place of its call row"},
	{"choice-none", "state choice: none; in choice, under a draft with no call row and no not-tried row"},
	{"rehearse-break", "state part build=H: breaks line-N; in rehearse, once for each build that the call names, --base, BUILD and each SWITCHED, in that order, and each line with a check that fails on it"},
	{"rehearse-keep", "state part build=H: keeps; in rehearse, for a build that the call names that fails no check"},
	{"rehearse-add", "offer add: hyp ARGS; in rehearse, after the stops, the add of the cut checks"},
	{"stop-keep", "state stop keep build=H blocks=land waits=owner; in rehearse, for a SWITCHED that fails no check: an output that the words leave open, for the owner to pick"},
	{"stop-lines", "state stop lines build=H blocks=add waits=caller: TEXT; in rehearse, for a SWITCHED that breaks more than one line, apart from each gap line that --base breaks too when the SWITCHED breaks each gap line that --base breaks, a switched build of H0; TEXT names each line that it counts"},
	{"stop-no-check", "state stop no-check blocks=add waits=caller: line-N; in rehearse, for a line whose drafts get no check"},
	{"stop-base-refuses", "state stop base-refuses line-N/KEY blocks=add waits=caller: ROW; in rehearse, once for each call of a draft before its last call that --base refuses as a whole command, by rule calls/1, with its $ row"},
	{"stop-refused", "state stop refused blocks=add waits=caller: ROW; in rehearse, once for each block row of the scratch add"},
	{"stop-no-call", "state stop no-call blocks=add waits=caller: line-N: TEXT; in rehearse, once for each call of the program that a line names in backticks, by a command of its help, whose call row no check of that line holds"},
	{"stop-lands", "state stop lands build=H blocks=land waits=owner; in rehearse, for a SWITCHED that a land would take"},
	{"replay", "state replay: build=H, last-land=build=H, point=ID; in replay, after when, with the newest owner call as its point"},
	{"replay-none", "state replay: none; in replay, when no row differs"},
	{"page", "state page: ROW; in choice with --page, after the move row, once for each row of the picks page: for each draft and each call of its choice rows, the rows of each build as a see to pick; in rehearse with --page, after the add row, once for each row of the checks page: under each line, each draft of it with each check it cut and each build that the call names that fails it, then the rows of each landed example whose rows differ, as rehearse replies them; then once for each row of the picks page of each draft of --examples on BUILD, on each SWITCHED that keeps, and on --base"},
}

// slots maps each slot word of a shape to the pattern of its value: a hash
// or an id is hex digits, a count is digits, and any other slot is text.
var slots = map[string]string{
	"ID": "[0-9a-f]+", "H": "[0-9a-f]+", "N": "[0-9]+",
	"NAME": ".*?", "KEY": ".*?", "CHECK": ".*?", "ROW": ".*?",
	"MOVE": "[a-z-]+", "S": ".*?", "ACT": ".*?", "ACTOR": ".*?", "ARGS": ".*?", "STATES": ".*?", "STATE": ".*?",
	"TEXT": ".*?", "KIND": ".*?", "TYPE": ".*?", "GUARD": ".*?", "SHAPE": ".*?", "FILE": ".*?",
}

var wordRe = regexp.MustCompile(`[A-Za-z0-9_]+`)

// shape gives the shape of the prints row NAME: its first clause.
func shape(name string) string {
	for _, p := range prints {
		if p[0] == name {
			s, _, _ := strings.Cut(p[1], "; ")
			return s
		}
	}
	panic("no prints row " + name)
}

// pieces splits a shape into its literal text and its slots, in order. A
// slot is a word of the shape that slots names.
func pieces(s string) (lits []string, names []string) {
	at := 0
	for _, m := range wordRe.FindAllStringIndex(s, -1) {
		w := s[m[0]:m[1]]
		if _, ok := slots[w]; !ok {
			continue
		}
		lits = append(lits, s[at:m[0]])
		names = append(names, w)
		at = m[1]
	}
	return append(lits, s[at:]), names
}

// row writes a reply row of the prints row NAME: its shape, with each slot
// filled by the next value.
func row(name string, vals ...string) string {
	lits, names := pieces(shape(name))
	if len(vals) != len(names) {
		panic(fmt.Sprintf("prints %s has %d slots, not %d", name, len(names), len(vals)))
	}
	var b strings.Builder
	for i, v := range vals {
		b.WriteString(lits[i] + v)
	}
	b.WriteString(lits[len(lits)-1])
	return b.String()
}

// keyRow splits a key line-N/KEY into the values of its N and KEY slots.
func keyRow(key string) (string, string) {
	n, k, _ := strings.Cut(strings.TrimPrefix(key, "line-"), "/")
	return n, k
}

// exact gives the pattern of the prints row NAME: a reply row of that shape
// matches it, with any indent, and each slot is a named group. A slot that
// comes again is named with its count, as h2.
func exact(name string) string {
	lits, names := pieces(shape(name))
	seen := map[string]int{}
	var b strings.Builder
	b.WriteString("^ *")
	for i, n := range names {
		g := strings.ToLower(n)
		seen[g]++
		if seen[g] > 1 {
			g += strconv.Itoa(seen[g])
		}
		b.WriteString(regexp.QuoteMeta(lits[i]) + "(?P<" + g + ">" + slots[n] + ")")
	}
	b.WriteString(regexp.QuoteMeta(lits[len(lits)-1]) + "$")
	return b.String()
}

// Exact is the text hyp spec --exact prints: one exact row for each prints
// row.
func Exact() string {
	var b strings.Builder
	for _, p := range prints {
		b.WriteString(row("exact", p[0], exact(p[0])) + "\n")
	}
	return b.String()
}

// whoText gives the actor of an act as an offer row names it.
func whoText(c *command) string {
	if c.Who == "owner" {
		return "the owner"
	}
	if c.Who == "a read" {
		return "any actor"
	}
	return c.Who
}

// Spec is the text hyp spec prints. Each row starts with a kind of the
// model: the kind rows come first, then the rows of hyp-cli, with the rule
// rows after the rows of the machine, and the exit and row rules last. Each row holds one clause: a text of clauses
// split by "; " gives one row for each, named NAME/N.
func Spec() string {
	var b strings.Builder
	line := func(kind, name, text string) {
		if !model.Has(kind) {
			panic("no kind " + kind)
		}
		parts := strings.Split(text, "; ")
		if len(parts) == 1 {
			b.WriteString(row("spec", kind, name, text) + "\n")
			return
		}
		for i, p := range parts {
			b.WriteString(row("spec", kind, fmt.Sprintf("%s/%d", name, i+1), p) + "\n")
		}
	}
	for _, k := range model.Kinds {
		line("kind", k.Name, k.Clause)
	}
	var acts, anyActor []string
	for _, c := range commands {
		if c.Who != "owner" {
			anyActor = append(anyActor, c.Name)
		}
		acts = append(acts, c.Name)
	}
	line("actor", "owner", "HYP_ACTOR is owner; takes "+strings.Join(acts, ", "))
	line("actor", "runner", "HYP_ACTOR is any other name; takes "+strings.Join(anyActor, ", "))
	for _, c := range commands {
		text := c.Who
		if c.Who == "a read" {
			text = "any actor"
		}
		if len(c.Checks) > 0 {
			text += "; guards: " + strings.Join(c.Checks, ", ")
		}
		line("act", c.Name, text+"; "+c.Does+"; moves "+strings.Join(actPaths(c.Name), ", ")+"; its form is "+c.Usage)
	}
	for _, s := range states {
		if s[0] == stOpen {
			continue // status shows one of the two states it holds
		}
		var offers []string
		for _, c := range commands {
			if len(toList(c.Name, s[0])) > 0 {
				offers = append(offers, c.Name+" by "+whoText(c))
			}
		}
		if len(offers) == 0 {
			offers = []string{"no act"}
		}
		line("offer", s[0], strings.Join(offers, "; "))
	}
	for _, g := range guards {
		line("guard", g.Name, fmt.Sprintf("%s, with exit %d", g.Blocks, g.Exit))
	}
	for _, e := range events {
		line("event", e[0], e[1])
	}
	for _, l := range logs {
		line("log", l[0], l[1])
	}
	for _, s := range states {
		line("state", s[0], s[1])
	}
	for _, m := range paths() {
		line("move", m.path(), "from "+m.From+" to "+m.To)
	}
	for _, r := range rules {
		line("rule", r[0], r[1])
	}
	for _, e := range exits {
		line("rule", "exit-"+e[0], e[1])
	}
	for _, p := range prints {
		line("rule", "row-"+p[0], p[1])
	}
	return b.String()
}
