#!/usr/bin/env python3
"""Собирает конспект из zametki.txt в HTML — по файлу на заметку — для Apple Notes.

Запуск:  python3 konspekt/build.py <папка для html>
Запись в Заметки (папка «Tomorrow School — конспект», iCloud), по одной заметке:
    osascript - "<папка>/04.html" <<'EOS'
    on run argv
        set html to read (POSIX file (item 1 of argv)) as «class utf8»
        tell application "Notes" to tell account "iCloud" to make new note at folder "Tomorrow School — конспект" with properties {body:html}
    end run
    EOS
Имя заметки Notes берёт из первой строки (<h1>). Перед повторной записью старую заметку с тем же
именем убрать, иначе будет дубль. Формат zametki.txt: «=== имя» — новая заметка, «## » — раздел,
«- » — пункт, ``` — код, «| a | b |» — таблица, `код` в тексте, @@FULLPROGRAM@@ — программа целиком.
"""
import html
import os
import re
import sys

K = os.path.dirname(os.path.abspath(__file__))
OUT = sys.argv[1] if len(sys.argv) > 1 else os.path.join(K, 'html')
os.makedirs(OUT, exist_ok=True)

# Программа целиком берётся из эталона ступени; английские строки комментариев и метки убираются
# (для переписывания от руки хватает русских).
FULL = os.path.join(K, '..', 'sandbox', 'go-refresh-mini', 'try', 'hex-bin-full', 'main.go')
lines_full = []
for line in open(FULL).read().split('\n'):
    line = line.replace(' // ← НОВОЕ', '').rstrip()
    s = line.strip()
    if s.startswith('//') and not re.search('[А-Яа-яЁё]', s):
        continue
    lines_full.append(line)
full = '\n'.join(lines_full).rstrip('\n')


def inline(text):
    parts = text.split('`')
    res = []
    for n, p in enumerate(parts):
        e = html.escape(p, quote=False)
        res.append('<tt>%s</tt>' % e if n % 2 == 1 else e)
    return ''.join(res)


def pre(lines):
    body = '\n'.join(l.replace('\t', '    ') for l in lines)
    return '<pre>%s</pre>' % html.escape(body, quote=False)


def table(rows):
    out = ['<table>']
    for n, r in enumerate(rows):
        cells = [c.strip() for c in r.strip().strip('|').split('|')]
        tds = ''.join('<td>%s</td>' % ('<b>%s</b>' % inline(c) if n == 0 else inline(c)) for c in cells)
        out.append('<tr>%s</tr>' % tds)
    out.append('</table>')
    return ''.join(out)


def render(title, lines):
    out = ['<h1>%s</h1>' % html.escape(title, quote=False)]
    i = 0
    while i < len(lines):
        l = lines[i]
        if l.strip() == '@@FULLPROGRAM@@':
            out.append(pre(full.split('\n')))
            i += 1
        elif l.startswith('```'):
            j = i + 1
            block = []
            while not lines[j].startswith('```'):
                block.append(lines[j])
                j += 1
            out.append(pre(block))
            i = j + 1
        elif l.startswith('## '):
            out.append('<div><br></div><h2>%s</h2>' % inline(l[3:]))
            i += 1
        elif l.startswith('- '):
            items = []
            while i < len(lines) and lines[i].startswith('- '):
                items.append('<li>%s</li>' % inline(lines[i][2:]))
                i += 1
            out.append('<ul>%s</ul>' % ''.join(items))
        elif l.startswith('| '):
            rows = []
            while i < len(lines) and lines[i].startswith('| '):
                rows.append(lines[i])
                i += 1
            out.append(table(rows))
        elif l.strip() == '':
            i += 1
        else:
            out.append('<div>%s</div>' % inline(l))
            i += 1
    return '\n'.join(out)


notes = []
cur = None
for line in open(os.path.join(K, 'zametki.txt')).read().split('\n'):
    if line.startswith('=== '):
        cur = [line[4:].strip(), []]
        notes.append(cur)
    elif cur is not None:
        cur[1].append(line)

index = []
for title, lines in notes:
    num = title.split(' ')[0]
    path = os.path.join(OUT, num + '.html')
    open(path, 'w').write(render(title, lines))
    index.append('%s\t%s' % (num, title))
open(os.path.join(OUT, 'index.tsv'), 'w').write('\n'.join(index) + '\n')
print(len(notes), 'заметок')
for row in index:
    print(row)
