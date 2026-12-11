#!/usr/bin/env python3
"""Run the mechanical steps of a hyp Goal rehearsal with one judge hyp.

Each step runs the judge and shows its real reply. Python 3 standard
library only; macOS and Linux (hyp runs each example with /bin/sh).

  switch SRC DST --file PATH --old TEXT --new TEXT
      Copy the build folder SRC to the new folder DST and make one source
      change. --old and --new hold no newline. --old names one place of the
      file: the only span between newlines that equals it, or else the only
      part of the file that holds it.
  switch --list FILE
      Make each switched build of the list file (below). When its folder
      exists and an earlier switch --list made it, make each build again.
      An entry is stale when its file lacks its old text, as after the fold
      of its pick. switch --list then names each stale entry, makes no
      build, and exits 2, as for a bad list.
  probe DIR --look TEXT [--do STEP]... [--input PATH=FILE]... [--point PATH=ID]
        [--words TEXT] [--key line-N/NAME]
      Write the draft DIR/KEY.txtar in the example form: its inputs, at most
      one point, its do steps, one look, and no check. KEY is line-1/probe
      unless --key gives it. DIR may exist, but DIR/KEY.txtar must not, so
      one DIR holds the probe of each line. A try shows a probe as an
      unchecked row, with its whole reply under it.
  try --judge HYP --examples DIR BUILD...
      Run `hyp try DIR BUILD` on each build, then write a table of verdicts.
      An example's cell is failed when one of its checks fails.
  cut --judge HYP --examples DIR --trial BUILD --h0 BUILD [--keep BUILD]...
      [--break line-N=BUILD]... [--guard line-N]... [--relation line-N/KEY=line-M]...
      [--store DIR] --out DIR [--report FILE] [--jobs N]
      Cut each line's checks from real replies. A look writes `$ COMMAND`
      before each call, and the cut splits each reply at those rows.
      On a gap line, H0 is the breaking build. Each call whose rows differ
      on H0 gets one check: its `$ COMMAND` row, then its rows up to its
      last row that H0's reply of that call lacks. A --break build of a gap
      line is optional. When no such check fails on it, the cut adds the
      fewest checks that do.
      On a --guard line, a check is output that H0 holds and some --break
      build of its line lacks; the line keeps the fewest such checks.
      With --relation line-N/KEY=line-M, each call of the relation example
      line-N/KEY whose rows H0 also gives becomes a guard check of line-M:
      its `$ COMMAND` row and all its rows. They go to the probe line-M/KEY
      of --out, and the report lists them under line-M as guard checks of
      line-N/KEY, apart from the checks that fail on H0. A --break build of
      line-M is a breaking build of those checks.
      Each check holds on the trial build and on each --keep build, on
      whole words as a see holds. A check keeps its `$ COMMAND` row: for a
      --keep build that lacks it, the check becomes its longest start that
      the build holds. When H0's reply holds that start too, the cut drops
      the check and names its call. Write the probes of DIR with those
      checks, each a see, to --out, then try --out on every build and give
      the verdicts. With --store, each try reads a temp copy of DIR's store.
      --jobs tries that many builds at once (default 1). --list FILE gives
      --trial, --h0, --keep and --break. Each h0_break build of the list is
      a --break build of its line, and each check of any line names it
      among the builds that the check fails on.
  scratch --judge HYP --base H0 --words TEXT --line KIND:TEXT...
          --examples DIR --trial BUILD [--switch BUILD]...
          [--h0-switch line-N=BUILD]... [--store DIR] [--keep DIR] [--new-hyp]
      Add the Goal in a new scratch store, run each build, read status and
      name the build of each land row. With --store, the scratch store
      starts as a copy of DIR, for an example with a point; DIR is only
      read. The store is deleted unless --keep names a new folder. --new-hyp
      goes to the add, for a judge that no earlier owner call names. It also
      gives the Goal's name from the reply of the add. That name holds only
      for the same add: the same words, lines, examples, base, hyp and flags.
      --list FILE gives --trial, --base, --switch and --h0-switch. Each
      break entry of the list names its line: the scratch names each check
      that the entry's build fails and that is not of that line, and then
      exits 1.
  choice --judge HYP --examples DIR --trial BUILD [--switched BUILD]... --h0 BUILD
       --question TEXT [--note TEXT] [--spec DIR] [--checks DIR]... [--of TEXT]
       --out CHOICE.json [--force]
      Try one draft on build, each switched build and H0, and keep their
      replies and each change. --trial is `build`: the build that replies as
      the Goal wants now. Give --switched once for each other output of one
      question, such as two wordings that a decision item and the owner
      name. The page sets them side by side under one number, and the owner
      picks one of them. Each name must differ.
      The page names each switched build by the last part of its
      folder, such as s2. A variant, whose --spec reply differs, then gives
      those rows of build and of the variant. Then comes its call: the
      `$ COMMAND` row of its first call whose rows differ from build's,
      apart from hashes and Goal names.
      Then it gives the first such row, then the source change.
      With no --switched, H0 stands beside build, for a pick that no other
      wording challenges. The page names it H0, the reply before the Goal,
      with no source change and no spec rows. H0 is no pick, because a check
      of a gap line must fail on it: the owner picks build or own words.
      --spec DIR is a probe folder whose look reads the app's own words,
      such as `hyp spec`. A try of it on both builds decides whether that
      reply is the same on the switched build and on build.
      --checks DIR is an examples folder of the Goal, given once for each.
      It needs --spec. For a variant, the page names each example with a
      check row that holds the name of a changed spec row, then its colon.
      The name is the words between the row's kind and its first colon,
      such as Point in `guard Point: ...` or store/3 in `rule store/3: ...`.
      Give, for each switched build, the count of rows that differ between
      `build` and it apart from hashes and Goal names, and each such row. A row that
      differs only in how its values repeat counts as no difference. A count
      of 0 gives a warning: the choice has no consequence. It does not refuse.
      --force replaces an earlier choice file at --out, and names the pick
      that it held as dropped. It refuses a file that is not a choice file.
      Without it, a file at --out exits 2.
  pick CHOICE.json --words TEXT
      Keep the owner's answer, as given, in the choice file.
  page --goal NAME [--app NAME] [--pr N] --out PAGE.html CHOICE.json...
      Write the owner's picks page from the choice files, numbered in the
      order given. The owner picks as N=build, N=NAME of a switched build, or
      N="words". With --pr, `build` is the candidate of /goal pull request N,
      not a trial build. Each choice names each switched build by its call,
      then its first moved row, with the source change under them, and the
      result of --spec when `choice` had it. Give the count and the name of
      each choice as `choice` does. The page does not show the count.
  checks-page --report CUT.json --list FILE --goal NAME --words TEXT
              --line KIND:TEXT... [--answers FILE] --out PAGE.html
      Write the owner's checks page from a cut report: each line, its
      checks, the breaking builds that each check fails on with their
      change, and each part that no breaking build changes. It names a
      switched build of H0 as one, and marks a check that no build fails. --answers is a
      JSON list of {"id", "what", "said", "became"}: the owner's answers.

The list file is JSON. Its paths are relative to its own folder:
  {"trial": DIR, "h0": DIR, "dir": DIR,
   "keep": [{"name", "file", "old", "new"}],
   "break": [{"name", "line": "line-N", "part", "file", "old", "new"}],
   "h0_break": [{"name", "line": "line-N", "part", "file", "old", "new"}],
   "free": [{"line": "line-N", "part", "why"}],
   "unchecked": [{"line": "line-N", "part"}]}
Each build is DIR/NAME. A keep or break build is a copy of trial; an
h0_break build is a copy of h0, for a guard line. A free part is one whose
line gives the rule and leaves its shape to the builder. An unchecked part
has no breaking build yet.

No HYP_ variable of the environment reaches the judge. Only `scratch` and
`cut --store` set HYP_STORE, to a new store or a temp copy. Exit 0 when done;
1 when hyp refuses an act, --old names no single place, or a cut leaves a
--break build that no check fails on or a verdict that its build must not
have; 2 for bad arguments, a bad list or a stale list entry; 3 when the
judge cannot run.
"""
import argparse, difflib, html, json, os, re, shlex, shutil, subprocess, sys, tempfile, unicodedata
from concurrent.futures import ThreadPoolExecutor

PROBE_WORDS = "A probe. It has no check, so a try shows its whole reply."
# A try writes one verdict row for each check, and an unchecked row for a draft with no check.
VERDICT = re.compile(r"^state (met|failed|unchecked) draft (line-\d+/[a-z0-9-]+) pair=\w+ (?:check=\w+ )?build=(\w+) judge=(\w+)", re.M)
# A run writes one run row for each do + look pair, with no verdict.
RUN = re.compile(r"^event run \w+: ran \S+ pair=\w+ build=(\w+)", re.M)
# Status computes one verdict row for each check, build and verdict, by the hyp that reads.
STATUS_VERDICT = re.compile(r"^ +state (met|failed) \S+ (line-\d+/[a-z0-9-]+) pair=\w+ check=(\w+) build=(\w+) judge=\w+", re.M)
CHECK_SECTIONS = ("see", "never see", "see only")
LAND = re.compile(r"hyp land \S+ \S+ # build=(\w+)")
STATE = re.compile(r"^state state: (.+)$", re.M)
ADDED = re.compile(r"^event add \w+: added (\S+) with H0 build=(\w+)", re.M)
HEADER = re.compile(r"^-- .* --$", re.M)


class Fail(Exception):
    def __init__(self, code, msg):
        super().__init__(msg)
        self.code = code


def judge_path(judge):
    p = shutil.which(judge)
    if not p:
        raise Fail(3, f"the judge {judge} cannot run: no such program")
    return p


def hyp(judge, args, store=None, actor="rehearsal"):
    """Run the judge with no HYP_ variable but the ones given; return (output, exit).
    Every call names its actor, a read too: a read is by the actor rehearsal."""
    env = {k: v for k, v in os.environ.items() if not k.startswith("HYP_")}
    if store:
        env["HYP_STORE"] = store
    env["HYP_ACTOR"] = actor
    try:
        r = subprocess.run([judge] + args, env=env, capture_output=True, text=True)
    except OSError as err:
        raise Fail(3, f"the judge cannot run: {err}")
    return r.stdout + r.stderr, r.returncode


def block(args, out, code):
    """One hyp call as a terminal shows it."""
    if out and not out.endswith("\n"):
        out += "\n"
    return f"$ hyp {shlex.join(args)}\n{out}exit {code}\n"


def read_bytes(path):
    with open(path, "rb") as f:
        return f.read()


def new_folder(path, what):
    if os.path.lexists(path):
        raise Fail(2, f"{path} exists; {what} needs a new folder")


# switch

