#!/usr/bin/env python3
import re
import sys

print("shape mutation seed cap order roots packs pure_free pinned dead one_fd eight_fd rewrite reclaim".replace(" ", "\t"))
for filename in sys.argv[1:]:
    count = 0
    with open(filename) as log:
        for line in log:
            if " LR205 shape " not in line:
                continue
            values = re.findall(r"\d+", line.split(" LR205 ", 1)[1])
            assert len(values) == 14
            print("\t".join(values))
            count += 1
    assert count == 576, count
