// The view of loop.tla: the states of belief of one Goal and its H0.

export const title = "The life of one Goal: its states of belief and its H0";

export const state = (v) => {
  if (!v.added) return "no Goal";
  if (v.landed !== "none") return "ended: the owner's snapshot";
  if (v.closed) return "ended: closed";
  if (v.placed.length === 0) return "written: the prior stated";
  if (v.met === "h0" || v.met === "same") return "selected: the evidence names one build";
  return "open: the prior tested on H0";
};

export const step = (action) => ({
  LoopAdd: "the owner adds the Goal on H0",
  LoopPlace: "the owner places the examples",
  LoopRun: "the runner runs a Hypothesis",
  LoopLand: "the owner lands the selected row",
  LoopClose: "the owner closes the Goal",
  LoopSpec: null,
}[action] ?? action);

export const print = (action, from, to) => {
  if (action === "LoopSpec") {
    const s = to.spec;
    return `the rules of one Goal: the prior, on one H0 (${[...s.head].join(", ")})\n${s.first === "states" ? "states:" : "events:"}`;
  }
  if (action === "LoopAdd") return to.placed.length === 0 ? "add goal exit 0: written" : "add goal exit 0: open";
  if (action === "LoopPlace") return "place exit 0: open";
  if (action === "LoopRun") {
    if (from.met !== to.met) return `run exit 0: met on ${to.met}`;
    const b = Object.keys(to.fails).find((k) => from.fails[k] !== to.fails[k]);
    return `run exit 0: failed on ${b}`;
  }
  if (action === "LoopLand") return `land exit 0: ${to.landed}`;
  if (action === "LoopClose") return "close exit 0";
  return action;
};
