# The picks page

Read this for `visualize #N`, for `place #N` with no picks, or when the owner asks for
output choices to pick from. Before the add, the picks page comes from the rehearse, as
step 5 of `references/add.md` says. After the add, it comes from the `choice` offer of
the Goal, as below. At the end of a landing, take each step below for each Goal of the
landing. `build` is then the head of `landing`, which holds the build of each Goal. Get
the judge first, as `SKILL.md` says. Its section "What a draft is, and what reaches the
owner" decides what a choice shows. The page holds no pick and no lean.

## The builds

Each choice shows the output of these builds, each by its name:

- **`build`**, and **a switched build** for each other output of the question, as
  `SKILL.md`, "Words", says.
- **The last land**, which the `choice` offer names `last-land`, by rule last-land/1. With
  no land after the add, it is H0.

Get them first.

1. **`build`.** Run `gh pr view N` in the app's repository. The body gives the actor, the
   build and each variant, and the Goal NAME is the end of the branch `feat/goal-NAME`.
   `git archive` its head commit into a new folder, such as `./cand`, with no binary in
   it. Make the entry call with NAME, and take the `get` offer of each example. Its
   `event build call:` row gives the Goal's build call. Take the `try` offer with each
   `./ex-ID` and `./cand`, with that build call as `--build`. Its reply must name the
   build that the body names.
2. **Each variant.** The body names each variant s1, s2 and so on, with its source change.
   Make each one from `build`, in a folder with its name. Make a change of one place with
   the `switch` offer, and a larger change by hand. The `variants` offer with NAME and `build`
   replies with each row of `hyp spec` that differs from the last land. Each such row has
   one variant, or the body says why it has none. Take the `try` offer with each example
   on each variant. A variant that fails a check is pinned. For the variants met on every
   example, take the `choice` offer with each example folder, `build` and those variants.
   The first call whose rows it replies for a variant is the call of that variant. When it
   replies no row for a variant, no example reaches its row.
3. **Each other reading of a line.** Read the choices of mechanics in the body. When one
   reads a line of the Goal one of two ways, the other reading is a switched build. Make
   it as step 2 says. It needs a choice even when its row gets no variant, because then no
   example reaches it.

## Names

A choice names a variant by its row first: the row of the spec that differs, as `build`
and the variant reply it. A spec draft finds it: a draft whose one call reads the app's
own words, such as `./hyp spec`. Put it in the folder of the choice, with the key of the
choice's line. The `choice` offer then shows the spec rows that differ, beside the rows of
the Goal's drafts. Then comes the call: the `state call:` row of the first call whose rows
differ from the rows of `build`. Then the `state side` rows of that call, one for each
build. The source change comes in your message, under the page.

- The `choice` offer finds each part of the name from the replies of the builds.
- The name holds across builds, because the call is text of the example.

A switched build can change what the app does while the app's own words read the same.
Such a build is no variant. A run must show this, so give each choice its spec draft. Its
`state choice: none` row under the spec draft says that the app's own words read the same
on each build. Read that reply once: it must show the app's rows, not a refusal.

## Steps

1. **Write one draft for each choice.** Start from the choice's draft in the body, under
   the line it names: its inputs and its calls. When the body quotes the app's rows for
   the choice, start from them too. When the body gives only prose or no line, write the
   draft with the `probe` offer, and name the line you chose. Take its inputs and its
   calls from the Goal's examples. Its words state no output, because its calls show it.

   A choice of the body can be a check that failed in the run. It names the example's key
   and its check, with the try output of `build` and of the build of the last land. It
   has no switched build. Write its draft with the `probe` offer, from the inputs and the
   calls of that example. A pick `build` takes the reply of `build` as a new check, as
   `references/place.md` says. Until a place and a withdraw replace the example, its check
   stands.

   For another switched build, read its source change. Find what it moves: a step, a value
   or an order. Pick an input that reaches that part of the code. The two builds must then
   reply with a row that differs in more than a hash or a Goal name. For example, when the
   change moves the order of two checks, give the input one fault for each check. Each
   build then replies with the refusal of another check. More calls that show more names
   add no difference.

   Keep only the calls that the question needs, and drop a call whose reply is the same on
   every build. The `choice` offer puts each hash, id and Goal name in place before it
   compares two rows, as rule cut/1 says. So a row unlike its partner differs in more than
   a hash. With fewer calls, the row of the choice stands out.

   On a gap line, a check must fail on the last land. When `build` replies to the choice's
   call as the last land does, a pick of `build` gives no gap check. So add one more call
   to the draft, on the same line. The last land must lack its rows, such as a row that the
   line adds. The cut then keeps one check that fails on the last land and holds the
   picked rows. A call of another line makes a breaking build of that line fail this check
   too.
2. **Take the `choice` offer** once for each question, with `--page`. Give it the folder of
   the question's drafts, `build`, and each switched build that answers that question
   otherwise. The page then sets them side by side. Give it the Goal's build call as
   `--build`. When two switched builds of one question reply alike, give it one of them,
   and name the other in your message.

   Its `state call:` and `state side` rows give each row that differs, apart from hashes
   and Goal names. A `state choice: none` row under a draft means no consequence for it:
   change the input as step 1 says, or send the choice to the builder.
3. **Write the page** from the `state page:` rows, as `SKILL.md`, "Resources", says. Give
   the owner one file. At the end of a landing, put the page of each Goal into that file,
   one after another.

   When no draft has a row that differs, tell the owner that no choice exists. List each
   row that no example reaches, with its variant.
4. **Check each choice, then give the owner the page.** For each choice, name the row that
   differs, as hyp wrote it, from the `state side` rows. Never check from a screenshot of
   the page. A screenshot read can return nothing. The check then passes unseen. Give the
   page, the source change of each switched build that it names, and the pick form with no
   pick in it: `place #N line-1/KEY-1=… line-2/KEY-1=…`.

When the owner changes the method, write the page again at once, in the new method. Do
not add a question about the change to the old page.

When you make another switched build for a question on the page, take the `choice` offer
again with it, and write the page again. Show the owner its rows only on the page.

## Done when

- Each variant that every example meets has a choice on the page, or its row is listed as
  one that no example reaches.
- Each line that a choice of mechanics of the body reads one of two ways has a choice on
  the page.
- Each choice shows a consequence that a run shows, or went to the builder.
- Each choice of a variant shows its spec draft, with the row that differs. Your message
  names each example whose check fails on each pinned variant.
- Each switched build that the page names has its source change in your message.
- The page holds no pick and no lean, and your message gives the pick form with no pick
  in it. With no choice, your message says so, and lists each row that no example reaches.
