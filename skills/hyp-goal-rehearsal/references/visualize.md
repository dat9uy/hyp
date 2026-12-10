# The picks page

Read this for `visualize #N`, for `place #N` with no picks, or when the owner asks for
output choices to pick from. The page shows each choice, and the owner picks there. Get
the judge first, as `SKILL.md` says. Its rules hold here.

Three rules of `SKILL.md` decide what a choice shows. They are in "What a check is, and
what reaches the owner":

- "A look shows the app's own rows";
- "Ask at the level of the want";
- "Ask only with a consequence".

The page holds no pick and no lean.

## The builds

Each choice shows the output of these builds, each by its name:

- **`build`** replies as the Goal wants now.
- **A switched build** is `build` with one source change, such as `s2`. A choice holds one
  for each other output of its question. A variant is a switched build that changes one
  row of the spec, as `SKILL.md` says.
- **H0** is the Goal's starting build. It shows the reply before the Goal, and is never a
  pick. When a land follows the add, H0's output can differ from `build`'s for changes of
  that land. The body then gives the output of the build of the last land, as step 7 of
  "Run a Goal with /goal" in AGENTS.md says. The page still shows H0, because
  `rehearse.py` names that column.

Get them first.

1. **H0.** Run `HYP_STORE=~/.hyp HYP_ACTOR=rehearsal ./judge/hyp get H0BUILD ./h0`, with the H0 build that
   the reply of `status NAME` holds.
2. **`build`.** Without `#N`, it is the trial build of the add. With `#N`, run
   `gh pr view N` in the app's repository. The body gives the actor, the build and each
   choice, and the Goal NAME is the end of the branch `feat/goal-NAME`. `git archive` its
   head commit into a new folder, such as `./cand`, with no binary in it. Get each example
   of the Goal with `HYP_STORE=~/.hyp HYP_ACTOR=rehearsal ./judge/hyp get ID ./ex-ID`. Then the reply of
   `HYP_STORE=~/.hyp HYP_ACTOR=rehearsal ./judge/hyp try ./ex-ID ./cand` must name the build that the body
   names.
3. **Each switched build**, in a folder with its name. With `#N`, it is `build` with the
   change that the body gives it. Make a change of one place with `rehearse.py switch`,
   and a larger change by hand. Without `#N`, make the variants of `SKILL.md`, "A variant
   changes one row of the app's spec". Run `rehearse.py scratch` with them. A variant
   with no land row fails a check, so its row is pinned. A land row that names a variant
   marks a choice. Write a draft of each example of the Goal with `rehearse.py probe`, from
   its `do` steps and its look. Run `rehearse.py choice` with each draft, with `--spec DIR`,
   and with `--checks ./ex-ID` for each example of the Goal. The spec rows must differ in
   the variant's row only. The first draft with a count above 0 gives the call of the
   choice. When each count is 0, list the variant's row as one that no example reaches.
4. **Each other reading of a line.** With `#N`, read the choices of mechanics in the body.
   When one reads a line of the Goal one of two ways, the other reading is a switched
   build. Make it as step 3 says. It needs a choice even when its row gets no variant,
   because then no example reaches it.

## Names

The page names each variant by its row first: the row of the spec that differs, as `build`
and the variant reply it. `choice --spec DIR` finds it. Beside the row, the page names each
example whose check holds the row's name, as `choice --checks` finds them. Then comes the
call: the `$ COMMAND` row of the first call whose rows differ from the rows of `build`. Then
the page gives the first row of that call that moves, with the row of `build` in its place.
The source change comes under them. Another switched build starts at its call. Rows compare
apart from hashes and Goal names, as the count of `choice` does.

- A run decides each part of the name, never your reading. `choice` finds it from the
  replies of the two builds.
- The name holds across builds, because the call is text of the example.
- A look with no `$ COMMAND` row has no call. The page then names the look of the draft.

A switched build can change what the app does while the app's own words read the same.
Such a build is no variant. A run must show this, so give `choice` a spec look with
`--spec DIR`. DIR holds a probe from `rehearse.py probe`, whose look reads the app's own
words. Its `do` steps make the app, as the `do` steps of the Goal's examples do. Its look
calls that app, such as `echo '$ hyp spec'; ./hyp spec`. `choice` tries it on `build` and on
the switched build. The page then states whether that reply is the same on both builds,
with each row that differs. Read that try once: it must show the app's rows. `choice` also
calls two equal failures the same, such as `command not found` with `exit 127`.

## Steps

