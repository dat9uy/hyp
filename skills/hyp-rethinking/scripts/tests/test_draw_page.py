import json, os, random, re, subprocess, sys, tempfile, unittest

HERE = os.path.dirname(__file__)
CHECK = os.path.join(HERE, '..', 'check_items.py')
DRAW = os.path.join(HERE, '..', 'draw_page.py')
PAGE = os.path.join(HERE, '..', 'check_page.py')
sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(HERE, '..'))
import draw_page  # noqa: E402


def state(name, parent=None):
    s = {'name': name, 'condition': f'The {name} condition.', 'events': ['e']}
    return dict(s, parent=parent) if parent else s


def move(name, a, b, when=None, act=None):
    """A move; its act is its name unless one is given."""
    return {'name': name, 'act': act or name, 'from': a, 'to': b,
            'when': when or f'you {name} from {a}'}


STATES = {
    'states': [state('absent'), state('open'), state('unmet', 'open'), state('met', 'open'),
               state('closed')],
    'moves': [move('add', 'absent', 'unmet'), move('run', 'unmet', 'met'),
              move('place', 'open', 'unmet'), move('close', 'open', 'closed')],
}

WHOLE = {
    'id': 'demo', 'minted': 0, 'old_ids': 4, 'concept': 'the key',  # 4 ids of the old form
    'items': [
        {'id': 'demo-I1', 'tag': 'Owner said', 'date': '2026-11-27',
         'text': 'Keep the words of the owner.', 'section': 1},
        {'id': 'demo-I2', 'tag': 'Fact', 'date': '2026-11-28', 'text': 'Items are data.'},
        {'id': 'demo-I3', 'tag': 'Fact', 'date': '2026-11-28', 'section': 1,
         'text': 'A runner meets the refusal.', 'source': 'F-1', 'findings': ['F-1']},
        {'id': 'demo-I4', 'tag': 'Fact', 'date': '2026-11-28', 'section': 2,
         'text': 'The key names a Goal.', 'source': 'docs/glossary.md'},
    ],
    'diagrams': [{'id': 'problem', 'section': 0, 'caption': 'States against the budget',
                  'bars': [{'label': 'goal-model', 'value': 11150},
                           {'label': 'after-fix', 'value': 320}],
                  'limit': {'label': 'chart budget', 'value': 500}},
                 {'id': 'commits', 'section': 1, 'caption': 'The fix from main',
                  'nodes': [{'id': 'h0', 'label': 'H0'}, {'id': 'a', 'label': 'add A'},
                            {'id': 'fix', 'label': 'fix'}],
                  'edges': [{'from': 'h0', 'to': 'a'}, {'from': 'a', 'to': 'fix'},
                            {'from': 'h0', 'to': 'fix'}]}],
    'parties': [{'id': 'owner', 'label': 'Owner'}, {'id': 'tool', 'label': 'Tool'}],
    'approaches': [
        {'name': n, 'concept_at': at, 'state_diagram': STATES,
         'steps': ['The owner writes.', {'text': 'The tool reads.', 'from': 'owner',
                                         'to': 'tool', 'mark': 'caught'}]}
        for n, at in (('A', 'owner'), ('B', 'tool'), ('C', 'owner'))
    ],
}


def with_states(sd):
    page = json.loads(json.dumps(WHOLE))
    page['approaches'][0]['state_diagram'] = sd
    return page


LAND = {'subject': 'a land', 'caption': 'Only later events move the land.',
        'states': [state('unanswered'), state('answered')],
        'moves': [move('name it', 'unanswered', 'answered')]}


def with_lists():
    """WHOLE with approach A drawing two subjects, and B and C one subject each."""
    page = json.loads(json.dumps(WHOLE))
    for ap in page['approaches']:
        ap['state_diagram']['subject'] = 'the Goal'
    a = page['approaches'][0]
    a['state_diagrams'] = [a.pop('state_diagram'), json.loads(json.dumps(LAND))]
    return page


def want_item(iid, text, tag='Proposed', **fields):
    """An item of section 11: a want item, or a part when fields hold a want."""
    return dict({'id': iid, 'tag': tag, 'date': '2026-12-02', 'text': text,
                 'section': 11}, **fields)


def with_wants():
    """WHOLE with two wants and three parts in section 11; the second want needs the
    first. Items 4 to 8 are demo-W1, demo-W1a, demo-W1b, demo-W2 and demo-W2a."""
    page = json.loads(json.dumps(WHOLE))
    page['items'] += [
        want_item('demo-W1', 'The tool prints each key.'),
        want_item('demo-W1a', 'One line prints the key of each Goal.', want='demo-W1',
                  rests_on=['demo-I1', 'other-K2']),
        want_item('demo-W1b', 'The line names the store.', want='demo-W1',
                  rests_on=['demo-I4']),
        want_item('demo-W2', 'The tool refuses a key it cannot read.', 'Owner said',
                  needs=['demo-W1']),
        want_item('demo-W2a', 'The refusal names the key.', want='demo-W2',
                  rests_on=['demo-I3']),
    ]
    page['old_ids'] = 9
    return page