def switch_one(src, dst, file, old, new):
    """Copy src to dst and make one change in file; give the number of the changed span
    between newlines, and its text before and after."""
    if not os.path.isdir(src):
        raise Fail(2, f"{src} is not a folder")
    if not old or "\n" in old or "\n" in new or old == new:
        raise Fail(2, "--old and --new must be two different texts, each with no newline")
    new_folder(dst, "a switched build")
    try:
        spans = read_bytes(os.path.join(src, file)).split(b"\n")
    except OSError:
        raise Fail(2, f"{file} is not a file of {src}")
    o, n = old.encode(), new.encode()
    hits = [i for i, s in enumerate(spans) if s == o]
    parts = [i for i, s in enumerate(spans) for _ in range(s.count(o))]
    if len(hits) == 1:
        i, after = hits[0], n
    elif not hits and len(parts) == 1:
        i = parts[0]
        after = spans[i].replace(o, n)
    else:
        raise Fail(1, f"{file} holds --old in {len(parts)} places; a switch changes exactly one place")
    before = spans[i]
    shutil.copytree(src, dst, symlinks=True)
    spans[i] = after
    with open(os.path.join(dst, file), "wb") as f:
        f.write(b"\n".join(spans))
    return i + 1, before.decode(errors="replace"), after.decode(errors="replace")


NAME = re.compile(r"[a-z0-9][a-z0-9._-]*")
MARK = ".rehearse-list"


def load_list(path):
    """Read a list file; give its folders and builds, with each path relative to the working folder."""
    try:
        with open(path, encoding="utf-8") as f:
            raw = json.load(f)
    except (OSError, ValueError) as err:
        raise Fail(2, f"--list {path}: {err}")
    at = lambda p: os.path.join(os.path.dirname(path), p)
    for k in ("trial", "h0", "dir"):
        if not isinstance(raw.get(k), str) or not raw[k]:
            raise Fail(2, f"--list {path}: {k} must name a folder")
    names, builds = set(), []
    for kind, src in (("keep", "trial"), ("break", "trial"), ("h0_break", "h0")):
        for e in raw.get(kind, []):
            name = e.get("name", "")
            if not NAME.fullmatch(name) or name in names:
                raise Fail(2, f"--list {path}: {kind} entry {name!r} needs a name of its own, of a-z, 0-9, '.', '_' and '-'")
            if kind != "keep" and not re.fullmatch(r"line-\d+", e.get("line", "")):
                raise Fail(2, f"--list {path}: {kind} entry {name} needs \"line\": \"line-N\"")
            for f in ("file", "old", "new"):
                if not isinstance(e.get(f), str):
                    raise Fail(2, f"--list {path}: {kind} entry {name} needs {f}")
            names.add(name)
            builds.append(dict(e, kind=kind, src=at(raw[src]), path=os.path.join(at(raw["dir"]), name)))
    for kind in ("free", "unchecked"):
        for e in raw.get(kind, []):
            if not re.fullmatch(r"line-\d+", e.get("line", "")) or not e.get("part"):
                raise Fail(2, f"--list {path}: each {kind} entry needs \"line\": \"line-N\" and a part")
    return {"trial": at(raw["trial"]), "h0": at(raw["h0"]), "dir": at(raw["dir"]), "builds": builds,
            "free": raw.get("free", []), "unchecked": raw.get("unchecked", [])}


def stale_entries(lst):
    """Each entry of a list whose file lacks its old text, such as after the fold of its pick."""
    stale = []
    for b in lst["builds"]:
        try:
            held = b["old"].encode() in read_bytes(os.path.join(b["src"], b["file"]))
        except OSError:
            stale.append(f"{b['kind']} entry {b['name']} is stale: {b['file']} is not a file of {b['src']}")
            continue
        if not held:
            stale.append(f"{b['kind']} entry {b['name']} is stale: {b['file']} of {b['src']} lacks its old text")
    return stale


def switch_list(path):
    lst = load_list(path)
    stale = stale_entries(lst)
    if stale:
        raise Fail(2, f"--list {path}:\n" + "".join(f"  {s}\n" for s in stale)
                   + "Take each stale entry out of the list file, or give it old text that its file holds.")
    d = lst["dir"]
    if os.path.lexists(d):
        if not os.path.isfile(os.path.join(d, MARK)):
            raise Fail(2, f"{d} exists, and no switch --list made it")
        shutil.rmtree(d)
        print(f"{d}: made again")
    os.makedirs(d)
    with open(os.path.join(d, MARK), "w") as f:
        f.write(f"switch --list {path} made each folder here. The next switch --list makes them again.\n")
    for b in lst["builds"]:
        try:
            i, _, _ = switch_one(b["src"], b["path"], b["file"], b["old"], b["new"])
        except Fail as err:
            raise Fail(err.code, f"{b['name']}: {err}")
        print(f"switched {b['path']}: {b['file']}:{i}")
    print(f"{len(lst['builds'])} switched builds in {d}")


def cmd_switch(a):
    if a.list:
        if a.src or a.dst or a.file or a.old is not None or a.new is not None:
            raise Fail(2, "switch takes --list FILE alone, or SRC DST --file PATH --old TEXT --new TEXT")
        return switch_list(a.list)
    if not (a.src and a.dst and a.file and a.old is not None and a.new is not None):
        raise Fail(2, "switch needs SRC DST --file PATH --old TEXT --new TEXT, or --list FILE")
    i, before, after = switch_one(a.src, a.dst, a.file, a.old, a.new)
    print(f"switched {a.dst}: {a.file}:{i}\n< {before}\n> {after}")


# probe

def no_newline(what, text):
    if not text.strip() or "\n" in text:
        raise Fail(2, f"{what} must hold text and no newline")
    return text


def probe_text(look, do, inputs, words, point=None):
    """A draft in the example form with no check, so a try shows its whole reply."""
    text = f"-- words --\n{words}\n"
    for path, data in inputs:
        if HEADER.search(data):
            raise Fail(2, f"input {path} holds a section header")
        if data and not data.endswith("\n"):
            data += "\n"  # a section ends at a newline
        text += f"-- input/{path} --\n{data}"
    if point:
        path, sep, at = point.partition("=")
        if not sep or not path:
            raise Fail(2, f"--point {point}: write PATH=ID")
        text += f"-- point: {path} --\n{no_newline('--point ID', at)}\n"
    if do:
        text += "-- do --\n" + "".join(no_newline("a --do step", s) + "\n" for s in do)
    return text + f"-- look --\n{no_newline('--look', look)}\n"


def is_probe(text):
    """Whether a draft has no check."""
    return not any(n in CHECK_SECTIONS for n, _ in txtar_sections(text))


PROBE_KEY = re.compile(r"line-[1-9][0-9]*/[a-z0-9][a-z0-9-]{0,39}")


def write_probe(folder, look, do, inputs, words=PROBE_WORDS, point=None, key="line-1/probe"):
    """Write the draft folder/key.txtar, and give its path. A probe never replaces a file."""
    if not PROBE_KEY.fullmatch(key):
        raise Fail(2, f"--key {key}: write line-N/NAME, NAME of a-z, 0-9 and -")
    text = probe_text(look, do, inputs, words, point)
    path = os.path.join(folder, *key.split("/")) + ".txtar"
    if os.path.lexists(path):
        raise Fail(2, f"{path} exists; a probe never replaces a file")
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)
    return path


def read_text(path):
    try:
        with open(path, encoding="utf-8") as f:
            return f.read()
    except (OSError, UnicodeDecodeError) as err:
        raise Fail(2, f"{path} cannot be read as text: {err}")


def cmd_probe(a):
    inputs = []
    for spec in a.input:
        path, sep, src = spec.partition("=")
        if not sep:
            raise Fail(2, f"--input {spec}: write PATH=FILE")
        inputs.append((path, read_text(src)))
    print(f"wrote {write_probe(a.dir, a.look, a.do, inputs, a.words, a.point, a.key)}")


# try

def table(rows):
    widths = [max(len(r[i]) for r in rows) for i in range(len(rows[0]))]
    for r in rows:
        print("  " + "  ".join(c.ljust(w) for c, w in zip(r, widths)).rstrip())


def key_verdicts(out):
    """One verdict for each example of a try: failed when one check fails, met when each is met."""
    got = {}
    for verdict, key, _, _ in VERDICT.findall(out):
        got.setdefault(key, set()).add(verdict)
    return {k: next(v for v in ("failed", "met", "unchecked") if v in vs) for k, vs in got.items()}


def cmd_try(a):
    judge = judge_path(a.judge)
    cells, refused = {}, set()
    for b in a.builds:
        args = ["try", a.examples, b]
        out, code = hyp(judge, args)
        print(block(args, out, code))
        if code != 0:
            refused.add(b)
        for key, verdict in key_verdicts(out).items():
            cells.setdefault(key, {})[b] = verdict
    print("verdicts:")
    rows = [["example"] + a.builds]
    for key in sorted(cells):
        rows.append([key] + [cells[key].get(b, "refused" if b in refused else "-") for b in a.builds])
    if len(rows) == 1:
        rows.append(["(none)"] + ["refused" if b in refused else "-" for b in a.builds])
    table(rows)
    return 1 if refused else 0


# cut

# Each row of a try's output, under its draft row.
OUTPUT = "  event output: "
TRY_HEAD = re.compile(r"^state (met|failed|unchecked) draft (line-(\d+)/[a-z0-9-]+) ")


def replies(rows):
    """{key: rows} of one try: the first block of output rows under each draft's verdict row.

    That verdict row is an unchecked row, or a failed one. Each failed check repeats the rows."""
    out, key = {}, None
    for r in rows:
        m = TRY_HEAD.match(r)
        if m:
            key = m.group(2) if m.group(2) not in out else None
            if key:
                out[key] = []
        elif key and r.startswith(OUTPUT):
            out[key].append(r[len(OUTPUT):])
    return out


def try_blocks(judge, examples, build, store):
    """Try the drafts of examples on build; give {key: output rows} and {key: verdict}."""
    with tempfile.TemporaryDirectory() as tmp:
        s = None
        if store:
            s = os.path.join(tmp, "store")
            shutil.copytree(store, s, symlinks=True)
        out, code = hyp(judge, ["try", examples, build], store=s)
        out = out.replace(tmp, "TMP")
    if code not in (0, 1):
        raise Fail(3, f"hyp try {examples} {build} exits {code}:\n{out}")
    return replies(out.splitlines()), key_verdicts(out)


def segments(rows):
    """Split a reply at its `$ COMMAND` rows: [(call, n, rows)].

    call is the `$ ` row, or None for the rows before the first one. n counts the earlier
    segments whose call reads the same apart from hashes and Goal names, so that two builds
    that make their own ids still pair each call."""
    segs, n = [], {}
    for r in rows:
        call = r if r.startswith("$ ") else None
        if call or not segs:
            k = plain(call) if call else None
            segs.append((call, n.get(k, 0), []))
            n[k] = n.get(k, 0) + 1
        if not call:
            segs[-1][2].append(r)
    return segs


def by_call(segs):
    """{(call apart from hashes and Goal names, n): rows} of segments."""
    return {(plain(c) if c else None, i): rows for c, i, rows in segs}


