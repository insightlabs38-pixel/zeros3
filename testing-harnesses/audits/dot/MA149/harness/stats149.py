import pathlib, statistics as stat, sys

root = pathlib.Path(sys.argv[1])
variants = {}
for variant in ('base', 'tail', 'list'):
    rows = {}
    failures = []
    for line in (root / f'grid-{variant}.log').read_text().splitlines():
        fields = line.split('\t')
        if line.startswith('PAIR\t'):
            _, cohort, kind = fields
            assert kind == variant
        elif line.startswith('IDX149\t'):
            _, n, kind, rep, calls, ns, alloc, wire = fields
            key = int(cohort), int(n), kind, int(rep)
            assert key not in rows and int(calls) == 8192
            rows[key] = (int(ns) / int(calls), int(alloc), int(wire))
        elif line.startswith(('FAIL', '--- FAIL')):
            failures.append(line)
    assert not failures and len(rows) == 324, (variant, failures, len(rows))
    variants[variant] = rows
assert variants['base'].keys() == variants['tail'].keys() == variants['list'].keys()
print('stubs access base_ns/hit mru_ns/hit linked_ns/hit paired_linked/base max_alloc_bytes/8192')
for n in (16, 512, 8192):
    for kind in ('mru', 'zipf', 'uniform'):
        keys = [k for k in variants['base'] if k[1:3] == (n, kind)]
        assert len(keys) == 36
        each = [[a[k][0] for k in keys] for a in variants.values()]
        for k in keys:
            assert len({a[k][2] for a in variants.values()}) == 1
        res = [stat.median(v) for v in each]
        ratio = stat.median(c / a for a, c in zip(each[0], each[2]))
        alloc = max(a[k][1] for a in variants.values() for k in keys)
        print(n, kind, *(f'{v:.2f}' for v in res), f'{ratio:.3f}', alloc)

memory = {}
for line in (root / 'memory.log').read_text().splitlines():
    if line.startswith('MEM149\t'):
        _, n, rep, new, size = line.split('\t')
        memory[int(n), int(rep), new] = int(size)
assert len(memory) == 48
print('keys stock_metadata_bytes linked_metadata_bytes paired_extra_bytes_per_key')
for n in (512, 8192, 32768):
    old, new = ([memory[n, j, k] for j in range(8)] for k in ('false', 'true'))
    print(n, stat.median(old), stat.median(new), f'{stat.median(b-a for a,b in zip(old,new))/n:.2f}')
