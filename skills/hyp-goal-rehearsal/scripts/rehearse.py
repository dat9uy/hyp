#!/usr/bin/env python3
"""Run the mechanical steps of a hyp Goal rehearsal with one judge hyp.

Each step runs the judge and prints its real output. Python 3 standard
library only; macOS and Linux (hyp runs each example with /bin/sh).

  switch SRC DST --file PATH --old LINE --new LINE
      Copy the build folder SRC to the new folder DST and change one line.
  probe DIR --run TEXT [--input PATH=FILE]... [--words TEXT]
      Write the draft DIR/line-1/probe.txtar. Its only check is the equals
      floor "(probe)". No output equals it, so a try prints each whole output.
  try --judge HYP --examples DIR BUILD...
      Run `hyp try DIR BUILD` on each build, then print a table of verdicts.
  scratch --judge HYP --name NAME --base H0 --words TEXT --line KIND:TEXT...
          --examples DIR --trial BUILD [--switch BUILD]...
          [--h0-switch line-N=BUILD]... [--keep DIR]
      Add the Goal in a new scratch store, run each build, read status and
      name the build of each land line. The store is deleted unless --keep
      names a new folder.
  search --judge HYP --run TEXT --input-path PATH --inputs DIR
         --trial BUILD --switched BUILD --out DIR
      Try one probe for each file of --inputs on both builds. Write the first
      probe whose output differs to --out.
  choice --judge HYP --examples DIR --trial BUILD --switched BUILD --h0 BUILD
       --question TEXT [--note TEXT] --out CHOICE.json
      Try one draft on the three builds and keep the lines and the change.
  pick CHOICE.json --words TEXT
      Keep the owner's answer, as given, in the choice file.
  page --goal NAME [--app NAME] --out PAGE.html CHOICE.json...
      Write the owner's picks page from the choice files.

No HYP_ variable of the environment reaches the judge. Only `scratch` sets
HYP_STORE, to its own new store. Exit 0 when done; 1 when hyp refuses an act,
a switch matches no single line, or a search finds no input; 2 for bad
arguments; 3 when the judge cannot run.
"""
import argparse, difflib, html, json, os, re, shlex, shutil, subprocess, sys, tempfile

PROBE = "(probe)"
PROBE_WORDS = "A probe. No output equals its check, so a try prints the whole output."
VERDICT = re.compile(r"^(met|failed) draft (line-\d+/[a-z0-9-]+) example=\w+ build=(\w+) judge=(\w+)", re.M)
RESULT = re.compile(r"^result \w+: (met|failed) \S+ (line-\d+/[a-z0-9-]+) example=\w+ build=(\w+) judge=\w+", re.M)
LAND = re.compile(r"hyp land \S+ \S+ # build=(\w+)")
STATE = re.compile(r"^state: (.+)$", re.M)
ADDED = re.compile(r"added \S+ with H0 build=(\w+)")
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


def hyp(judge, args, store=None, actor=None):
    """Run the judge with no HYP_ variable but the ones given; return (output, exit)."""
    env = {k: v for k, v in os.environ.items() if not k.startswith("HYP_")}
    if store:
        env["HYP_STORE"] = store
    if actor:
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

def cmd_switch(a):
    if not os.path.isdir(a.src):
        raise Fail(2, f"{a.src} is not a folder")
    if "\n" in a.old or "\n" in a.new or a.old == a.new:
        raise Fail(2, "--old and --new must be two different single lines")
    new_folder(a.dst, "a switched build")
    shutil.copytree(a.src, a.dst, symlinks=True)
    p = os.path.join(a.dst, a.file)
    try:
        lines = read_bytes(p).split(b"\n")
    except OSError:
        shutil.rmtree(a.dst)
        raise Fail(2, f"{a.file} is not a file of {a.src}")
    hits = [i for i, ln in enumerate(lines) if ln == a.old.encode()]
    if len(hits) != 1:
        shutil.rmtree(a.dst)
        raise Fail(1, f"{len(hits)} lines of {a.file} equal --old; a switch changes exactly one line")
    lines[hits[0]] = a.new.encode()
    with open(p, "wb") as f:
        f.write(b"\n".join(lines))
    print(f"switched {a.dst}: {a.file}:{hits[0] + 1}\n< {a.old}\n> {a.new}")


# probe