1. **Write one draft for each choice.** Without `#N`, a variant's draft is the draft of
   step 3 of "The builds" whose call moves. With `#N`, start from the choice's draft in the
   body, under the line it names. When the body quotes the app's rows for the choice,
   start from them too. When the body gives only prose or no line, write the draft with
   `rehearse.py probe`, and name the line you chose. Take its inputs and `do` steps from
   the Goal's examples. Its words state no output, because the look shows it. Its look
   writes `$ COMMAND` before each call, then the app's own rows, as `SKILL.md` says.

   A choice of the body can be a check that failed in the run. It names the example's key
   and its check, with the try output of `build` and of the build of the last land. With
   no land after the add, H0 takes its place. It has no switched build. Write its draft
   with `rehearse.py probe`, from the `do` steps and the look of that example. A pick
   `build` takes the reply of `build` as a new check, as `references/place.md` says. Until
   a place and a withdraw replace the example, its check stands.

   For another switched build, read its source change. Find what it moves: a step, a value
   or an order. Pick an input that reaches that part of the code. The two builds must then
   reply with a row that differs in more than a hash or a Goal name. For example, when the
   change moves the order of two checks, give the input one fault for each check. Each
   build then replies with the refusal of another check. More calls that show more names
   add no difference.

   Keep only the calls that the question and the note need, and drop a call whose reply is
   the same on every build. The page blanks each `build=` and `judge=` hash, and the
   `$ hyp try` row of each side. Each build makes its own hashes, ids and Goal names, so
   the page compares each one by where it first appears. It marks one only where one side
   repeats an earlier value and the other shows a new one. A mark on such a value alone is
   no consequence. A row unlike its partner is marked whole. With fewer calls, the row of
   the choice stands out.

   On a gap line, a check must fail on the last land. When `build` replies to the
   choice's call as the last land does, a pick of `build` gives no gap check. Guard
   Goal kind then refuses its place. So add one more call to the draft's look, on the
   same line. The last land must lack its rows, such as a row that the line adds. The cut
   then keeps one check that fails on the last land and holds the picked rows. A call
   of another line makes a breaking build of that line fail this check too.
2. **Run `rehearse.py choice`** once for each question. Write the calls into one script,
   because zsh does not split a variable into words. A rerun needs `--force`, because
   `choice` refuses an output file that exists. `pick` writes into that file too, so
   `--force` drops the pick that the file held, and names it. Give `choice` `--switched`
   once for each switched build that answers that question otherwise. The page sets them
   side by side under one number, so the owner picks among all of them at once. Never give
   one question two numbers. `--trial` is `build`. `--question` asks at the level of the
   want, as `SKILL.md` says. `--note` gives the consequence: what a reader or a later act
   does differently. Each fact in it is a row that one build replies with and the other
   does not, as "Ask only with a consequence" says. Give `--spec DIR` when the app has a
   look that reads its own words, as "Names" says. For a variant, also give
   `--checks ./ex-ID` for each example of the Goal. When two switched builds of one question reply
   alike, give `choice` one of them, and name the other in `--note`.

   `choice` gives the count of rows that differ apart from hashes and Goal names, and each
   such row. A count of 0 means that the choice has no consequence. Then change the input
   as step 1 says, or send the choice to the builder. `choice` gives the count, the name
   and the result of `--spec` for each switched build.
3. **Write the page** with `rehearse.py page`, and with `--pr N` for a pull request. It
   numbers the choices in the order of the choice files that you give it. Keep that order:
   the place writes the page again from the same files. `page` gives the count and the name
   of each choice again. The count is for your check only. The page does not show it.

   With no choice file, `page` refuses, so the owner gets no page and no pick form. Tell
   the owner that no choice exists. List each row that no example reaches, with its variant.
4. **Check each choice, then give the owner the page.** For each choice, name the row that
   differs, as hyp wrote it, from the output of `page`. Never check from a screenshot of
   the page. A screenshot read can return nothing. The check then passes unseen. Give the
   page and the pick form with no pick in it, with one number for each choice:
   `place #N 1=… 2=…`. Without `#N`, ask for each pick by its number.

When the owner changes the method, write the page again at once, in the new method. Do
not add a question about the change to the old page.

When you make another switched build for a question on the page, add it to that
question's choice, and write the page again. Show the owner its rows only on the page,
never only in chat.

## Done when

- Each land row of a variant has a choice on the page, or its row is listed as one that no
  example reaches.
- Each line that a choice of mechanics of the body reads one of two ways has a choice on
  the page.
- Each choice shows a consequence that a run shows. A choice with none went to the
  builder, as "Ask only with a consequence" says.
- Each choice names a variant by its row first, with the examples that `choice --checks`
  found beside it. Each choice names its switched build by its
  call, its first moved row and its source change, as `choice` found them.
- When the app has a spec look, each choice holds the result of `choice --spec`.
- The page holds no pick and no lean, and your message gives the pick form with no pick
  in it. With no choice, your message says so, and lists each row that no example reaches.
