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

if __name__ == '__main__':
    unittest.main()