def probe_text(run, inputs, words):
    text = f"-- words --\n{words}\n"
    for path, data in inputs:
        if HEADER.search(data):
            raise Fail(2, f"input {path} holds a line that reads as a section header")
        if data and not data.endswith("\n"):
            data += "\n"  # a section ends at a line end
        text += f"-- input/{path} --\n{data}"
    if not run.endswith("\n"):
        run += "\n"
    return text + f"-- run --\n{run}-- floor: equals --\n{PROBE}\n"


def write_probe(folder, run, inputs, words=PROBE_WORDS):
    text = probe_text(run, inputs, words)
    new_folder(folder, "a probe")
    os.makedirs(os.path.join(folder, "line-1"))
    with open(os.path.join(folder, "line-1", "probe.txtar"), "w", encoding="utf-8") as f:
        f.write(text)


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
    write_probe(a.dir, a.run, inputs, a.words)
    print(f"wrote {os.path.join(a.dir, 'line-1', 'probe.txtar')}")


# try

def table(rows):
    widths = [max(len(r[i]) for r in rows) for i in range(len(rows[0]))]
    for r in rows:
        print("  " + "  ".join(c.ljust(w) for c, w in zip(r, widths)).rstrip())


def cmd_try(a):
    judge = judge_path(a.judge)
    cells, refused = {}, set()
    for b in a.builds:
        args = ["try", a.examples, b]
        out, code = hyp(judge, args)
        print(block(args, out, code))
        if code != 0:
            refused.add(b)
        for verdict, key, _, _ in VERDICT.findall(out):
            cells.setdefault(key, {})[b] = verdict
    print("verdicts:")
    rows = [["example"] + a.builds]
    for key in sorted(cells):
        rows.append([key] + [cells[key].get(b, "refused" if b in refused else "-") for b in a.builds])
    if len(rows) == 1:
        rows.append(["(none)"] + ["refused" if b in refused else "-" for b in a.builds])
    table(rows)
    return 1 if refused else 0


# scratch

def owner_stores():
    stores = {os.path.realpath(os.path.expanduser("~/.hyp"))}
    if os.environ.get("HYP_STORE"):
        stores.add(os.path.realpath(os.path.expanduser(os.environ["HYP_STORE"])))
    return stores


def cmd_scratch(a):
    judge = judge_path(a.judge)
    kinds = {f"line-{i}": ln.split(":", 1)[0].strip() for i, ln in enumerate(a.line, 1)}
    h0_switches = []
    for spec in a.h0_switch:
        line, sep, path = spec.partition("=")
        if not sep or kinds.get(line) != "guard":
            raise Fail(2, f"--h0-switch {spec}: write line-N=BUILD, with N a guard line")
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
    try:
        return scratch(a, judge, store, kinds, h0_switches)
    finally:
        if tmp:
            shutil.rmtree(tmp, ignore_errors=True)
            print("\nThe scratch store is deleted.")
        else:
            print(f"\nThe scratch store is kept at {a.keep}. No one keeps it as a want.")


