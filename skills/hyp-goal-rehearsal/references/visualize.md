# The picks page

Read this for `visualize #N`, for `place #N` with no picks, or when the owner asks for
output choices to pick from. The page shows each choice, and the owner picks there. Get
the judge first, as `SKILL.md` says. Its rules hold here.

Three rules of `SKILL.md`, "What a check is, and what reaches the owner", decide what a
choice shows: "A look prints the app's own lines", "Ask at the level of the want" and
"Ask only with a consequence". The page holds no pick and no lean.

## The builds

Each choice shows the output of three builds, each by its name:

- **`build`** prints what the Goal wants now.
- **A switched build** is `build` with one line changed, such as `s2`.
- **H0** is the Goal's starting build.

Get them first.

1. **H0.** Run `HYP_STORE=~/.hyp ./judge/hyp get H0BUILD ./h0`, with the H0 build that
   `status NAME` prints.
2. **`build`.** Without `#N`, it is the trial build of the add. With `#N`, run
   `gh pr view N` in the app's repository. The body gives the actor, the build and each
   choice, and the Goal NAME is the end of the branch `feat/goal-NAME`. `git archive` its
   head commit into a new folder, such as `./cand`, with no binary in it. Get each example
   of the Goal with `hyp get ID ./ex-ID`. Then `./judge/hyp try ./ex-ID ./cand` must
   print the build that the body names.
3. **Each switched build**, in a folder with its name. With `#N`, it is `build` with the
   change that the body gives it. Make a one-line change with `rehearse.py switch`, and a
   change of more than one line by hand. Without `#N`, make the keeping builds of step 3
   of `references/add.md`, "Make switched builds". Run `rehearse.py scratch` with them. A
   land line that names a keeping build marks a choice. Find its input with
   `rehearse.py search`, which tries each input on both builds. It takes a difference only
   in hashes or Goal names as none. When the search finds no input, name that switched
   build, and say that the search proves nothing.

## Steps

1. **Write one draft for each choice.** With `#N`, start from the choice's draft in the
   body, under the line it names. When the body quotes the app's lines for the choice,
   start from them too. When the body gives only prose or no line, write the draft with
   `rehearse.py probe`, and name the line you chose. Take its inputs and `do` steps from
   the Goal's examples. Its words state no output, because the look shows it. Its look
   prints the app's own lines, as `SKILL.md` says.

   Then read the one-line change of the switched build. Find what it moves: a step, a
   value or an order. Pick an input that reaches that part of the code. The two builds
   must then print a line that differs in more than a hash or a Goal name. For example,
   when the change moves the order of two checks, give the input one fault for each
   check. Each build then prints the refusal of another check. A draft from the body can
   differ in one name only, because a search stops at the first difference. Change the
   input of such a draft. More commands that print more names add no difference.

   Keep only the commands that the question and the note need, and drop a command whose
   output is the same on every build. The page blanks each `build=` and `judge=` hash, and
   each line that starts with `$ `. Each build makes its own hashes, ids and Goal names, so
   the page compares each one by where it first appears. It marks one only where one side
   repeats an earlier value and the other shows a new one. A mark on such a value alone is
   no consequence. A line unlike its partner is marked whole. With fewer commands, the
   line of the choice stands out.
2. **Run `rehearse.py choice`** for each switched build that prints another output.
   `--trial` is `build`. `--question` asks at the level of the want, as `SKILL.md` says.
   `--note` gives the consequence: what a reader or a later act does differently. Each
   fact in it is a line that one build prints and the other does not, as "Ask only with a
   consequence" says. When two switched builds of one choice print the same output, run
   `choice` for one, and name the other in `--note`. `choice` prints the count of lines
   that differ apart from hashes and Goal names, and each such line. A count of 0 means
   that the choice has no consequence. Then change the input as step 1 says, or send the
   choice to the builder.
3. **Write the page** with `rehearse.py page`, and with `--pr N` for a pull request. It
   numbers the choices in the order of the choice files that you give it. Keep that order:
   the place writes the page again from the same files. `page` prints the count of each
   choice again. The count is for your check only. The page does not show it.
4. **Check each choice, then give the owner the page.** For each choice, name the line
   that differs, as hyp printed it, from the lines that `page` printed. Never check from a
   screenshot of the page. A screenshot read can return nothing. The check then passes
   unseen. Give the page and the pick form with no pick in it, with one number for each
   choice: `place #N 1=… 2=…`. Without `#N`, ask for each pick by its number.

When the owner changes the method, write the page again at once, in the new method. Do
not add a question about the change to the old page.

## Done when

- Each land line of a keeping build has a choice on the page, or a search named as proving
  nothing.
- Each choice shows a consequence that a run shows. A choice with none went to the
  builder, as "Ask only with a consequence" says.
- The page holds no pick and no lean, and the reply gives the pick form with no pick in it.
