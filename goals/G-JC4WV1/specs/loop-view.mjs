// The view of loop.tla: the states of belief of one Goal and its H0.

export const title = "The life of one Goal: its states of belief and its H0";

const refusedStop = (v) => v.refused.tip !== "none";

export const state = (v) => {
  if (!v.added) return "no Goal";
  if (v.gone) return "pruned";
  if (v.landed !== "none") return "ended: the owner's snapshot";
  if (v.closed) return "ended: closed";
  if (v.placed.length === 0) return "written: the prior stated";
  if (v.met !== "none") return refusedStop(v) ? "selected: land refused" : "selected: the evidence names one build";
  return "open: the prior tested on H0";
};

export const step = (action) => ({
  TipMoves: "new commits reach the default branch",
  LoopAdd: "the owner adds the Goal",
  LoopPlace: "the owner places the examples on the tip",
  LoopRun: "the runner runs a Hypothesis",
  LoopLand: "the owner lands the selected row",
  LoopReopen: "the owner opens the Goal again on the tip",
  OwnerPushes: null,
  LoopClose: "the owner closes the Goal",
  LoopPrune: "the owner prunes the trace",
  LoopSpec: null,
  LoopStatus: "the owner reads hyp status",
  LoopDraft: null,
}[action] ?? action);

const goalState = (v) =>
  v.landed !== "none" || v.closed ? "ended"
  : v.placed.length === 0 ? "written"
  : v.met !== "none" ? "selected" : "open";

const runs = (v) => (v.met !== "none" ? 1 : 0) + v.fails.h0 + v.fails.newer;

export const print = (action, from, to) => {
  if (action === "LoopDraft") return "";
  if (action === "LoopStatus") {
    const head = `GOAL  ${goalState(to)}  runs: ${runs(to)} of 3 used`;
    if (to.seen !== "land refused") return head;
    const cause = to.refused.conflict === "yes" ? "a conflict with the tip" : "an example's verdict on the tip";
    return `${head}\nstop: land refused: ${cause}`;
  }
  if (action === "LoopSpec") {
    const s = to.spec;
    return `the rules of one Goal: the prior, on one H0 (${[...s.head].join(", ")})\n${s.first === "states" ? "states:" : "events:"}`;
  }
  if (action === "TipMoves" || action === "OwnerPushes") return "";
  if (action === "LoopAdd") return to.placed.length === 0 ? "add goal exit 0: written" : "add goal exit 0: open";
  if (action === "LoopPlace") return "place exit 0: open";
  if (action === "LoopRun") {
    if (from.met !== to.met) return `run exit 0: met on ${to.met}`;
    const b = Object.keys(to.fails).find((k) => from.fails[k] !== to.fails[k]);
    return `run exit 0: failed on ${b}`;
  }
  if (action === "LoopLand") {
    if (to.landed === "none") {
      const r = to.refused;
      const cause = r.conflict === "yes" ? "a conflict with the tip" : "an example's verdict on the tip";
      return `land exit 1: land refused: ${cause}`;
    }
    return `land exit 0: ${to.landed}`;
  }
  if (action === "LoopReopen") return "open exit 0: open on the tip";
  if (action === "LoopClose") return "close exit 0";
  if (action === "LoopPrune") return "prune exit 0";
  return action;
};
