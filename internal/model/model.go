// Package model holds the kinds of the hyp model. An app of the model, such
// as hyp-cli, names each row of its machine by one of these kinds.
package model

// Kind is one kind of the hyp model: its name and its one clause.
type Kind struct {
	Name   string
	Clause string
}

// Kinds lists the 14 kinds of the hyp model, in the order spec replies them.
var Kinds = []Kind{
	{"actor", "a party that takes acts"},
	{"act", "an ability that an actor can take"},
	{"call", "one act, taken one time, with its arguments"},
	{"offer", "an act that the app offers to one actor"},
	{"guard", "a condition that blocks a call"},
	{"rule", "a statement that the app keeps true"},
	{"event", "what the app's program cannot compute: what an actor gave in a call, or what the app observed from the world"},
	{"log", "the events of an app, in order"},
	{"state", "what the machine calculates from the log"},
	{"move", "an act from one state to the states it can lead to"},
	{"view", "the rows that a read replies with"},
	{"reply", "what one call gives back, with its exit code"},
	{"trace", "the reply of one call: the call, its move, and each event it wrote or each block"},
	{"kind", "the name of one of these kinds"},
}

// Has tells whether name is a kind of the model.
func Has(name string) bool {
	for _, k := range Kinds {
		if k.Name == name {
			return true
		}
	}
	return false
}
