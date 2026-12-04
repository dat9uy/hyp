import json, os, shutil, subprocess, sys, tempfile, unittest

SCRIPT = os.path.join(os.path.dirname(__file__), '..', 'check_chain.py')


def item(iid, tag, text='Words.', section=5, source=None):
    it = {'id': iid, 'tag': tag, 'date': '2026-12-04', 'text': text, 'section': section}
    return dict(it, source=source) if source else it


def page(pid, items, concept=None):
    return {'id': pid, 'concept': concept or f'the {pid}', 'items': items}


def run(pages, extra=None):
    """Write the pages to a new folder, run the script on it, and return (code, out)."""
    folder = tempfile.mkdtemp()
    try:
        for p in pages:
            with open(os.path.join(folder, p['id'] + '.json'), 'w') as f:
                json.dump(p, f)
        for name, body in (extra or {}).items():
            with open(os.path.join(folder, name), 'w') as f:
                f.write(body)
        r = subprocess.run([sys.executable, '-B', SCRIPT, folder],
                           capture_output=True, text=True)
        return r.returncode, r.stdout
    finally:
        shutil.rmtree(folder)


TOP = page('top', [item('top-E1', 'Fact', section=1, source='a run'),
                   item('top-Q1', 'Open', section=10, source='the owner; mid')])
MID = page('mid', [item('mid-E1', 'Owner said', section=1, source='the owner; top-Q1'),
                   item('mid-Q2', 'Open', section=10, source='leaf')])
LEAF = page('leaf', [item('leaf-E1', 'Owner said', section=1, source='mid-Q2'),
                     item('leaf-Y1', 'Owner said', 'Keep one set.'),
                     item('leaf-R1', 'Proposed'), item('leaf-R2', 'Proposed'),
                     item('leaf-B1', 'Fact')])


def carried(parent, child_item, tag, text):
    return item(f'{parent["id"]}-{child_item}', tag, text, source=child_item)


class CheckChain(unittest.TestCase):
    def test_line_chain_prints_top_page_first_with_waits(self):
        code, out = run([LEAF, MID, TOP])
        self.assertEqual(code, 0)
        lines = out.splitlines()
        self.assertEqual(lines[0], 'chain from top:')
        self.assertTrue(lines[1].startswith('  top: waiting; waits on mid through top-Q1'))
        self.assertTrue(lines[2].startswith('    mid: waiting; waits on leaf through mid-Q2'))
        self.assertTrue(lines[3].startswith('      leaf: settled; no Open item'))

    def test_carry_names_state_and_counts_what_stayed(self):
        mid = page('mid', MID['items'] + [
            carried(MID, 'leaf-Y1', 'Owner said', 'Keep one set.'),
            carried(MID, 'leaf-R1', 'Proposed', 'Words.'),
            item('mid-leaf-Y1z', 'Proposed', 'Check: two reads show one set.')])
        code, out = run([TOP, mid, LEAF])
        self.assertEqual(code, 0)
        self.assertIn('leaf: carried; into mid', out)
        self.assertIn('mid: waiting; waits on the owner: Open items 1', out)
        self.assertIn('not carried from leaf into mid:', out)
        self.assertIn('  Owner said 1: leaf-E1', out)
        self.assertIn('  Proposed 1: leaf-R2', out)
        self.assertIn('  Fact 1: leaf-B1', out)
        self.assertNotIn('carried-looking', out)

    def test_carried_owner_said_item_that_differs_exits_1(self):
        mid = page('mid', MID['items'] + [
            carried(MID, 'leaf-Y1', 'Owner said', 'Keep one set. Check: two reads.')])
        code, out = run([TOP, mid, LEAF])
        self.assertEqual(code, 1)
        self.assertIn('mid-leaf-Y1 text differs from leaf-Y1', out)
        moved = page('mid', MID['items'] + [carried(MID, 'leaf-R1', 'Owner said', 'Words.')])
        code, out = run([TOP, moved, LEAF])
        self.assertEqual(code, 1)
        self.assertIn('mid-leaf-R1 is Owner said, leaf-R1 is Proposed', out)

    def test_page_with_no_link_is_named(self):
        alone = page('alone', [item('alone-E1', 'Fact', section=1, source='a run')])
        code, out = run([alone])
        self.assertEqual((code, out.strip()), (0, 'alone: no link found'))

    def test_child_with_two_parents_lists_both(self):
        other = page('other', [item('other-Q1', 'Open', section=10, source='leaf')])
        leaf = page('leaf', [item('leaf-E1', 'Owner said', section=1,
                                  source='mid-Q2; other-Q1')])
        code, out = run([TOP, MID, other, leaf])
        self.assertEqual(code, 0)
        self.assertIn('chain from other:', out)
        self.assertIn('parents: mid, other', out)
        self.assertIn('leaf: settled, shown above', out)

    def test_quote_of_owner_words_is_no_parent_link(self):
        other = page('other', [item('other-K1', 'Owner said', 'Keep it small.')])
        leaf = page('leaf', [item('leaf-E1', 'Owner said', section=1, source='mid-Q2'),
                             item('leaf-E2', 'Owner said', 'You said before: keep it small.',
                                  section=1, source='other-K1')])
        code, out = run([TOP, MID, other, leaf])
        self.assertEqual(code, 0)
        self.assertNotIn('parents: mid, other', out)
        self.assertIn('other: no link found', out)

    def test_abbreviated_carried_id_is_listed_not_guessed(self):
        old = page('goal-check', [item('goal-check-up-ww-Q2', 'Owner said'),
                                  item('goal-check-E1', 'Fact', section=1)])
        ww = page('waiting-want', [item('waiting-want-Q2', 'Owner said')])
        code, out = run([old, ww])
        self.assertEqual(code, 0)
        self.assertIn('goal-check: 1 carried-looking ids name no child item in full: '
                      'goal-check-up-ww-Q2', out)
        self.assertIn('waiting-want: no link found', out)

    def test_backup_and_broken_files_are_not_read(self):
        extra = {'top.json.bak-before-x': '{"id": "ghost", "items": []}',
                 'broken.json': '{not json', 'other.json': '[1, 2]'}
        code, out = run([TOP], extra)
        self.assertEqual(code, 0)
        self.assertNotIn('ghost', out)
        self.assertIn('top: no link found', out)

    def test_missing_folder_exits_2(self):
        r = subprocess.run([sys.executable, '-B', SCRIPT, '/no/such/folder'],
                           capture_output=True)
        self.assertEqual(r.returncode, 2)


if __name__ == '__main__':
    unittest.main()
