"""Run rehearse.py on a toy repo, judged by a hyp built from this repo's source.

The toy app is greet. H0 prints hello. The trial build prints hi and the name
it reads, or nobody. Every store is a temp folder, and HYP_STORE names a decoy
that must stay absent. The test skips when Go is missing, or when the skill
does not sit inside the hyp repository.
"""
import html, json, os, re, shutil, subprocess, sys, tempfile, unittest

HERE = os.path.dirname(os.path.realpath(__file__))
SCRIPT = os.path.join(HERE, "..", "rehearse.py")
REPO = os.path.realpath(os.path.join(HERE, "..", "..", "..", ".."))

H0 = "#!/bin/sh\necho hello\n"
TRIAL = '#!/bin/sh\nname=$(cat name 2>/dev/null)\n[ -n "$name" ] || name=nobody\necho "hi, $name"\n'
HI = ("-- words --\ngreet says hi to the name it reads.\n-- input/name --\nAnn\n"
      "-- run --\nsh greet.sh\n-- floor: contains --\nhi, Ann\n")
QUIET = ("-- words --\ngreet prints no debug text.\n-- input/name --\nAnn\n"
         "-- run --\nsh greet.sh\n-- floor: contains --\nexit 0\n-- ceiling --\ndebug\n")
LINES = ["--line", "gap: greet says hi to the name it reads", "--line", "guard: greet prints no debug text"]


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as f:
        f.write(text)


def read(path):
    with open(path) as f:
        return f.read()


def visible(page):
    page = re.sub(r"<style>.*?</style>", " ", page, flags=re.S)
    return html.unescape(re.sub(r"<[^>]+>", " ", page))