def call_cut(probes):
    """The checks of a gap line, one for each call whose rows differ on H0.

    probes: [(key, trial, keeps, h0, {break: rows})], each masked. A check is the call's `$ `
    row, then its rows up to its last row that H0's reply of that call lacks. It must hold on
    each keeping build as a see holds. For a keeping build that lacks it, the check becomes
    its longest start that the build holds, so it keeps its `$ ` row. A run cut from the
    middle would lose the call, and its rows could then be met under another call. When H0's
    reply holds that start too, the check is dropped. Give [(key, check, the builds it fails
    on)], with H0 first, and [(key, call, why)] for each dropped check."""
    checks, dropped = [], []
    for key, t, ks, h0, bs in probes:
        theirs = by_call(segments(h0))
        for call, i, rows in segments(t):
            other = theirs.get((plain(call) if call else None, i), [])
            lack = [j for j, r in enumerate(rows) if r not in other]
            if not lack:
                continue
            c = "\n".join(([call] if call else []) + rows[:lack[-1] + 1])
            for kl in ks:
                if c and not seen(c, kl):
                    c = common_start(c, kl) if call else common_run(c, ["\n".join(kl)]).strip()
            if call and not c.startswith(call):
                dropped.append((key, call, "a keeping build changes its `$` row"))
                continue
            if call and seen(c, h0):
                dropped.append((key, call, "the keeping builds hold no start of it that H0's reply lacks"))
                continue
            if (c and any(map(is_word, c)) and not seen(c, h0)
                    and all((key, c) != (k, x) for k, x, _ in checks)):
                checks.append((key, c, ["H0"] + sorted(b for b, bl in bs.items() if not seen(c, bl))))
    return checks, dropped


def relation_checks(probe, breaks):
    """The guard checks of a relation example: one for each call whose rows H0 also gives.

    probe: (key, trial, keeps, h0, _), each masked; breaks: {break: rows} of the relation's
    line. A check is the call's `$ ` row and all its rows. A keeping build cuts it down as in
    call_cut, so it keeps its `$ ` row. A check that H0's reply does not hold is left out.
    Give [(check, the breaking builds it fails on)]."""
    key, t, ks, h0, _ = probe
    theirs, checks = by_call(segments(h0)), []
    for call, i, rows in segments(t):
        k = (plain(call) if call else None, i)
        if not call or k not in theirs or any(r not in theirs[k] for r in rows):
            continue
        c = "\n".join([call] + rows)
        for kl in ks:
            if not seen(c, kl):
                c = common_start(c, kl)
        if not c.startswith(call) or not seen(c, h0) or any(c == x for x, _ in checks):
            continue
        checks.append((c, sorted(b for b, bl in breaks.items() if not seen(c, bl))))
    return checks


def toks(s):
    return [x for x in re.split(r"(\s+|=|:|,)", s) if x]


def is_word(ch):
    """A word rune as hyp reads one: a letter, a digit, _ or -."""
    cat = unicodedata.category(ch)
    return cat[0] == "L" or cat == "Nd" or ch in "_-"


def whole_words(s, text):
    """Whether text is in s with no word running on past either end, as a see holds.

    An end of text that is no word rune needs nothing next to it."""
    if not text:
        return False
    first, last, i = is_word(text[0]), is_word(text[-1]), 0
    while True:
        at = s.find(text, i)
        if at < 0:
            return False
        end = at + len(text)
        if (at == 0 or not first or not is_word(s[at - 1])) and (end == len(s) or not last or not is_word(s[end])):
            return True
        i = at + 1


def seen(text, rows):
    """Whether the reply of rows holds text as a see holds it."""
    return whole_words("\n".join(rows) + "\n", text)


def masked(keys, rows):
    for k in sorted(keys):
        rows = [re.sub(rf"\b{k}=[0-9a-f]{{12}}", f"{k}=H", r) for r in rows]
    return rows


def mask_keys(trial, keep):
    """Each KEY whose 12-hex value after KEY= a keeping build changes."""
    keys = set()
    for key, t in trial.items():
        k = keep.get(key, [])
        for op, i1, i2, j1, j2 in difflib.SequenceMatcher(a=t, b=k, autojunk=False).get_opcodes():
            if op == "replace":
                for x, y in zip(t[i1:i2], k[j1:j2]):
                    keys |= {m.group(1) for m in re.finditer(r"([a-z]+)=([0-9a-f]{12})", x) if m.group(0) not in y}
    return keys


def common_run(text, rows):
    """The longest run of text's tokens that one of rows holds."""
    best, tt = "", toks(text)
    for r in rows:
        tr = toks(r)
        m = difflib.SequenceMatcher(a=tt, b=tr, autojunk=False).find_longest_match(0, len(tt), 0, len(tr))
        run = "".join(tt[m.a:m.a + m.size]).strip(" ,:")
        if len(run) > len(best) and seen(run, [r]):
            best = run
    return best


def common_start(text, rows):
    """The longest start of text, cut at the end of a token, that the reply of rows holds."""
    tt = toks(text)
    for n in range(len(tt), 0, -1):
        run = "".join(tt[:n]).rstrip(" ,:\n\t")
        if run and seen(run, rows):
            return run
    return ""


def line_cut(probes, guard):
    """probes: [(key, trial, keeps, h0, {break: rows})], each masked. Give checks and the uncaught breaks."""
    cands, kills = [], {}

    def keep(c, key, h0, bs):
        if not c or not any(map(is_word, c)) or (key, c) in kills or seen(c, h0) != guard:
            return
        k = {b for b, bl in bs.items() if not seen(c, bl)}
        if k:
            cands.append((key, c)); kills[(key, c)] = k

    def cover(pool, left, picked):
        while left:
            best = max(pool, key=lambda x: len(kills[x] & left), default=None)
            if best is None or not kills[best] & left:
                return
            picked.append(best); left -= kills[best]

    left = set().union(*(set(bs) for *_, bs in probes)) if probes else set()
    for key, t, ks, h0, bs in probes:
        for r in t:
            c = r
            for kl in ks:
                if c and not seen(c, kl):
                    c = common_run(c, kl)
            keep(c, key, h0, bs)
    picked = []
    cover(list(cands), left, picked)
    if left:
        start = len(cands)
        for key, t, ks, h0, bs in probes:
            for a, b in zip(t, t[1:]):
                ta, tb = toks(a), toks(b)
                ws = sorted(("".join(ta[i:]).lstrip() + "\n" + "".join(tb[:j]).rstrip()
                             for i in range(len(ta)) for j in range(1, len(tb) + 1)), key=len, reverse=True)
                for c in ws:
                    if all(seen(c, kl) for kl in ks):
                        keep(c, key, h0, bs)
                        break
        cover(cands[start:], left, picked)
    for x in list(picked):
        if kills[x] <= set().union(*(kills[y] for y in picked if y != x)):
            picked.remove(x)
    return [(key, c, sorted(kills[(key, c)])) for key, c in picked], sorted(left)


MASK_OUT = ".rehearse-out"


def mask_look(look, keys):
    """One look that writes what look writes, with the 12-hex value after each KEY= masked as KEY=H.

    It keeps the look's exit code, so the reply still ends with the same exit row."""
    pat = "s/(" + "|".join(sorted(keys)) + ")=[0-9a-f]{12}/\\1=H/g"
    look = look.rstrip().rstrip(";").rstrip()
    group = f"{{ {look} }}" if look.endswith("&") else f"{{ {look}; }}"
    return f"{group} >{MASK_OUT} 2>&1; c=$?; sed -E '{pat}' {MASK_OUT}; exit $c"


def cut_probe(text, checks, keys):
    """The probe text with its look masked and each check added as a see."""
    if not is_probe(text):
        raise Fail(2, "a probe for the cut must have no check")
    head, sep, rest = text.rpartition("\n-- look --\n")
    if not sep or HEADER.search(rest):
        raise Fail(2, "a probe for the cut must end with its look section")
    look = rest.rstrip("\n")
    if keys:
        look = mask_look(look, keys)
    return head + sep + look + "\n" + "".join(f"-- see --\n{c}\n" for c in checks)


