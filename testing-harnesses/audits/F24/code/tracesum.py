#!/usr/bin/env python3
"""Collapse an strace -y -tt trace into a durability sequence: consecutive
writes to one file become one line with a count and byte total; reads of
sysfs and signals are dropped; store paths are shortened."""
import re, sys
store = sys.argv[2] if len(sys.argv) > 2 else None
pat = re.compile(r'^(\d+)\s+(\S+)\s+(\w+)\((.*)\)\s+=\s+(-?\d+|\?)(.*)$')
out, last = [], None
for line in open(sys.argv[1], errors='replace'):
    line = line.strip()
    if '<unfinished ...>' in line:
        line = line.replace(' <unfinished ...>', ') = ?')
    m = pat.match(line)
    if not m: continue
    pid, ts, sc, args, ret, rest = m.groups()
    if store: args = args.replace(store + '/', '').replace(store, '<store>')
    if '/sys/' in args or 'socket:' in args or 'anon_inode' in args or 'eventfd' in args: continue
    paths = re.findall(r'<([^<>]*)>', args)
    path = paths[0] if paths else ''
    if sc == 'openat':
        q = re.findall(r'"([^"]*)"', args); path = q[0] if q else path
        flags = 'W' if ('O_WRONLY' in args or 'O_RDWR' in args) else 'R'
        if flags == 'R': continue
        sc = 'open' + ('+creat' if 'O_CREAT' in args else '')
    if sc in ('renameat', 'renameat2', 'rename', 'linkat'):
        q = re.findall(r'"([^"]*)"', args); path = ' -> '.join(q)
    if sc in ('unlinkat', 'mkdirat'):
        q = re.findall(r'"([^"]*)"', args); path = q[0] if q else path
    nbytes = int(ret) if sc in ('write', 'pwrite64', 'writev') and ret.lstrip('-').isdigit() else 0
    path = re.sub(r'\d{6,}', 'N', path)
    key = (sc, path)
    if last and last[0] == key and sc in ('write', 'pwrite64', 'writev'):
        last[1] += 1; last[2] += nbytes; continue
    last = [key, 1, nbytes, ret if not ret.lstrip('-').isdigit() or int(ret) < 0 else '']
    out.append(last)
for (sc, path), n, b, r in out:
    print(f"{sc:10s} {path}" + (f"  x{n} {b}B" if b else '') + (f"  ={r}" if r else ''))
