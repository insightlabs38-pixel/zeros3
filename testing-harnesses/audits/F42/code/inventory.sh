#!/bin/sh
# F42 inventory of deterministic/random data producers at the engine pin.
# usage: inventory.sh <zeros3 worktree>
set -eu
cd "$1"
echo "pin: $(git rev-parse HEAD)"
echo "== DF25 generator"; grep -n "Random(25)\|randbytes" testing-harnesses/deep-frontier/DF25/make_inputs.py
echo "DF25 last change: $(git log -1 --format='%h %ad' --date=short -- testing-harnesses/deep-frontier/DF25/make_inputs.py)"
echo "== python files using random.Random( : $(git grep -l 'random.Random(' -- '*.py' | wc -l)"
echo "== python files using randbytes: $(git grep -l 'randbytes' -- '*.py' | wc -l)"
echo "== python seeds (distinct literal ints)"; git grep -ho 'random.Random([0-9]*)' -- '*.py' | sort | uniq -c | sort -rn | head -30
echo "== python os.urandom/secrets: $(git grep -l 'os.urandom\|import secrets' -- '*.py' | wc -l)"
echo "== numpy RNG users"; git grep -l 'default_rng\|np.random' -- '*.py' | head -20
echo "== go math/rand: $(git grep -l '"math/rand"' -- '*.go' | wc -l)  math/rand/v2: $(git grep -l '"math/rand/v2"' -- '*.go' | wc -l)  crypto/rand: $(git grep -l '"crypto/rand"' -- '*.go' | wc -l)"
echo "== /dev/urandom in scripts"; git grep -l '/dev/urandom' | head -30
echo "== DF110 c-rand provenance (generator recorded?)"; git grep -n 'c-rand' -- testing-harnesses/deep-frontier/DF110 | head -20