def scratch(a, judge, store, kinds, h0_switches):
    args = ["add", a.name, "--base", a.base, "--words", a.words]
    for ln in a.line:
        args += ["--line", ln]
    args += ["--examples", a.examples]
    out, code = hyp(judge, args, store, "owner")
    print(block(args, out, code))
    if code != 0:
        print("The add was refused, so no build ran. The refusal above is what to show.")
        return code
    m = ADDED.search(out)
    h0 = m.group(1) if m else None
    builds = [("trial build", a.trial, None)] + [("switched build", s, None) for s in a.switch]
    builds += [("switched build of H0", p, line) for line, p in h0_switches]
    ran = []
    for role, path, line in builds:
        args = ["run", a.name, path]
        out, code = hyp(judge, args, store, "rehearsal")
        print(block(args, out, code))
        results = RESULT.findall(out)
        ran.append({"role": role, "path": path, "line": line, "code": code,
                    "hash": results[0][2] if results else None,
                    "failed": [r[1] for r in results if r[0] == "failed"]})
    args = ["status", a.name]
    out, code = hyp(judge, args, store, "rehearsal")
    print(block(args, out, code))
    state = STATE.search(out)
    lands = LAND.findall(out)
    print("== the rehearsal")
    print(f"state: {state.group(1) if state else 'not printed'}")
    print(f"H0: build={h0}")
    name = lambda r: f"{r['role']} {r['path']}, build={r['hash']}"
    print("land lines:")
    for r in ran:
        if r["hash"] in lands:
            tail = "" if r["role"] == "trial build" else ": the examples do not separate it from the trial build"
            print(f"  {name(r)}{tail}")
    for h in lands:
        if not any(r["hash"] == h for r in ran):
            print(f"  build={h}: no build of this rehearsal")
    print("no land line:")
    for r in ran:
        if r["hash"] in lands:
            continue
        if r["code"] != 0:
            print(f"  {r['role']} {r['path']}: the run exited {r['code']}")
        elif not r["hash"]:
            print(f"  {r['role']} {r['path']}: no new verdict; its bytes match a build that ran before")
        else:
            print(f"  {name(r)}: failed {', '.join(r['failed']) or 'nothing'}")
    guards = [ln for ln, k in kinds.items() if k == "guard"]
    if guards:
        print("guard lines:")
    for ln in guards:
        mine = [r for r in ran if r["line"] == ln]
        if not mine:
            print(f"  {ln}: no switched build of H0")
        for r in mine:
            hit = [k for k in r["failed"] if k.startswith(ln + "/")]
            if hit:
                print(f"  {ln}: {name(r)}: failed {', '.join(hit)}")
            else:
                print(f"  {ln}: {name(r)}: no example of {ln} failed; nothing shows that its guard check can fail")
    return 0


# search

def output_lines(out):
    return [ln for ln in out.splitlines() if ln.startswith("  output: ")]


def cmd_search(a):
    judge = judge_path(a.judge)
    if not os.path.isdir(a.inputs):
        raise Fail(2, f"{a.inputs} is not a folder")
    names = sorted(n for n in os.listdir(a.inputs) if os.path.isfile(os.path.join(a.inputs, n)))
    if not names:
        raise Fail(2, f"{a.inputs} holds no input file")
    new_folder(a.out, "the found probe")
    tmp = tempfile.mkdtemp(prefix="hyp-search-")
    count = [0]

    def look(build, data):
        count[0] += 1
        folder = os.path.join(tmp, f"p{count[0]}")
        write_probe(folder, a.run, [(a.input_path, data)])
        out, code = hyp(judge, ["try", folder, build])
        if code != 0:
            raise Fail(1, f"the try was refused on {build}:\n{out}")
        return output_lines(out)

    try:
        first = read_text(os.path.join(a.inputs, names[0]))
        if not HEADER.search(first) and look(a.trial, first) != look(a.trial, first):
            print("The run prints another output on each run of the trial build. A search cannot compare it.")
            return 1
        for i, n in enumerate(names, 1):
            data = read_text(os.path.join(a.inputs, n))
            if HEADER.search(data):
                print(f"skipped {n}: it holds a line that reads as a section header")
                continue
            if look(a.trial, data) != look(a.switched, data):
                write_probe(a.out, a.run, [(a.input_path, data)])
                print(f"Input {n}, {i} of {len(names)}, separates the two builds. The probe is in {a.out}.\n")
                for b in (a.trial, a.switched):
                    args = ["try", a.out, b]
                    print(block(args, *hyp(judge, args)))
                return 0
        print(f"No input of {len(names)} separates {a.trial} and {a.switched}.")
        print("This proves nothing: another input may separate them. It is no evidence for the owner.")
        return 1
    finally:
        shutil.rmtree(tmp, ignore_errors=True)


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
    """The lines that differ from folder a to folder b."""
    if not (os.path.isdir(a) and os.path.isdir(b)):
        return ["The two builds are not both folders, so no change is shown."]
    ta, tb, lines = tree(a), tree(b), []
    for rel in sorted(set(ta) | set(tb)):
        if rel not in tb:
            lines.append(f"only in A: {rel}")
            continue
        if rel not in ta:
            lines.append(f"only in B: {rel}")
            continue
        x, y = read_bytes(ta[rel]), read_bytes(tb[rel])
        if x == y:
            continue
        try:
            xl, yl = x.decode().split("\n"), y.decode().split("\n")
        except UnicodeDecodeError:
            lines.append(f"{rel}: the bytes differ")
            continue
        for op, i1, i2, j1, j2 in difflib.SequenceMatcher(None, xl, yl, autojunk=False).get_opcodes():
            if op != "equal":
                lines.append(f"{rel}:{i1 + 1}")
                lines += ["< " + s for s in xl[i1:i2]] + ["> " + s for s in yl[j1:j2]]
    return lines


