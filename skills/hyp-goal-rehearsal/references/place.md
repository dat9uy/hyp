# The place

Read this for `place #N PICKS`, for picks in the owner's words, for a hit, or for a finer
case of a coarse line. It rehearses a place on a copy of the owner's store, and ends with
the commands that the owner runs. Get the judge first, as `SKILL.md` says.

## Record the picks

1. **Make the choices first** when no picks page exists yet, as `references/visualize.md`
   says.
2. **Record each pick** in your message, as the owner typed it. A pick `KEY-N=WHAT`
   belongs to call N of the draft KEY on the picks page. Each build of a picked choice
   with another output than the pick becomes a breaking build of its line.
3. **Fold the picks into one trial build** that replies with every pick. Keep the old one
   beside it. With `#N`, it is a copy of `build`. Without `#N`, it is the trial build of
   the add. Add each pick to the patch of that trial build. Make it again from the build
   of the last land, as step 2 of `references/add.md` says, with that build in place of
   H0. With no land after the add, make it again from H0. Take the entry of each picked
   switched build out of the list file. Its `old` text is gone from the new trial build.
   Then remove the list's `dir`, and take the `switch` offer as `switch --list FILE`
   again, since each switched build is a copy.
   - `KEY-N=build` takes the output of `build`, so it needs no change.
   - `KEY-N=s2` takes the output of switched build s2: add its change.
   - `KEY-N="words"` takes an output that no build replies with yet: add a change that
     gives it.
4. **Show the consequences of the picks.** A pick can reach outputs that no choice showed.
   Look in each call that replies with the same kind of row, and at each two picks that
   touch one output. Read a temp copy of `~/.hyp` with the trial build. When the owner
   states a rule with a pick, try every command against it, `get` and `show` too. A rule
   such as a skip holds both where the store keeps a fact and where each command reads it.
   Before you ask, check two things. When the pick's own words already say the output,
   record it under that pick. When an owner decision already answers it, cite that
   decision. Ask only what neither decides: a new choice on the picks page. Name the pick
   that it follows from in your message.

## Names

A new choice names its switched build as `references/visualize.md`, "Names", says:

- by its spec row, when it is a variant;
- then by its call, the `state call:` row of its first call whose rows differ;
- then by its first row that differs;
- then by its source change, in your message.

## Write and cut the examples

5. **Write each example** from one pick, one hit, or a finer case of a coarse line, with
   the owner's words. Write it as a draft with the `probe` offer and `--key line-N/NAME`,
   as `SKILL.md`, "What a draft is", says.
6. **Cut its checks** with the `cut` offer. Give it the folder of the drafts, the folded
   trial build as BUILD, and a breaking build in the place of H0. Give it a new folder too,
   and the Goal's build call as `--build`. It keeps a see for each call whose rows differ on that breaking
   build, by rule cut/3, and a never see of the rows of that build that BUILD does not write, by rule cut/5. On a gap line, the breaking build is H0. On a keep line, it is a
   switched build of H0, and each check must then be met on H0.

   Then take the `try` offer with the cut folder on each other breaking build of its line.
   Each one must fail a check. For each choice, each build with another output of that
   choice is such a breaking build, on the line that its draft names. With a pick of
   `build`, that is each switched build of the choice. When one fails no check, grow the
   draft until a call shows its change, and cut again.

   A relation example on a gap line takes keep checks only when the Goal has a keep line
   for the members that H0 meets. Lines are fixed at the add. Without such a line, name
   those members under "Not covered" in your message, with the calls that hold them.
7. **Try each example on H0, and on the build of the last land when one follows the add.**
   A gap example must fail on both, and a keep example must be met on H0. Guard `Line type`
   reads only H0. A gap example met on the build of the last land is met by that land
   already, so stop, as `SKILL.md` says.
8. **With `#N`, try each one on `build`.** Show the owner each row of the try. When one
   fails there, try it on a copy of `build` with the fix. The builder writes the real fix.

## Rehearse the place on a copy

9. **Place on a copy.** Copy `~/.hyp` to a temp folder COPY. Make the entry call with
   NAME on COPY, as the actor `owner`: its offers then name COPY. Take its `place` offer
   with DIR. Never take an offer of the status of `~/.hyp` here: it names `~/.hyp`. Show
   the place row or the refusal, then the status of the copy.
10. **Withdraw on the copy.** A placed example can replace another: a coarse one, or one
    whose check failed on `build` when the owner picked `build`. Withdraw the old one on
    the same copy, after the place, since guard `Goal lines` blocks a withdraw that empties
    a line. The new one takes a new key, such as `KEY-2`, because of guard `Adds only`.
    Take the `withdraw` offer of the same status of COPY.
11. **Show the checks.** Show the owner each cut example as it stands. Under each check,
    name each build that it fails on, H0 first, from the tries of steps 6 and 7. Name a
    switched build of H0 as one, with its source change. Name each part that is free for
    the builder or not checked. The owner edits or removes checks there. An edited check
    is a new example to place, and the old one is withdrawn.
12. **Give the owner the commands.** When you act for the owner, split them as the
    paragraph after this list says. The entry call with NAME offers `place` and
    `withdraw` to the owner. Write the `place` offer into `place.sh` in the scratch folder
    as PLACE, with the examples in a folder that stays. Then write each `withdraw` offer
    as WITHDRAW. Each takes `"$D/judge/hyp"` for `hyp`. Name it by its absolute path, as
    step 6 of `references/add.md` says for `add.sh`. A place writes run rows too, so the
    script keeps the whole reply in `place-reply.txt` and shows it. It stops at the first
    command that exits otherwise than 0:
    ```sh
    D=$(cd "$(dirname "$0")" && pwd)
    cd ROOT || exit 3
    { PLACE &&
      WITHDRAW
    } >"$D/place-reply.txt" 2>&1
    s=$?
    cat "$D/place-reply.txt"
    exit $s
    ```

When you act for the owner, as "The owner's delegate" of `AGENTS.md` says, split the
script. Put only the place of the owner's picks into `place.sh`, and run it yourself. Put
each withdraw and the place of each hit into `withdraw.sh`, for the owner. Until the owner
runs it, a coarse example that a pick replaces can fail on the new build. The Goal then
has no candidate.

When a line must change, the owner closes the Goal and adds a new one with `--after` the
old add. The `scratch` offer has no `--after`: rehearse that add by hand on a copy.

## Done when

- Each choice and each consequence has the owner's pick, in the owner's words, or waits on
  the picks page.
- Each new choice is named as "Names" says.
- Each cut example fails on each breaking build of its line, and passed the tries of step
  7.
- The place on the copy gave no refusal, and so did each withdraw of an example that it
  replaces.
- Your message gives the checks as step 11 says, and `place.sh` by its absolute path,
  written as step 12 says. When you act for the owner, it gives `withdraw.sh` too.
