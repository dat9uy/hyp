import json, os, stat, subprocess, sys, tempfile, unittest

HERE = os.path.dirname(__file__)
MINT = os.path.join(HERE, '..', 'mint_ids.py')
CHECK = os.path.join(HERE, '..', 'check_items.py')
sys.dont_write_bytecode = True
sys.path.insert(0, HERE)
from test_draw_page import WHOLE  # noqa: E402


def unminted():
    """WHOLE before the first run: four item ids of the old form, and no minted."""
    page = json.loads(json.dumps(WHOLE))
    del page['minted'], page['old_ids']
    return page


def minted_before():
    """WHOLE minted to 3 before quotes_from: demo-1 to demo-3 were given out, and
    demo-1 is an Owner said item of the old, mixed form."""
    page = json.loads(json.dumps(WHOLE))
    page['minted'] = 3
    page['items'].append({'id': 'demo-1', 'tag': 'Owner said', 'date': '2026-12-07',
                          'section': 5, 'text': 'Keep it small. You said: “small”.'})
    return page


def write(page, indent=1, ascii_only=False, end='\n', path=None):
    path = path or os.path.join(tempfile.mkdtemp(), 'page.json')
    with open(path, 'w', encoding='utf-8') as f:
        f.write(page if isinstance(page, str)
                else json.dumps(page, indent=indent, ensure_ascii=ascii_only) + end)
    return path


def read(path):
    with open(path, encoding='utf-8') as f:
        return json.load(f)


def run(*args):
    r = subprocess.run([sys.executable, '-B', *args], capture_output=True, text=True)
    return r.returncode, r.stdout


def add_items(path, ids):
    """Write one Proposed item of section 5 per id into the page at path."""
    page = read(path)
    page['items'] += [{'id': i, 'tag': 'Proposed', 'date': '2026-12-07', 'section': 5,
                       'text': 'A new item.'} for i in ids]
    write(page, path=path)


