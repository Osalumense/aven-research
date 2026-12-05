#!/usr/bin/env python3
"""Render the controlled white-paper Markdown dialect using the standard library.

Supports headings, paragraphs, ordered/unordered lists, standalone images,
pipe tables, fenced code, inline code, links and bold. Raw HTML is escaped.
Local document links are resolved relative to docs/whitepaper.md.
"""
from pathlib import Path
import html
import posixpath
import re
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[1]
TOKEN = re.compile(r'(`[^`\n]+`|\[[^\]\n]+\]\([^\s)]+\)|\*\*[^*\n]+\*\*)')

def target(value):
    parts = urlsplit(value)
    if parts.scheme and parts.scheme not in ('http', 'https'):
        raise ValueError(f'Unsupported link scheme: {value}')
    if parts.scheme or value.startswith(('#', '/')):
        return value
    return posixpath.normpath('docs/' + value)

def inline(value):
    result = []
    for token in TOKEN.split(value):
        if token.startswith('`') and token.endswith('`'):
            result.append('<code>' + html.escape(token[1:-1]) + '</code>')
        elif token.startswith('**') and token.endswith('**'):
            result.append('<strong>' + html.escape(token[2:-2]) + '</strong>')
        elif (match := re.fullmatch(r'\[([^\]]+)\]\(([^)]+)\)', token)):
            result.append('<a href="' + html.escape(target(match[2]), quote=True) + '">' + html.escape(match[1]) + '</a>')
        else:
            result.append(html.escape(token))
    return ''.join(result)

def slug(value):
    return re.sub(r'[^a-z0-9 -]', '', value.lower()).replace(' ', '-')

def cells(line):
    return [cell.strip() for cell in line.strip().strip('|').split('|')]

def table_separator(line):
    return line.strip().startswith('|') and all(re.fullmatch(r':?-{3,}:?', c) for c in cells(line))

def render(source):
    lines = source.splitlines()
    output, contents = [], []
    i = 0
    while i < len(lines):
        line = lines[i]
        if not line.strip():
            i += 1
            continue
        if line.startswith('```'):
            language = line[3:].strip()
            code = []
            i += 1
            while i < len(lines) and not lines[i].startswith('```'):
                code.append(lines[i])
                i += 1
            if i == len(lines):
                raise ValueError('Unclosed code fence')
            output.append('<pre><code' + (' class="language-' + html.escape(language, quote=True) + '"' if language else '') + '>' + html.escape('\n'.join(code)) + '</code></pre>')
            i += 1
            continue
        if (match := re.fullmatch(r'(#{1,6}) (.+)', line)):
            level, title = len(match[1]), match[2]
            anchor = slug(title)
            output.append(f'<h{level} id="{anchor}">{inline(title)}</h{level}>')
            if level == 2 and (title == 'Abstract' or re.match(r'^\d+\.', title) or title == 'References and revision history'):
                contents.append((anchor, title))
            i += 1
            continue
        if (match := re.fullmatch(r'!\[([^\]]*)\]\(([^)]+)\)', line)):
            output.append('<figure><img class="architecture" src="' + html.escape(target(match[2]), quote=True) + '" alt="' + html.escape(match[1], quote=True) + '"><figcaption>Proposed architecture and current implementation boundaries.</figcaption></figure>')
            i += 1
            continue
        if i + 1 < len(lines) and line.startswith('|') and table_separator(lines[i + 1]):
            headers = cells(line)
            rows = []
            i += 2
            while i < len(lines) and lines[i].startswith('|'):
                row = cells(lines[i])
                if len(row) != len(headers):
                    raise ValueError(f'Table width mismatch on line {i+1}')
                rows.append(row)
                i += 1
            output.append('<div class="paper-table"><table><thead><tr>' + ''.join('<th scope="col">' + inline(c) + '</th>' for c in headers) + '</tr></thead><tbody>' + ''.join('<tr>' + ''.join('<td>' + inline(c) + '</td>' for c in row) + '</tr>' for row in rows) + '</tbody></table></div>')
            continue
        if re.match(r'^\d+\. ', line) or line.startswith('- '):
            ordered = bool(re.match(r'^\d+\. ', line))
            pattern = r'^\d+\. ' if ordered else r'^- '
            tag = 'ol' if ordered else 'ul'
            items = []
            while i < len(lines) and re.match(pattern, lines[i]):
                items.append('<li>' + inline(re.sub(pattern, '', lines[i])) + '</li>')
                i += 1
            output.append(f'<{tag}>' + ''.join(items) + f'</{tag}>')
            continue
        paragraph = []
        while i < len(lines) and lines[i].strip():
            paragraph.append(lines[i])
            i += 1
        output.append('<p>' + inline(' '.join(paragraph)) + '</p>')
    toc = '<details class="paper-toc" open><summary>Contents</summary><nav aria-label="White paper contents"><ul>' + ''.join('<li><a href="#' + a + '">' + html.escape(t) + '</a></li>' for a, t in contents) + '</ul></nav></details>'
    # Keep title, subtitle, version and status together before the contents.
    output.insert(4, toc)
    return '\n'.join(output)

def main():
    source = (ROOT / 'docs/whitepaper.md').read_text()
    version = re.search(r'Version ([\d.]+)', source)[1]
    head = f'''<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="theme-color" content="#101817"><link rel="icon" href="favicon.svg" type="image/svg+xml"><link rel="stylesheet" href="styles.css"><title>Aven — Technical research white paper v{version}</title><meta name="description" content="Aven technical protocol draft: state transitions, signatures, delegation exposure, consensus assumptions, economics, and reproducible evaluation."></head><body><main class="paper"><a href="./">Aven home</a><p><a href="docs/whitepaper.md" download>Download Markdown</a> · <a href="app-blueprint.html">Explore app concept</a></p>
'''
    (ROOT / 'whitepaper.html').write_text(head + render(source) + '\n</main></body></html>\n')
    print(f'Rendered whitepaper.html, version {version}')

if __name__ == '__main__':
    main()
