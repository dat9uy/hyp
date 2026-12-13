#!/usr/bin/env python3
"""Give out the next item ids of a rethink page.

Usage: mint_ids.py PAGE.json [COUNT]
Prints COUNT new item ids, one per line, each the page id, a dash and a number, such
as demo-41. COUNT is 1 when it is left out. The number is a label with no meaning:
what an item is lives in its tag, its section and its fields. This script is the one
place a new item id comes from. check_items.py refuses an id it did not give out.

The script writes three page fields and touches no item:

  minted       the highest number given out on the page. Each run adds COUNT to it,
               so no number is given out twice, also when its item is deleted. A
               number given out and never used is a gap that does no harm.
  old_ids      the count of item ids of the old form, such as demo-K3, when the
               script first ran on the page. check_items.py refuses a page that holds
               more.
  quotes_from  the next number to give out, minted + 1, at the run that writes it on
               a page that lacked it. check_items.py judges each Owner said item
               from this number on, and no item before it.

The first run on a page with no minted field sets minted to 0, and old_ids to the
count of item ids that are not the page id, a dash and a bare number. It puts both
fields after the page id. A run on a page with no quotes_from puts it after old_ids.
COUNT 0 does only this, and writes nothing on a page that holds the three fields.
You write each new item yourself, with an id the script printed.

The script keeps the indent of the file, its escapes and its last line end, so the
file changes only in the three fields. It replaces the file in one step, so a reader
never meets half a file.

Exit 0 when the ids are given out, 1 when the file holds no page id, a minted or
old_ids that is not a whole number, 0 or more, or a quotes_from that is not a whole
number from 1 to minted + 1. Exit 2 when the arguments are wrong, or the file cannot
be read, is not JSON, or cannot be written. Python 3 standard library only.
"""
import json, os, sys, tempfile

sys.dont_write_bytecode = True  # keep the skill folder free of caches
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import check_items  # noqa: E402


def style(text):
    """The json.dumps indent and ensure_ascii that rewrite text as it was written, and
    its last line end."""
    lines = text.split('\n')
    indent = len(lines[1]) - len(lines[1].lstrip(' ')) if len(lines) > 1 else 0
    return indent or None, text.isascii(), '\n' if text.endswith('\n') else ''


def with_counts(page):
    """The page with minted 0 and old_ids after its id, the fields of a first run."""
    out = {}
    for k, v in page.items():
        if k in check_items.COUNTS:
            continue
        out[k] = v
        if k == 'id':
            out['minted'], out['old_ids'] = 0, check_items.old_form_count(page)
    return out


def with_quotes_from(page):
    """The page with quotes_from after old_ids: the next number to give out, so each
    id given out from now on is judged."""
    out = {}
    for k, v in page.items():
        out[k] = v
        if k == 'old_ids':
            out[check_items.QUOTES_FROM] = page['minted'] + 1
    return out


def write(path, page, text):
    """Replace the file at path with page, in the style of its old text."""
    indent, ascii_only, end = style(text)
    body = json.dumps(page, indent=indent, ensure_ascii=ascii_only) + end
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(os.path.abspath(path)),
                               prefix='.mint-', suffix='.tmp')
    try:
        with os.fdopen(fd, 'w', encoding='utf-8') as f:
            f.write(body)
        os.chmod(tmp, os.stat(path).st_mode & 0o7777)
        os.replace(tmp, path)
    except OSError:
        if os.path.exists(tmp):
            os.unlink(tmp)
        raise


def main(argv):
    if len(argv) not in (1, 2) or (len(argv) == 2 and not (argv[1].isascii()
                                                         and argv[1].isdigit())):
        print('usage: mint_ids.py PAGE.json [COUNT]; COUNT is a whole number, 0 or more',
              file=sys.stderr)
        return 2
    path, count = argv[0], int(argv[1]) if len(argv) == 2 else 1
    try:
        with open(path, encoding='utf-8') as f:
            text = f.read()
        page = json.loads(text)
    except (OSError, ValueError) as e:
        print(f'cannot read {path}: {e}', file=sys.stderr)
        return 2
    if not (isinstance(page, dict) and isinstance(page.get('id'), str)
            and page['id'].strip()):
        print(f'{path} holds no page id', file=sys.stderr)
        return 1
    first = 'minted' not in page
    if first:
        page = with_counts(page)
    for k in check_items.COUNTS:
        if not check_items.is_count(page.get(k)):
            print(f'{path}: {k} is not a whole number, 0 or more', file=sys.stderr)
            return 1
    added = check_items.QUOTES_FROM not in page
    if added:
        page = with_quotes_from(page)
    if not check_items.is_quotes_from(page[check_items.QUOTES_FROM], page['minted']):
        print(f'{path}: quotes_from is not a whole number from 1 to minted + 1',
              file=sys.stderr)
        return 1
    start = page['minted']
    page['minted'] = start + count
    if first or added or count:
        try:
            write(path, page, text)
        except OSError as e:
            print(f'cannot write {path}: {e}', file=sys.stderr)
            return 2
    for n in range(start + 1, start + count + 1):
        print(f'{page["id"]}-{n}')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