class MintIds(unittest.TestCase):
    def test_the_first_run_counts_the_old_ids_and_touches_no_item(self):
        page = unminted()
        p = write(page)
        self.assertEqual(run(MINT, p, '0'), (0, ''))
        after = read(p)
        self.assertEqual(list(after)[:4], ['id', 'minted', 'old_ids', 'quotes_from'])
        self.assertEqual((after['minted'], after['old_ids'], after['quotes_from']),
                         (0, 4, 1))
        del after['minted'], after['old_ids'], after['quotes_from']
        self.assertEqual(after, page)

    def test_each_run_gives_the_next_numbers_and_never_one_twice(self):
        p = write(unminted())
        self.assertEqual(run(MINT, p, '2'), (0, 'demo-1\ndemo-2\n'))
        self.assertEqual(run(MINT, p), (0, 'demo-3\n'))  # COUNT is 1 when left out
        self.assertEqual(run(MINT, p, '0'), (0, ''))
        self.assertEqual(read(p)['minted'], 3)
        add_items(p, ['demo-1'])
        page = read(p)
        page['items'].pop()  # a deleted item keeps its number from the next run
        write(page, path=p)
        self.assertEqual(run(MINT, p), (0, 'demo-4\n'))

    def test_the_file_changes_only_in_the_three_fields(self):
        for indent, ascii_only, end in ((1, False, '\n'), (2, True, ''), (None, False, '')):
            page = unminted()
            page['items'][0]['text'] = 'Keep “the words” of the owner.'
            p = write(page, indent, ascii_only, end)
            os.chmod(p, 0o640)
            self.assertEqual(run(MINT, p, '0'), (0, ''))
            want = {'id': 'demo', 'minted': 0, 'old_ids': 4, 'quotes_from': 1}
            want.update((k, v) for k, v in page.items() if k != 'id')
            with open(p, encoding='utf-8') as f:
                self.assertEqual(f.read(), json.dumps(want, indent=indent,
                                                      ensure_ascii=ascii_only) + end)
            self.assertEqual(stat.S_IMODE(os.stat(p).st_mode), 0o640)  # the mode stays

    def test_a_page_minted_before_quotes_from_gets_the_next_number(self):
        for indent, ascii_only, end in ((1, False, '\n'), (2, True, '')):
            page = minted_before()
            p = write(page, indent, ascii_only, end)
            self.assertEqual(run(MINT, p, '0'), (0, ''))
            want = {}
            for k, v in page.items():
                want[k] = v
                if k == 'old_ids':
                    want['quotes_from'] = 4  # minted 3 + 1, after old_ids
            with open(p, encoding='utf-8') as f:
                self.assertEqual(f.read(), json.dumps(want, indent=indent,
                                                      ensure_ascii=ascii_only) + end)
            self.assertEqual(run(MINT, p, '2'), (0, 'demo-4\ndemo-5\n'))
            self.assertEqual((read(p)['minted'], read(p)['quotes_from']), (5, 4))

    def test_the_old_owner_said_item_stays_and_a_new_one_is_judged(self):
        p = write(minted_before())
        self.assertEqual(run(CHECK, p), (0, ''))  # no quotes_from: nothing is judged
        self.assertEqual(run(MINT, p, '2'), (0, 'demo-4\ndemo-5\n'))
        self.assertEqual(run(CHECK, p), (0, ''))  # demo-1 is below quotes_from 4
        page = read(p)
        page['items'] += [
            {'id': 'demo-4', 'tag': 'Owner said', 'date': '2026-12-14', 'section': 5,
             'text': '“Keep it small.”'},
            {'id': 'demo-5', 'tag': 'Owner said', 'date': '2026-12-14', 'section': 5,
             'text': 'Keep it small. You said: “small”.'}]
        write(page, path=p)
        code, out = run(CHECK, p)
        self.assertEqual((code, out.split(':')[0]), (1, 'owner-said-not-quote items[6]'))
        self.assertEqual(len(out.splitlines()), 1)

    def test_count_0_on_a_minted_page_writes_nothing(self):
        p = write(unminted())
        self.assertEqual(run(MINT, p, '0'), (0, ''))
        folder = os.path.dirname(p)
        os.chmod(folder, 0o555)  # no new file can be written in the folder
        try:
            self.assertEqual(run(MINT, p, '0'), (0, ''))
            self.assertEqual(run(MINT, p, '1'), (2, ''))
        finally:
            os.chmod(folder, 0o755)
        self.assertEqual(read(p)['minted'], 0)
        self.assertEqual(os.listdir(folder), ['page.json'])

    def test_wrong_arguments_or_an_unreadable_file_exit_2(self):
        p = write(unminted())
        for args in ((), (p, '-1'), (p, 'two'), (p, '٣'), (p, '1', '2'),
                     ('/no/such/page.json',), (write('{not json'),)):
            self.assertEqual(run(MINT, *args), (2, ''), args)
        self.assertEqual(read(p), unminted())

    def test_no_page_id_or_a_bad_count_exits_1(self):
        for body in ([1, 2], {'items': []}, {'id': ' ', 'items': []},
                     dict(unminted(), minted=-1, old_ids=0), dict(unminted(), minted=2),
                     dict(unminted(), minted=2, old_ids='4'),
                     dict(unminted(), minted=2, old_ids=4, quotes_from=0),
                     dict(unminted(), minted=2, old_ids=4, quotes_from=4),
                     dict(unminted(), minted=2, old_ids=4, quotes_from='3')):
            p = write(body)
            self.assertEqual(run(MINT, p), (1, ''), body)
            self.assertEqual(read(p), body)

    def test_two_items_added_through_the_script_pass_check_items(self):
        p = write(unminted())
        code, out = run(MINT, p, '2')
        self.assertEqual((code, out), (0, 'demo-1\ndemo-2\n'))
        add_items(p, out.split())
        self.assertEqual(run(CHECK, p), (0, ''))

    def test_a_hand_made_number_above_minted_is_refused(self):
        p = write(unminted())
        self.assertEqual(run(MINT, p, '2')[0], 0)
        add_items(p, ['demo-3'])
        self.assertEqual(run(CHECK, p), (1, 'id-unminted items[4]: id "demo-3" is above '
                                            'minted 2: take each new id from mint_ids.py\n'))


if __name__ == '__main__':
    unittest.main()