class Rehearse(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        if not shutil.which("go"):
            raise unittest.SkipTest("Go is missing")
        if not os.path.isfile(os.path.join(REPO, "cmd", "hyp", "main.go")):
            raise unittest.SkipTest("the skill does not sit inside the hyp repository")
        cls.root = tempfile.mkdtemp(prefix="rehearse-test-")
        cls.judge = os.path.join(cls.root, "judge", "hyp")
        env = dict(os.environ, CGO_ENABLED="0")
        r = subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-o", cls.judge, "./cmd/hyp"],
                           cwd=REPO, env=env, capture_output=True, text=True)
        if r.returncode != 0:
            raise RuntimeError("go build: " + r.stdout + r.stderr)
        cls.toy = os.path.join(cls.root, "toy")
        cls.decoy = os.path.join(cls.root, "owner-store")
        cls.env = {k: v for k, v in os.environ.items() if not k.startswith("HYP_")}
        cls.env.update(HOME=os.path.join(cls.root, "home"), HYP_STORE=cls.decoy, HYP_ACTOR="owner")
        write(os.path.join(cls.toy, "h0", "greet.sh"), H0)
        write(os.path.join(cls.toy, "trial", "greet.sh"), TRIAL)
        write(os.path.join(cls.toy, "ex", "line-1", "hi.txtar"), HI)
        write(os.path.join(cls.toy, "ex", "line-2", "quiet.txtar"), QUIET)
        for name, text in (("1", "Ann\n"), ("2", "Bo\n"), ("3", "")):
            write(os.path.join(cls.toy, "inputs", name), text)
        write(os.path.join(cls.toy, "inputs-ann", "1"), "Ann\n")
        for src, dst, old, new in (
                ("trial", "s-hey", 'echo "hi, $name"', 'echo "hey, $name"'),
                ("trial", "s-nobody", '[ -n "$name" ] || name=nobody', ":"),
                ("h0", "h0-debug", "echo hello", "echo debug: hello"),
                ("h0", "h0-shout", "echo hello", "echo DEBUG: hello")):
            code, out = cls.run_script("switch", src, dst, "--file", "greet.sh", "--old", old, "--new", new)
            if code != 0:
                raise RuntimeError(out)

    @classmethod
    def tearDownClass(cls):
        shutil.rmtree(cls.root, ignore_errors=True)

    @classmethod
    def run_script(cls, *args):
        r = subprocess.run([sys.executable, "-B", SCRIPT] + list(args), cwd=cls.toy, env=cls.env,
                           capture_output=True, text=True)
        return r.returncode, r.stdout + r.stderr

    def tearDown(self):
        self.assertFalse(os.path.exists(self.decoy), "a step wrote to the store HYP_STORE names")

    def test_switch_changes_exactly_one_line(self):
        code, out = self.run_script("switch", "trial", "s-one", "--file", "greet.sh",
                                    "--old", 'echo "hi, $name"', "--new", 'echo "yo, $name"')
        self.assertEqual(code, 0, out)
        self.assertIn("greet.sh:4", out)
        code, out = self.run_script("switch", "trial", "s-none", "--file", "greet.sh",
                                    "--old", "no such line", "--new", "x")
        self.assertEqual(code, 1, out)
        self.assertIn("0 lines of greet.sh equal --old", out)
        self.assertFalse(os.path.exists(os.path.join(self.toy, "s-none")))

    def test_try_prints_each_verdict_by_build(self):
        code, out = self.run_script("try", "--judge", self.judge, "--examples", "ex",
                                    "h0", "trial", "s-hey", "s-nobody")
        self.assertEqual(code, 0, out)
        self.assertIn("$ hyp try ex s-hey\nfailed draft line-1/hi ", out)
        rows = out.split("verdicts:\n", 1)[1].splitlines()
        self.assertEqual(rows[1].split(), ["line-1/hi", "failed", "met", "failed", "met"])
        self.assertEqual(rows[2].split(), ["line-2/quiet", "met", "met", "met", "met"])

    def test_scratch_names_the_build_of_each_land_line(self):
        code, out = self.run_script("scratch", "--judge", self.judge, "--name", "greet", "--base", "h0",
                                    "--words", "greet says hi.", *LINES, "--examples", "ex", "--trial", "trial",
                                    "--switch", "s-hey", "--switch", "s-nobody",
                                    "--h0-switch", "line-2=h0-debug", "--h0-switch", "line-2=h0-shout")
        self.assertEqual(code, 0, out)
        summary = out.split("== the rehearsal\n", 1)[1]
        self.assertIn("state: open has a candidate", summary)
        lands = summary.split("land lines:\n", 1)[1].split("no land line:\n", 1)[0]
        self.assertRegex(lands, r"trial build trial, build=\w{12}\n")
        self.assertRegex(lands, r"switched build s-nobody, build=\w{12}: the examples do not separate it")
        self.assertNotIn("s-hey", lands)
        self.assertRegex(summary, r"switched build s-hey, build=\w{12}: failed line-1/hi")
        self.assertRegex(summary, r"line-2: switched build of H0 h0-debug, build=\w{12}: failed line-2/quiet")
        self.assertRegex(summary, r"h0-shout, build=\w{12}: no example of line-2 failed")
        self.assertIn("The scratch store is deleted.", out)

    def test_scratch_shows_a_refused_add_and_runs_nothing(self):
        code, out = self.run_script("scratch", "--judge", self.judge, "--name", "greet", "--base", "h0",
                                    "--words", "greet says hi.", "--line", "gap: hi", "--line", "gap: quiet",
                                    "--examples", "ex", "--trial", "trial")
        self.assertEqual(code, 1, out)
        self.assertIn("refused: Kind:", out)
        self.assertNotIn("$ hyp run", out)

    def test_scratch_never_keeps_its_store_at_the_owner_store(self):
        code, out = self.run_script("scratch", "--judge", self.judge, "--name", "greet", "--base", "h0",
                                    "--words", "w", *LINES, "--examples", "ex", "--trial", "trial",
                                    "--keep", self.decoy)
        self.assertEqual(code, 2, out)
        self.assertIn("is the owner's store", out)

    def test_search_finds_no_input_and_says_it_proves_nothing(self):
        code, out = self.run_script("search", "--judge", self.judge, "--run", "sh greet.sh",
                                    "--input-path", "name", "--inputs", "inputs-ann",
                                    "--trial", "trial", "--switched", "s-nobody", "--out", "found-none")
        self.assertEqual(code, 1, out)
        self.assertIn("This proves nothing", out)
        self.assertFalse(os.path.exists(os.path.join(self.toy, "found-none")))

    def test_search_pair_pick_and_page(self):
        code, out = self.run_script("search", "--judge", self.judge, "--run", "sh greet.sh",
                                    "--input-path", "name", "--inputs", "inputs",
                                    "--trial", "trial", "--switched", "s-nobody", "--out", "found")
        self.assertEqual(code, 0, out)
        self.assertIn("Input 3, 3 of 3, separates the two builds.", out)
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "found", "--trial", "trial",
                                    "--switched", "s-nobody", "--h0", "h0", "--out", "choice-empty.json",
                                    "--question", "What does greet say when the name is empty?",
                                    "--note", "The `name` file is empty.")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "probe-ann", "--run", "sh greet.sh", "--input", "name=inputs/1")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "probe-ann", "--trial", "trial",
                                    "--switched", "s-hey", "--h0", "h0", "--out", "choice-word.json",
                                    "--question", "Which word starts the greeting?")
        self.assertEqual(code, 0, out)

        rec = json.loads(read(os.path.join(self.toy, "choice-empty.json")))
        self.assertEqual(rec["change"], ["greet.sh:3", '< [ -n "$name" ] || name=nobody', "> :"])
        self.assertIsNone(rec["pick"])

        code, out = self.run_script("page", "--goal", "greet", "--app", "greet", "--out", "picks.html",
                                    "choice-empty.json", "choice-word.json")
        self.assertEqual(code, 0, out)
        page = read(os.path.join(self.toy, "picks.html"))
        sections = re.findall(r'<section class="q".*?</section>', page, flags=re.S)
        self.assertEqual(len(sections), 2)
        self.assertEqual(len(re.findall(r'<li><a href="#q\d">', page)), 2)
        ka = re.search(r'<pre class="ka">(.*?)</pre>', sections[0], flags=re.S).group(1)
        kb = re.search(r'<pre class="kb">(.*?)</pre>', sections[0], flags=re.S).group(1)
        a, b = (html.unescape(re.sub(r"<[^>]+>", "", k)) for k in (ka, kb))
        # The one word that differs is marked on each side; the build and judge hashes are not.
        self.assertIn("output: hi, <mark>nobody</mark>", ka)
        self.assertNotIn("<mark>build=", ka + kb)
        # A probe fails by design, so its choice has no row of verdicts.
        self.assertNotIn('class="verdicts"', sections[0])
        self.assertIn("$ hyp try found trial", a)
        self.assertRegex(a, r"failed draft line-1/probe example=\w{12} build=\w{12} judge=\w{12}: floor 1: equals \(probe\)")
        self.assertIn("  output: hi, nobody\n", a)
        self.assertIn("  output: hi, \n", b)
        self.assertNotIn("output: hi, nobody", b)
        self.assertIn(f"build={rec['sides']['A']['hash']}", page)
        self.assertIn(f"build={rec['sides']['H0']['hash']}", page)
        self.assertIn("<details><summary>H0's output</summary>", sections[0])
        self.assertIn("<details><summary>The example and the one-line change</summary>", sections[0])
        self.assertIsNone(re.search(r"\b(wrong|right|demo)\b", visible(page), flags=re.I))
        self.assertEqual(page.count("Your pick: not given yet."), 2)

        code, out = self.run_script("pick", "choice-empty.json", "--words", "A, hi, nobody.")
        self.assertEqual(code, 0, out)
        self.run_script("page", "--goal", "greet", "--app", "greet", "--out", "picks.html",
                        "choice-empty.json", "choice-word.json")
        page = read(os.path.join(self.toy, "picks.html"))
        self.assertIn("Your pick: A, hi, nobody.", page)
        self.assertEqual(page.count("Your pick: not given yet."), 1)

    def test_page_verdicts_and_table(self):
        rule = os.path.join(self.toy, "rule", "line-1")
        write(os.path.join(rule, "hi.txtar"), HI)
        write(os.path.join(rule, "ann.txtar"), HI.replace("-- floor: contains --\nhi, Ann", "-- floor: contains --\nAnn"))
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "rule", "--trial", "trial",
                                    "--switched", "s-hey", "--h0", "h0", "--out", "choice-rule.json",
                                    "--question", "Which word starts the greeting?",
                                    "--note", "Two examples show the rule.")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("page", "--goal", "greet", "--app", "greet", "--out", "rule.html", "choice-rule.json")
        self.assertEqual(code, 0, out)
        page = read(os.path.join(self.toy, "rule.html"))
        row = re.search(r'<p class="verdicts">(.*?)</p>', page, flags=re.S)
        self.assertIsNotNone(row, page)
        self.assertEqual(" ".join(visible(row.group(1)).split()).replace(" ,", ","), "A met, met · B met, failed · H0 failed, failed")
        table = re.search(r"<table>.*?</table>", page, flags=re.S).group(0)
        cells = [" ".join(visible(c).split()).replace(" ,", ",") for c in re.findall(r"<tr>(.*?)</tr>", table, flags=re.S)[1:]]
        self.assertEqual(cells, ["line-1/ann sh greet.sh floor: contains Ann met met failed",
                                 "line-1/hi sh greet.sh floor: contains hi, Ann met failed failed"])
        kb = re.search(r'<pre class="kb">(.*?)</pre>', page, flags=re.S).group(1)
        ka = re.search(r'<pre class="ka">([^~]+?)</pre>', page).group(1)
        # The verdict word that differs is marked on its own, and B's extra output lines are marked whole.
        self.assertIn('<span class="met"><mark>met</mark> draft line-1/hi', ka)
        self.assertIn('<span class="failed"><mark>failed</mark> draft line-1/hi', kb)
        self.assertIn("<mark>  output: hey, Ann</mark>", kb)
        same = [ln for ln in (ka + "\n" + kb).split("\n") if "line-1/ann" in ln]
        self.assertEqual(len(same), 2)
        self.assertNotIn("<mark>", "".join(same))
        self.assertIsNone(re.search(r"\b(wrong|right|demo)\b", visible(page), flags=re.I))

        # A consequence of an earlier pick goes after the open questions, under its own heading.
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "rule", "--trial", "trial",
                                    "--switched", "s-nobody", "--h0", "h0", "--out", "choice-of.json",
                                    "--question", "Does an empty name still greet?", "--of", "Which word starts the greeting?")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("page", "--goal", "greet", "--app", "greet", "--out", "of.html",
                                    "choice-of.json", "choice-rule.json")
        self.assertEqual(code, 0, out)
        page = read(os.path.join(self.toy, "of.html"))
        heads = re.findall(r'<h2><span class="num">(\d+)\.</span>([^<]+)', page)
        self.assertEqual(heads, [("1", "Which word starts the greeting?"), ("2", "Does an empty name still greet?")])
        self.assertLess(page.index("Which word starts"), page.index("Consequences of your picks"))
        self.assertLess(page.index("Consequences of your picks"), page.index("Does an empty name still greet?</h2>"))
        self.assertIn("Follows from: Which word starts the greeting?", visible(page))


if __name__ == "__main__":
    unittest.main()