def cmd_cut(a):
    judge = judge_path(a.judge)
    if a.list:
        lst = load_list(a.list)
        a.trial, a.h0 = a.trial or lst["trial"], a.h0 or lst["h0"]
        a.keep += [b["path"] for b in lst["builds"] if b["kind"] == "keep"]
        a.breaks += [f"{b['line']}={b['path']}" for b in lst["builds"] if b["kind"] in ("break", "h0_break")]
    if not a.trial or not a.h0:
        raise Fail(2, "cut needs --trial and --h0, or --list")
    # A switched build of H0 breaks its own line, and each check of any line names it when it fails there.
    h0_breaks = [b["path"] for b in lst["builds"] if b["kind"] == "h0_break"] if a.list else []
    breaks = {}
    for spec in a.breaks:
        n, sep, b = spec.partition("=")
        if not sep or not re.fullmatch(r"line-\d+", n):
            raise Fail(2, f"--break {spec}: write line-N=BUILD")
        breaks.setdefault(b, set()).add(int(n[5:]))
    guards = {int(g[5:]) for g in a.guard if re.fullmatch(r"line-\d+", g)}
    if len(guards) != len(a.guard):
        raise Fail(2, "--guard takes line-N")
    relations = {}
    for spec in a.relation:
        m = re.fullmatch(r"(line-(\d+)/([a-z0-9-]+))=line-(\d+)", spec)
        if not m or m.group(2) == m.group(4):
            raise Fail(2, f"--relation {spec}: write line-N/KEY=line-M, with M not N")
        src, dst = m.group(1), f"line-{m.group(4)}/{m.group(3)}"
        if not os.path.isfile(os.path.join(a.examples, src + ".txtar")):
            raise Fail(2, f"--relation {spec}: {a.examples} has no example {src}")
        if os.path.exists(os.path.join(a.examples, dst + ".txtar")) or dst in relations.values():
            raise Fail(2, f"--relation {spec}: {dst} is already an example")
        relations[src] = dst
    new_folder(a.out, "a cut")
    builds = [a.trial, a.h0] + a.keep + list(breaks)
    every = list(dict.fromkeys(builds))
    with ThreadPoolExecutor(max_workers=max(1, a.jobs)) as pool:
        outs = dict(zip(every, pool.map(lambda b: try_blocks(judge, a.examples, b, a.store), every)))
    trial = outs[a.trial][0]
    keys = set()
    for k in a.keep:
        keys |= mask_keys(trial, outs[k][0])
    print("mask: " + (" ".join(f"{k}=H" for k in sorted(keys)) or "none"))
    m = lambda b, key: masked(keys, outs[b][0].get(key, []))
    report, uncaught = {}, []
    for n in sorted({int(k.split("/")[0][5:]) for k in list(trial) + list(relations.values())}):
        probes = [(key, m(a.trial, key), [m(k, key) for k in a.keep], m(a.h0, key),
                   {b: m(b, key) for b, ns in breaks.items() if n in ns})
                  for key in sorted(trial) if key.startswith(f"line-{n}/")]
        dropped = []
        if n in guards:
            checks, left = line_cut(probes, True)
        else:
            # H0 breaks each call it replies to otherwise. A breaking build that those checks
            # miss gets the fewest more checks, cut as on a line with breaking builds alone.
            checks, dropped = call_cut(probes)
            caught = {b for *_, f in checks for b in f}
            more, left = line_cut([(k, t, ks, h0, {b: bl for b, bl in bs.items() if b not in caught})
                                   for k, t, ks, h0, bs in probes], False)
            bs_of = {k: bs for k, *_, bs in probes}
            checks += [(k, c, ["H0"] + sorted(b for b, bl in bs_of[k].items() if not seen(c, bl)))
                       for k, c, _ in more]
        checks = [(k, c, f, None) for k, c, f in checks]
        for src, dst in sorted(relations.items()):
            if dst.startswith(f"line-{n}/"):
                rel = (src, m(a.trial, src), [m(k, src) for k in a.keep], m(a.h0, src), None)
                bs = {b: m(b, src) for b, ns in breaks.items() if n in ns}
                checks += [(dst, c, f, src) for c, f in relation_checks(rel, bs)]
        checks = [(k, c, [x for x in f if x == "H0"] + sorted(
                      {x for x in f if x != "H0"} | {b for b in h0_breaks if not seen(c, m(b, o or k))}), o)
                  for k, c, f, o in checks]
        report[f"line-{n}"] = {"kind": "guard" if n in guards or not probes else "gap",
                               "checks": [dict({"probe": k, "text": c, "fails_on": f}, **({"of": o} if o else {}))
                                          for k, c, f, o in checks],
                               "uncaught": left}
        print(f"\nline-{n}: {len(checks)} checks")
        if not checks and not dropped:
            print("  no check: " + ("a guard line takes its checks from its --break builds"
                                    if n in guards else "no call of its probes replies otherwise on H0"))
        for key, call, why in dropped:
            print(f"  {key}: no check for {call}: {why}")
        for key, c, f, of in checks:
            head = f"{key}, a guard check of {of}, which H0 meets" if of else key
            print(f"  {head}: " + c.replace("\n", "\n    | ") + f"\n    fails on: {', '.join(f) or 'no breaking build'}")
        for b in left:
            same = all(outs[b][0].get(k) == trial.get(k) for k, *_ in probes)
            why = "its output is the same as the trial build's" if same else "no output row holds what it changes"
            print(f"  no check fails on {b}: {why}")
            uncaught.append(f"line-{n} {b}")
    for root, _, files in os.walk(a.examples):
        for f in files:
            src = os.path.join(root, f)
            key = os.path.relpath(src, a.examples)[:-len(".txtar")] if f.endswith(".txtar") else None
            mine = [c["text"] for c in report.get(key.split("/")[0], {}).get("checks", [])
                    if c["probe"] == key and "of" not in c] if key else []
            if not mine:
                if key:
                    print(f"no check: {key} is left out of {a.out}")
                continue
            dst = os.path.join(a.out, os.path.relpath(src, a.examples))
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            with open(dst, "w", encoding="utf-8") as fh:
                fh.write(cut_probe(read_text(src), mine, keys))
    for src, dst in sorted(relations.items()):
        mine = [c["text"] for c in report[dst.split("/")[0]]["checks"] if c["probe"] == dst]
        if not mine:
            print(f"no check: {dst} is left out of {a.out}")
            continue
        out = os.path.join(a.out, dst + ".txtar")
        os.makedirs(os.path.dirname(out), exist_ok=True)
        with open(out, "w", encoding="utf-8") as fh:
            fh.write(cut_probe(read_text(os.path.join(a.examples, src + ".txtar")), mine, keys))
    os.makedirs(a.out, exist_ok=True)  # a cut that keeps no check still gets its verdicts and mismatches
    print("\nverdicts of the cut:")
    rows, bad = [["build"] + sorted(report)], []
    with ThreadPoolExecutor(max_workers=max(1, a.jobs)) as pool:
        tried = dict(zip(every, pool.map(lambda b: try_blocks(judge, a.out, b, a.store)[1], every)))
    for b in every:
        v = tried[b]
        row = [b]
        for ln in sorted(report):
            got = {x for k, x in v.items() if k.startswith(ln + "/")}
            cell = "failed" if "failed" in got else "met" if got else "-"
            n = int(ln[5:])
            must = ("met" if b in [a.trial] + a.keep else
                    ("met" if report[ln]["kind"] == "guard" else "failed") if b == a.h0 else
                    "failed" if n in breaks.get(b, set()) else None)
            if must and cell != must:
                bad.append(f"{b} {ln}: {cell}, must be {must}")
                cell += "!"
            row.append(cell)
        rows.append(row)
    table(rows)
    print("mismatches: " + ("; ".join(bad) or "none"))
    if a.report:
        with open(a.report, "w") as fh:
            json.dump({"judge": "hyp " + hyp(judge, ["version"])[0].split()[-1], "trial": a.trial, "h0": a.h0,
                       "builds": len(every), "mask": sorted(keys), "keep": a.keep, "lines": report,
                       "verdicts": rows, "mismatches": bad}, fh, indent=1)
    return 1 if uncaught or bad else 0


# scratch

def owner_stores():
    stores = {os.path.realpath(os.path.expanduser("~/.hyp"))}
    if os.environ.get("HYP_STORE"):
        stores.add(os.path.realpath(os.path.expanduser(os.environ["HYP_STORE"])))
    return stores


def cmd_scratch(a):
    judge = judge_path(a.judge)
    if a.list:
        lst = load_list(a.list)
        a.trial, a.base = a.trial or lst["trial"], a.base or lst["h0"]
        a.switch += [b["path"] for b in lst["builds"] if b["kind"] in ("keep", "break")]
        a.breaks = {b["path"]: b["line"] for b in lst["builds"] if b["kind"] == "break"}
        a.h0_switch += [f"{b['line']}={b['path']}" for b in lst["builds"] if b["kind"] == "h0_break"]
    if not a.trial or not a.base:
        raise Fail(2, "scratch needs --trial and --base, or --list")
    kinds = {f"line-{i}": ln.split(":", 1)[0].strip() for i, ln in enumerate(a.line, 1)}
    h0_switches = []
    for spec in a.h0_switch:
        line, sep, path = spec.partition("=")
        if not sep or kinds.get(line) != "keep":
            raise Fail(2, f"--h0-switch {spec}: write line-N=BUILD, with N a keep line")
        h0_switches.append((line, path))
    tmp = None
    if a.keep:
        if os.path.realpath(a.keep) in owner_stores():
            raise Fail(2, f"{a.keep} is the owner's store; a rehearsal never runs there")
        new_folder(a.keep, "a scratch store")
        store = os.path.abspath(a.keep)
    else:
        tmp = tempfile.mkdtemp(prefix="hyp-rehearsal-")
        store = os.path.join(tmp, "store")
    if a.store:
        if not os.path.isdir(a.store):
            raise Fail(2, f"--store {a.store} is not a folder")
        shutil.copytree(a.store, store, symlinks=True)
        print(f"The scratch store starts as a copy of {a.store}.")
    else:
        # A store is a folder that holds an events folder, as hyp init makes it.
        os.makedirs(os.path.join(store, "events"), exist_ok=True)
    try:
        return scratch(a, judge, store, kinds, h0_switches)
    finally:
        if tmp:
            shutil.rmtree(tmp, ignore_errors=True)
            print("\nThe scratch store is deleted.")
        else:
            print(f"\nThe scratch store is kept at {a.keep}. No one keeps it as a want.")


def scratch(a, judge, store, kinds, h0_switches):
    args = ["add", "--base", a.base, "--words", a.words]
    for ln in a.line:
        args += ["--line", ln]
    args += ["--examples", a.examples] + (["--new-hyp"] if a.new_hyp else [])
    out, code = hyp(judge, args, store, "owner")
    print(block(args, out, code))
    if code != 0:
        print("The add was refused, so no build ran. The refusal above is what to show.")
        return code
    m = ADDED.search(out)
    h0 = m.group(2) if m else None
    named = m.group(1) if m else None
    breaks = getattr(a, "breaks", {})
    builds = [("trial build", a.trial, None)] + [("switched build", s, None) for s in a.switch]
    builds += [("switched build of H0", p, line) for line, p in h0_switches]
    ran = []
    for role, path, line in builds:
        args = ["run", named, path]
        out, code = hyp(judge, args, store, "rehearsal")
        print(block(args, out, code))
        runs = RUN.findall(out)
        ran.append({"role": role, "path": path, "line": line, "code": code,
                    "of": breaks.get(path) if role == "switched build" else None,
                    "hash": runs[0] if runs else None})
    args = ["status", named]
    out, code = hyp(judge, args, store, "rehearsal")
    print(block(args, out, code))
    verdicts = STATUS_VERDICT.findall(out)
    for r in ran:
        mine = [v for v in verdicts if r["hash"] and v[3] == r["hash"] and v[0] == "failed"]
        r["failed"] = list(dict.fromkeys(v[1] for v in mine))
        r["checks"] = [(v[1], v[2]) for v in mine]
    state = STATE.search(out)
    lands = LAND.findall(out)
    print("== the rehearsal")
    print(f"state: {state.group(1) if state else 'no state row'}")
    print(f"H0: build={h0}")
    print(f"name: {named or 'not found'}" + (" (from the reply of the add; it holds only for this add, on this store, base and hyp)" if named else ""))
    name = lambda r: f"{r['role']} {r['path']}, build={r['hash']}"
    print("land rows:")
    for r in ran:
        if r["hash"] in lands:
            tail = "" if r["role"] == "trial build" else ": the examples do not separate it from the trial build"
            print(f"  {name(r)}{tail}")
    for h in lands:
        if not any(r["hash"] == h for r in ran):
            print(f"  build={h}: no build of this rehearsal")
    print("no land row:")
    for r in ran:
        if r["hash"] in lands:
            continue
        if r["code"] != 0:
            print(f"  {r['role']} {r['path']}: the run exited {r['code']}")
        elif not r["hash"]:
            print(f"  {r['role']} {r['path']}: no new run; its bytes match a build that ran before")
        else:
            print(f"  {name(r)}: failed {', '.join(r['failed']) or 'nothing'}")
    keeps = [ln for ln, k in kinds.items() if k == "keep"]
    if keeps:
        print("keep lines:")
    for ln in keeps:
        mine = [r for r in ran if r["line"] == ln]
        if not mine:
            print(f"  {ln}: no switched build of H0")
        for r in mine:
            hit = [k for k in r["failed"] if k.startswith(ln + "/")]
            if hit:
                print(f"  {ln}: {name(r)}: failed {', '.join(hit)}")
            else:
                print(f"  {ln}: {name(r)}: no example of {ln} failed; nothing shows that its keep check can fail")
    outside = [(r, key, check) for r in ran if r["of"] for key, check in r["checks"]
               if not key.startswith(r["of"] + "/")]
    if outside:
        print("failed outside its line:")
    for r, key, check in outside:
        print(f"  {r['role']} {r['path']} of {r['of']}, build={r['hash']}: failed {key} check={check}")
    return 1 if outside else 0


# choice

def draft_files(folder):
    files = []
    for root, _, names in os.walk(folder):
        for n in names:
            p = os.path.join(root, n)
            files.append({"path": os.path.relpath(p, folder), "text": read_text(p)})
    return sorted(files, key=lambda f: f["path"])


def tree(folder):
    out = {}
    for root, _, names in os.walk(folder):
        for n in names:
            p = os.path.join(root, n)
            if os.path.isfile(p) and not os.path.islink(p):
                out[os.path.relpath(p, folder)] = p
    return out


