#!/usr/bin/env python3
"""Запись собранных заметок в Apple Notes (папка «Tomorrow School — конспект», iCloud).

Вызывается из build.py:  python3 konspekt/build.py --notes 18 00

Новая заметка создаётся. Прежняя обновляется на месте, только если она в Заметках та же, какой
мы её оставили: после каждой записи в notes-state.json ложатся отпечаток её текста и разница
между датой изменения и датой создания (любая правка, даже выделение жирным, сдвигает дату).
Файл коммитится вместе с zametki.txt, чтобы вторая машина знала то же. Заметка без записи в
файле (создана до этого скрипта) считается нашей, пока дата изменения равна дате создания.

Заметка другая — её правил Нурс: она остаётся как есть, скрипт пишет об этом строку и выходит
с кодом 1. Заменить её можно только после его слова: та же команда с --replace.
"""
import hashlib
import json
import os
import subprocess

K = os.path.dirname(os.path.abspath(__file__))
STATE = os.path.join(K, 'notes-state.json')
FOLDER = 'Tomorrow School — конспект'
NONE = '@@NONE@@'
CHANGED = '@@CHANGED@@'

# Имя заметки Notes берёт из первой строки (<h1>), поэтому заметку ищем по началу имени «NN · ».
# Оба скрипта отдают: первая строка — разница дат в секундах, дальше — текст заметки.
READ = '''
on run argv
	set pfx to item 2 of argv
	tell application "Notes" to tell account "iCloud"
		repeat with n in notes of folder (item 1 of argv)
			if (name of n) starts with pfx then
				return (((modification date of n) - (creation date of n)) as string) & linefeed & (plaintext of n)
			end if
		end repeat
	end tell
	return "@@NONE@@"
end run
'''

# Четвёртое значение — что мы ждём увидеть перед записью:
#   "new" — заметки нет; "any" — заменить без сверки (--replace); число — разница дат при чтении.
# Сверка и запись идут в одном скрипте: правка, пришедшая между чтением и записью, не затрётся.
WRITE = '''
on run argv
	set pfx to item 2 of argv
	set html to read (POSIX file (item 3 of argv)) as «class utf8»
	set expected to item 4 of argv
	tell application "Notes" to tell account "iCloud"
		set target to missing value
		repeat with n in notes of folder (item 1 of argv)
			if (name of n) starts with pfx then
				set target to contents of n
				exit repeat
			end if
		end repeat
		if target is missing value then
			if expected is not "new" and expected is not "any" then return "@@CHANGED@@"
			set target to make new note at folder (item 1 of argv) with properties {body:html}
		else
			if expected is "new" then return "@@CHANGED@@"
			if expected is not "any" then
				if (((modification date of target) - (creation date of target)) as string) is not expected then return "@@CHANGED@@"
			end if
			set body of target to html
		end if
		return (((modification date of target) - (creation date of target)) as string) & linefeed & (plaintext of target)
	end tell
end run
'''


def osa(script, *args):
    r = subprocess.run(['osascript', '-'] + list(args), input=script,
                       capture_output=True, text=True, encoding='utf-8')
    if r.returncode != 0:
        raise SystemExit('Заметки: ' + r.stderr.strip())
    return r.stdout.rstrip('\n')


def mark(out):
    """Из ответа скрипта — то, что кладём в notes-state.json."""
    delta, _, text = out.partition('\n')
    return {'delta': delta, 'text': hashlib.sha256(text.encode('utf-8')).hexdigest()}


def read_note(num):
    """None, если заметки нет; иначе её отметка {'delta', 'text'}."""
    out = osa(READ, FOLDER, num + ' · ')
    return None if out == NONE else mark(out)


def load_state():
    if not os.path.exists(STATE):
        return {}
    try:
        with open(STATE, encoding='utf-8') as f:
            return json.load(f)
    except ValueError:
        raise SystemExit('notes-state.json не читается (конфликт git?) — почини файл и запусти снова')


def save_state(state):
    tmp = STATE + '.tmp'
    with open(tmp, 'w', encoding='utf-8') as f:
        json.dump(state, f, indent=1, sort_keys=True)
        f.write('\n')
    os.replace(tmp, STATE)


def push(nums, out_dir, replace=False):
    """Записывает заметки с номерами nums из out_dir. Код выхода: 1 — есть оставленные как есть."""
    out_dir = os.path.abspath(out_dir)
    for num in nums:
        if not os.path.exists(os.path.join(out_dir, num + '.html')):
            raise SystemExit('нет заметки %s в zametki.txt' % num)
    state = load_state()
    kept = 0
    for num in nums:
        cur = read_note(num)
        known = state.get(num)
        if replace:
            expected = 'any'
        elif cur is None:
            if known is not None:
                kept += 1
                print('%s\tне нашёл в папке — переименована или перенесена; не записана' % num)
                continue
            expected = 'new'
        else:
            ours = cur == known if known is not None else cur['delta'] == '0'
            if not ours:
                kept += 1
                print('%s\tправил он — оставлена как есть' % num)
                continue
            expected = cur['delta']
        out = osa(WRITE, FOLDER, num + ' · ', os.path.join(out_dir, num + '.html'), expected)
        if out == CHANGED:
            kept += 1
            print('%s\tизменилась, пока писал — оставлена как есть' % num)
            continue
        state[num] = mark(out)
        save_state(state)
        print('%s\t%s' % (num, 'записана' if cur is None else 'обновлена'))
    return 1 if kept else 0
