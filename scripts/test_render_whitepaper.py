"""Checks for technical-document rendering and published navigation."""
import importlib.util
from html.parser import HTMLParser
from pathlib import Path
import unittest

SPEC = importlib.util.spec_from_file_location('whitepaper', Path(__file__).with_name('render-whitepaper.py'))
renderer = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(renderer)

class Document(HTMLParser):
    def __init__(self):
        super().__init__()
        self.ids = []
        self.links = []
        self.tables = 0
        self.pre = 0
    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if 'id' in a:
            self.ids.append(a['id'])
        for key in ('href', 'src'):
            if key in a:
                self.links.append(a[key])
        self.tables += tag == 'table'
        self.pre += tag == 'pre'

class RenderingTests(unittest.TestCase):
    def test_code_and_html_are_escaped_without_interpreting_links(self):
        self.assertEqual(renderer.inline('`[x](javascript:bad)`'), '<code>[x](javascript:bad)</code>')
        self.assertEqual(renderer.inline('<script>x</script>'), '&lt;script&gt;x&lt;/script&gt;')
        with self.assertRaises(ValueError):
            renderer.inline('[x](javascript:bad)')
        result = renderer.render('```text\n<a>&\n```')
        self.assertIn('&lt;a&gt;&amp;', result)
        self.assertNotIn('<a>', result)

    def test_source_links_resolve_for_root_web_edition(self):
        self.assertEqual(renderer.target('../assets/architecture.svg'), 'assets/architecture.svg')
        self.assertEqual(renderer.target('archive/whitepaper-v0.2.md'), 'docs/archive/whitepaper-v0.2.md')
        self.assertEqual(renderer.target('https://example.com/p?q=1'), 'https://example.com/p?q=1')

    def test_tables_have_headers_and_malformed_rows_fail(self):
        result = renderer.render('| A | B |\n| --- | --- |\n| x | y |')
        self.assertIn('<th scope="col">A</th>', result)
        self.assertIn('<td>y</td>', result)
        with self.assertRaises(ValueError):
            renderer.render('| A | B |\n| --- | --- |\n| x |')

    def test_published_document_structure_and_navigation(self):
        source = (renderer.ROOT / 'docs/whitepaper.md').read_text()
        rendered = (renderer.ROOT / 'whitepaper.html').read_text()
        self.assertIn(renderer.render(source), rendered)
        doc = Document()
        doc.feed(rendered)
        self.assertEqual(len(doc.ids), len(set(doc.ids)))
        self.assertGreaterEqual(doc.tables, 10)
        self.assertGreaterEqual(doc.pre, 8)
        for link in doc.links:
            if link.startswith('#'):
                self.assertIn(link[1:], doc.ids)
            elif not link.startswith(('https:', 'http:', 'data:')):
                self.assertTrue((renderer.ROOT / link.split('#')[0]).exists(), link)
        for n in range(1, 20):
            self.assertTrue(any(anchor.startswith(f'{n}-') for anchor in doc.ids), n)

if __name__ == '__main__':
    unittest.main()