def touches(sd):
    """Each label that touches a box, a frame side, another label or another arc's line."""
    lay = draw_page.state_layout(sd)
    lines, labels, shapes = [], [], []
    for i, a in enumerate(lay['arcs']):
        lines += [(i, (a['x1'], a['y1'], a['x1'], a['y'])),
                  (i, (a['x2'], a['y2'], a['x2'], a['y'])), (i, (a['lo'], a['y'], a['hi'], a['y']))]
        half = a['lw'] / 2 + 2
        labels.append((i, (a['cx'] - half, a['y'] + 1, a['cx'] + half,
                           a['y'] + 1 + draw_page.LABEL_H)))
    for n in lay['names']:
        x0, x1 = lay['x'][n], lay['x'][n] + lay['w'][n]
        y0, y1 = lay['bottom'][n], lay['top'][n]
        if lay['kids'][n]:
            shapes += [(x0, y0, x0, y1), (x1, y0, x1, y1), (x0, y0, x1, y0), (x0, y1, x1, y1)]
        else:
            shapes.append((x0, y0, x1, y1))
    ov = draw_page._overlap
    return [lay['arcs'][i]['label'] for i, b in labels
            if any(j != i and ov(b, ln) for j, ln in lines) or any(ov(b, s) for s in shapes)
            or any(j != i and ov(b, o) for j, o in labels)]


def write(data):
    d = tempfile.mkdtemp()
    p = os.path.join(d, 'page.json')
    with open(p, 'w') as f:
        f.write(data if isinstance(data, str) else json.dumps(data))
    return d, p


def run(*args):
    r = subprocess.run([sys.executable, *args], capture_output=True, text=True)
    return r.returncode, r.stdout