def cmd_choice(a):
    judge = judge_path(a.judge)
    if os.path.lexists(a.out):
        raise Fail(2, f"{a.out} exists; remove it to try the choice again")
    if not os.path.isdir(a.examples):
        raise Fail(2, f"{a.examples} is not a folder")
    out, _ = hyp(judge, ["version"])
    version = out.split()
    sides = {}
    for key, build in (("A", a.trial), ("B", a.switched), ("H0", a.h0)):
        args = ["try", a.examples, build]
        out, code = hyp(judge, args)
        print(f"== {key}\n{block(args, out, code)}")
        m = VERDICT.search(out)
        sides[key] = {"build": build, "hash": m.group(3) if m else None, "judge": m.group(4) if m else None,
                      "lines": block(args, out, code)}
    rec = {"question": a.question, "note": a.note, "of": a.of or None, "pick": None,
           "judge": version[1] if len(version) > 1 else None,
           "draft": draft_files(a.examples), "change": change(a.trial, a.switched), "sides": sides}
    with open(a.out, "w", encoding="utf-8") as f:
        json.dump(rec, f, indent=1, ensure_ascii=False)
        f.write("\n")
    print("change, B against A:\n" + "\n".join("  " + ln for ln in rec["change"]))
    print(f"wrote {a.out}")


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

STYLE = """:root{--bg:#f7f6f2;--fg:#1d1c1a;--muted:#5f5b53;--line:#d9d5cb;--card:#fffefa;--term:#efede6;--a:#2f5d8a;--b:#8a4b2f;--met:#2e6b3a;--fail:#a3322a;--hl:#f3dc8c}
@media (prefers-color-scheme:dark){:root:not([data-theme="light"]){--bg:#171614;--fg:#ebe8e1;--muted:#a49f95;--line:#38352f;--card:#1f1e1b;--term:#12110f;--a:#86b1dc;--b:#dca386;--met:#7fc58d;--fail:#ee8a80;--hl:#5c4a12;color-scheme:dark}}
:root[data-theme="dark"]{--bg:#171614;--fg:#ebe8e1;--muted:#a49f95;--line:#38352f;--card:#1f1e1b;--term:#12110f;--a:#86b1dc;--b:#dca386;--met:#7fc58d;--fail:#ee8a80;--hl:#5c4a12;color-scheme:dark}
body{background:var(--bg);color:var(--fg);font:15px/1.55 "IBM Plex Sans",system-ui,sans-serif;padding-left:max(16px,env(safe-area-inset-left,0px));padding-right:max(16px,env(safe-area-inset-right,0px));padding-block:28px 64px}
main{max-width:1080px;margin:0 auto}
h1{font-size:1.7rem;margin:0 0 .3rem;text-wrap:balance}
h2{font-size:1.15rem;margin:0 0 .4rem;text-wrap:balance}
.lede{color:var(--muted);max-width:68ch;margin:0 0 1.6rem}
code{font-family:"IBM Plex Mono",ui-monospace,monospace;font-size:.92em;background:var(--term);padding:.05em .3em;border-radius:3px}
ol.index{margin:0 0 2rem;padding-left:1.4rem}
dl.src{display:grid;grid-template-columns:auto 1fr;gap:.35rem 1rem;max-width:80ch;margin:0 0 1.6rem;padding:12px 14px;border:1px solid var(--line);border-radius:8px;background:var(--card)}
dl.src dt{font-weight:600;font-family:"IBM Plex Mono",monospace}
dl.src dd{margin:0;min-width:0}
ol.index li{margin:.15rem 0}
ol.index a{color:inherit}
section.q{background:var(--card);border:1px solid var(--line);border-radius:8px;padding:18px 18px 14px;margin:0 0 22px}
.num{font-family:"IBM Plex Mono",monospace;color:var(--muted);margin-right:.4rem}
.note{color:var(--muted);max-width:72ch;margin:0 0 .9rem}
.choice{display:grid;grid-template-columns:1fr;gap:12px}
.choice>div{min-width:0}
.label{font-size:.78rem;letter-spacing:.06em;text-transform:uppercase;font-weight:600;margin:0 0 .3rem}
.la{color:var(--a)}.lb{color:var(--b)}
pre{background:var(--term);border:1px solid var(--line);border-radius:6px;padding:10px 12px;margin:0;overflow-x:auto;font:12.5px/1.5 "IBM Plex Mono",ui-monospace,monospace;white-space:pre-wrap;overflow-wrap:anywhere}
.ka{border-left:3px solid var(--a)}.kb{border-left:3px solid var(--b)}
.met{color:var(--met)}.failed{color:var(--fail)}
.unchecked{color:var(--muted)}
mark{background:var(--hl);color:inherit;border-radius:2px;padding:0 .1em}
.verdicts{font-family:"IBM Plex Mono",ui-monospace,monospace;font-size:.92rem;margin:0 0 .7rem}
.verdicts .vk{font-weight:600}.verdicts .sep{color:var(--muted);margin:0 .35rem}
.tw{overflow-x:auto;margin:.8rem 0 0}
table{border-collapse:collapse;font-size:.9rem}
th,td{text-align:left;padding:.3rem .9rem .3rem 0;border-bottom:1px solid var(--line);vertical-align:top}
th{font-size:.78rem;letter-spacing:.06em;text-transform:uppercase}
td.v{font-family:"IBM Plex Mono",monospace;font-weight:600}
details{margin-top:.8rem}
summary{cursor:pointer;color:var(--muted);font-size:.9rem}
details pre{margin-top:.5rem}
.answer{margin:.9rem 0 0;font-size:.92rem;color:var(--muted)}
h2.part{font-size:1.35rem;margin:2.2rem 0 .3rem}
.of{font-size:.9rem;margin:0 0 .5rem;color:var(--muted)}"""


