# The place

Read this for `place #N PICKS`, for picks in the owner's words, for a hit, or for a finer
case of a coarse line. It rehearses a place on a copy of the owner's store, and ends with
the commands that the owner runs. Get the judge first, as `SKILL.md` says. Its rules hold
here.

## Record the picks

1. **Make the choices first** when no choice file exists yet, as `references/visualize.md`
   says.
2. **Record each pick.** A pick `N=WHAT` belongs to choice N on the picks page. Record it
   with `rehearse.py pick CHOICE.json --words TEXT`, as the owner typed it. Write the page
   again from the same choice files, in the same order, so that each number stays. Each
   build of a picked choice with another output than the pick becomes a breaking build of
   its line.
3. **Fold the picks into one trial build** that replies with every pick. Keep the old one
   beside it. With `#N`, it is a copy of `build`. Without `#N`, it is the trial build of
   the add. Add each pick to the patch of that trial build. Make it again from the build
   of the last land, as step 2 of `references/add.md` says, with that build in place of
   H0. With no land after the add, make it again from H0. Take the entry of each picked
   switched build out of the list file. Its `old` text is gone from the new trial build.
   Then run `switch --list` again, since each switched build is a copy.
   - `N=build` takes the output of `build`, so it needs no change.
   - `N=s2` takes the output of switched build s2: add its change.
   - `N="words"` takes an output that no build replies with yet: add a change that gives it.
4. **Show the consequences of the picks.** A pick can reach outputs that no choice showed.
   Look in each call that replies with the same kind of row, and at each two picks that
   touch one output. Read a temp copy of `~/.hyp` with the trial build. When the owner
   states a rule with a pick, try every command against it, `get` and `show` too. A rule
   such as a skip holds both where the store keeps a fact and where each command reads it.
   Before you ask, check two things. When the pick's own words already say the output,
   record it under that pick. When an owner decision already answers it, cite that
   decision. Ask only what neither decides: a new choice on the picks page, with
   `choice --of` naming the pick.

## Names

A new choice names its switched build as the picks page does:

- by its call, the `$ COMMAND` row of its first call whose rows move;
- then by its first moved row;
- then by its source change.

A run decides each part, never your reading. For a new choice of step 4, give `choice` the
spec look with `--spec DIR`, as `references/visualize.md` says. A run then states whether
the reply of the spec look is the same on the switched build and on `build`. On the checks
page, each check of a gap line starts with its call. Each breaking build under it shows
its source change.

## Write and cut the examples

5. **Write each example** from one pick, one hit, or a finer case of a coarse line, with
   the owner's words. Write its look with `rehearse.py probe --key line-N/NAME`. The look
   writes `$ COMMAND` before each call, then the app's own rows, as `SKILL.md` says.
6. **Cut its checks**, as step 4 of `references/add.md`, "Cut the checks", says. The
   folded trial build is `--trial`. On a gap line, H0 breaks each call that it replies to
   otherwise. For each choice, each build with another output of that choice is also a
   `--break`, on the line that its draft names. With a pick of `build`, that is each
   switched build of the choice. Give each one to the cut as `--break line-N=DIR`.
   A relation example on a gap line takes `--relation` only when the Goal has a guard line
   for the members that H0 meets. Lines are fixed at the add. Without such a line, name
   those members under "Not covered" in your message, with the calls that hold them.
7. **Try each example on H0, and on the build of the last land when one follows the add.**
   A gap example must fail on both, and a guard example must be met on H0. Guard Goal kind
   reads only H0. A gap example met on the build of the last land is met by that land
   already, so stop, as `SKILL.md` says.
8. **With `#N`, try each one on `build`.** Show the owner each row of the try. When one
   fails there, try it on a copy of `build` with the fix. This shows that the example can
   be met. The builder writes the real fix.

## Rehearse the place on a copy

9. **Place on a copy.** Copy `~/.hyp` to a temp folder COPY. Make the entry call with
   NAME on COPY, as the actor `owner`: its offers then name COPY. Take its `place` offer
   with DIR. Never take an offer of the status of `~/.hyp` here: it names `~/.hyp`. Show
   the place row or the refusal, then the status of the copy.
10. **Withdraw on the copy.** A placed example can replace another: a coarse one, or one
    whose check failed on `build` when the owner picked `build`. Withdraw the old one on
    the same copy, after the place. The new one takes a new key, such as `KEY-2`, because
    guard Adds only blocks a place that changes an example the Goal holds. Take the
    `withdraw` offer of the same status of COPY. hyp refuses a withdraw that empties a
    line, so the place comes first.
11. **Show the checks page.** `rehearse.py checks-page` writes it from the cut's report,
    the list file, and the words and lines of the reply of status. It shows each line's
    checks as the cut wrote them, and the builds that each one fails on, H0 first. A
    switched build of H0 is named as one, with its source change. A check that no build
    fails is marked "No build fails this check": add its switched build and cut again
    before you show the page. It lists each part that is free for the builder or not checked, and the owner's answers.
    The owner edits or removes checks there. A placed example cannot change: an edited
    check is a new example to place, and the old one is withdrawn.
12. **Give the owner the commands.** Only the owner places and withdraws in `~/.hyp`.
    The entry call with NAME offers `place` and `withdraw` to the owner. Write the `place`
    offer into `place.sh` in the scratch folder as PLACE, with the examples in a folder
    that stays. Then write each `withdraw` offer as WITHDRAW. Each takes
    `"$D/judge/hyp"` for `hyp`. Name it by its absolute path,
    as step 7 of `references/add.md` says for `add.sh`. A place writes result rows too, so
    the script keeps the whole reply in `place-reply.txt` and shows each row up to its
    `judge=` hash. It stops at the first command that exits otherwise than 0:
    ```sh
    D=$(cd "$(dirname "$0")" && pwd)
    cd ROOT || exit 3
    { PLACE &&
      WITHDRAW
    } >"$D/place-reply.txt" 2>&1
    s=$?
    sed 's/\(judge=[0-9a-f]*\): .*/\1/' "$D/place-reply.txt"
    exit $s
    ```
    Status then reads `open no candidate` until the owner starts the `/goal` request
    again, and the builder runs the new examples.

When a line must change, the owner closes the Goal and adds a new one with `--after` the
old add. `rehearse.py scratch` has no `--after`: rehearse that add by hand on a copy.

## Done when

- Each choice and each consequence has the owner's pick, in the owner's words, or waits on
  the picks page.
- Each new choice names its switched build by its call, then its first moved row, then its
  source change.
- Each example failed or was met on H0 as its kind says, and each gap example failed on
  the build of the last land, when a land follows the add.
- The place on the copy gave no refusal, and so did each withdraw of an example that it
  replaces.
- Your message gives the checks page and `place.sh` by its absolute path. The script holds
  the place command and each withdraw command, with the examples in a folder that stays.
  It shows each row up to its `judge=` hash, keeps the whole reply in `place-reply.txt`,
  and stops at the first command that exits otherwise than 0.
