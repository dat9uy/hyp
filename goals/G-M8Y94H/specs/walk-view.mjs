// The view of G-M8Y94H's model. print() gives, on each step, the lines the
// reader prints in the words the examples' floors and ceilings use.
const stepOf = (cmd, step) => `${cmd}: ${step ? "SpecRead" : "no step"}`;

export const state = (v) =>
  v.ran === "none"
    ? `before a read: ${v.cmd}`
    : v.ran === "tool"
      ? `the tool read ${v.states} states, ${v.cmd}`
      : `hyp ${v.ran === "status" ? "status G" : "finding list"} read ${v.cmd}`;

export const step = (action) =>
  ({
    AddGoal: "you add a test Goal",
    FindingAdd: "a finding names its example",
    ToolRun: "the statechart tool runs",
    StatusWalk: "you read hyp status G",
    FindingListWalk: "you read hyp finding list",
  })[action] ?? action;

export const print = (action, from, to) => {
  if (action === "StatusWalk" || action === "FindingListWalk") return stepOf(to.cmd, to.step);
  if (action !== "ToolRun") return "";
  const out = [];
  if (to.chart) out.push("chart.mmd", ...(to.states === "few" ? ["The chart draws 9 states"] : []));
  else if (to.states === "huge") out.push("TLC reached 103,041 states, more than the chart budget of 500, so the command wrote no chart.mmd.");
  else out.push("the command wrote no chart.mmd");
  if (!to.walked) out.push("line-1/a: not searched.", "| line-1/a | not predicted |", "the tool finds no walk and predicts no example");
  else {
    if (to.cmd === "tool inc") out.push("line-1/a: walk IncA", "| line-1/a | met |", "| line-1/b | fail |", "| Separated by | line-1/b |");
    else out.push(`line-1/a: walk ${to.step ? "SpecRead" : "(no step)"}`);
    out.push("## BreakA: no example separates it", "The step no example takes: Reset");
  }
  return out.join("\n");
};