class CheckItems(unittest.TestCase):
    def test_whole_file_exits_0(self):
        _, p = write(WHOLE)
        self.assertEqual(run(CHECK, p), (0, ''))

    def test_picture_bars_and_event_length(self):
        page = json.loads(json.dumps(WHOLE))
        page['diagrams'].pop(0)
        self.assertIn('picture-missing diagrams', run(CHECK, write(page)[1])[1])
        page = json.loads(json.dumps(WHOLE))
        page['diagrams'][0]['bars'][1].pop('value')
        self.assertIn('bar-number-missing diagrams[0].bars[1]', run(CHECK, write(page)[1])[1])
        page = json.loads(json.dumps(WHOLE))
        page['items'] += [{'id': f'demo-X{i}', 'tag': 'Fact', 'date': '2026-11-28',
                           'section': 1, 'text': 'A fact.'} for i in range(6)]
        self.assertIn('event-too-long items', run(CHECK, write(page)[1])[1])

    def test_each_defect_has_its_code_and_path(self):
        page = json.loads(json.dumps(WHOLE))
        page['items'] = [
            {'tag': 'Proposed', 'date': 'd', 'text': 't'},
            {'id': 'demo-I1', 'tag': 'Proposed', 'date': 'd', 'text': 't'},
            {'id': 'demo-I1', 'tag': 'Proposed', 'date': 'd', 'text': 't'},
            {'id': 'other-I3', 'tag': 'Proposed', 'date': 'd', 'text': 't'},
            {'id': 'demo-I4', 'tag': 'Later', 'text': 't'},
            {'id': 'demo-I5', 'tag': 'Proposed', 'date': 'd', 'text': 't', 'replaced_by': 'x'},
        ]
        page['approaches'][0]['concept_at'] = 'nobody'
        _, p = write(page)
        code, out = run(CHECK, p)
        self.assertEqual(code, 1)
        for want in ('id-missing items[0]', 'id-duplicate items[2]', 'id-prefix items[3]',
                     'tag-unknown items[4]', 'date-missing items[4]',
                     'field-unknown items[5].replaced_by',
                     'party-unknown approaches[0].concept_at'):
            self.assertIn(want, out)

    def test_event_and_purpose_rules(self):
        page = json.loads(json.dumps(WHOLE))
        page['items'][2]['findings'] = []
        page['items'].append({'id': 'demo-I5', 'tag': 'Proposed', 'date': 'd', 'text': 't',
                              'section': 2})
        page['diagrams'][1]['edges'].append({'from': 'a', 'to': 'nowhere'})
        _, p = write(page)
        code, out = run(CHECK, p)
        self.assertEqual(code, 1)
        for want in ('impact-missing items:', 'purpose-not-fact items[4]',
                     'source-missing items[4]', 'node-unknown diagrams[1].edges[3].to'):
            self.assertIn(want, out)
        self.assertNotIn('items[3]', out)

    def test_a_page_with_no_event_items_needs_no_impact(self):
        page = json.loads(json.dumps(WHOLE))
        page['items'] = [it for it in page['items'] if it.get('section') != 1]
        _, p = write(page)
        self.assertEqual(run(CHECK, p), (0, ''))

    def test_every_approach_has_a_state_diagram(self):
        page = json.loads(json.dumps(WHOLE))
        del page['approaches'][1]['state_diagram']
        self.assertIn('states-missing approaches[1]:', run(CHECK, write(page)[1])[1])
        self.assertIn('states-missing approaches[0].state_diagram.states',
                      run(CHECK, write(with_states({'states': [], 'moves': []}))[1])[1])

    def test_each_state_defect_has_its_code_and_path(self):
        sd = json.loads(json.dumps(STATES))
        sd['states'][0] = {'name': 'absent'}
        sd['states'].append(state('ghostly', 'ghost'))
        sd['states'].append(dict(state('met')))
        sd['moves'] += [{'name': 'go-met', 'from': 'absent', 'to': 'met', 'when': 'never'},
                        move('go', 'absent', 'nowhere')]
        code, out = run(CHECK, write(with_states(sd))[1])
        self.assertEqual(code, 1)
        p = 'approaches[0].state_diagram'
        for want in (f'condition-missing {p}.states[0]', f'events-missing {p}.states[0]',
                     f'parent-unknown {p}.states[5].parent', f'id-duplicate {p}.states[6]',
                     f'act-missing {p}.moves[4]', f'state-unknown {p}.moves[5].to'):
            self.assertIn(want, out)

    def test_parents_form_a_tree_of_shared_conditions(self):
        sd = {'states': [state('a', 'b'), state('b', 'a'), state('c')],
              'moves': [move('go', 'c', 'a')]}
        out = run(CHECK, write(with_states(sd))[1])[1]
        self.assertIn('parent-cycle approaches[0].state_diagram.states[0]', out)
        self.assertIn('parent-cycle approaches[0].state_diagram.states[1]', out)
        sd = json.loads(json.dumps(STATES))
        sd['states'] = [s for s in sd['states'] if s['name'] != 'met']
        sd['moves'] = [m for m in sd['moves'] if 'met' not in (m['from'], m['to'])]
        self.assertIn('parent-one-child approaches[0].state_diagram.states[1]',
                      run(CHECK, write(with_states(sd))[1])[1])

    def test_a_state_that_names_its_own_act(self):
        sd = json.loads(json.dumps(STATES))
        sd['states'][4]['name'] = 'Close'
        sd['moves'][3]['to'] = 'Close'
        self.assertIn('state-names-act approaches[0].state_diagram.states[4]',
                      run(CHECK, write(with_states(sd))[1])[1])

    def test_a_move_is_drawn_once(self):
        p = 'approaches[0].state_diagram'
        for extra, want in (
                ([move('run', 'unmet', 'met')], f'id-duplicate {p}.moves[4]: move name "run"'),
                ([move('close', 'met', 'closed')], f'move-repeated {p}.moves[4]: "met" repeats'),
                ([move('try', 'unmet', 'unmet'), move('try', 'met', 'met')],
                 f'move-repeated {p}.states[1]: every child of "open"'),
                ([move('drop', 'unmet', 'absent'), move('drop', 'met', 'absent')],
                 f'move-repeated {p}.states[1]: every child of "open" makes the move "drop"')):
            sd = json.loads(json.dumps(STATES))
            sd['moves'] += extra
            self.assertIn(want, run(CHECK, write(with_states(sd))[1])[1])

    def test_a_move_says_when_it_takes_its_edge(self):
        sd = json.loads(json.dumps(STATES))
        del sd['moves'][1]['when']
        sd['moves'][2]['when'] = '  '
        code, out = run(CHECK, write(with_states(sd))[1])
        self.assertEqual(code, 1)
        p = 'approaches[0].state_diagram'
        self.assertIn(f'when-missing {p}.moves[1]: the move has no when', out)
        self.assertIn(f'when-missing {p}.moves[2]:', out)
        self.assertNotIn(f'{p}.moves[0]', out)
        page = with_lists()
        page['approaches'][0]['state_diagrams'][1]['moves'][0]['when'] = ''
        self.assertIn('when-missing approaches[0].state_diagrams[1].moves[0]:',
                      run(CHECK, write(page)[1])[1])

    def test_a_move_has_a_name_and_an_act(self):
        sd = json.loads(json.dumps(STATES))
        del sd['moves'][0]['name']
        sd['moves'][1]['name'] = ' '
        del sd['moves'][2]['act']
        sd['moves'][3]['act'] = ''
        code, out = run(CHECK, write(with_states(sd))[1])
        self.assertEqual(code, 1)
        p = 'approaches[0].state_diagram'
        for want in (f'id-missing {p}.moves[0]: the move has no name', f'id-missing {p}.moves[1]:',
                     f'act-missing {p}.moves[2]: the move has no act', f'act-missing {p}.moves[3]:'):
            self.assertIn(want, out)

    def test_each_move_of_a_diagram_has_its_own_name(self):
        sd = json.loads(json.dumps(STATES))
        sd['moves'].append(move('Close', 'unmet', 'absent', act='drop'))
        p = 'approaches[0].state_diagram'
        self.assertIn(f'id-duplicate {p}.moves[4]: move name "Close" is also the name of '
                      f'{p}.moves[3]', run(CHECK, write(with_states(sd))[1])[1])
        page = with_lists()  # another diagram may use the name again
        page['approaches'][0]['state_diagrams'][1]['moves'][0]['name'] = 'add'
        self.assertEqual(run(CHECK, write(page)[1]), (0, ''))

    def test_a_move_of_an_act_with_several_moves_has_its_own_name(self):
        sd = json.loads(json.dumps(STATES))
        sd['moves'].append(move('run-again', 'unmet', 'unmet', act='run'))
        p = 'approaches[0].state_diagram'
        out = run(CHECK, write(with_states(sd))[1])[1]
        self.assertIn(f'move-names-act {p}.moves[1]: move "run" has the name of its act, and '
                      'the act has 2 moves in this diagram', out)
        self.assertNotIn('moves[4]', out)
        sd['moves'][1]['name'] = 'run-meets'  # a lone move, such as add, may keep its act's name
        self.assertEqual(run(CHECK, write(with_states(sd))[1]), (0, ''))

    def test_only_the_start_state_has_no_move_in(self):
        sd = json.loads(json.dumps(STATES))
        sd['states'].append(state('lost'))
        self.assertIn('state-unreached approaches[0].state_diagram.moves: no move enters '
                      '"absent", "lost"', run(CHECK, write(with_states(sd))[1])[1])
        sd = json.loads(json.dumps(STATES))
        sd['moves'][0]['to'] = 'open'  # the add enters open, and nothing enters unmet
        sd['moves'] = [m for m in sd['moves'] if m['act'] != 'place']
        self.assertIn('no move enters "absent", "unmet"', run(CHECK, write(with_states(sd))[1])[1])

    def test_an_approach_may_hold_one_diagram_per_subject(self):
        self.assertEqual(run(CHECK, write(with_lists())[1]), (0, ''))

    def test_each_state_check_runs_on_each_diagram_of_a_list(self):
        page = with_lists()
        land = page['approaches'][0]['state_diagrams'][1]
        land['states'][0] = {'name': 'unanswered'}
        land['moves'] += [move('name it', 'unanswered', 'answered'),
                          move('go', 'answered', 'nowhere')]
        code, out = run(CHECK, write(page)[1])
        self.assertEqual(code, 1)
        p = 'approaches[0].state_diagrams[1]'
        for want in (f'condition-missing {p}.states[0]', f'events-missing {p}.states[0]',
                     f'id-duplicate {p}.moves[1]', f'state-unknown {p}.moves[2].to'):
            self.assertIn(want, out)
        self.assertNotIn('approaches[0].state_diagrams[0]', out)

    def test_subjects_tell_the_diagrams_apart(self):
        def defects(change):
            page = with_lists()
            change(page['approaches'])
            return run(CHECK, write(page)[1])[1]
        self.assertIn('subject-missing approaches[0].state_diagrams[1]: the state diagram '
                      'names no subject: each diagram of a list',
                      defects(lambda aps: aps[0]['state_diagrams'][1].pop('subject')))
        self.assertIn('subject-missing approaches[1].state_diagram: the state diagram names '
                      'no subject: another', defects(lambda aps: aps[1]['state_diagram'].pop('subject')))
        self.assertIn('id-duplicate approaches[0].state_diagrams[1].subject: subject "The goal"',
                      defects(lambda aps: aps[0]['state_diagrams'][1].update(subject='The goal')))
        self.assertIn('shape approaches[0]: an approach holds state_diagram or state_diagrams',
                      defects(lambda aps: aps[0].update(state_diagram=STATES)))
        self.assertIn('states-missing approaches[0]:',
                      defects(lambda aps: aps[0].update(state_diagrams=[])))

    def test_unreadable_file_exits_2(self):
        self.assertEqual(run(CHECK, '/no/such/page.json')[0], 2)
        _, p = write('{not json')
        self.assertEqual(run(CHECK, p)[0], 2)

    def test_wants_and_their_parts_exit_0(self):
        # other-K2 names another page; check_chain.py checks it, not this script
        self.assertEqual(run(CHECK, write(with_wants())[1]), (0, ''))

    def wants_defects(self, change):
        page = with_wants()
        change(page['items'])
        code, out = run(CHECK, write(page)[1])
        self.assertEqual(code, 1)
        return out

    def test_a_part_names_a_want_item_of_the_page(self):
        out = self.wants_defects(lambda its: its[5].update(want='demo-W9'))
        self.assertIn('want-unknown items[5].want: "demo-W9" is not a want item', out)
        out = self.wants_defects(lambda its: its[6].update(want='demo-W1a'))
        self.assertIn('want-unknown items[6].want: "demo-W1a"', out)  # a part is no want

    def test_a_want_item_has_a_part(self):
        out = self.wants_defects(lambda its: its.pop(8))
        self.assertIn('parts-missing items[7]: want "demo-W2" has no part', out)
        self.assertNotIn('items[4]', out)

    def test_needs_names_want_items_of_the_page(self):
        out = self.wants_defects(lambda its: its[7].update(needs=['demo-W1', 'demo-W9',
                                                                  'demo-W1a']))
        self.assertIn('needs-unknown items[7].needs: "demo-W9" is not a want item', out)
        self.assertIn('needs-unknown items[7].needs: "demo-W1a"', out)
        self.assertIn('shape items[7].needs: needs is a list of want item ids',
                      self.wants_defects(lambda its: its[7].update(needs='demo-W1')))

    def test_a_want_never_needs_itself(self):
        out = self.wants_defects(lambda its: its[4].update(needs=['demo-W1']))
        self.assertIn('needs-cycle items[4]: want "demo-W1" needs itself', out)
        out = self.wants_defects(lambda its: its[4].update(needs=['demo-W2']))
        self.assertIn('needs-cycle items[4]: want "demo-W1"', out)
        self.assertIn('needs-cycle items[7]: want "demo-W2"', out)

    def test_a_part_rests_on_a_list_of_ids(self):
        for change in (lambda its: its[5].pop('rests_on'),
                       lambda its: its[5].update(rests_on=[]),
                       lambda its: its[5].update(rests_on='demo-I1'),
                       lambda its: its[5].update(rests_on=['demo-I1', 3])):
            self.assertIn('rests-on-missing items[5]: the part names no item it rests on',
                          self.wants_defects(change))

    def test_rests_on_names_an_item_the_page_holds(self):
        out = self.wants_defects(lambda its: its[5].update(rests_on=['demo-Z9', 'other-K2']))
        self.assertIn('rests-on-unknown items[5].rests_on: "demo-Z9" starts with "demo-"',
                      out)
        self.assertNotIn('other-K2', out)

    def test_want_fields_sit_only_on_their_kind_in_section_11(self):
        def change(its):
            its[0]['want'] = 'demo-W1'           # section 1
            its[1]['rests_on'] = ['demo-I1']     # no section
            its[4]['rests_on'] = ['demo-I1']     # a want item
            its[5]['needs'] = ['demo-W2']        # a part
        out = self.wants_defects(change)
        for want in ('field-misplaced items[0].want: want sits only on an item of section 11',
                     'field-misplaced items[1].rests_on: rests_on sits only on an item of '
                     'section 11',
                     'field-misplaced items[4].rests_on: rests_on sits only on a part',
                     'field-misplaced items[5].needs: needs sits only on a want item'):
            self.assertIn(want, out)

    def test_section_11_takes_only_proposed_and_owner_said(self):
        def change(its):
            its[4]['tag'] = 'Fact'
            its[5]['tag'] = 'Open'
        out = self.wants_defects(change)
        self.assertIn('want-tag items[4]: an item of section 11, "The wants", is tagged Fact',
                      out)
        self.assertIn('want-tag items[5]:', out)
        self.assertNotIn('items[7]', out)  # Owner said

    def test_section_11_holds_no_diagram(self):
        page = with_wants()
        page['diagrams'][1]['section'] = 11
        page['items'][1]['section'] = 12
        out = run(CHECK, write(page)[1])[1]
        self.assertIn('section-unknown diagrams[1].section: section 11 is not 0 to 10', out)
        self.assertIn('section-unknown items[1]: section 12 is not 1 to 11', out)

    def new_items(self, ids, **fields):
        """WHOLE with one Proposed item per id after its four items."""
        page = json.loads(json.dumps(WHOLE))
        page['items'] += [dict({'id': i, 'tag': 'Proposed', 'date': 'd', 'text': 't'}, **fields)
                          for i in ids]
        return page

    def test_a_page_with_no_minted_field_is_refused(self):
        page = json.loads(json.dumps(WHOLE))
        del page['minted'], page['old_ids']
        self.assertEqual(run(CHECK, write(page)[1]), (1, 'id-unminted minted: the page has no '
                         'minted field: run mint_ids.py PAGE.json 0 one time, then take each '
                         'new id from it\n'))

    def test_a_number_above_minted_is_refused(self):
        page = self.new_items(['demo-1', 'demo-2', 'demo-3'])
        page['minted'] = 2
        self.assertEqual(run(CHECK, write(page)[1]), (1, 'id-unminted items[6]: id "demo-3" is '
                         'above minted 2: take each new id from mint_ids.py\n'))
        page['minted'] = 3
        self.assertEqual(run(CHECK, write(page)[1]), (0, ''))

    def test_a_new_id_of_the_old_form_is_refused(self):
        # a label with letters, a leading zero or no digit at all is of the old form
        for iid in ('demo-K18', 'demo-07', 'demo-0', 'demo-4a', 'demo-٣'):
            self.assertEqual(run(CHECK, write(self.new_items([iid]))[1]),
                             (1, 'id-unminted items: the page holds 5 ids of the old form, '
                              'and old_ids is 4: take each new id from mint_ids.py\n'), iid)
        page = self.new_items(['demo-K18'])
        page['items'].pop(0)  # one old id deleted and one added: the count cannot tell
        self.assertEqual(run(CHECK, write(page)[1]), (0, ''))

    def test_minted_and_old_ids_are_counts(self):
        for k, v in (('minted', -1), ('minted', '3'), ('old_ids', True), ('old_ids', 2.0)):
            page = json.loads(json.dumps(WHOLE))
            page[k] = v
            self.assertIn(f'shape {k}: {k} is a whole number, 0 or more',
                          run(CHECK, write(page)[1])[1])
        page = json.loads(json.dumps(WHOLE))
        del page['old_ids']
        self.assertEqual(run(CHECK, write(page)[1]),
                         (1, 'shape old_ids: a page with minted holds old_ids too\n'))

    def test_carried_from_names_one_child_item_on_another_page(self):
        # demo-child-3 starts with "demo-", but no item of this page has that id
        page = self.new_items(['demo-1', 'demo-2', 'demo-3'])
        page['minted'] = 3
        for it, ref in zip(page['items'][4:], ('child-7', 'demo-child-3', 'demo-I1')):
            it['carried_from'] = ref
        page['items'][1]['carried_from'] = ['child-7']
        self.assertEqual(run(CHECK, write(page)[1])[1].splitlines(), [
            'shape items[1].carried_from: carried_from is the id of the child item that this '
            'item carries',
            'shape items[6].carried_from: "demo-I1" is an item of this page: carried_from names '
            'the child item on another page'])