def change(a, b):
    """The source change from folder a to folder b: each file:N, then the text before and after."""
    if not (os.path.isdir(a) and os.path.isdir(b)):
        return ["The two builds are not both folders, so no change is shown."]
    ta, tb, out = tree(a), tree(b), []
    for rel in sorted(set(ta) | set(tb)):
        if rel not in tb:
            out.append(f"only in A: {rel}")
            continue
        if rel not in ta:
            out.append(f"only in B: {rel}")
            continue
        x, y = read_bytes(ta[rel]), read_bytes(tb[rel])
        if x == y:
            continue
        try:
            xs, ys = x.decode().split("\n"), y.decode().split("\n")
        except UnicodeDecodeError:
            out.append(f"{rel}: the bytes differ")
            continue
        for op, i1, i2, j1, j2 in difflib.SequenceMatcher(None, xs, ys, autojunk=False).get_opcodes():
            if op != "equal":
                out.append(f"{rel}:{i1 + 1}")
                out += ["< " + s for s in xs[i1:i2]] + ["> " + s for s in ys[j1:j2]]
    return out


def cmd_choice(a):
    judge = judge_path(a.judge)
    dropped = None
    if os.path.lexists(a.out):
        if not a.force:
            raise Fail(2, f"{a.out} exists; give --force to try the choice again")
        dropped = load_choice(a.out).get("pick")  # refuses a file that is not a choice file
    if not os.path.isdir(a.examples):
        raise Fail(2, f"{a.examples} is not a folder")
    if a.checks and not a.spec:
        raise Fail(2, "--checks needs --spec: a check names a row of the spec look")
    for d in a.checks:
        if not os.path.isdir(d):
            raise Fail(2, f"--checks {d} is not a folder")
    out, _ = hyp(judge, ["version"])
    version = out.split()
    sides = {}
    # With no --switched, H0 takes the place of the switched build: one try of H0 serves both.
    switched = [b for b in a.switched if b != a.h0]
    keys = [chr(ord("B") + i) for i in range(len(switched))]
    names = {"A": "build", "B": "H0", "H0": "H0"}
    names.update({k: switched_name(b) for k, b in zip(keys, switched)})
    dup = [n for n in set(names[k] for k in keys) if [names[k] for k in keys].count(n) > 1]
    if dup or "build" in [names[k] for k in keys] or "H0" in [names[k] for k in keys]:
        raise Fail(2, "each switched build needs a name of its own, not build or H0; rename its folder")
    tries = [("A", a.trial)] + list(zip(keys, switched)) + [("H0", a.h0)]
    for key, build in tries:
        args = ["try", a.examples, build]
        out, code = hyp(judge, args)
        print(f"== {names[key]}\n{block(args, out, code)}")
        m = VERDICT.search(out)
        sides[key] = {"build": build, "hash": m.group(3) if m else None, "judge": m.group(4) if m else None,
                      "lines": block(args, out, code)}
    if not switched:
        sides["B"] = dict(sides["H0"])
    draft = draft_files(a.examples)

    def alt(key, build):
        # H0 differs from build by design, so its spec rows teach nothing.
        spec = spec_of(judge, a.spec, a.trial, build) if a.spec and switched else None
        return {"key": key, "change": change(a.trial, build) if switched else [],
                "name": call_name(judge, draft, sides, a.trial, build, key), "spec": spec,
                "lines": naming_checks(a.checks, spec) if a.checks and spec and not spec["same"] else None}
    alts = [alt(k, b) for k, b in zip(keys, switched)] or [alt("B", a.h0)]
    # The first switched build keeps the fields of a choice file with one; each other one goes in more.
    first = alts[0]
    rec = {"question": a.question, "note": a.note, "of": a.of or None, "pick": None,
           "judge": version[-1] if len(version) > 1 else None,
           "draft": draft, "change": first["change"], "sides": sides,
           "name": first["name"], "spec": first["spec"], "lines": first["lines"], "more": alts[1:]}
    with open(a.out, "w", encoding="utf-8") as f:
        json.dump(rec, f, indent=1, ensure_ascii=False)
        f.write("\n")
    if not switched:
        print("change: none; H0 stands beside build as the reply before the Goal, and is no pick")
    for x in alts:
        k = x["key"]
        if switched:
            print(f"change, {names[k]} against build:\n" + "\n".join("  " + s for s in x["change"]))
        show_differs(rec, names, key=k)
        print(name_text(x["name"], names, k))
        if x["spec"]:
            print(spec_text(x["spec"], names, k))
        if x["lines"] is not None:
            print("checks that name its row: " + (", ".join(x["lines"]) or "none"))
    print(f"wrote {a.out}")
    if dropped:
        print(f"dropped pick: {dropped}")


def call_name(judge, draft, sides, trial, switched, key="B"):
    """The name of a switched build, from the whole replies of build and of it.

    A draft with a check gives no rows where it is met, so its probe form is tried again."""
    looks = {re.sub(r"\.txtar$", "", f["path"]): look_of(f["text"]) for f in draft}
    if all(is_probe(f["text"]) for f in draft):
        return moved(replies(sides["A"]["lines"].splitlines()), replies(sides[key]["lines"].splitlines()), looks)
    with tempfile.TemporaryDirectory() as tmp:
        for f in draft:
            p = os.path.join(tmp, f["path"])
            os.makedirs(os.path.dirname(p), exist_ok=True)
            with open(p, "w", encoding="utf-8") as fh:
                fh.write(without_checks(f["text"]))
        return moved(replies(hyp(judge, ["try", tmp, trial])[0].splitlines()),
                     replies(hyp(judge, ["try", tmp, switched])[0].splitlines()), looks)


def spec_of(judge, folder, trial, switched):
    """Try the spec look of folder on build and on the switched build; keep whether its reply is the same."""
    if not os.path.isdir(folder):
        raise Fail(2, f"--spec {folder} is not a folder")
    files = draft_files(folder)
    if not files or not all(is_probe(f["text"]) for f in files):
        raise Fail(2, f"--spec {folder} must hold probes with no check, so that a try gives the whole reply")
    rows = {}
    for side, build in (("A", trial), ("B", switched)):
        out, code = hyp(judge, ["try", folder, build])
        if code != 0:
            raise Fail(1, f"the try of --spec was refused on {build}:\n{out}")
        rows[side] = [r for r in out.splitlines() if r.startswith(OUTPUT)]
    n, ra, rb = differs(rows["A"], rows["B"])
    cut = lambda rs: [r[len(OUTPUT):] for r in rs]
    return {"look": "; ".join(look_of(f["text"]) for f in files), "same": n == 0,
            "build": cut(ra), "switched": cut(rb)}


# The name of a spec row: the words between its kind and its first colon, such as Point or store/3.
ROW_NAME = re.compile(r"^\S+ ([^:]+):")


def check_rows(text):
    """The rows of each check section of an example."""
    out, keep = [], False
    for s in text.splitlines():
        if HEADER.match(s):
            keep = s.strip()[3:-3] in CHECK_SECTIONS
        elif keep:
            out.append(s)
    return out


def naming_checks(folders, spec):
    """Each example, as line-N/KEY, with a check row that holds the name of a changed spec row,
    then its colon. A row that names a state with no colon after it is not found."""
    names = {m.group(1) for r in spec["build"] + spec["switched"] for m in [ROW_NAME.match(r)] if m}
    pats = [re.compile(r"(?:^|\s)" + re.escape(n) + ":") for n in sorted(names)]
    found = set()
    for folder in folders:
        for f in draft_files(folder):
            m = re.search(r"(line-\d+/[^/]+)\.txtar$", f["path"])
            if m and any(p.search(r) for r in check_rows(f["text"]) for p in pats):
                found.add(m.group(1))
    return sorted(found)


def spec_text(spec, names, key="B"):
    """What the try of the spec look decided, for the agent."""
    if spec["same"]:
        return f"spec look {spec['look']}: the same rows on {names[key]} and on build"
    return (f"spec look {spec['look']}: other rows on {names[key]} than on build\n"
            + "".join(f"  {names['A']}: {r}\n" for r in spec["build"])
            + "".join(f"  {names[key]}: {r}\n" for r in spec["switched"])).rstrip("\n")


# pick

def load_choice(path):
    try:
        with open(path, encoding="utf-8") as f:
            rec = json.load(f)
    except (OSError, ValueError) as err:
        raise Fail(2, f"{path} is not a choice file: {err}")
    if not isinstance(rec, dict) or not {"question", "sides", "draft", "change"} <= set(rec):
        raise Fail(2, f"{path} is not a choice file")
    return rec


def cmd_pick(a):
    rec = load_choice(a.choice)
    old = rec.get("pick")
    rec["pick"] = a.words
    with open(a.choice, "w", encoding="utf-8") as f:
        json.dump(rec, f, indent=1, ensure_ascii=False)
        f.write("\n")
    print(f"pick: {a.words}" + (f"\nwas: {old}" if old else ""))


# page

STYLE = """:root{--bg:#f7f6f2;--fg:#1d1c1a;--muted:#5f5b53;--edge:#d9d5cb;--card:#fffefa;--term:#efede6;--a:#2f5d8a;--b:#8a4b2f;--met:#2e6b3a;--fail:#a3322a;--hl:#f3dc8c}
@media (prefers-color-scheme:dark){:root:not([data-theme="light"]){--bg:#171614;--fg:#ebe8e1;--muted:#a49f95;--edge:#38352f;--card:#1f1e1b;--term:#12110f;--a:#86b1dc;--b:#dca386;--met:#7fc58d;--fail:#ee8a80;--hl:#5c4a12;color-scheme:dark}}
:root[data-theme="dark"]{--bg:#171614;--fg:#ebe8e1;--muted:#a49f95;--edge:#38352f;--card:#1f1e1b;--term:#12110f;--a:#86b1dc;--b:#dca386;--met:#7fc58d;--fail:#ee8a80;--hl:#5c4a12;color-scheme:dark}
body{background:var(--bg);color:var(--fg);font:15px/1.55 "IBM Plex Sans",system-ui,sans-serif;padding-left:max(16px,env(safe-area-inset-left,0px));padding-right:max(16px,env(safe-area-inset-right,0px));padding-block:28px 64px}
main{max-width:1080px;margin:0 auto}
h1{font-size:1.7rem;margin:0 0 .3rem;text-wrap:balance}
h2{font-size:1.15rem;margin:0 0 .4rem;text-wrap:balance}
.lede{color:var(--muted);max-width:68ch;margin:0 0 1.6rem}
code{font-family:"IBM Plex Mono",ui-monospace,monospace;font-size:.92em;background:var(--term);padding:.05em .3em;border-radius:3px}
ol.index{margin:0 0 2rem;padding-left:1.4rem}
dl.src{display:grid;grid-template-columns:auto 1fr;gap:.35rem 1rem;max-width:80ch;margin:0 0 1.6rem;padding:12px 14px;border:1px solid var(--edge);border-radius:8px;background:var(--card)}
dl.src dt{font-weight:600;font-family:"IBM Plex Mono",monospace}
dl.src dd{margin:0;min-width:0}
ol.index li{margin:.15rem 0}
ol.index a{color:inherit}
section.q{background:var(--card);border:1px solid var(--edge);border-radius:8px;padding:18px 18px 14px;margin:0 0 22px}
.num{font-family:"IBM Plex Mono",monospace;color:var(--muted);margin-right:.4rem}
.note{color:var(--muted);max-width:72ch;margin:0 0 .9rem}
.choice{display:grid;grid-template-columns:1fr;gap:12px}
.choice>div{min-width:0}
.label{font-size:.78rem;letter-spacing:.06em;text-transform:uppercase;font-weight:600;margin:0 0 .3rem}
.la{color:var(--a)}.lb{color:var(--b)}
pre{background:var(--term);border:1px solid var(--edge);border-radius:6px;padding:10px 12px;margin:0;overflow-x:auto;font:12.5px/1.5 "IBM Plex Mono",ui-monospace,monospace;white-space:pre-wrap;overflow-wrap:anywhere}
.ka{border-left:3px solid var(--a)}.kb{border-left:3px solid var(--b)}
.met{color:var(--met)}.failed{color:var(--fail)}
.unchecked{color:var(--muted)}
mark{background:var(--hl);color:inherit;border-radius:2px;padding:0 .1em}
.verdicts{font-family:"IBM Plex Mono",ui-monospace,monospace;font-size:.92rem;margin:0 0 .7rem}
.verdicts .vk{font-weight:600}.verdicts .sep{color:var(--muted);margin:0 .35rem}
.tw{overflow-x:auto;margin:.8rem 0 0}
table{border-collapse:collapse;font-size:.9rem}
th,td{text-align:left;padding:.3rem .9rem .3rem 0;border-bottom:1px solid var(--edge);vertical-align:top}
th{font-size:.78rem;letter-spacing:.06em;text-transform:uppercase}
td.v{font-family:"IBM Plex Mono",monospace;font-weight:600}
details{margin-top:.8rem}
summary{cursor:pointer;color:var(--muted);font-size:.9rem}
details pre{margin-top:.5rem}
.answer{margin:.9rem 0 0;font-size:.92rem;color:var(--muted)}
h2.part{font-size:1.35rem;margin:2.2rem 0 .3rem}
.of{font-size:.9rem;margin:0 0 .5rem;color:var(--muted)}
ul.fails{margin:.35rem 0 1rem;padding-left:1.2rem;font-size:.9rem}
ul.fails li{overflow-wrap:anywhere}"""