def esc(s):
    return html.escape(s or "", quote=False)


def code(s):
    return re.sub(r"`([^`]+)`", r"<code>\1</code>", esc(s))


def term(s):
    s = esc(s)
    s = re.sub(r"^(met draft.*)$", r'<span class="met">\1</span>', s, flags=re.M)
    return re.sub(r"^(failed draft.*)$", r'<span class="failed">\1</span>', s, flags=re.M)


LINE_VERDICT = re.compile(r"(met|failed|unchecked) draft (line-\d+/\S+)")
RUN_HASH = re.compile(r"\b(build|judge)=[0-9a-f]+")
CHECK_SECTIONS = ("see", "never see", "see only", "ceiling")


def verdict_of(line):
    """The verdict word a try line starts with, or None."""
    m = LINE_VERDICT.match(line)
    if m:
        return m.group(1)
    return "refused" if line.startswith("refused:") else None


def norm(line):
    """A try line with the parts that differ by design blanked: the command, and each build and judge hash."""
    return "$" if line.startswith("$ ") else RUN_HASH.sub(r"\1=", line)


def paint(line, marks=None):
    """One try line as HTML: its verdict colour, with <mark> on each token that differs."""
    body = esc(line) if marks is None else "".join(f"<mark>{esc(s)}</mark>" if m else esc(s) for s, m in marks)
    v = verdict_of(line)
    cls = "failed" if v == "refused" else v
    return f'<span class="{cls}">{body}</span>' if cls else body


def marked(xs, ys):
    """A's and B's try lines as HTML, with each line and word that differs between them marked."""
    sm = difflib.SequenceMatcher(a=[norm(x) for x in xs], b=[norm(y) for y in ys], autojunk=False)
    oa, ob = [], []
    for tag, i1, i2, j1, j2 in sm.get_opcodes():
        if tag == "equal":
            oa += [paint(x) for x in xs[i1:i2]]
            ob += [paint(y) for y in ys[j1:j2]]
        else:
            # Lines that differ pair up in order and are marked word by word; the extra lines are marked whole.
            n = min(i2 - i1, j2 - j1) if tag == "replace" else 0
            for x, y in zip(xs[i1:i1 + n], ys[j1:j1 + n]):
                tx = [s for s in re.split(r"(\s+)", x) if s]
                ty = [s for s in re.split(r"(\s+)", y) if s]
                mx, my = [False] * len(tx), [False] * len(ty)
                ws = difflib.SequenceMatcher(a=[norm(s) for s in tx], b=[norm(s) for s in ty], autojunk=False)
                for tg, a1, a2, b1, b2 in ws.get_opcodes():
                    if tg != "equal":
                        for k in range(a1, a2):
                            mx[k] = not tx[k].isspace()
                        for k in range(b1, b2):
                            my[k] = not ty[k].isspace()
                oa.append(paint(x, list(zip(tx, mx))))
                ob.append(paint(y, list(zip(ty, my))))
            oa += [paint(x, [(x, True)]) for x in xs[i1 + n:i2]]
            ob += [paint(y, [(y, True)]) for y in ys[j1 + n:j2]]
    return "\n".join(oa), "\n".join(ob)


