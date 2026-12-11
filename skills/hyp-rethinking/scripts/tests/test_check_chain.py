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


def want(iid, tag='Proposed', needs=None):
    it = item(iid, tag, section=11)
    return dict(it, needs=needs) if needs is not None else it


def part(iid, of, rests_on, tag='Proposed'):
    return dict(item(iid, tag, section=11), want=of, rests_on=rests_on)


# A settled chain whose top page holds two wants. top-mid-K1 carries mid-K1.
W_MID = page('mid', [item('mid-E1', 'Owner said', section=1, source='the owner; top-Q1'),
                     item('mid-K1', 'Owner said', 'Keep one set.'),
                     item('mid-K2', 'Owner said', 'Keep two.'),
                     item('mid-Q2', 'Owner said', 'Answered.', section=10, source='leaf')])
W_LEAF = page('leaf', [item('leaf-E1', 'Owner said', section=1, source='mid-Q2'),
                       item('leaf-B1', 'Fact'), item('leaf-Y1', 'Owner said', 'Keep it.')])


def w_top(parts=None, extra=()):
    return page('top', [
        item('top-E1', 'Fact', section=1, source='a run'),
        item('top-Q1', 'Owner said', 'Use one set.', section=10, source='the owner; mid'),
        item('top-K1', 'Owner said', 'Keep the key.'),
        item('top-K2', 'Owner said', 'Keep the log.'),
        item('top-mid-K1', 'Owner said', 'Keep one set.', source='mid-K1'),
        item('top-R1', 'Proposed'),
        want('top-W1'), want('top-W2', 'Owner said', needs=['top-W1']), *extra,
        *(parts if parts is not None else [
            part('top-W1a', 'top-W1', ['top-K1', 'mid-K1']),
            part('top-W2a', 'top-W2', ['top-R1', 'leaf-B1']),
            part('top-W2b', 'top-W2', ['top-K1'])])])


# A chain for the read of one want. Its parts rest on items of both pages, and
# rleaf-2 is named twice. The page alone is in no chain.
R_LEAF = page('rleaf', [item('rleaf-1', 'Owner said', section=1, source='rtop-2'),
                        item('rleaf-2', 'Owner said', 'Keep one set.'),
                        item('rleaf-3', 'Fact', 'The log holds one set.')])
R_ALONE = page('alone', [item('alone-1', 'Owner said', 'Not in the chain.')])


def r_top(rests_on=('rleaf-2', 'rleaf-3')):
    return page('rtop', [
        item('rtop-1', 'Fact', section=1, source='a run'),
        item('rtop-2', 'Owner said', 'Use one set.', section=10, source='the owner; rleaf'),
        item('rtop-3', 'Owner said', 'Keep the key.'),
        item('rtop-4', 'Owner said', 'The tool shows the key.', section=11),
        dict(part('rtop-5', 'rtop-4', ['rtop-3', 'rleaf-2'], 'Owner said'),
             text='`tool status` shows the key.'),
        dict(part('rtop-6', 'rtop-4', list(rests_on)), text='The row names its page.'),
        want('rtop-7', needs=['rtop-4']), part('rtop-8', 'rtop-7', ['rtop-3'])])


def run_want(pages, wid):
    """Write the pages to a new folder, run the read of one want, and return
    (code, out, err)."""
    folder = tempfile.mkdtemp()
    try:
        for p in pages:
            with open(os.path.join(folder, p['id'] + '.json'), 'w') as f:
                json.dump(p, f)
        r = subprocess.run([sys.executable, '-B', SCRIPT, folder, '--want', wid],
                           capture_output=True, text=True)
        return r.returncode, r.stdout, r.stderr
    finally:
        shutil.rmtree(folder)