def esc(s):
    return html.escape(s or "", quote=False)


def code(s):
    return re.sub(r"`([^`]+)`", r"<code>\1</code>", esc(s))


def term(s):
    s = esc(s)
    s = re.sub(r"^(state met draft.*)$", r'<span class="met">\1</span>', s, flags=re.M)
    s = re.sub(r"^(state unchecked draft.*)$", r'<span class="unchecked">\1</span>', s, flags=re.M)
    return re.sub(r"^(state failed draft.*)$", r'<span class="failed">\1</span>', s, flags=re.M)


ROW_VERDICT = re.compile(r"state (met|failed|unchecked) draft (line-\d+/\S+)")
RUN_HASH = re.compile(r"\b(build|judge)=[0-9a-f]+")


def verdict_of(row):
    """The verdict word a try row starts with, or None."""
    m = ROW_VERDICT.match(row)
    if m:
        return m.group(1)
    return "refused" if row.startswith("guard ") else None


def norm(row):
    """A try row with the parts that differ by design blanked: the command, the request row that
    names the build, and each build and judge hash."""
    if row.startswith("$ "):
        return "$"
    if row.startswith("call try: "):
        return "call try:"
    return RUN_HASH.sub(r"\1=", row)


def paint(row, marks=None):
    """One try row as HTML: its verdict colour, with <mark> on each token that differs."""
    body = esc(row) if marks is None else "".join(f"<mark>{esc(s)}</mark>" if m else esc(s) for s, m in marks)
    v = verdict_of(row)
    cls = "failed" if v == "refused" else v
    return f'<span class="{cls}">{body}</span>' if cls else body


HASH_VALUE = re.compile(r"\b[0-9a-f]{12,64}\b")
C, V = "[bdfghjklmnprstvz]", "[aiou]"
NAME_VALUE = re.compile(rf"\b{C}{V}{C}{V}{C}-{C}{V}{C}{V}{C}\b")


def numbering(rows):
    """Number each hash and each proquint name of one side by its first appearance, one count for each kind."""
    seen = {}
    for row in rows:
        for kind, rx in (("h", HASH_VALUE), ("n", NAME_VALUE)):
            for v in rx.findall(norm(row)):
                if v not in seen:
                    seen[v] = f"{kind}{sum(1 for k in seen.values() if k[0] == kind) + 1}"
    return seen


def canon(s, seen):
    """A row or a word with each value it holds replaced by its number on its own side."""
    s = norm(s)
    for rx in (HASH_VALUE, NAME_VALUE):
        s = rx.sub(lambda m: "#" + seen.get(m.group(0), "?"), s)
    return s


def marked(xs, ys):
    """A's and B's try rows as HTML, with each row and word that differs between them marked."""
    ma, mb = row_marks(xs, ys)
    return "\n".join(map(paint, xs, ma)), "\n".join(map(paint, ys, mb))


def row_marks(xs, ys):
    """The marks of A's and B's try rows: None for a row with no mark, else its (token, marked) pairs.
    Values that each build makes from a hash, such as ids and Goal names, compare by their order
    of first appearance on their own side, so only a difference in how they relate is marked."""
    nx, ny = numbering(xs), numbering(ys)
    sm = difflib.SequenceMatcher(a=[canon(x, nx) for x in xs], b=[canon(y, ny) for y in ys], autojunk=False)
    oa, ob = [], []
    for tag, i1, i2, j1, j2 in sm.get_opcodes():
        if tag == "equal":
            oa += [None] * (i2 - i1)
            ob += [None] * (j2 - j1)
        else:
            # Rows that differ pair up in order and are marked word by word; the extra rows are marked whole.
            n = min(i2 - i1, j2 - j1) if tag == "replace" else 0
            for x, y in zip(xs[i1:i1 + n], ys[j1:j1 + n]):
                bare = lambda row, seen: re.sub(r"^\s*event output:\s*", "", canon(row, seen))
                if difflib.SequenceMatcher(a=bare(x, nx), b=bare(y, ny), autojunk=False).ratio() < 0.5:
                    # Two rows that are not alike: mark each whole, not the words they share by chance.
                    oa.append([(x, True)])
                    ob.append([(y, True)])
                    continue
                tx = [s for s in re.split(r"(\s+)", x) if s]
                ty = [s for s in re.split(r"(\s+)", y) if s]
                mx, my = [False] * len(tx), [False] * len(ty)
                ws = difflib.SequenceMatcher(a=[canon(s, nx) for s in tx], b=[canon(s, ny) for s in ty],
                                             autojunk=False)
                for tg, a1, a2, b1, b2 in ws.get_opcodes():
                    if tg != "equal":
                        for k in range(a1, a2):
                            mx[k] = not tx[k].isspace()
                        for k in range(b1, b2):
                            my[k] = not ty[k].isspace()
                oa.append(list(zip(tx, mx)))
                ob.append(list(zip(ty, my)))
            oa += [[(x, True)] for x in xs[i1 + n:i2]]
            ob += [[(y, True)] for y in ys[j1 + n:j2]]
    return oa, ob


def union_marks(row, marks):
    """One row's marks from several comparisons: a word is marked when any comparison marks it."""
    marks = [m for m in marks if m is not None]
    if len(marks) < 2:
        return marks[0] if marks else None
    toks = [t for t in re.split(r"(\s+)", row) if t]
    on = [False] * len(toks)
    for m in marks:
        flags = [not t.isspace() for t in toks] if m == [(row, True)] else [f for _, f in m]
        on = [x or y for x, y in zip(on, flags)]
    return list(zip(toks, on))


def plain(s):
    """A text with each hash and each Goal name taken out, and each run of spaces made one."""
    for rx in (HASH_VALUE, NAME_VALUE):
        s = rx.sub("", s)
    return " ".join(s.split())


def bare(row):
    """A try row with the parts that differ by design blanked, each hash and each Goal name
    taken out, and each run of spaces made one."""
    return plain(norm(row))


def differs(xs, ys):
    """The count of try rows that differ between A and B apart from hashes and Goal names,
    and those rows of each side. A row that differs only in how its values repeat counts
    as no difference: the owner cannot pick between two names."""
    bx, by = [bare(x) for x in xs], [bare(y) for y in ys]
    n, ra, rb = 0, [], []
    for tag, i1, i2, j1, j2 in difflib.SequenceMatcher(a=bx, b=by, autojunk=False).get_opcodes():
        if tag != "equal":
            n += max(i2 - i1, j2 - j1)
            ra += xs[i1:i2]
            rb += ys[j1:j2]
    return n, ra, rb


def show_differs(rec, names, head="", key="B"):
    """Show, for the agent only, the count of rows that differ apart from values, and each row."""
    s = rec["sides"]
    n, ra, rb = differs(s["A"]["lines"].splitlines(), s[key]["lines"].splitlines())
    print(f"{head}rows that differ apart from hashes and Goal names: {n}")
    for name, rows in ((names["A"], ra), (names[key], rb)):
        for r in rows:
            print(f"  {name}: {r}")
    if n == 0:
        print(f"{head}no consequence: {names['A']} and {names[key]} differ only in hashes or Goal names. "
              "Change the input, or send the choice to the builder.")


def switched_name(path):
    """Name a switched build by the last part of its folder, such as s2."""
    return os.path.basename(os.path.normpath(path)) or "switched"


def look_of(text):
    """The look of a draft, as one text with no newline."""
    return "; ".join(b.replace("\n", "; ") for n, b in txtar_sections(text) if n == "look")


def moved(a, b, looks):
    """Name a switched build by the first call whose rows differ from build's.

    a, b: {key: rows} of build and of the switched build. Rows compare apart from hashes and
    Goal names, as `choice` counts them. Give {"key", "call", "look", "row", "was"}: the call's
    `$ ` row, or None with the draft's look when the rows come before any call; the switched
    build's first row that differs, and build's row in its place (None where a side has no
    row). Give None when no call moves."""
    for key in sorted(set(a) | set(b)):
        sa, sb = segments(a.get(key, [])), segments(b.get(key, []))
        pa, pb = by_call(sa), by_call(sb)
        order = [(plain(c) if c else None, i, c) for c, i, _ in sa]
        order += [(plain(c) if c else None, i, c) for c, i, _ in sb if (plain(c) if c else None, i) not in pa]
        for k, i, call in order:
            ra, rb = pa.get((k, i), []), pb.get((k, i), [])
            xa, xb = [plain(r) for r in ra], [plain(r) for r in rb]
            if xa == xb:
                continue
            j = next((j for j, (x, y) in enumerate(zip(xa, xb)) if x != y), min(len(xa), len(xb)))
            return {"key": key, "call": call, "look": None if call else looks.get(key),
                    "row": rb[j] if j < len(rb) else None, "was": ra[j] if j < len(ra) else None}
    return None


def without_checks(text):
    """A draft's text with each check section taken out, so that a try gives its whole reply."""
    out, drop = [], False
    for s in text.splitlines(keepends=True):
        m = HEADER.match(s.rstrip("\n"))
        if m:
            drop = s.strip()[3:-3] in CHECK_SECTIONS
        if not drop:
            out.append(s)
    return "".join(out)