def verdict_row(sides):
    """One row with each build's verdicts, in the order its try printed them."""
    parts = []
    for key in ("A", "B", "H0"):
        vs = [v for v in map(verdict_of, sides[key]["lines"].splitlines()) if v]
        words = ", ".join(f'<span class="{"failed" if v == "refused" else v}">{v}</span>' for v in vs) or "no verdict"
        parts.append(f'<span class="vk">{key}</span> {words}')
    return '<p class="verdicts">' + '<span class="sep">·</span>'.join(parts) + "</p>"


def txtar_sections(text):
    parts = re.split(r"^-- (.+?) --$", text, flags=re.M)
    return [(parts[i], parts[i + 1].strip("\n")) for i in range(1, len(parts), 2)]


def example_table(draft, sides):
    """One row per example: its look, its checks, and the verdicts of A, B and H0."""
    per = {}
    for key in ("A", "B", "H0"):
        for line in sides[key]["lines"].splitlines():
            m = LINE_VERDICT.match(line)
            if m:
                per.setdefault(m.group(2), {}).setdefault(key, []).append(m.group(1))
    rows = []
    for f in draft:
        name = re.sub(r"\.txtar$", "", f["path"])
        secs = txtar_sections(f["text"])
        look = "; ".join(b for n, b in secs if n in ("look", "run"))
        checks = "; ".join(f"{n} {b}" for n, b in secs if n in CHECK_SECTIONS or n.startswith("floor"))
        cells = "".join(f'<td class="v {" ".join(per.get(name, {}).get(k, []))}">{", ".join(per.get(name, {}).get(k, [])) or "none"}</td>'
                        for k in ("A", "B", "H0"))
        rows.append(f"<tr><td><code>{esc(name)}</code></td><td><code>{esc(look)}</code></td><td><code>{esc(checks)}</code></td>{cells}</tr>")
    return ('<div class="tw"><table><thead><tr><th>Example</th><th>Look</th><th>Check</th>'
            '<th class="la">A</th><th class="lb">B</th><th>H0</th></tr></thead><tbody>' + "".join(rows) + "</tbody></table></div>")


def hashes(recs, side, field="hash"):
    seen = []
    for r in recs:
        h = r["sides"].get(side, {}).get(field)
        if h and h not in seen:
            seen.append(h)
    return ", ".join(seen)


