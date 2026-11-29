# The holder check of an issue drawn from rethink pages passes only when every item of every page is held by a record that exists and still says it

The spec of Goal G-JES7KH. It has no model, and the kept model in
`goals/model/` does not change: the change is to two scripts the hyp-grill
skill ships and the skill text that names them, which move no Goal between
states. Every command the examples run takes no step of the kept model.

## Line 1: a chain of pages is drawn into one body

- `skills/hyp-grill/scripts/draw_issue.py TOP.json [BELOW.json ...]` checks
  each data file with `check_items.py`, then draws one body: for each page,
  top first, its sections that hold items. With more than one page each
  section heading names its page, `## ID, N. Name`. The body ends with one
  `## Holders` table holding a row for each item of every page, in order.
- An item id that repeats an item of an earlier page is a defect,
  `id-duplicate`.
- One page draws the same body as before.

## Line 2: the check reads every holder table

- `check_holders.py` reads the rows of every `| Item | Tag | Holder |` table
  of the body; `id-duplicate` counts rows across tables.

## Line 3 and line 7: what the draw refuses

- `local-source`: an item's text or source names `this conversation` (any
  case), a local path (`/A/B...`, `~/...`, `file:...`), or a page file whose
  name ends in `.html` or `.htm`. The draw prints each defect to stderr as
  `CODE PATH: message`, prints no body and exits 1.
- A repository path such as `skills/hyp-grill/SKILL.md at 1a03ff1f` is no
  local path, and is drawn.

## Line 4: finding and draft holders

- `F-X` is read with `hyp finding list --all`: no such finding is
  `holder-unknown`, a refuted one is `holder-refuted`.
- `draft NAME line-N/EX` is read with `hyp draft path NAME`: no
  `LINE/EX/example.txtar` in that folder is `holder-unknown`.

## Line 5: a Goal line holder carries its words

- The line form is `G-X line-N "WORDS"`. The words are compared, with runs
  of white space as one space, to the words `hyp status G` prints in the
  heading `## line-N (KIND): WORDS`. A difference is `holder-words`, naming
  the Goal, the line and its words now.
- A bare `G-X line-N` is `holder-form`.
- An example holder `G-X line-N/NAME` keeps its form: an example's key is
  fixed, so it carries no words.

## Line 6: what stays refused

- `holder-missing`, `holder-kind`, `holder-unknown` for a Goal or line the
  store does not hold, and `holder-ended` for a Goal closed or landed with no
  select, in that order of checks: unknown, ended, then words.
