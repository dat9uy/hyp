"""Run rehearse.py on a toy repo, judged by a hyp built from this repo's source.

The toy app is greet. H0 says hello. The trial build says hi and the name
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
      "-- look --\nsh greet.sh\n-- see --\nhi, Ann\n")
QUIET = ("-- words --\ngreet writes no debug text.\n-- input/name --\nAnn\n"
         "-- look --\nsh greet.sh\n-- see --\nexit 0\n-- never see --\ndebug\n")
LINES = ["--line", "gap: greet says hi to the name it reads", "--line", "keep: greet prints no debug text"]
# An app with calls: H0 says hello to each hi; the trial build greets a name, or refuses no name.
APP_H0 = '#!/bin/sh\ncase "$1" in\nhi) echo hello; echo done;;\nver) echo v1;;\nspec) echo "rule hi/1: hi greets";;\nesac\n'
APP_TRIAL = ('#!/bin/sh\ncase "$1" in\nhi) [ -n "$2" ] || { echo "no name"; exit 2; }; echo "hi, $2"; echo done;;\n'
             'ver) echo v1;;\nspec) echo "rule hi/1: hi needs a name";;\nesac\n')
CALLS = 'for a in "hi Ann" ver hi; do echo "$ sh app.sh $a"; sh app.sh $a; echo "exit $?"; done'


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
        write(os.path.join(cls.toy, "app", "h0", "app.sh"), APP_H0)
        write(os.path.join(cls.toy, "app", "trial", "app.sh"), APP_TRIAL)
        write(os.path.join(cls.toy, "ex", "line-1", "hi.txtar"), HI)
        write(os.path.join(cls.toy, "ex", "line-2", "quiet.txtar"), QUIET)
        for name, text in (("1", "Ann\n"), ("2", "Bo\n"), ("3", "")):
            write(os.path.join(cls.toy, "inputs", name), text)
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

    def test_marks_compare_hashes_and_names_by_first_appearance(self):
        sys.dont_write_bytecode = True
        sys.path.insert(0, os.path.dirname(SCRIPT))
        import rehearse
        marks = lambda h: [html.unescape(m) for m in re.findall(r"<mark>(.*?)</mark>", h)]
        # Each build makes its own ids, hashes and names: values alone mark nothing.
        a, b = rehearse.marked(["add 70956292a0e2: added hahij-jabas with H0 hyp=82e49e52242d"],
                               ["add b6e8647a494e: added rotab-vofur with H0 hyp=5a906f8be01d"])
        self.assertEqual((marks(a), marks(b)), ([], []))
        # A name in the refusal is new; the add then takes a second name, not the first.
        a, b = rehearse.marked(["guard form: line-1/hello has no check",
                                "add 70956292a0e2: added hahij-jabas with H0 hyp=82e49e52242d"],
                               ["guard form: zujag-zihat line-1/hello has no check",
                                "add b6e8647a494e: added rotab-vofur with H0 hyp=5a906f8be01d"])
        self.assertEqual(marks(a), ["hahij-jabas"])
        self.assertEqual(marks(b), ["zujag-zihat", "rotab-vofur"])
        # Two rows that are not alike are marked whole, not word by word.
        a, b = rehearse.marked(["  event output: state when: b99975ff57aa + 0 results, hyp=82e49e52242d"],
                               ["  event output: refused: no Goal named diroh-tatir"])
        self.assertEqual(marks(a), ["  event output: state when: b99975ff57aa + 0 results, hyp=82e49e52242d"])
        self.assertEqual(marks(b), ["  event output: refused: no Goal named diroh-tatir"])

    def test_differs_counts_no_row_that_differs_only_in_values(self):
        sys.dont_write_bytecode = True
        sys.path.insert(0, os.path.dirname(SCRIPT))
        import rehearse
        # One fault: the outputs differ only in Goal names, ids and how the names repeat.
        a = ["$ hyp try d cand",
             "state unchecked draft line-2/form pair=568671e0c93f build=0ef13fb1c6e4 judge=ddbdbfe34f5d",
             "  event output: refused: form: line-1/hello has no check", "  event output: exit 1",
             "  event output: event add 70956292a0e2: added hahij-jabas with H0 build=fbc5e46e3d5b hyp=82e49e52242d",
             "  event output: $ hyp status ", "  event output: refused: no Goal named ", "exit 0"]
        b = ["$ hyp try d sw/s3",
             "state unchecked draft line-2/form pair=568671e0c93f build=de804d1536c5 judge=ddbdbfe34f5d",
             "  event output: refused: form: zujag-zihat line-1/hello has no check", "  event output: exit 1",
             "  event output: event add b6e8647a494e: added rotab-vofur with H0 build=fbc5e46e3d5b hyp=5a906f8be01d",
             "  event output: $ hyp status zujag-zihat", "  event output: refused: no Goal named zujag-zihat", "exit 0"]
        self.assertEqual(rehearse.differs(a, b), (0, [], []))
        # One fault for each check: each build refuses at another check.
        a2 = a[:2] + ["  event output: refused: form: line-1/hello has no check", "  event output: exit 1", "exit 0"]
        b2 = b[:2] + ["  event output: refused: Lines: jogif-lidog has no gap line", "  event output: exit 1", "exit 0"]
        self.assertEqual(rehearse.differs(a2, b2), (1, [a2[2]], [b2[2]]))
        # A row that one side alone holds counts once.
        self.assertEqual(rehearse.differs(a2, a2[:3] + ["  event output: event tail: x"] + a2[3:])[0], 1)

    def test_choice_and_page_give_the_count_and_the_page_hides_it(self):
        code, out = self.run_script("switch", "trial", "s-same", "--file", "greet.sh",
                                    "--old", 'echo "hi, $name"', "--new", 'echo "hi, $name" # same output')
        self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "probe-count", "--look", "sh greet.sh", "--input", "name=inputs/1")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "probe-count", "--trial", "trial",
                                    "--switched", "s-same", "--h0", "h0", "--out", "count-same.json",
                                    "--question", "Does a comment change the greeting?")
        # A count of 0 warns and does not refuse.
        self.assertEqual(code, 0, out)
        self.assertIn("rows that differ apart from hashes and Goal names: 0\n", out)
        self.assertIn("no consequence: build and s-same differ only in hashes or Goal names.", out)
        code, out = self.run_script("switch", "trial", "s-hey2", "--file", "greet.sh",
                                    "--old", 'echo "hi, $name"', "--new", 'echo "hey, $name"')
        self.assertEqual(code, 0, out)
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "probe-count", "--trial", "trial",
                                    "--switched", "s-hey2", "--h0", "h0", "--out", "count-hey.json",
                                    "--question", "Which word starts the greeting?")
        self.assertEqual(code, 0, out)
        self.assertIn("rows that differ apart from hashes and Goal names: 1\n"
                      "  build:   event output: hi, Ann\n  s-hey2:   event output: hey, Ann\n", out)
        self.assertNotIn("no consequence", out)
        code, out = self.run_script("page", "--goal", "greet", "--app", "greet", "--out", "count.html",
                                    "count-same.json", "count-hey.json")
        self.assertEqual(code, 0, out)
        self.assertIn("choice 1, s-same: rows that differ apart from hashes and Goal names: 0\n", out)
        self.assertIn("choice 2, s-hey2: rows that differ apart from hashes and Goal names: 1\n", out)
        # The page shows hyp's rows and no count that a script decides.
        page = visible(read(os.path.join(self.toy, "count.html")))
        self.assertNotIn("rows that differ", page)
        self.assertNotIn("no consequence", page)

    def test_whole_words_match_a_see_as_hyp_holds_it(self):
        sys.dont_write_bytecode = True
        sys.path.insert(0, os.path.dirname(SCRIPT))
        import rehearse
        w = rehearse.whole_words
        self.assertTrue(w("hi, Ann\nexit 0\n", "Ann"))
        self.assertFalse(w("hi, Anna\n", "Ann"))
        self.assertTrue(w("hi, Anna\nAnn\n", "Ann"))
        self.assertTrue(w("hi, Ann\n", ", Ann"))  # a text that ends in punctuation needs nothing next to it
        self.assertFalse(w("x-y\n", "x"))  # - and _ are word runes
        self.assertFalse(w("h\u00e9llo\n", "h"))  # so is each letter
        self.assertTrue(w("hi, Ann\nexit 0\n", "Ann\nexit 0"))
        self.assertTrue(rehearse.seen("exit 0", ["hi", "exit 0"]))

    def test_switch_changes_exactly_one_place(self):
        code, out = self.run_script("switch", "trial", "s-one", "--file", "greet.sh",
                                    "--old", 'echo "hi, $name"', "--new", 'echo "yo, $name"')
        self.assertEqual(code, 0, out)
        self.assertIn("greet.sh:4", out)
        code, out = self.run_script("switch", "trial", "s-none", "--file", "greet.sh",
                                    "--old", "no such text", "--new", "x")
        self.assertEqual(code, 1, out)
        self.assertIn("greet.sh holds --old in 0 places; a switch changes exactly one place", out)
        self.assertFalse(os.path.exists(os.path.join(self.toy, "s-none")))

    def test_probe_writes_do_steps_and_a_try_shows_the_whole_reply(self):
        code, out = self.run_script("probe", "p-do", "--do", "echo Bo > name", "--do", "true",
                                    "--look", "sh greet.sh", "--point", "s=0123abcd")
        self.assertEqual(code, 0, out)
        text = read(os.path.join(self.toy, "p-do", "line-1", "probe.txtar"))
        self.assertEqual(text, "-- words --\nA probe. It has no check, so a try shows its whole reply.\n"
                               "-- point: s --\n0123abcd\n-- do --\necho Bo > name\ntrue\n-- look --\nsh greet.sh\n")
        code, out = self.run_script("probe", "p-run", "--do", "echo Bo > name", "--look", "sh greet.sh")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("try", "--judge", self.judge, "--examples", "p-run", "trial")
        self.assertEqual(code, 0, out)
        self.assertRegex(out, r"state unchecked draft line-1/probe pair=\w{12} build=\w{12} judge=\w{12}\n"
                              r"  event output: hi, Bo\n  event output: exit 0\n")
        self.assertEqual(out.split("states of the checks:\n", 1)[1].splitlines()[1].split(), ["line-1/probe", "unchecked"])
        code, out = self.run_script("probe", "p-two", "--look", "sh greet.sh\necho x")
        self.assertEqual(code, 2, out)
        self.assertIn("--look must hold text and no newline", out)
        self.assertFalse(os.path.exists(os.path.join(self.toy, "p-two")))

    def test_probe_key_puts_the_probe_of_each_line_in_one_folder(self):
        code, out = self.run_script("probe", "p-keys", "--look", "sh greet.sh", "--key", "line-1/hi")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "p-keys", "--look", "cat greet.sh", "--key", "line-2/source")
        self.assertEqual(code, 0, out)
        self.assertIn(os.path.join("p-keys", "line-2", "source.txtar"), out)
        code, out = self.run_script("try", "--judge", self.judge, "--examples", "p-keys", "trial")
        self.assertEqual(code, 0, out)
        self.assertRegex(out, r"state unchecked draft line-1/hi pair=")
        self.assertRegex(out, r"state unchecked draft line-2/source pair=")
        before = read(os.path.join(self.toy, "p-keys", "line-1", "hi.txtar"))
        code, out = self.run_script("probe", "p-keys", "--look", "true", "--key", "line-1/hi")
        self.assertEqual(code, 2, out)
        self.assertIn("exists", out)
        self.assertEqual(read(os.path.join(self.toy, "p-keys", "line-1", "hi.txtar")), before)
        code, out = self.run_script("probe", "p-bad", "--look", "true", "--key", "hi")
        self.assertEqual(code, 2, out)
        self.assertIn("write line-N/NAME", out)
        self.assertFalse(os.path.exists(os.path.join(self.toy, "p-bad")))

    def test_try_shows_the_state_of_each_check_by_build(self):
        code, out = self.run_script("try", "--judge", self.judge, "--examples", "ex",
                                    "h0", "trial", "s-hey", "s-nobody")
        self.assertEqual(code, 0, out)
        self.assertIn("$ hyp try ex s-hey\ncall try: HYP_ACTOR=rehearsal hyp try ex s-hey\n"
                      "move absent-to-absent: none\nstate failed draft line-1/hi ", out)
        rows = out.split("states of the checks:\n", 1)[1].splitlines()
        self.assertEqual(rows[1].split(), ["line-1/hi", "failed", "met", "failed", "met"])
        self.assertEqual(rows[2].split(), ["line-2/quiet", "met", "met", "met", "met"])

    def test_scratch_names_the_build_of_each_land_row(self):
        code, out = self.run_script("scratch", "--judge", self.judge, "--base", "h0",
                                    "--words", "greet says hi.", *LINES, "--examples", "ex", "--trial", "trial",
                                    "--switch", "s-hey", "--switch", "s-nobody",
                                    "--h0-switch", "line-2=h0-debug", "--h0-switch", "line-2=h0-shout")
        self.assertEqual(code, 0, out)
        summary = out.split("== the rehearsal\n", 1)[1]
        self.assertIn("state: open has a candidate", summary)
        self.assertRegex(summary, r"\nname: [bdfghjklmnprstvz][aiou][bdfghjklmnprstvz][aiou][bdfghjklmnprstvz]-[a-z]{5} \(from the reply of the add")
        lands = summary.split("land rows:\n", 1)[1].split("no land row:\n", 1)[0]
        self.assertRegex(lands, r"trial build trial, build=\w{12}\n")
        self.assertRegex(lands, r"switched build s-nobody, build=\w{12}: the examples do not separate it")
        self.assertNotIn("s-hey", lands)
        self.assertRegex(summary, r"switched build s-hey, build=\w{12}: failed line-1/hi")
        self.assertRegex(summary, r"line-2: switched build of H0 h0-debug, build=\w{12}: failed line-2/quiet")
        self.assertRegex(summary, r"h0-shout, build=\w{12}: no example of line-2 failed")
        self.assertIn("The scratch store is deleted.", out)

    def test_scratch_store_starts_as_a_copy_and_leaves_the_source(self):
        code, out = self.run_script("scratch", "--judge", self.judge, "--base", "h0",
                                    "--words", "greet says hi.", *LINES, "--examples", "ex", "--trial", "trial",
                                    "--keep", "first")
        self.assertEqual(code, 0, out)
        src = os.path.join(self.toy, "first")
        before = sorted(os.path.relpath(os.path.join(r, f), src) for r, _, fs in os.walk(src) for f in fs)
        code, out = self.run_script("scratch", "--judge", self.judge, "--base", "h0",
                                    "--words", "greet says hi.", *LINES, "--examples", "ex", "--trial", "trial",
                                    "--store", "first")
        self.assertEqual(code, 1, out)
        self.assertIn("The scratch store starts as a copy of first.", out)
        self.assertIn("guard ", out)
        self.assertIn("The scratch store is deleted.", out)
        after = sorted(os.path.relpath(os.path.join(r, f), src) for r, _, fs in os.walk(src) for f in fs)
        self.assertEqual(before, after)

    def test_scratch_shows_a_refused_add_and_runs_nothing(self):
        code, out = self.run_script("scratch", "--judge", self.judge, "--base", "h0",
                                    "--words", "greet says hi.", "--line", "gap: hi", "--line", "gap: quiet",
                                    "--examples", "ex", "--trial", "trial")
        self.assertEqual(code, 2, out)
        self.assertIn("guard Kind:", out)
        self.assertIn("rule kinds/1:", out)
        self.assertNotIn("$ hyp run", out)

    def test_scratch_never_keeps_its_store_at_the_owner_store(self):
        code, out = self.run_script("scratch", "--judge", self.judge, "--base", "h0",
                                    "--words", "w", *LINES, "--examples", "ex", "--trial", "trial",
                                    "--keep", self.decoy)
        self.assertEqual(code, 2, out)
        self.assertIn("is the owner's store", out)

    def test_one_choice_holds_several_switched_builds(self):
        code, out = self.run_script("switch", "trial", "s-yo", "--file", "greet.sh",
                                    "--old", 'echo "hi, $name"', "--new", 'echo "yo, $name"')
        self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "probe-two", "--look", "sh greet.sh", "--input", "name=inputs/1")
        self.assertEqual(code, 0, out)
        # Two switched builds of one name cannot both be picked by it.
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "probe-two", "--trial", "trial",
                                    "--switched", "s-hey", "--switched", "s-hey", "--h0", "h0", "--out", "dup.json",
                                    "--question", "Which word starts the greeting?")
        self.assertEqual(code, 2, out)
        self.assertFalse(os.path.exists(os.path.join(self.toy, "dup.json")))
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "probe-two", "--trial", "trial",
                                    "--switched", "s-hey", "--switched", "s-yo", "--h0", "h0", "--out", "two.json",
                                    "--question", "Which word starts the greeting?")
        self.assertEqual(code, 0, out)
        self.assertIn("  build:   event output: hi, Ann\n  s-hey:   event output: hey, Ann\n", out)
        self.assertIn("  build:   event output: hi, Ann\n  s-yo:   event output: yo, Ann\n", out)
        rec = json.loads(read(os.path.join(self.toy, "two.json")))
        self.assertEqual(rec["change"], ["greet.sh:4", '< echo "hi, $name"', '> echo "hey, $name"'])
        self.assertEqual([x["key"] for x in rec["more"]], ["C"])
        self.assertEqual(rec["more"][0]["change"], ["greet.sh:4", '< echo "hi, $name"', '> echo "yo, $name"'])
        code, out = self.run_script("page", "--goal", "greet", "--app", "greet", "--out", "two.html", "two.json")
        self.assertEqual(code, 0, out)
        self.assertIn("choice 1, s-hey: rows that differ apart from hashes and Goal names: 1\n", out)
        self.assertIn("choice 1, s-yo: rows that differ apart from hashes and Goal names: 1\n", out)
        page = read(os.path.join(self.toy, "two.html"))
        # One number holds both switched builds, side by side with build, each named as a pick names it.
        self.assertEqual(len(re.findall(r'<section class="q"', page)), 1)
        for name in ("s-hey", "s-yo"):
            self.assertIn(f"{name} · switched build", page)
            self.assertIn(f"<dt>switched build</dt><dd><b>{name}</b></dd>", page)
        self.assertEqual(len(re.findall(r'<pre class="kb">', page)), 2)
        ka = re.search(r'<pre class="ka">(.*?)</pre>', page, flags=re.S).group(1)
        self.assertIn("event output: <mark>hi,</mark> Ann", ka)
        self.assertIn("event output: <mark>yo,</mark> Ann", page)

    def test_choice_pick_and_page(self):
        code, out = self.run_script("probe", "found", "--look", "sh greet.sh", "--input", "name=inputs/3")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "found", "--trial", "trial",
                                    "--switched", "s-nobody", "--h0", "h0", "--out", "choice-empty.json",
                                    "--question", "What does greet say when the name is empty?",
                                    "--note", "The `name` file is empty.")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "probe-ann", "--look", "sh greet.sh", "--input", "name=inputs/1")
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
        self.assertIn("event output: hi, <mark>nobody</mark>", ka)
        self.assertNotIn("<mark>build=", ka + kb)
        # A probe fails by design, so its choice has no row of the states of its checks.
        self.assertNotIn('class="verdicts"', sections[0])
        self.assertIn("$ hyp try found trial", a)
        self.assertRegex(a, r"state unchecked draft line-1/probe pair=\w{12} build=\w{12} judge=\w{12}\n")
        self.assertIn("  event output: hi, nobody\n", a)
        self.assertIn("  event output: hi, \n", b)
        self.assertNotIn("event output: hi, nobody", b)
        self.assertIn(f"build={rec['sides']['A']['hash']}", page)
        self.assertIn(f"build={rec['sides']['H0']['hash']}", page)
        self.assertIn("<details><summary>H0's output</summary>", sections[0])
        self.assertIn("<details><summary>The example</summary>", sections[0])
        self.assertIn('<dt>source change</dt><dd><pre>greet.sh:3\n&lt; [ -n "$name" ] || name=nobody\n&gt; :</pre>',
                      sections[0])
        self.assertIsNone(re.search(r"\b(wrong|right|demo)\b", visible(page), flags=re.I))
        self.assertEqual(page.count("Your pick: not given yet."), 2)

        code, out = self.run_script("pick", "choice-empty.json", "--words", "A, hi, nobody.")
        self.assertEqual(code, 0, out)
        self.run_script("page", "--goal", "greet", "--app", "greet", "--out", "picks.html",
                        "choice-empty.json", "choice-word.json")
        page = read(os.path.join(self.toy, "picks.html"))
        self.assertIn("Your pick: A, hi, nobody.", page)
        self.assertEqual(page.count("Your pick: not given yet."), 1)
        self.assertIn("build · trial build", page)
        # Each pickable side has a name the owner can type: build and the switched build's folder.
        self.assertIn("s-nobody · switched build", page)
        self.assertIn("<dt>switched build</dt><dd><b>s-nobody</b></dd>", page)
        self.assertIsNone(re.search(r">(A|B) ·|\bA and B\b", page))

        # From a /goal pull request, A is the builder's candidate, not an agent's trial build.
        code, out = self.run_script("page", "--goal", "greet", "--app", "greet", "--pr", "7",
                                    "--out", "pr.html", "choice-empty.json")
        self.assertEqual(code, 0, out)
        page = read(os.path.join(self.toy, "pr.html"))
        self.assertIn("The candidate of pull request #7", page)
        self.assertIn("build · candidate", page)
        self.assertNotIn("trial build", page)
        self.assertNotIn("An agent wrote it", page)

    def test_cut_keeps_what_every_keeping_build_holds_and_a_break_does_not(self):
        tagged = TRIAL + 'echo "run=0123456789ab"\n'
        write(os.path.join(self.toy, "c-trial", "greet.sh"), tagged)
        for dst, old, new in (("c-keep", 'echo "run=0123456789ab"', 'echo "run=ba9876543210"'),
                              ("c-hey", 'echo "hi, $name"', 'echo "hey, $name"'),
                              ("c-same", '[ -n "$name" ] || name=nobody', ":")):
            code, out = self.run_script("switch", "c-trial", dst, "--file", "greet.sh", "--old", old, "--new", new)
            self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "c-probe", "--look", "sh greet.sh", "--input", "name=inputs/1")
        self.assertEqual(code, 0, out)
        args = ["cut", "--judge", self.judge, "--examples", "c-probe", "--trial", "c-trial", "--h0", "h0",
                "--keep", "c-keep", "--break", "line-1=c-hey", "--out", "c-out", "--report", "c-report.json"]
        code, out = self.run_script(*args)
        self.assertEqual(code, 0, out)
        self.assertIn("mask: run=H", out)
        # H0 lacks both rows, so the check runs to the masked one.
        self.assertIn("line-1/probe: hi, Ann\n    | run=H\n    fails on: H0, c-hey", out)
        self.assertIn("mismatches: none", out)
        cut = read(os.path.join(self.toy, "c-out", "line-1", "probe.txtar"))
        self.assertIn("-- see --\nhi, Ann\nrun=H\n", cut)
        self.assertIn("-- look --\n{ sh greet.sh; } >.rehearse-out 2>&1; c=$?; "
                      "sed -E 's/(run)=[0-9a-f]{12}/\\1=H/g' .rehearse-out; exit $c\n", cut)
        rep = json.loads(read(os.path.join(self.toy, "c-report.json")))
        self.assertEqual(rep["lines"]["line-1"]["checks"][0]["fails_on"], ["H0", "c-hey"])
        code, out = self.run_script(*[x if x not in ("c-out", "c-report.json") else x + "2" for x in args],
                                    "--break", "line-1=c-same")
        self.assertEqual(code, 1, out)
        self.assertIn("no check fails on c-same: its output is the same as the trial build's", out)

    def test_switch_list_makes_each_build_then_scratch_runs_them(self):
        lst = {"trial": "trial", "h0": "h0", "dir": "l-sw",
               "keep": [{"name": "hey", "file": "greet.sh", "old": 'echo "hi, $name"', "new": 'echo "hey, $name"'}],
               "break": [{"name": "somebody", "line": "line-1", "part": "nobody", "file": "greet.sh",
                          "old": "name=nobody", "new": "name=somebody"}],
               "h0_break": [{"name": "debug", "line": "line-2", "part": "no debug text", "file": "greet.sh",
                             "old": "echo hello", "new": "echo debug: hello"}]}
        write(os.path.join(self.toy, "l-builds.json"), json.dumps(lst))
        code, out = self.run_script("switch", "--list", "l-builds.json")
        self.assertEqual(code, 0, out)
        self.assertIn("3 switched builds in l-sw", out)
        self.assertIn('echo "hey, $name"', read(os.path.join(self.toy, "l-sw", "hey", "greet.sh")))
        self.assertIn("[ -n \"$name\" ] || name=somebody", read(os.path.join(self.toy, "l-sw", "somebody", "greet.sh")))
        self.assertIn("echo debug: hello", read(os.path.join(self.toy, "l-sw", "debug", "greet.sh")))
        code, out = self.run_script("switch", "--list", "l-builds.json")
        self.assertEqual(code, 0, out)
        self.assertIn("l-sw: made again", out)
        os.makedirs(os.path.join(self.toy, "l-mine"))
        write(os.path.join(self.toy, "l-mine.json"), json.dumps(dict(lst, dir="l-mine")))
        code, out = self.run_script("switch", "--list", "l-mine.json")
        self.assertEqual(code, 2, out)
        self.assertIn("no switch --list made it", out)
        code, out = self.run_script("switch", "trial", "l-two", "--file", "greet.sh", "--old", "name", "--new", "x")
        self.assertEqual(code, 1, out)
        self.assertIn("a switch changes exactly one place", out)
        code, out = self.run_script("scratch", "--judge", self.judge, "--words", "greet says hi.",
                                    *LINES, "--examples", "ex", "--list", "l-builds.json")
        self.assertEqual(code, 0, out)
        summary = out.split("== the rehearsal\n", 1)[1]
        self.assertRegex(summary, r"trial build trial, build=\w{12}\n")
        self.assertRegex(summary, r"switched build l-sw/somebody, build=\w{12}: the examples do not separate it")
        self.assertRegex(summary, r"switched build l-sw/hey, build=\w{12}: failed line-1/hi")
        self.assertRegex(summary, r"line-2: switched build of H0 l-sw/debug, build=\w{12}: failed line-2/quiet")
        self.assertNotIn("failed outside its line:", summary)

    def test_scratch_names_each_check_a_break_fails_outside_its_line(self):
        lst = {"trial": "trial", "h0": "h0", "dir": "o-sw",
               "break": [{"name": "hey", "line": "line-2", "part": "no debug text", "file": "greet.sh",
                          "old": 'echo "hi, $name"', "new": 'echo "hey, $name"'}]}
        write(os.path.join(self.toy, "o-builds.json"), json.dumps(lst))
        code, out = self.run_script("switch", "--list", "o-builds.json")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("scratch", "--judge", self.judge, "--words", "greet says hi.",
                                    *LINES, "--examples", "ex", "--list", "o-builds.json")
        self.assertEqual(code, 1, out)
        summary = out.split("== the rehearsal\n", 1)[1]
        self.assertRegex(summary, r"failed outside its line:\n"
                                  r"  switched build o-sw/hey of line-2, build=\w{12}: failed line-1/hi check=\w{12}\n")
        self.assertIn("The scratch store is deleted.", out)

    def test_cut_list_and_checks_page(self):
        lst = {"trial": "trial", "h0": "h0", "dir": "cl-sw",
               "break": [{"name": "hey", "line": "line-1", "part": "says hi", "file": "greet.sh",
                          "old": 'echo "hi, $name"', "new": 'echo "hey, $name"'}],
               "free": [{"line": "line-1", "part": "the comma", "why": "Your line leaves it to the builder."}],
               "unchecked": [{"line": "line-1", "part": "an empty name"}]}
        write(os.path.join(self.toy, "cl.json"), json.dumps(lst))
        write(os.path.join(self.toy, "cl-answers.json"),
              json.dumps([{"id": "C1", "what": "The greeting", "said": "hi", "became": "Line-1's check."}]))
        code, out = self.run_script("switch", "--list", "cl.json")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "cl-probe", "--look", "sh greet.sh", "--input", "name=inputs/1")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("cut", "--judge", self.judge, "--examples", "cl-probe", "--list", "cl.json",
                                    "--out", "cl-out", "--report", "cl-report.json")
        self.assertEqual(code, 0, out)
        self.assertIn("line-1/probe: hi, Ann\n    fails on: H0, cl-sw/hey", out)
        rep = json.loads(read(os.path.join(self.toy, "cl-report.json")))
        self.assertEqual(rep["mismatches"], [])
        self.assertTrue(rep["judge"].startswith("hyp "))
        code, out = self.run_script("checks-page", "--report", "cl-report.json", "--list", "cl.json",
                                    "--goal", "greet", "--words", "greet says hi.",
                                    "--line", "gap: greet says hi to the name it reads",
                                    "--answers", "cl-answers.json", "--out", "cl-page.html")
        self.assertEqual(code, 0, out)
        page = " ".join(visible(read(os.path.join(self.toy, "cl-page.html"))).split())
        self.assertIn("line-1 gap: greet says hi to the name it reads", page)
        self.assertIn('hey breaks “says hi”. greet.sh: echo "hi, $name" becomes echo "hey, $name"', page)
        self.assertIn("Free for the builder: the comma. Your line leaves it to the builder.", page)
        self.assertIn("Not checked yet: an empty name.", page)
        self.assertIn("Mismatches: none.", page)
        self.assertIn("H0 , the Goal's starting build", page)
        self.assertIn("C1 The greeting “hi” Line-1's check.", page)
        code, out = self.run_script("checks-page", "--report", "cl-report.json", "--list", "cl.json",
                                    "--goal", "greet", "--words", "w", "--line", "gap: x", "--line", "gap: y",
                                    "--out", "cl-page2.html")
        self.assertEqual(code, 0, out)
        self.assertIn("No check yet.", visible(read(os.path.join(self.toy, "cl-page2.html"))))

    def test_page_check_states_and_table(self):
        rule = os.path.join(self.toy, "rule", "line-1")
        write(os.path.join(rule, "hi.txtar"), HI)
        write(os.path.join(rule, "ann.txtar"), HI.replace("-- see --\nhi, Ann", "-- see --\nAnn"))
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
        self.assertEqual(" ".join(visible(row.group(1)).split()).replace(" ,", ","), "build met, met · s-hey met, failed · H0 failed, failed")
        table = re.search(r"<table>.*?</table>", page, flags=re.S).group(0)
        cells = [" ".join(visible(c).split()).replace(" ,", ",") for c in re.findall(r"<tr>(.*?)</tr>", table, flags=re.S)[1:]]
        self.assertEqual(cells, ["line-1/ann sh greet.sh see Ann met met failed",
                                 "line-1/hi sh greet.sh see hi, Ann met failed failed"])
        kb = re.search(r'<pre class="kb">(.*?)</pre>', page, flags=re.S).group(1)
        ka = re.search(r'<pre class="ka">([^~]+?)</pre>', page).group(1)
        # The word of a check's state that differs is marked on its own, and B's extra output rows are marked whole.
        self.assertIn('<span class="met">state <mark>met</mark> draft line-1/hi', ka)
        self.assertIn('<span class="failed">state <mark>failed</mark> draft line-1/hi', kb)
        self.assertIn("<mark>  event output: hey, Ann</mark>", kb)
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


    def test_cut_keeps_one_check_for_each_call_that_differs_on_h0(self):
        code, out = self.run_script("probe", "pc-probe", "--look", CALLS, "--key", "line-1/calls")
        self.assertEqual(code, 0, out)
        # No breaking build: H0 breaks the line.
        code, out = self.run_script("cut", "--judge", self.judge, "--examples", "pc-probe",
                                    "--trial", "app/trial", "--h0", "app/h0", "--out", "pc-out")
        self.assertEqual(code, 0, out)
        # Each check stops at the last row that H0 lacks; the call that H0 replies to alike gets none.
        self.assertIn("line-1: 2 checks\n"
                      "  line-1/calls: $ sh app.sh hi Ann\n    | hi, Ann\n    fails on: H0\n"
                      "  line-1/calls: $ sh app.sh hi\n    | no name\n    | exit 2\n    fails on: H0\n", out)
        self.assertNotIn("sh app.sh ver\n    |", out)
        self.assertIn("mismatches: none", out)
        cut = read(os.path.join(self.toy, "pc-out", "line-1", "calls.txtar"))
        self.assertTrue(cut.endswith("-- see --\n$ sh app.sh hi Ann\nhi, Ann\n"
                                     "-- see --\n$ sh app.sh hi\nno name\nexit 2\n"), cut)
        # A breaking build stays optional. One that no call check fails on gets the fewest more checks.
        code, out = self.run_script("switch", "app/trial", "pc-fin", "--file", "app.sh",
                                    "--old", "echo done", "--new", "echo fin")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("cut", "--judge", self.judge, "--examples", "pc-probe", "--trial", "app/trial",
                                    "--h0", "app/h0", "--break", "line-1=pc-fin", "--out", "pc-out2")
        self.assertEqual(code, 0, out)
        self.assertIn("line-1: 3 checks\n", out)
        self.assertIn("  line-1/calls: hi, Ann\n    | done\n    fails on: H0, pc-fin\n", out)
        self.assertIn("mismatches: none", out)

    def test_cut_relation_keeps_each_call_that_h0_meets_as_a_guard_check(self):
        code, out = self.run_script("probe", "rc-probe", "--look", CALLS, "--key", "line-1/calls")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("switch", "app/trial", "rc-v2", "--file", "app.sh",
                                    "--old", "ver) echo v1;;", "--new", "ver) echo v2;;")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("cut", "--judge", self.judge, "--examples", "rc-probe", "--trial", "app/trial",
                                    "--h0", "app/h0", "--relation", "line-1/calls=line-2",
                                    "--break", "line-2=rc-v2", "--out", "rc-out", "--report", "rc.json")
        self.assertEqual(code, 0, out)
        # The call that H0 replies to alike is a guard check of line-2, with its call row and all its rows.
        self.assertIn("line-2: 1 checks\n  line-2/calls, a guard check of line-1/calls, which H0 meets: "
                      "$ sh app.sh ver\n    | v1\n    | exit 0\n    fails on: rc-v2\n", out)
        self.assertIn("line-1: 2 checks\n", out)
        self.assertIn("mismatches: none", out)
        cut = read(os.path.join(self.toy, "rc-out", "line-2", "calls.txtar"))
        self.assertTrue(cut.endswith("-- see --\n$ sh app.sh ver\nv1\nexit 0\n"), cut)
        self.assertNotIn("hi, Ann", cut)
        rep = json.loads(read(os.path.join(self.toy, "rc.json")))
        self.assertEqual(rep["lines"]["line-2"]["kind"], "guard")
        self.assertEqual(rep["lines"]["line-2"]["checks"][0]["of"], "line-1/calls")
        code, out = self.run_script("cut", "--judge", self.judge, "--examples", "rc-probe", "--trial", "app/trial",
                                    "--h0", "app/h0", "--relation", "line-1/calls=line-1", "--out", "rc-out2")
        self.assertEqual(code, 2, out)

    def test_choice_force_replaces_a_choice_file_and_names_its_dropped_pick(self):
        code, out = self.run_script("probe", "fc-probe", "--look", "sh greet.sh", "--input", "name=inputs/1")
        self.assertEqual(code, 0, out)
        args = ("choice", "--judge", self.judge, "--examples", "fc-probe", "--trial", "trial",
                "--switched", "s-hey", "--h0", "h0", "--out", "fc.json", "--question", "Which word starts it?")
        code, out = self.run_script(*args)
        self.assertEqual(code, 0, out)
        code, out = self.run_script("pick", "fc.json", "--words", "hey")
        self.assertEqual(code, 0, out)
        # A rerun refuses the file that exists, and names the flag that replaces it.
        code, out = self.run_script(*args)
        self.assertEqual(code, 2, out)
        self.assertIn("fc.json exists; give --force to try the choice again", out)
        self.assertEqual(json.loads(read(os.path.join(self.toy, "fc.json")))["pick"], "hey")
        # --force replaces it, and names the pick that the old file held.
        code, out = self.run_script(*args, "--force")
        self.assertEqual(code, 0, out)
        self.assertIn("wrote fc.json\ndropped pick: hey\n", out)
        self.assertIsNone(json.loads(read(os.path.join(self.toy, "fc.json")))["pick"])
        # --force replaces only a choice file.
        write(os.path.join(self.toy, "notes.json"), "{}\n")
        code, out = self.run_script(*args[:-4], "--out", "notes.json", "--question", "Which word starts it?", "--force")
        self.assertEqual(code, 2, out)
        self.assertIn("notes.json is not a choice file", out)
        self.assertEqual(read(os.path.join(self.toy, "notes.json")), "{}\n")

    def test_choice_and_page_name_a_switched_build_by_its_call(self):
        for dst, old, new in (("pn-word", 'echo "no name"', 'echo "name missing"'),
                              ("pn-rule", "hi needs a name", "hi takes a name")):
            code, out = self.run_script("switch", "app/trial", dst, "--file", "app.sh", "--old", old, "--new", new)
            self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "pn-probe", "--look", CALLS, "--key", "line-1/calls")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "pn-spec", "--look", "sh app.sh spec")
        self.assertEqual(code, 0, out)
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "pn-probe", "--trial", "app/trial",
                                    "--switched", "pn-word", "--h0", "app/h0", "--spec", "pn-spec",
                                    "--question", "What does hi reply with no name?", "--out", "pn-word.json")
        self.assertEqual(code, 0, out)
        # The name: the call of the first moved segment, then its first moved row.
        self.assertIn("name, pn-word: call $ sh app.sh hi\n"
                      "  first moved row: 'name missing' on pn-word, 'no name' on build\n", out)
        # A run decides whether the spec look's reply is the same on both builds.
        self.assertIn("spec look sh app.sh spec: the same rows on pn-word and on build\n", out)
        # The Goal's examples: one check holds the rule row that pn-rule changes, one holds another row.
        write(os.path.join(self.toy, "pn-checks", "line-2", "rule-words.txtar"),
              "-- words --\nThe rule row of hi.\n-- look --\nsh app.sh spec\n-- see --\nrule hi/1: hi needs a name\n")
        write(os.path.join(self.toy, "pn-checks", "line-1", "greet.txtar"),
              "-- words --\nA greeting.\n-- look --\nsh app.sh hi Ann\n-- see --\nhi, Ann\n")
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "pn-probe", "--trial", "app/trial",
                                    "--switched", "pn-rule", "--h0", "app/h0", "--checks", "pn-checks",
                                    "--question", "Which words does the rule row hold?", "--out", "pn-none.json")
        self.assertEqual(code, 2, out)
        self.assertIn("--checks needs --spec", out)
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "pn-probe", "--trial", "app/trial",
                                    "--switched", "pn-rule", "--h0", "app/h0", "--spec", "pn-spec",
                                    "--checks", "pn-checks",
                                    "--question", "Which words does the rule row hold?", "--out", "pn-rule.json")
        self.assertEqual(code, 0, out)
        self.assertIn("name, pn-rule: no call moves apart from hashes and Goal names\n", out)
        # A check names the changed row when it holds the row's name, the words before its colon.
        self.assertIn("checks that name its row: line-2/rule-words\n", out)
        self.assertIn("spec look sh app.sh spec: other rows on pn-rule than on build\n"
                      "  build: rule hi/1: hi needs a name\n  pn-rule: rule hi/1: hi takes a name\n", out)
        rec = json.loads(read(os.path.join(self.toy, "pn-word.json")))
        self.assertEqual(rec["name"], {"key": "line-1/calls", "call": "$ sh app.sh hi", "look": None,
                                       "row": "name missing", "was": "no name"})
        code, out = self.run_script("page", "--goal", "app", "--app", "app", "--out", "pn.html",
                                    "pn-word.json", "pn-rule.json")
        self.assertEqual(code, 0, out)
        self.assertIn("choice 1, name, pn-word: call $ sh app.sh hi\n", out)
        sections = re.findall(r'<section class="q".*?</section>', read(os.path.join(self.toy, "pn.html")), flags=re.S)
        first = " ".join(visible(sections[0]).split())
        # The page gives the call first, then the first moved row, then the source change.
        self.assertIn("switched build pn-word call $ sh app.sh hi first moved row pn-word: name missing · build: no name "
                      "source change app.sh:3", first)
        self.assertIn("spec look sh app.sh spec : the same rows on pn-word and on build.", first)
        second = " ".join(visible(sections[1]).split())
        # A variant leads with its row of the spec, as build and the variant reply it, then its call.
        self.assertIn("switched build pn-rule row of sh app.sh spec : build: rule hi/1: hi needs a name "
                      "pn-rule: rule hi/1: hi takes a name checks that name it line-2/rule-words "
                      "call No call moves apart from hashes and Goal names.", second)
        self.assertNotIn("checks that name it", first)
        self.assertNotIn("other rows on pn-rule", second)

    def test_choice_sets_h0_beside_build_as_no_pick(self):
        code, out = self.run_script("probe", "h0c-probe", "--look", "sh greet.sh", "--input", "name=inputs/1")
        self.assertEqual(code, 0, out)
        # A spec look and the Goal's checks give H0 no spec rows: H0 differs from build by design.
        code, out = self.run_script("choice", "--judge", self.judge, "--examples", "h0c-probe", "--trial", "trial",
                                    "--h0", "h0", "--spec", "h0c-probe", "--checks", "h0c-probe",
                                    "--out", "h0c.json", "--question", "What does greet say to Ann?")
        self.assertEqual(code, 0, out)
        self.assertIn("change: none; H0 stands beside build as the reply before the Goal, and is no pick\n", out)
        self.assertNotIn("spec look", out)
        self.assertNotIn("checks that name its row", out)
        self.assertIn("rows that differ apart from hashes and Goal names: 1\n"
                      "  build:   event output: hi, Ann\n  H0:   event output: hello\n", out)
        self.assertIn("name, H0: call the look of line-1/probe: sh greet.sh\n"
                      "  first moved row: 'hello' on H0, 'hi, Ann' on build\n", out)
        self.assertEqual(out.count("$ hyp try h0c-probe h0\n"), 1)
        rec = json.loads(read(os.path.join(self.toy, "h0c.json")))
        self.assertEqual(rec["change"], [])
        self.assertEqual(rec["sides"]["B"], rec["sides"]["H0"])
        self.assertIsNone(rec["spec"])
        code, out = self.run_script("page", "--goal", "greet", "--app", "greet", "--out", "h0c.html", "h0c.json")
        self.assertEqual(code, 0, out)
        self.assertIn("choice 1, H0: rows that differ apart from hashes and Goal names: 1\n", out)
        page = read(os.path.join(self.toy, "h0c.html"))
        shown = " ".join(visible(page).split()).replace(" ,", ",")
        # H0 stands beside build once, by its name, with no source change of the trial build. It is no pick:
        # a check of a gap line must fail on H0.
        self.assertIn("H0 · the Goal's starting build", page)
        self.assertIn("switched build none. H0 shows the reply before the Goal, and is no pick. "
                      "look sh greet.sh of line-1/probe "
                      "first moved row H0: hello · build: hi, Ann build · trial build", shown)
        self.assertIn("A choice with no switched build sets H0 beside build, with no source change. "
                      "H0 is no pick there, because a check of a gap line must fail on it. "
                      "Pick build or your own words.", shown)
        self.assertNotIn("row of sh greet.sh", shown)
        self.assertNotIn("spec look", shown)
        self.assertIn("It shows the reply before the Goal, and is never a pick.", shown)
        self.assertNotIn("source change greet.sh", shown)
        self.assertNotIn("<summary>H0's output</summary>", page)
        self.assertIn('<pre class="kb">$ hyp try h0c-probe h0\n', page)
        self.assertIn("<mark>  event output: hello</mark>", page)

    def test_cut_keeps_the_call_row_of_a_check_that_a_keeping_build_cuts_down(self):
        write(os.path.join(self.toy, "kc", "h0", "app.sh"), '#!/bin/sh\ncase "$1" in\nhi) echo hello;;\nesac\n')
        write(os.path.join(self.toy, "kc", "trial", "app.sh"),
              '#!/bin/sh\ncase "$1" in\nhi) echo "hi, $2"\necho "id 7"\necho "welcome, $2, to the app, and have a good day";;\nesac\n')
        for dst, old, new in (("kc/id", 'echo "id 7"', 'echo "id 8"'), ("kc/hey", 'echo "hi, $2"', 'echo "hey, $2"')):
            code, out = self.run_script("switch", "kc/trial", dst, "--file", "app.sh", "--old", old, "--new", new)
            self.assertEqual(code, 0, out)
        code, out = self.run_script("probe", "kc-probe", "--look", 'echo "$ sh app.sh hi Ann"; sh app.sh hi Ann',
                                    "--key", "line-1/one")
        self.assertEqual(code, 0, out)
        # The keeping build changes a row in the middle. The check keeps its call row and its start,
        # not the longer tail that a run cut from the middle would give.
        code, out = self.run_script("cut", "--judge", self.judge, "--examples", "kc-probe", "--trial", "kc/trial",
                                    "--h0", "kc/h0", "--keep", "kc/id", "--out", "kc-out")
        self.assertEqual(code, 0, out)
        self.assertIn("line-1: 1 checks\n  line-1/one: $ sh app.sh hi Ann\n    | hi, Ann\n    | id\n    fails on: H0\n", out)
        self.assertIn("mismatches: none", out)
        # A keeping build that changes the first row H0 lacks leaves no start of the check apart from H0.
        code, out = self.run_script("cut", "--judge", self.judge, "--examples", "kc-probe", "--trial", "kc/trial",
                                    "--h0", "kc/h0", "--keep", "kc/hey", "--out", "kc-out2")
        self.assertEqual(code, 1, out)
        self.assertIn("line-1: 0 checks\n  line-1/one: no check for $ sh app.sh hi Ann: "
                      "the keeping builds hold no start of it that H0's reply lacks\n", out)
        self.assertNotIn("welcome", out.split("line-1: 0 checks", 1)[1].split("states of the checks of the cut", 1)[0])
        self.assertNotIn("no call of its probes replies otherwise on H0", out)
        self.assertIn("kc/h0 line-1: -, must be failed", out)

    def test_switch_list_names_each_stale_entry(self):
        lst = {"trial": "trial", "h0": "h0", "dir": "st-sw",
               "keep": [{"name": "fine", "file": "greet.sh", "old": 'echo "hi, $name"', "new": 'echo "hey, $name"'},
                        {"name": "gone", "file": "greet.sh", "old": 'echo "yo, $name"', "new": 'echo "hey, $name"'}],
               "break": [{"name": "gone2", "line": "line-1", "part": "nobody", "file": "greet.sh",
                          "old": "name=anybody", "new": "name=somebody"}]}
        write(os.path.join(self.toy, "st.json"), json.dumps(lst))
        code, out = self.run_script("switch", "--list", "st.json")
        self.assertEqual(code, 2, out)
        self.assertIn("keep entry gone is stale: greet.sh of trial lacks its old text\n", out)
        self.assertIn("break entry gone2 is stale: greet.sh of trial lacks its old text\n", out)
        self.assertNotIn("entry fine", out)
        self.assertIn("Take each stale entry out of the list file", out)
        self.assertFalse(os.path.exists(os.path.join(self.toy, "st-sw")))


if __name__ == "__main__":
    unittest.main()