def cmd_page(a):
    recs = [load_choice(p) for p in a.choices]
    goal, app = esc(a.goal), esc(a.app)
    probe = any(f"-- floor: equals --\n{PROBE}\n" in f["text"] for r in recs for f in r["draft"])
    judges = ", ".join(dict.fromkeys(filter(None, [hashes(recs, s, "judge") for s in ("A", "B", "H0")])))
    a_hash, h0_hash = hashes(recs, "A"), hashes(recs, "H0")
    w = [f'<meta charset="utf-8">\n<title>{goal} output picks</title>',
         '<meta name="viewport" content="width=device-width, initial-scale=1">',
         '<meta name="claude:viewport-fit-sides" content="cover">',
         '<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@400;600&family=IBM+Plex+Mono:wght@400;600&display=swap">',
         f"<style>\n{STYLE}\n</style>", "<main>", f"<h1>{goal} output picks</h1>"]
    lede = (f"Questions on what the output of {app} shows, for the Goal {goal}. "
            "Each shows the real <code>hyp try</code> lines of two builds, A and B. "
            "The examples do not decide between their outputs. "
            "You pick the output you want, and a check cut from it becomes an example. "
            "A row of verdicts heads each choice, and a mark shows each line and word that differs between A and B.")
    if probe:
        lede += (" The agent wrote only each run and its inputs. "
                 f"No output equals the check <code>{PROBE}</code>, so each try prints the whole output.")
    w.append(f'<p class="lede">{lede}</p>')
    w.append('<dl class="src">')
    w.append("<dt>A</dt><dd>The trial build" + (f", <code>build={esc(a_hash)}</code>" if a_hash else "")
             + ". An agent wrote it to print the output before the add. The Goal's builder writes its own code.</dd>")
    w.append("<dt>B</dt><dd>A switched build: a copy of A with one line changed. "
             "Each question has its own B, and its one-line change is folded under the choice.</dd>")
    w.append("<dt>H0</dt><dd>The Goal's starting build" + (f", <code>build={esc(h0_hash)}</code>" if h0_hash else "")
             + ". Its output is folded under each choice.</dd>")
    w.append(f"<dt>{app}</dt><dd>The app the examples run on. In each line, <code>build=</code> names a build of {app}, "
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
        probed = all(f"-- floor: equals --\n{PROBE}\n" in f["text"] for f in r["draft"])
        if not probed:
            w.append(verdict_row(s))
        ha, hb = marked(s["A"]["lines"].splitlines(), s["B"]["lines"].splitlines())
        w.append(f'<div class="choice"><div><p class="label la">A · trial build</p><pre class="ka">{ha}</pre></div>'
                 f'<div><p class="label lb">B · switched build</p><pre class="kb">{hb}</pre></div></div>')
        if not probed and len(r["draft"]) > 1:
            w.append(example_table(r["draft"], s))
        example = "".join(f"--- {f['path']}\n{f['text']}" for f in r["draft"])
        example += "\nThe one-line change, B against A:\n" + "\n".join(r["change"])
        for title, text in (("The example and the one-line change", example), ("H0's output", s["H0"]["lines"])):
            w.append(f"<details><summary>{esc(title)}</summary><pre>{term(text)}</pre></details>")
        pick = esc(r["pick"]) if r.get("pick") else "not given yet."
        w.append(f'<p class="answer">Your pick: {pick}</p></section>')
    w.append("</main>")
    with open(a.out, "w", encoding="utf-8") as f:
        f.write("\n".join(w) + "\n")
    print(f"wrote {a.out}")


def main(argv=None):
    ap = argparse.ArgumentParser(prog="rehearse.py", description=__doc__,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)

    p = sub.add_parser("switch")
    p.add_argument("src"); p.add_argument("dst")
    p.add_argument("--file", required=True); p.add_argument("--old", required=True); p.add_argument("--new", required=True)
    p.set_defaults(func=cmd_switch)

    p = sub.add_parser("probe")
    p.add_argument("dir"); p.add_argument("--run", required=True)
    p.add_argument("--input", action="append", default=[]); p.add_argument("--words", default=PROBE_WORDS)
    p.set_defaults(func=cmd_probe)

    p = sub.add_parser("try")
    p.add_argument("--judge", required=True); p.add_argument("--examples", required=True)
    p.add_argument("builds", nargs="+")
    p.set_defaults(func=cmd_try)

    p = sub.add_parser("scratch")
    for f in ("--judge", "--name", "--base", "--words", "--examples", "--trial"):
        p.add_argument(f, required=True)
    p.add_argument("--line", action="append", required=True)
    p.add_argument("--switch", action="append", default=[])
    p.add_argument("--h0-switch", action="append", default=[])
    p.add_argument("--keep")
    p.set_defaults(func=cmd_scratch)

    p = sub.add_parser("search")
    for f in ("--judge", "--run", "--input-path", "--inputs", "--trial", "--switched", "--out"):
        p.add_argument(f, required=True)
    p.set_defaults(func=cmd_search)

    p = sub.add_parser("choice")
    for f in ("--judge", "--examples", "--trial", "--switched", "--h0", "--question", "--out"):
        p.add_argument(f, required=True)
    p.add_argument("--note", default="")
    p.add_argument("--of", default="", help="the pick this choice follows from, when it is a consequence of one")
    p.set_defaults(func=cmd_choice)

    p = sub.add_parser("pick")
    p.add_argument("choice"); p.add_argument("--words", required=True)
    p.set_defaults(func=cmd_pick)

    p = sub.add_parser("page")
    p.add_argument("--goal", required=True); p.add_argument("--app", default="the app")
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