class NamesCall(unittest.TestCase):
    def test_a_call_is_a_command_word_a_space_and_more_in_backticks(self):
        from check_chain import names_call
        self.assertTrue(names_call('Run `hyp status NAME` to see it.'))
        self.assertFalse(names_call('The `judge:` row goes.'))
        self.assertFalse(names_call('The rows take the kind `prints`.'))
        self.assertFalse(names_call('No backticks at all.'))
        self.assertFalse(names_call(None))


class WantRead(unittest.TestCase):
    def test_the_read_shows_the_want_its_parts_and_what_they_rest_on(self):
        code, out, err = run_want([r_top(), R_LEAF, R_ALONE], 'rtop-4')
        self.assertEqual((code, err), (0, ''))
        self.assertEqual(out.splitlines(), [
            'want rtop-4 (Owner said, page rtop): The tool shows the key.',
            '  part rtop-5 (Owner said, page rtop): `tool status` shows the key.',
            '    rests on rtop-3 (Owner said, page rtop): Keep the key.',
            '    rests on rleaf-2 (Owner said, page rleaf): Keep one set.',
            '  part rtop-6 (Proposed, page rtop): The row names its page.',
            '    names no call: name the call that shows this part, in backticks',
            '    rests on rleaf-2 (Owner said, page rleaf), shown above',
            '    rests on rleaf-3 (Fact, page rleaf): The log holds one set.',
            '  named by rtop-7 (Proposed, page rtop): Words.'])

    def test_the_read_shows_each_want_that_the_want_needs(self):
        code, out, err = run_want([r_top(), R_LEAF], 'rtop-7')
        self.assertEqual((code, err), (0, ''))
        self.assertEqual(out.splitlines()[1],
                         '  needs rtop-4 (Owner said, page rtop): The tool shows the key.')
        self.assertEqual(out.splitlines()[2][:16], '  part rtop-8 (P')

    def test_a_rests_on_id_that_names_no_item_of_the_chain_exits_1(self):
        top = r_top(['rleaf-3', 'nowhere-9', 'alone-1'])
        code, out, _ = run_want([top, R_LEAF, R_ALONE], 'rtop-4')
        self.assertEqual(code, 1)
        self.assertEqual(out.splitlines()[-4:-1], [
            '    rests on rleaf-3 (Fact, page rleaf): The log holds one set.',
            '    rests on nowhere-9: names no item of the chain from rtop',
            '    rests on alone-1: names no item of the chain from rtop'])

    def test_the_read_shows_each_other_item_that_names_the_want(self):
        # nleaf is in no chain: the read still lists its items that name the want.
        top = page('ntop', [
            item('ntop-1', 'Fact', section=1, source='a run'),
            item('ntop-2', 'Owner said', 'Keep the key.'),
            dict(item('ntop-WANT2', 'Owner said', 'The tool shows the key.', section=11)),
            dict(part('ntop-WANT2a', 'ntop-WANT2', ['ntop-2', 'ntop-8']), text='`tool status` gives one row.'),
            dict(want('ntop-WANT3', needs=['ntop-WANT2']), text='The tool shows the log.'),
            item('ntop-7', 'Owner said', 'Want 2 keeps the log out.'),
            item('ntop-8', 'Owner said', 'One row, as WANT2 asks.')])
        leaf = page('nleaf', [
            item('nleaf-1', 'Owner said', 'ntop-WANT2 renames the key.'),
            item('nleaf-2', 'Owner said', 'After WANT2, the log moves.'),
            item('nleaf-3', 'Proposed', 'WANT2a and WANT20 and want 2b name no want.'),
            dict(item('nleaf-4', 'Fact', 'A field names it.'), rests_on=['ntop-WANT2']),
            item('nleaf-5', 'Fact', 'The key stays.')])
        code, out, err = run_want([top, leaf], 'ntop-WANT2')
        self.assertEqual((code, err), (0, ''))
        self.assertEqual(out.splitlines(), [
            'want ntop-WANT2 (Owner said, page ntop): The tool shows the key.',
            '  part ntop-WANT2a (Proposed, page ntop): `tool status` gives one row.',
            '    rests on ntop-2 (Owner said, page ntop): Keep the key.',
            '    rests on ntop-8 (Owner said, page ntop): One row, as WANT2 asks.',
            '  named by nleaf-1 (Owner said, page nleaf): ntop-WANT2 renames the key.',
            '  named by nleaf-2 (Owner said, page nleaf): After WANT2, the log moves.',
            '  named by nleaf-4 (Fact, page nleaf): A field names it.',
            '  named by ntop-WANT3 (Proposed, page ntop): The tool shows the log.',
            '  named by ntop-7 (Owner said, page ntop): Want 2 keeps the log out.'])

    def test_an_id_that_names_no_want_item_exits_2(self):
        for wid in ('nowhere-1', 'rtop-5', 'rtop-3'):  # no item, a part, no section 11
            code, out, err = run_want([r_top(), R_LEAF], wid)
            self.assertEqual((code, out), (2, ''))
            self.assertEqual(len(err.splitlines()), 1)
            self.assertIn(f'{wid} names no want item', err)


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

    def test_wants_print_three_reads_of_the_chain(self):
        code, out = run([w_top(), W_MID, W_LEAF])
        self.assertEqual(code, 0)
        lines = out.splitlines()
        at = lines.index('wants of top:')
        self.assertEqual(lines[at:at + 9], [
            'wants of top:',
            '  top-W1: Proposed; needs none; parts 1',
            '  top-W2: Owner said; needs top-W1; parts 2',
            'not under a want in top:',
            # top-mid-K1 is covered: a part names mid-K1, its child item
            '  top, Owner said 2: top-Q1, top-K2',
            '  mid, Owner said 3: mid-E1, mid-K2, mid-Q2',
            '  leaf, Owner said 2: leaf-E1, leaf-Y1',
            'rests on a Proposed item:',
            '  top-W2a: top-R1, leaf-B1 (Fact)'])

    def test_a_carried_item_and_its_child_count_as_one(self):
        parts = [part('top-W1a', 'top-W1', ['top-mid-K1']), part('top-W2a', 'top-W2', ['top-K1'])]
        out = run([w_top(parts), W_MID, W_LEAF])[1]
        self.assertIn('  mid, Owner said 3: mid-E1, mid-K2, mid-Q2', out)  # mid-K1 is covered
        parts = [part('top-W1a', 'top-W1', ['top-K2']), part('top-W2a', 'top-W2', ['top-K1'])]
        out = run([w_top(parts), W_MID, W_LEAF])[1]
        # neither is named: the list names the carried item only
        self.assertIn('  top, Owner said 2: top-Q1, top-mid-K1', out)
        self.assertIn('  mid, Owner said 3: mid-E1, mid-K2, mid-Q2', out)
        self.assertIn('rests on a Proposed item: none', out)

    def test_every_id_not_under_a_want_is_shown(self):
        leaf = page('leaf', W_LEAF['items'] + [item(f'leaf-K{i}', 'Owner said', 'Keep.')
                                               for i in range(1, 9)])
        out = run([w_top(), W_MID, leaf])[1]
        self.assertIn('  leaf, Owner said 10: leaf-E1, leaf-Y1, ' + ', '.join(
            f'leaf-K{i}' for i in range(1, 9)), out)
        self.assertNotIn('more', out)

    def test_a_part_that_rests_on_no_item_of_the_chain_exits_1(self):
        alone = page('alone', [item('alone-K1', 'Owner said', 'Not in the chain.')])
        parts = [part('top-W1a', 'top-W1', ['top-K1', 'nowhere-X1', 'alone-K1']),
                 part('top-W2a', 'top-W2', ['top-K1'])]
        code, out = run([w_top(parts), W_MID, W_LEAF, alone])
        self.assertEqual(code, 1)
        self.assertIn('rests on no item of the chain from top: 1\n'
                      '  top-W1a: nowhere-X1, alone-K1', out)

    def test_a_chain_with_no_wants_prints_no_want_read(self):
        out = run([TOP, MID, LEAF])[1]
        for read in ('wants of', 'not under a want', 'rests on'):
            self.assertNotIn(read, out)

    def test_a_page_with_no_link_and_with_wants_is_its_own_chain(self):
        alone = page('alone', [item('alone-K1', 'Owner said', 'Keep.'),
                               item('alone-K2', 'Owner said', 'Keep more.'), want('alone-W1'),
                               part('alone-W1a', 'alone-W1', ['alone-K1'])])
        code, out = run([alone])
        self.assertEqual(code, 0)
        self.assertEqual(out.splitlines(), [
            'alone: no link found', 'wants of alone:',
            '  alone-W1: Proposed; needs none; parts 1', 'not under a want in alone:',
            '  alone, Owner said 1: alone-K2', 'rests on a Proposed item: none'])

    def test_carried_from_links_a_carry_with_minted_ids(self):
        # mid-7 carries leaf-Y1 by its field; mid-8, its check, names it in its source
        mid = page('mid', MID['items'] + [
            dict(item('mid-7', 'Owner said', 'Keep one set.', source='leaf-Y1'),
                 carried_from='leaf-Y1'),
            item('mid-8', 'Proposed', 'Check: two reads show one set.', source='mid-7')])
        code, out = run([TOP, mid, LEAF])
        self.assertEqual(code, 0)
        self.assertIn('leaf: carried; into mid', out)
        self.assertIn('  Owner said 1: leaf-E1\n  Proposed 2: leaf-R1, leaf-R2', out)
        self.assertNotIn('carried-looking', out)
        self.assertNotIn('carried_from', out)
        mid['items'][-2]['text'] = 'Keep one set. Check: two reads.'
        code, out = run([TOP, mid, LEAF])
        self.assertEqual(code, 1)
        self.assertIn('mid-7 text differs from leaf-Y1', out)

    def test_carried_from_wins_over_the_id_and_one_that_names_nothing_is_listed(self):
        mid = page('mid', MID['items'] + [
            dict(item('mid-leaf-Y1', 'Proposed', source='leaf-R1'), carried_from='leaf-R1'),
            dict(item('mid-9', 'Proposed'), carried_from='gone-K1'),
            dict(item('mid-10', 'Proposed'), carried_from='mid-E1')])
        code, out = run([TOP, mid, LEAF])
        self.assertEqual(code, 0)
        self.assertIn('  Owner said 2: leaf-E1, leaf-Y1\n  Proposed 1: leaf-R2', out)
        self.assertIn('mid: 2 items have a carried_from that names no item of another page: '
                      'mid-9, mid-10', out)

    def test_a_question_is_an_item_of_section_10_whatever_its_id(self):
        top = page('top', [item('top-1', 'Fact', section=1, source='a run'),
                           item('top-3', 'Owner said', 'Use one set.', section=10,
                                source='the owner')])
        leaf = page('leaf', [item('leaf-1', 'Owner said', section=1, source='top-3')])
        self.assertEqual(run([top, leaf])[1].splitlines(), [
            'chain from top:', '  top: settled; no Open item; concept: the top',
            '    leaf: settled; no Open item; concept: the leaf'])
        # other-Q1 sits in section 5: it only quotes the owner, so it is no parent
        other = page('other', [item('other-Q1', 'Owner said', 'Keep it small.')])
        leaf = page('leaf', [item('leaf-1', 'Owner said', section=1, source='top-3; other-Q1')])
        out = run([top, other, leaf])[1]
        self.assertIn('other: no link found', out)
        self.assertNotIn('parents:', out)

    def test_missing_folder_exits_2(self):
        r = subprocess.run([sys.executable, '-B', SCRIPT, '/no/such/folder'],
                           capture_output=True)
        self.assertEqual(r.returncode, 2)


if __name__ == '__main__':
    unittest.main()
