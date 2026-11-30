// The view of rules.tla: the rules of one Goal in the clone's store.

export const title = "The rules of one Goal: from the draft to the store, the select and the record";

export const state = (v) => {
  if (v.stage === "none") return v.refusedDraft !== "-" ? "no Goal: add refused" : "no Goal";
  const model = v.store === "none" ? "no model" : "a model in the store";
  return `${v.stage}: ${model}`;
};

export const step = (action) => ({
  Add: "the owner adds the Goal",
  Place: "the owner places the set",
  Run: "the runner runs a commit met on every line",
  Land: "the owner lands the selected commit",
  Status: "the owner reads hyp status G",
  Draft: null,
}[action] ?? action);

export const print = (action, from, to) => {
  if (action === "Draft") return "";
  if (action === "Add") {
    if (to.refusedDraft !== "-") return "add exit 1: loop rule missing";
    return to.stage === "written" ? "add exit 0: written" : "add exit 0: open";
  }
  if (action === "Place") {
    if (to.refusedDraft !== "-") return "place exit 1: loop rule missing";
    return "place exit 0: open";
  }
  if (action === "Run") return to.held ? "run exit 0: held back: Spec" : "run exit 0: selected";
  if (action === "Land") return to.record === "none" ? "land exit 0: no specs/ in the record" : "land exit 0: specs/ in the record";
  if (action === "Status") {
    const r = { "no model yet": "rules: no model yet", "no model": "rules: no model", nothing: "", rules: "rules: each with its line" }[to.seen.rules];
    return to.seen.keptList ? `${r}\nkept model: each step and rule the commit adds` : r;
  }
  return action;
};