class DrawPage(unittest.TestCase):
    def test_drawn_page_passes_check_page(self):
        d, p = write(WHOLE)
        out = os.path.join(d, 'page.html')
        self.assertEqual(run(DRAW, p, out)[0], 0)
        self.assertEqual(run(PAGE, out), (0, ''))
        page = open(out, encoding='utf-8').read()
        self.assertEqual(page.count("<svg"), 14)
        for want in ('demo-I1', 'Owner said', '2026-11-27', 'Keep the words of the owner.',
                     '2. What it is for</h2>', '<h3>Who meets it</h3>', 'docs/glossary.md',
                     'findings: <code>F-1</code>', 'The fix from main'):
            self.assertIn(want, page)
        event = page[page.index('1. The event'):page.index('2. What it is for')]
        self.assertIn('add A', event)

    def test_a_long_source_path_wraps(self):
        # A path such as plans/handoffs/...md:64 is wider than a phone screen, so a
        # source note that cannot wrap makes the whole page scroll sideways.
        css = re.search(r'\.src code,\.fnd code\{([^}]*)\}', draw_page.CSS).group(1)
        self.assertNotIn('nowrap', css)
        self.assertIn('overflow-wrap:anywhere', css)

    def test_each_approach_draws_its_state_diagram(self):
        d, p = write(WHOLE)
        out = os.path.join(d, 'page.html')
        self.assertEqual(run(DRAW, p, out)[0], 0)
        with open(out, encoding='utf-8') as f:
            page = f.read()
        side = page[page.index('8. Side by side'):]
        self.assertEqual(side.count('class="frame"'), 3)
        for want in ('Approach A, states and moves.', '<th>Derived from</th>',
                     'The unmet condition.', '>place</text>', 'class="pname"'):
            self.assertIn(want, page)
        rows = side.split('<div class="row">')[2:]  # the first row holds the canvases
        self.assertEqual(len(rows), 1)
        self.assertEqual(re.findall(r'<figcaption>([^<]*)', rows[0]),
                         ['Approach A, states', 'Approach B, states', 'Approach C, states'])

    def test_each_move_has_a_row_with_its_act_and_when(self):
        sd = json.loads(json.dumps(STATES))
        sd['moves'][1].update(name='run-meets', act='run')
        sd['moves'].append(move('run-again', 'open', 'open', 'a run gives only the states that '
                                'the store holds', act='run'))
        page_data = with_lists()
        page_data['approaches'][0]['state_diagrams'][0] = dict(sd, subject='the Goal')
        d, p = write(page_data)
        out = os.path.join(d, 'page.html')
        self.assertEqual(run(DRAW, p, out)[0], 0)
        self.assertEqual(run(PAGE, out), (0, ''))
        with open(out, encoding='utf-8') as f:
            page = f.read()
        a = page[page.index('<h3>Approach A'):page.index('<h3>Approach B')]
        head = '<th>Act</th><th>Move</th><th>From</th><th>To</th><th>When</th></tr>'
        tables = a.split(head)[1:]
        self.assertEqual(len(tables), 2)  # one moves table under each states table
        self.assertLess(a.index('<th>Derived from</th>'), a.index('<th>Act</th>'))
        for table, diagram in zip(tables, (sd, LAND)):
            body = table[:table.index('</table>')]
            rows = re.findall(r'<tr><td[^>]*>([^<]*)</td><td[^>]*>([^<]*)</td><td>([^<]*)</td>'
                              r'<td>([^<]*)</td><td>([^<]*)</td></tr>', body)
            self.assertEqual(rows, [(m['act'], m['name'], m['from'], m['to'], m['when'])
                                    for m in diagram['moves']])
        # a name of one word stays on one line, so run-meets never reads as run
        self.assertIn('<tr><td class="word">run</td><td class="word">run-meets</td>'
                      '<td>unmet</td><td>met</td>', a)
        self.assertIn('<td>name it</td>', a)
        self.assertIn('>run-meets</text>', a)  # the arrow carries the move's name
        self.assertNotIn('>run</text>', a)
        goal, land = tables[0][tables[0].index('</table>'):], tables[1]
        self.assertIn('<p class="note">A move from open is a move from each state inside '
                      'it.</p>', goal)
        self.assertIn('<p class="note">A move with the same From and To keeps the state it '
                      'starts in.</p>', goal)
        self.assertEqual(goal.count('class="note"'), 2)
        self.assertNotIn('class="note"', land[:land.index('</table>') + 30])
        self.assertEqual(draw_page.moves_table({'states': [state('alone')], 'moves': []}), '')

    def test_a_list_draws_each_diagram_and_one_row_per_subject(self):
        d, p = write(with_lists())
        out = os.path.join(d, 'page.html')
        self.assertEqual(run(DRAW, p, out)[0], 0)
        self.assertEqual(run(PAGE, out), (0, ''))
        with open(out, encoding='utf-8') as f:
            page = f.read()
        # 2 page diagrams; 3 canvases and 4 state diagrams in section 7; in section 8,
        # 3 canvases and the Goal row of 3, but no row for the land, which only A draws
        self.assertEqual(page.count('<svg'), 15)
        a = page[page.index('<h3>Approach A'):page.index('<h3>Approach B')]
        self.assertLess(a.index('Approach A, states of the Goal.'),
                        a.index('Approach A, states of a land. Only later events move the land.'))
        self.assertEqual(a.count('<th>Derived from</th>'), 2)
        self.assertIn('aria-label="Approach A: states and moves of a land"', a)
        side = page[page.index('8. Side by side'):page.index('9. The lean')]
        rows = side.split('<div class="row"')[2:]
        self.assertEqual([re.findall(r'<figcaption>([^<]*)', r) for r in rows],
                         [['Approach A, states of the Goal', 'Approach B, states of the Goal',
                           'Approach C, states of the Goal']])
        self.assertTrue(all('calc((100% - 24px) / 3 - 1px)' in r for r in rows))
        # a subject that only one approach draws compares nothing, so it gets a line
        self.assertIn('<p>Only approach “A” draws the states of a land; see '
                      '<a href="#s7">section 7</a>.</p>', side)
        self.assertNotIn('Approach A, states of a land</figcaption>', side)

    def test_a_subject_two_approaches_share_keeps_its_row(self):
        page_data = with_lists()
        b = page_data['approaches'][1]
        b['state_diagrams'] = [b.pop('state_diagram'), json.loads(json.dumps(LAND))]
        d, p = write(page_data)
        out = os.path.join(d, 'page.html')
        self.assertEqual(run(DRAW, p, out)[0], 0)
        with open(out, encoding='utf-8') as f:
            page = f.read()
        side = page[page.index('8. Side by side'):page.index('9. The lean')]
        rows = side.split('<div class="row"')[2:]
        self.assertEqual(re.findall(r'<figcaption>([^<]*)', rows[1]),
                         ['Approach A, states of a land', 'Approach B, states of a land'])
        # a row of two keeps the columns of a row of three
        self.assertIn('calc((100% - 24px) / 3 - 1px)', rows[1])
        self.assertNotIn('Only approach', side)

    def test_no_label_touches_a_box_a_line_or_a_label(self):
        machines = [STATES,
                    {'states': [state('a'), state('b'), state('c')],
                     'moves': [move('review-again', 'a', 'b'), move('review-again', 'b', 'a'),
                               move('run-meets', 'a', 'c'), move('select', 'a', 'a')]},
                    {'states': [state('s'), state('p'), state('q', 'p'), state('r', 'p'),
                                state('x', 'q'), state('y', 'q'), state('t')],
                     'moves': [move('enter', 's', 'x'), move('step', 'x', 'y'),
                               move('again', 'y', 'y'), move('jump', 'q', 'r'),
                               move('leave', 'p', 't'), move('reset', 'p', 'x'),
                               move('stay', 'p', 'p')]}]
        rng = random.Random(7)
        acts = ['add', 'place', 'run-meets', 'land', 'close', 'review-again', 'x']
        for _ in range(150):
            names = [f's{k}' for k in range(rng.randint(3, 9))]
            states = [state(n, names[rng.randrange(k)] if k and rng.random() < 0.35 else None)
                      for k, n in enumerate(names)]
            moves = [move(rng.choice(acts), rng.choice(names), rng.choice(names))
                     for _ in range(rng.randint(2, 12))]
            machines.append({'states': states, 'moves': moves})
        for sd in machines:
            self.assertEqual(touches(sd), [], json.dumps(sd))

    def test_the_wants_follow_section_10_and_pass_check_page(self):
        d, p = write(with_wants())
        out = os.path.join(d, 'page.html')
        self.assertEqual(run(DRAW, p, out)[0], 0)
        self.assertEqual(run(PAGE, out), (0, ''))
        with open(out, encoding='utf-8') as f:
            page = f.read()
        self.assertEqual(re.findall(r'<h2 id="s(\d+)">', page)[-2:], ['10', '11'])
        wants = page[page.index('<h2 id="s11">11. The wants</h2>'):]
        w1, w2 = wants[:wants.index('<li id="demo-W2">')], wants[wants.index('<li id="demo-W2">'):]
        # each want shows its tag, its text and its Needs line, and its parts under it
        self.assertIn('<li id="demo-W1"><span class="tag t-proposed">Proposed</span>', w1)
        self.assertIn('The tool prints each key.<p class="ids">Needs: none</p>', w1)
        self.assertIn('<li id="demo-W2"><span class="tag t-owner">Owner said</span>', w2)
        self.assertIn('<p class="ids">Needs: <a href="#demo-W1"><code>demo-W1</code></a></p>',
                      w2)
        self.assertLess(w1.index('<ul class="items parts">'), w1.index('<li id="demo-W1a">'))
        self.assertLess(w1.index('<li id="demo-W1a">'), w1.index('<li id="demo-W1b">'))
        self.assertIn('One line prints the key of each Goal.<p class="ids">Rests on: '
                      '<a href="#demo-I1"><code>demo-I1</code></a>, <code>other-K2</code></p>',
                      w1)
        self.assertIn('<li id="demo-W2a"><span class="tag t-proposed">Proposed</span>', w2)
        self.assertIn('Rests on: <a href="#demo-I3"><code>demo-I3</code></a>', w2)
        self.assertNotIn('demo-W2', w1)

    def test_a_page_with_no_wants_draws_no_section_11(self):
        d, p = write(WHOLE)
        out = os.path.join(d, 'page.html')
        self.assertEqual(run(DRAW, p, out)[0], 0)
        with open(out, encoding='utf-8') as f:
            page = f.read()
        self.assertNotIn('The wants', page)
        self.assertNotIn('id="s11"', page)

    def test_the_wants_wrap_at_phone_width_on_theme_tokens(self):
        # a list of long ids wraps inside the screen, and each color is a theme token,
        # so the dark theme redraws the wants as it redraws every other section
        rules = dict(re.findall(r'(\.ids[^{]*|ul\.parts[^{]*)\{([^}]*)\}', draw_page.CSS))
        self.assertIn('overflow-wrap:anywhere', rules['.ids code'])
        for body in rules.values():
            self.assertNotRegex(body, r'#[0-9a-fA-F]{3}|nowrap|width:\s*\d')
        self.assertIn('var(--line)', rules['ul.parts'])
        self.assertIn('var(--muted)', rules['.ids'])

    def test_defective_data_draws_nothing(self):
        page = json.loads(json.dumps(WHOLE))
        del page['items'][0]['date']
        d, p = write(page)
        out = os.path.join(d, 'page.html')
        code, text = run(DRAW, p, out)
        self.assertEqual(code, 1)
        self.assertIn('date-missing items[0]', text)
        self.assertFalse(os.path.exists(out))

    def test_unwritable_page_exits_2(self):
        _, p = write(WHOLE)
        self.assertEqual(run(DRAW, p, '/no/such/dir/page.html')[0], 2)


if __name__ == '__main__':
    unittest.main()