def name_text(nm, names, key="B"):
    """The name of a switched build for the agent: its call, then its first moved row."""
    if not nm:
        return f"name, {names[key]}: no call moves apart from hashes and Goal names"
    call = nm["call"] or f"the look of {nm['key']}: {nm['look']}"
    show = lambda r: "no row" if r is None else repr(r)
    return (f"name, {names[key]}: call {call}\n"
            f"  first moved row: {show(nm['row'])} on {names[key]}, {show(nm['was'])} on build")


def h0_side(sides):
    """Whether H0 stands beside build in a choice, with no switched build."""
    return sides["B"]["build"] == sides["H0"]["build"]


def side_keys(sides):
    """The sides a page shows once each: build, each switched build unless H0 stands in, and H0."""
    if h0_side(sides):
        return ("A", "H0")
    return ("A",) + tuple(sorted(k for k in sides if k not in ("A", "H0"))) + ("H0",)


def side_names(rec):
    """The names the page gives a choice's sides: build, each switched build's name, and H0."""
    s = rec["sides"]
    names = {k: switched_name(s[k]["build"]) for k in s if k not in ("A", "H0")}
    if h0_side(s):
        names["B"] = "H0"
    return dict(names, A="build", H0="H0")


def alts_of(rec):
    """Each switched build of a choice, in order: its key, change, name and spec result.
    A choice file with one switched build holds only the first; more holds each other one."""
    first = {"key": "B", "change": rec["change"], "name": rec_name(rec), "spec": rec.get("spec"),
             "lines": rec.get("lines")}
    return [first] + rec.get("more", [])


def verdict_row(sides, names):
    """One row with each build's verdicts, in the order of its try."""
    parts = []
    for key in side_keys(sides):
        vs = [v for v in map(verdict_of, sides[key]["lines"].splitlines()) if v]
        words = ", ".join(f'<span class="{"failed" if v == "refused" else v}">{v}</span>' for v in vs) or "no verdict"
        parts.append(f'<span class="vk">{esc(names[key])}</span> {words}')
    return '<p class="verdicts">' + '<span class="sep">·</span>'.join(parts) + "</p>"


def txtar_sections(text):
    parts = re.split(r"^-- (.+?) --$", text, flags=re.M)
    return [(parts[i], parts[i + 1].strip("\n")) for i in range(1, len(parts), 2)]


def example_table(draft, sides, names):
    """One row per example: its do and look, its checks, and the verdicts of build, the switched build and H0."""
    keys, per = side_keys(sides), {}
    for key in keys:
        for row in sides[key]["lines"].splitlines():
            m = ROW_VERDICT.match(row)
            if m:
                per.setdefault(m.group(2), {}).setdefault(key, []).append(m.group(1))
    rows = []
    for f in draft:
        name = re.sub(r"\.txtar$", "", f["path"])
        secs = txtar_sections(f["text"])
        look = "; ".join(b.replace("\n", "; ") for n, b in secs if n in ("do", "look"))
        checks = "; ".join(f"{n} {b}" for n, b in secs if n in CHECK_SECTIONS)
        cells = "".join(f'<td class="v {" ".join(per.get(name, {}).get(k, []))}">{", ".join(per.get(name, {}).get(k, [])) or "none"}</td>'
                        for k in keys)
        rows.append(f"<tr><td><code>{esc(name)}</code></td><td><code>{esc(look)}</code></td><td><code>{esc(checks)}</code></td>{cells}</tr>")
    heads = {k: f'<th class="lb">{esc(names[k])}</th>' for k in keys}
    heads.update(A=f'<th class="la">{esc(names["A"])}</th>', H0="<th>H0</th>")
    return ('<div class="tw"><table><thead><tr><th>Example</th><th>Look</th><th>Check</th>'
            + "".join(heads[k] for k in keys) + "</tr></thead><tbody>"
            + "".join(rows) + "</tbody></table></div>")


def hashes(recs, side, field="hash"):
    seen = []
    for r in recs:
        h = r["sides"].get(side, {}).get(field)
        if h and h not in seen:
            seen.append(h)
    return ", ".join(seen)


def page_head(title):
    return [f'<meta charset="utf-8">\n<title>{esc(title)}</title>',
            '<meta name="viewport" content="width=device-width, initial-scale=1">',
            '<meta name="claude:viewport-fit-sides" content="cover">',
            '<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@400;600&family=IBM+Plex+Mono:wght@400;600&display=swap">',
            f"<style>\n{STYLE}\n</style>", "<main>"]


def cmd_page(a):
    recs = [load_choice(p) for p in a.choices]
    goal, app = esc(a.goal), esc(a.app)
    probe = any(is_probe(f["text"]) for r in recs for f in r["draft"])
    all_keys = sorted({k for r in recs for k in r["sides"]})
    judges = ", ".join(dict.fromkeys(filter(None, [hashes(recs, s, "judge") for s in all_keys])))
    a_hash, h0_hash = hashes(recs, "A"), hashes(recs, "H0")
    w = page_head(f"{a.goal} output picks") + [f"<h1>{goal} output picks</h1>"]
    lede = (f"Questions on what the output of {app} shows, for the Goal {goal}. "
            "Each choice is one input, with a number. It shows the real <code>hyp try</code> rows of "
            "<code>build</code> and of one or more switched builds, and H0's output under them. "
            "The examples do not decide between their outputs. "
            "Each choice names each switched build by its call, the row that starts with <code>$</code>. "
            "Then it gives the first row that moves, with the source change under them. "
            "You pick the output you want, and a check cut from it becomes an example. "
            "A row of verdicts heads each choice. A mark shows each row and word that differs between "
            "<code>build</code> and a switched build. "
            "Hashes, ids and Goal names differ on every build, so a mark ignores their values. "
            "It marks one only where one side repeats an earlier value and the other shows a new one. "
            "To pick, give the choice's number and the name of the output you want, or your own words: "
            "<code>N=build</code>, <code>N=NAME</code> or <code>N=\"your words\"</code>.")
    if any(h0_side(r["sides"]) for r in recs):
        lede += (" A choice with no switched build sets H0 beside <code>build</code>, with no source change."
                 " H0 is no pick there, because a check of a gap line must fail on it."
                 " Pick <code>build</code> or your own words.")
    if probe:
        lede += (" The agent wrote only how to look: each do, look and input. "
                 "A try shows a draft with no check as an unchecked row, with its whole reply under it.")
    w.append(f'<p class="lede">{lede}</p>')
    w.append('<dl class="src">')
    a_build = f", <code>build={esc(a_hash)}</code>" if a_hash else ""
    if a.pr:
        a_label = "candidate"
        w.append(f"<dt>build</dt><dd>The candidate of pull request #{esc(a.pr)}{a_build}. "
                 "The Goal's builder wrote it, and its run met every example of the Goal.</dd>")
    else:
        a_label = "trial build"
        w.append(f"<dt>build</dt><dd>The trial build{a_build}. "
                 "An agent wrote it to show the output before the add. The Goal's builder writes its own code.</dd>")
    w.append("<dt>NAME</dt><dd>A switched build: a copy of <code>build</code> with one source change. "
             "Each choice names its own, with its call, its first moved row and its change.</dd>")
    w.append("<dt>H0</dt><dd>The Goal's starting build" + (f", <code>build={esc(h0_hash)}</code>" if h0_hash else "")
             + ". Its output is folded under each choice. It shows the reply before the Goal, and is never a pick.</dd>")
    w.append(f"<dt>{app}</dt><dd>The app the examples run on. In each row, <code>build=</code> names a build of {app}, "
             "and <code>judge=</code> names the hyp that ran the try" + (f", {esc(judges)}" if judges else "") + ".</dd>")
    w.append("</dl>")
    # Consequences of earlier picks come after the open questions, under their own heading.
    recs = [r for r in recs if not r.get("of")] + [r for r in recs if r.get("of")]
    first_of = next((i for i, r in enumerate(recs, 1) if r.get("of")), None)
    w.append('<ol class="index">')
    for i, r in enumerate(recs, 1):
        w.append(f'<li><a href="#q{i}">{code(r["question"])}</a></li>')
    w.append("</ol>")
    for i, r in enumerate(recs, 1):
        s = r["sides"]
        if i == first_of:
            w.append('<h2 class="part">Consequences of your picks</h2><p class="lede">Each choice below follows from a pick '
                     "you already made. It shows an output that no earlier choice showed.</p>")
        w.append(f'<section class="q" id="q{i}"><h2><span class="num">{i}.</span>{code(r["question"])}</h2>')
        if r.get("of"):
            w.append(f'<p class="of">Follows from: {code(r["of"])}</p>')
        if r.get("note"):
            w.append(f'<p class="note">{code(r["note"])}</p>')
        probed = all(is_probe(f["text"]) for f in r["draft"])
        names, h0b = side_names(r), h0_side(s)
        w.append(name_block(r, names))
        if not probed:
            w.append(verdict_row(s, names))
        # build's rows carry each mark of any comparison; each switched build's rows, its own against build.
        rows_a = s["A"]["lines"].splitlines()
        keys = [x["key"] for x in alts_of(r)]
        pairs = [row_marks(rows_a, s[k]["lines"].splitlines()) for k in keys]
        ha = "\n".join(paint(x, union_marks(x, [p[0][j] for p in pairs])) for j, x in enumerate(rows_a))
        b_label = "the Goal's starting build" if h0b else "switched build"
        w.append(f'<div class="choice"><div><p class="label la">build · {a_label}</p><pre class="ka">{ha}</pre></div>')
        for k, (_, mb) in zip(keys, pairs):
            hb = "\n".join(map(paint, s[k]["lines"].splitlines(), mb))
            w.append(f'<div><p class="label lb">{esc(names[k])} · {b_label}</p><pre class="kb">{hb}</pre></div>')
        w.append("</div>")
        if not probed and len(r["draft"]) > 1:
            w.append(example_table(r["draft"], s, names))
        example = "".join(f"--- {f['path']}\n{f['text']}" for f in r["draft"])
        folds = [("The example", example)] + ([] if h0b else [("H0's output", s["H0"]["lines"])])
        for title, text in folds:
            w.append(f"<details><summary>{esc(title)}</summary><pre>{term(text)}</pre></details>")
        pick = esc(r["pick"]) if r.get("pick") else "not given yet."
        w.append(f'<p class="answer">Your pick: {pick}</p></section>')
    w.append("</main>")
    with open(a.out, "w", encoding="utf-8") as f:
        f.write("\n".join(w) + "\n")
    # The count is for the agent only: the page shows hyp's rows and no count that a script decides.
    for i, r in enumerate(recs, 1):
        names = side_names(r)
        for x in alts_of(r):
            k = x["key"]
            show_differs(r, names, head=f"choice {i}, {names[k]}: ", key=k)
            print(f"choice {i}, " + name_text(x["name"], names, k))
    print(f"wrote {a.out}")


def rec_name(rec):
    """The name that `choice` kept, or one from the kept replies for a choice file made before names."""
    if "name" in rec:
        return rec["name"]
    looks = {re.sub(r"\.txtar$", "", f["path"]): look_of(f["text"]) for f in rec["draft"]}
    return moved(replies(rec["sides"]["A"]["lines"].splitlines()),
                 replies(rec["sides"]["B"]["lines"].splitlines()), looks)


