#!/usr/bin/env python3
"""Render the repository's constrained Markdown white paper without dependencies.

Supports headings, paragraphs, ordered lists, standalone images, links and bold.
Edit docs/whitepaper.md, then run this script from any working directory.
"""
from pathlib import Path
import html
import re

ROOT = Path(__file__).resolve().parents[1]

def target(value):
    return value[3:] if value.startswith('../') else value

def inline(value):
    value = html.escape(value)
    value = re.sub(r'\[([^\]]+)\]\(([^)]+)\)',
                   lambda m: '<a href="' + target(m[2]) + '">' + m[1] + '</a>', value)
    value = re.sub(r'(?<!["(])(https://[^\s<]+)',
                   lambda m: '<a href="' + m[1] + '">' + m[1] + '</a>', value) if '<a ' not in value else value
    return re.sub(r'\*\*(.+?)\*\*', r'<strong>\1</strong>', value)

def render(source):
    output = []
    for block in source.strip().split('\n\n'):
        lines = block.splitlines()
        if lines[0].startswith('#'):
            level = len(lines[0]) - len(lines[0].lstrip('#'))
            output.append(f'<h{level}>{inline(lines[0][level:].strip())}</h{level}>')
        elif re.fullmatch(r'!\[([^\]]*)\]\(([^)]+)\)', block):
            image = re.fullmatch(r'!\[([^\]]*)\]\(([^)]+)\)', block)
            output.append('<figure><img class="architecture" src="' + html.escape(target(image[2]), quote=True) + '" alt="' + html.escape(image[1], quote=True) + '"><figcaption>Proposed architecture and current implementation boundaries.</figcaption></figure>')
        elif all(re.match(r'\d+\. ', line) for line in lines):
            output.append('<ol>' + ''.join('<li>' + inline(re.sub(r'^\d+\. ', '', line)) + '</li>' for line in lines) + '</ol>')
        else:
            output.append('<p>' + '<br>'.join(inline(line) for line in lines) + '</p>')
    return '\n'.join(output)

source = (ROOT / 'docs/whitepaper.md').read_text()
head = '''<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="theme-color" content="#101817"><link rel="icon" href="favicon.svg" type="image/svg+xml"><link rel="stylesheet" href="styles.css"><title>Aven — Preliminary white paper v0.2</title><meta name="description" content="Aven protocol proposal, architecture, application flows, and prototype implementation boundaries."></head><body><main class="paper"><a href="./">Aven home</a><p><a href="docs/whitepaper.md" download>Download Markdown</a> · <a href="app-blueprint.html">Explore app concept</a></p>
'''
(ROOT / 'whitepaper.html').write_text(head + render(source) + '\n</main></body></html>\n')
print('Rendered whitepaper.html from docs/whitepaper.md')
