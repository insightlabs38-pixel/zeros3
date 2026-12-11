from collections import Counter, defaultdict
from statistics import median
from sys import argv
import tarfile

for path in argv[1:]:
    dirs = defaultdict(Counter)
    with tarfile.open(path, "r:gz") as archive:
        for entry in archive:
            if entry.isfile():
                parts = entry.name.split("/")[1:]
                for i in range(len(parts)-1):
                    dirs["/".join(parts[:i])][parts[i]] += 1
    eligible = [len(("/".join(filter(None, (p, name)))+"/").encode())
                for p, entries in dirs.items() for name, n in entries.items()
                if n >= 9]
    print(path, "groups", sum(map(len, dirs.values())), "seek-eligible", len(eligible),
          "median bytes", median(eligible), "max bytes", max(eligible))