def name_block(rec, names):
    """Each switched build's name on the page, one block for each."""
    return "".join(alt_block(rec, x, names) for x in alts_of(rec))


def alt_block(rec, alt, names):
    """A switched build's name on the page. A variant, whose spec look replies otherwise, leads
    with the rows of the spec that differ. Then come its call, its first moved row and its source
    change. A spec look that replies alike comes last. When H0 stands beside build, there is no
    source change and no spec row: H0 is the reply before the Goal, and no pick."""
    key = alt["key"]
    nm, b, h0b = alt["name"], esc(names[key]), h0_side(rec["sides"])
    row = lambda r: "no row" if r is None else f"<code>{esc(r)}</code>"
    spec = None if h0b else alt["spec"]
    w = [f'<dl class="src name"><dt>switched build</dt><dd>'
         + ("none. <b>H0</b> shows the reply before the Goal, and is no pick." if h0b else f"<b>{b}</b>") + "</dd>"]
    if spec and not spec["same"]:
        w.append(f"<dt>row</dt><dd>of <code>{esc(spec['look'])}</code>:<pre>"
                 + esc("\n".join([f"build: {r}" for r in spec["build"]] + [f"{names[key]}: {r}" for r in spec["switched"]]))
                 + "</pre></dd>")
    if spec and alt.get("lines") is not None:
        w.append("<dt>checks that name it</dt><dd>"
                 + (esc(", ".join(alt["lines"])) or "no check of the Goal names it") + "</dd>")
    if not nm:
        w.append("<dt>call</dt><dd>No call moves apart from hashes and Goal names.</dd>")
    else:
        if nm["call"]:
            w.append(f"<dt>call</dt><dd><code>{esc(nm['call'])}</code></dd>")
        else:
            w.append(f"<dt>look</dt><dd><code>{esc(nm['look'])}</code> of {esc(nm['key'])}</dd>")
        w.append(f"<dt>first moved row</dt><dd>{b}: {row(nm['row'])} · build: {row(nm['was'])}</dd>")
    if not h0b:
        w.append(f"<dt>source change</dt><dd><pre>{esc(chr(10).join(alt['change']))}</pre></dd>")
    if spec and spec["same"]:
        w.append(f"<dt>spec look</dt><dd><code>{esc(spec['look'])}</code>: the same rows on {b} and on build.</dd>")
    return "".join(w) + "</dl>"


def load_json(path, flag):
    try:
        with open(path, encoding="utf-8") as f:
            return json.load(f)
    except (OSError, ValueError) as err:
        raise Fail(2, f"{flag} {path}: {err}")


def cmd_checks_page(a):
    rep = load_json(a.report, "--report")
    lst = load_list(a.list)
    answers = load_json(a.answers, "--answers") if a.answers else []
    by_name = {b["name"]: b for b in lst["builds"]}
    keys = [f"line-{i}" for i in range(1, len(a.line) + 1)]
    extra = sorted(set(rep.get("lines", {})) - set(keys))
    if extra:
        raise Fail(2, f"the report has {', '.join(extra)}, and no --line gives it")

    def fails(path):
        if path == "H0":
            return "<li><b>H0</b>, the Goal's starting build</li>"
        n = os.path.basename(path)
        b = by_name.get(n)
        if not b:
            return f"<li><b>{esc(n)}</b></li>"
        of = ", a switched build of H0," if b["kind"] == "h0_break" else ""
        part = f" breaks “{esc(b['part'])}”." if b.get("part") else ("" if not of else ",")
        return (f"<li><b>{esc(n)}</b>{of}{part} {esc(b['file'])}: <code>{esc(b['old'])}</code> "
                f"becomes <code>{esc(b['new'])}</code></li>")

    mis = rep.get("mismatches", [])
    keep = ", ".join(os.path.basename(k) for k in rep.get("keep", [])) or "none"
    w = page_head(f"{a.goal} checks") + [f"<h1>{esc(a.goal)}: the checks</h1>"]
    w.append('<p class="lede">Each section is one line of the Goal. Its checks are rows that the trial build replied with. '
             "One rule cut them, and you can edit or remove any of them before the add.</p>")
    w.append('<p class="lede">The rule on a gap line: H0 is the breaking build. Each call whose rows differ on H0 '
             "gets one check: its row that starts with <code>$</code>, then its rows up to its last row that H0 lacks. "
             "When no such check fails on a build that breaks the line, the line takes the fewest more checks that do.</p>")
    w.append('<p class="lede">The rule on a guard line: H0 replies with each check. '
             "At least one build that breaks the line lacks it. The line keeps the fewest checks that fail on every such build. "
             "Each check holds on the trial build and on each keeping build.</p>")
    w.append(f'<p class="lede">Keeping builds: {esc(keep)}. They change a place that no line decides. '
             f"The judge, {esc(rep.get('judge', 'not named'))}, tried every line on {rep.get('builds', '?')} builds. "
             f"Mismatches: {esc('; '.join(mis) or 'none')}.</p>")
    if rep.get("mask"):
        w.append('<p class="lede">A check holds ' + ", ".join(f"<code>{esc(k)}=H</code>" for k in rep["mask"])
                 + " in place of the hash values that a keeping build changes.</p>")
    w.append(f'<p class="of">Words: {esc(a.words)}</p>')
    for key, ln in zip(keys, a.line):
        kind, _, text = ln.partition(":")
        r = rep.get("lines", {}).get(key, {"checks": [], "uncaught": []})
        w.append(f'<section class="q" id="{key}"><h2><span class="num">{key}</span>{esc(kind.strip())}: {esc(text.strip())}</h2>')
        if not r["checks"]:
            w.append('<p class="note">No check yet.</p>')
        for c in r["checks"]:
            of = f': a guard check of {c["of"]}, which H0 meets' if c.get("of") else ""
            under = (f'<ul class="fails">{"".join(fails(b) for b in c["fails_on"])}</ul>' if c["fails_on"]
                     else '<p class="note">No build fails this check.</p>')
            w.append(f'<p class="of">{esc(c["probe"] + of)}</p><pre>{esc(c["text"])}</pre>{under}')
        for b in r.get("uncaught", []):
            w.append(f'<p class="note">No check fails on {esc(os.path.basename(b))}.</p>')
        for e in lst["unchecked"]:
            if e["line"] == key:
                w.append(f'<p class="note">Not checked yet: {esc(e["part"])}. No breaking build changes it.</p>')
        for e in lst["free"]:
            if e["line"] == key:
                why = f" {esc(e['why'])}" if e.get("why") else ""
                w.append(f'<p class="note">Free for the builder: {esc(e["part"])}.{why}</p>')
        w.append("</section>")
    if answers:
        w.append('<h2 class="part" id="answers">Your answers</h2><div class="tw"><table>'
                 "<tr><th>Choice</th><th>What</th><th>You said</th><th>What it became</th></tr>")
        for x in answers:
            w.append(f"<tr><td>{esc(x.get('id'))}</td><td>{esc(x.get('what'))}</td>"
                     f"<td>“{esc(x.get('said'))}”</td><td>{esc(x.get('became'))}</td></tr>")
        w.append("</table></div>")
    w.append("</main>")
    with open(a.out, "w", encoding="utf-8") as f:
        f.write("\n".join(w) + "\n")
    print(f"wrote {a.out}")


def main(argv=None):
    ap = argparse.ArgumentParser(prog="rehearse.py", description=__doc__,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)

    p = sub.add_parser("switch")
    p.add_argument("src", nargs="?"); p.add_argument("dst", nargs="?")
    p.add_argument("--file"); p.add_argument("--old"); p.add_argument("--new"); p.add_argument("--list")
    p.set_defaults(func=cmd_switch)

    p = sub.add_parser("probe")
    p.add_argument("dir"); p.add_argument("--look", required=True)
    p.add_argument("--do", action="append", default=[]); p.add_argument("--point")
    p.add_argument("--input", action="append", default=[]); p.add_argument("--words", default=PROBE_WORDS)
    p.add_argument("--key", default="line-1/probe")
    p.set_defaults(func=cmd_probe)

    p = sub.add_parser("try")
    p.add_argument("--judge", required=True); p.add_argument("--examples", required=True)
    p.add_argument("builds", nargs="+")
    p.set_defaults(func=cmd_try)

    p = sub.add_parser("cut")
    for f in ("--judge", "--examples", "--out"):
        p.add_argument(f, required=True)
    p.add_argument("--trial"); p.add_argument("--h0"); p.add_argument("--list")
    p.add_argument("--keep", action="append", default=[])
    p.add_argument("--break", dest="breaks", action="append", default=[])
    p.add_argument("--guard", action="append", default=[])
    p.add_argument("--relation", action="append", default=[])
    p.add_argument("--store"); p.add_argument("--report")
    p.add_argument("--jobs", type=int, default=1)
    p.set_defaults(func=cmd_cut)

    p = sub.add_parser("scratch")
    for f in ("--judge", "--words", "--examples"):
        p.add_argument(f, required=True)
    p.add_argument("--base"); p.add_argument("--trial"); p.add_argument("--list")
    p.add_argument("--line", action="append", required=True)
    p.add_argument("--switch", action="append", default=[])
    p.add_argument("--h0-switch", action="append", default=[])
    p.add_argument("--store"); p.add_argument("--keep")
    p.add_argument("--new-hyp", action="store_true")
    p.set_defaults(func=cmd_scratch)

    p = sub.add_parser("checks-page")
    for f in ("--report", "--list", "--goal", "--words", "--out"):
        p.add_argument(f, required=True)
    p.add_argument("--line", action="append", required=True)
    p.add_argument("--answers")
    p.set_defaults(func=cmd_checks_page)

    p = sub.add_parser("choice")
    for f in ("--judge", "--examples", "--trial", "--h0", "--question", "--out"):
        p.add_argument(f, required=True)
    p.add_argument("--switched", action="append", default=[],
                   help="a switched build, once for each other output; with none, H0 stands beside build, as no pick")
    p.add_argument("--note", default="")
    p.add_argument("--spec", help="a probe folder whose look reads the app's own words, such as hyp spec")
    p.add_argument("--of", default="", help="the pick this choice follows from, when it is a consequence of one")
    p.add_argument("--force", action="store_true", help="replace an earlier choice file at --out; its pick is dropped")
    p.add_argument("--checks", action="append", default=[],
                   help="an examples folder of the Goal, once for each; needs --spec")
    p.set_defaults(func=cmd_choice)

    p = sub.add_parser("pick")
    p.add_argument("choice"); p.add_argument("--words", required=True)
    p.set_defaults(func=cmd_pick)

    p = sub.add_parser("page")
    p.add_argument("--goal", required=True); p.add_argument("--app", default="the app")
    p.add_argument("--pr", default=None)
    p.add_argument("--out", required=True); p.add_argument("choices", nargs="+")
    p.set_defaults(func=cmd_page)

    a = ap.parse_args(argv)
    try:
        return a.func(a) or 0
    except Fail as f:
        print(f"rehearse.py: {f}", file=sys.stderr)
        return f.code


if __name__ == "__main__":
    sys.exit(main())
