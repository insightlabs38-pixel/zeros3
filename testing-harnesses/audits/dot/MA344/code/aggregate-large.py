import collections, statistics, sys
for path in sys.argv[1:]:
    with open(path) as stream:
        groups = collections.defaultdict(list)
        vectors = set()
        run = []
        for line in stream:
            fields = line.split()
            if line.startswith("round="):
                if run:
                    vectors.add(tuple(run))
                run = []
                arm = fields[1].split("=")[1]
            elif line.startswith("MA344 "):
                assert int(fields[1]) == 32768
                assert int(fields[2]) == len(run)
                run.append(int(fields[3]))
                groups[arm].append(tuple(map(int, fields[4:])))
        vectors.add(tuple(run))
        assert len(vectors) == 1 and len(run) == 8, vectors
        print(path.split("/")[-1], "vector", run)
        for arm, rows in sorted(groups.items()):
            print(arm, len(rows), *(statistics.median(col) for col in zip(*rows)))
