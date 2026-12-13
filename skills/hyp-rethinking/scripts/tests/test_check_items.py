import os, sys, unittest

sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..'))
from check_items import check, MAX_WORDS

WORDS = ' '.join(f'w{i}' for i in range(MAX_WORDS + 1))

def page(text):
    return {'id': 't', 'minted': 1, 'old_ids': 0,
            'items': [{'id': 't-1', 'tag': 'Proposed', 'date': '2026-12-12',
                       'section': 5, 'text': text}]}

def codes(text):
    return [c for c, _, _ in check(page(text)) if c == 'sentence-too-long']

MIXED = 'The example brings it. You said: “yes to others”.'

def said(text, iid='t-3', quotes_from=2, **fields):
    """A page minted to 3 with one Owner said item; quotes_from None leaves it out."""
    pg = {'id': 't', 'minted': 3, 'old_ids': 0,
          'items': [dict({'id': iid, 'tag': 'Owner said', 'date': '2026-12-14',
                          'section': 5, 'text': text}, **fields)]}
    if quotes_from is not None:
        pg['quotes_from'] = quotes_from
    return pg

def said_codes(pg):
    """The codes and paths of the Owner said check and of shape; the small page lacks
    the rest of a whole page, such as its picture."""
    return [(c, p) for c, p, _ in check(pg) if c in ('owner-said-not-quote', 'shape')]

class SentenceLength(unittest.TestCase):
    def test_a_long_sentence_is_refused(self):
        self.assertEqual(codes(WORDS + '.'), ['sentence-too-long'])

    def test_each_sentence_counts_on_its_own(self):
        short = ' '.join(f'w{i}' for i in range(MAX_WORDS)) + '.'
        self.assertEqual(codes(short + ' ' + short), [])

    def test_a_quotation_counts_as_one_word(self):
        self.assertEqual(codes('You said: “' + WORDS + '”.'), [])
        self.assertEqual(codes('You said: "' + WORDS + '".'), [])

    def test_a_code_span_counts_as_one_word(self):
        self.assertEqual(codes('Run `' + WORDS + '` now.'), [])

class OwnerSaid(unittest.TestCase):
    def test_a_new_item_that_is_only_quotes_passes(self):
        for text in ('“the example brings it”', '“yes”, “keep it small”.',
                     '“yes” — “keep it small”', '(“yes”)', '“' + WORDS + '”'):
            self.assertEqual(said_codes(said(text)), [], text)

    def test_a_new_mixed_item_fails_with_its_own_code(self):
        for text in (MIXED, '“yes” and “no”', '"yes"', '“ ”', '“yes', 'yes'):
            self.assertEqual(said_codes(said(text)), [('owner-said-not-quote', 'items[0]')],
                             text)

    def test_the_item_at_quotes_from_is_judged(self):
        self.assertEqual(said_codes(said(MIXED, 't-2')), [('owner-said-not-quote',
                                                           'items[0]')])

    def test_an_old_item_of_the_mixed_form_is_not_judged(self):
        self.assertEqual(said_codes(said(MIXED, 't-1')), [])  # below quotes_from 2
        self.assertEqual(said_codes(said(MIXED, quotes_from=None)), [])  # no quotes_from
        pg = said(MIXED, 't-K1')  # an id of the old form
        pg['old_ids'] = 1
        self.assertEqual(said_codes(pg), [])

    def test_a_carried_item_and_another_tag_are_not_judged(self):
        self.assertEqual(said_codes(said(MIXED, carried_from='child-4')), [])
        for tag in ('Proposed', 'Fact', 'Open', 'Hypothetical'):
            pg = said(MIXED)
            pg['items'][0]['tag'] = tag
            self.assertEqual(said_codes(pg), [], tag)

    def test_quotes_from_is_a_number_from_1_to_minted_plus_1(self):
        self.assertEqual(said_codes(said('“yes”', quotes_from=4)), [])
        for v in (0, 5, '2', True, 2.0):
            self.assertEqual(said_codes(said(MIXED, quotes_from=v)),
                             [('shape', 'quotes_from')], v)

if __name__ == '__main__':
    unittest.main()
