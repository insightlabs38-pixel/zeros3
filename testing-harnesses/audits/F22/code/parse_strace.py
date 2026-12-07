#!/usr/bin/env python3
"""Classify an strace -ff -y log set into (syscall, file class) counts and bytes.

usage: parse_strace.py STORE_ROOT PREFIX [--json OUT]
PREFIX is the strace -o prefix (files PREFIX.<tid>). Paths come from -y fd
annotations or path arguments; classes are relative to STORE_ROOT.
"""
import collections, glob, json, os, re, sys

root = os.path.realpath(sys.argv[1])
prefix = sys.argv[2]
out = None
win = None
a = sys.argv[3:]
while a:
    if a[0] == '--json':
        out = a[1]; a = a[2:]
    elif a[0] == '--window':  # t0,t1 unix seconds (strace -ttt)
        win = tuple(float(x) for x in a[1].split(',')); a = a[2:]
    else:
        sys.exit('bad arg ' + a[0])

LINE = re.compile(r'^(?:\d+\.\d+ )?(\w+)\((.*)\)\s+=\s+(-?\d+|\?)(?:<[^>]*>)?(?:\s+\S+.*)?(?:\s+<([\d.]+)>)?\s*$')
FD = re.compile(r'^(-?\d+|AT_FDCWD)<([^>]*)>')
STR = re.compile(r'"((?:[^"\\]|\\.)*)"')

RW = {'read', 'write', 'pread64', 'pwrite64', 'readv', 'writev', 'preadv', 'pwritev', 'preadv2', 'pwritev2',
      'copy_file_range', 'sendfile', 'splice'}
READS = {'read', 'pread64', 'readv', 'preadv', 'preadv2'}


def klass(path):
    if path.startswith('socket:') or path.startswith('TCP') or path.startswith('UNIX') or 'socket' in path:
        return 'net'
    if path.startswith('pipe:') or path.startswith('anon_inode'):
        return 'kernel'
    if path in ('/dev/null', '/dev/urandom'):
        return 'dev'
    rp = path
    if not rp.startswith(root):
        if rp.startswith('/proc') or rp.startswith('/sys'):
            return 'procfs'
        return 'outside'
    rel = os.path.relpath(rp, root)
    if rel == '.':
        return 'dir:.'
    parts = rel.split('/')
    isdir = os.path.isdir(rp) or (not os.path.splitext(rp)[1] and len(parts) <= 3 and parts[0] in ('chunks', 'manifests', 'segments', 'packs', 'tmp', 'tiers', 'journal'))
    top = parts[0]
    if top == 'journal':
        name = parts[-1]
        if len(parts) >= 3:
            return 'journal/' + parts[1] + ('/' if os.path.isdir(rp) else '')
        if name.startswith('visibility.log'):
            return 'journal.log'
        if name.startswith('visibility.ack'):
            return 'journal.ack'
        return 'journal:' + re.sub(r'[0-9a-f]{8,}', '*', name)
    if top == 'tiers' and len(parts) >= 3:
        top = 'tiers/' + parts[1] + '/' + parts[2]
    if isdir and os.path.isdir(rp):
        return 'dir:' + (top if len(parts) <= 1 else top + '/' + ('*/' * (len(parts) - 1)))
    if len(parts) == 1:
        return 'root:' + re.sub(r'[0-9a-f]{8,}', '*', top)
    return top


def fdpath(arg):
    m = FD.match(arg.strip())
    return m.group(2) if m else None


stats = collections.defaultdict(lambda: [0, 0])  # (syscall, class) -> [count, bytes]
per_file_writes = collections.Counter()
for fn in sorted(glob.glob(prefix + '.*')):
    with open(fn, errors='replace') as f:
        for line in f:
            if line.startswith('+++') or line.startswith('---'):
                continue
            if win is not None:
                try:
                    ts = float(line.split(' ', 1)[0])
                except ValueError:
                    continue
                if ts < win[0] or ts > win[1]:
                    continue
            m = LINE.match(line.rstrip('\n'))
            if not m:
                continue
            sc, args, ret = m.group(1), m.group(2), m.group(3)
            if ret == '?':
                continue
            r = int(ret)
            path = None
            if sc in ('openat',):
                strs = STR.findall(args)
                path = strs[0] if strs else None
                if path and not path.startswith('/'):
                    base = fdpath(args)
                    path = os.path.join(base or '', path)
                if r < 0:
                    sc = 'openat-fail'
            elif sc in ('renameat', 'renameat2', 'linkat', 'unlinkat', 'mkdirat', 'newfstatat', 'statx', 'symlinkat', 'faccessat2', 'readlinkat'):
                strs = STR.findall(args)
                base = fdpath(args)
                path = strs[-1] if sc in ('renameat', 'renameat2', 'linkat') and len(strs) >= 2 else (strs[0] if strs else None)
                if path and not path.startswith('/') and base:
                    path = os.path.join(base, path)
                if r < 0:
                    sc = sc + '-fail'
            else:
                path = fdpath(args.split(',')[0]) if args else None
            if path is None:
                path = '?'
            c = klass(os.path.normpath(path) if path not in ('?',) else path)
            s = stats[(sc, c)]
            s[0] += 1
            if sc in RW and r > 0:
                s[1] += r
                if sc not in READS and c not in ('net', 'kernel'):
                    per_file_writes[c] += r

rows = sorted(((k[0], k[1], v[0], v[1]) for k, v in stats.items()), key=lambda x: (x[1], x[0]))
if out:
    json.dump([{'syscall': a, 'class': b, 'count': n, 'bytes': by} for a, b, n, by in rows], open(out, 'w'), indent=0)
for a, b, n, by in rows:
    if b in ('kernel', 'procfs', 'dev'):
        continue
    print(f'{b:28s} {a:16s} {n:8d} {by:12d}')
