// The view of own.tla: Own path at one run and one land of a Goal, with the
// store off git.

export const title = "Own path compares the commit's tree with H0's";

export const state = (v) =>
  v.landResult === "landed" ? "the commit is landed"
  : v.landResult === "newer" ? "the land is refused: newer default code"
  : v.landResult === "no goal" ? "the land is refused by Own path"
  : v.result === "none" ? "before the run"
  : v.result === "recorded" ? "the run is recorded"
  : "the run is refused by Own path";

export const step = (action, from, to) =>
  action === "Land" ? "the owner lands the commit"
  : to.result === "recorded" ? "the runner runs its commit"
  : to.result === "other goal" ? "the runner runs a commit that changes a file H0 holds under goals/"
  : "the runner runs a commit that adds a folder of no Goal";

export const print = (action, from, to) => {
  if (action === "Land")
    return to.landResult === "landed" ? "land exit 0"
      : to.landResult === "newer" ? "land exit 1: the commit holds default code newer than H0"
      : "Own path: a folder of no Goal\nland exit 1";
  return to.result === "recorded" ? "run exit 0"
    : to.result === "other goal" ? "Own path: a path of another Goal\nrun exit 1"
    : "Own path: a folder of no Goal\nrun exit 1";
};
