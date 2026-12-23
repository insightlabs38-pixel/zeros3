"""prep.py SRC OUT SPEC: the first 2 MiB (whole lines) of every source, and the client's spec."""
import gzip, io, json, os, sys, zipfile
src, out, spec, cap = sys.argv[1], sys.argv[2], [], 2 << 20
def head(f):
    b = b''
    try:
        while len(b) <= cap:
            x = f.read(1 << 16)
            if not x: break
            b += x
    except EOFError: pass # a source fetched in part
    return b
for n in sorted(os.listdir(src)):
    p = os.path.join(src, n)
    d = head(zipfile.ZipFile(p).open(zipfile.ZipFile(p).namelist()[0]) if n.endswith('.zip') else gzip.open(p))
    if len(d) > cap: d = d[:d.rindex(b'\n', 0, cap) + 1]
    name = n.split('.')[0]; q = os.path.join(out, name + '.txt')
    open(q, 'wb').write(d); spec.append({'Name': name, 'File': q}); print(name, len(d), d.count(b'\n'), 'lines')
json.dump(spec, open(sys.argv[3], 'w'))
