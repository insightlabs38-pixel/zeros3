# Held-out plan, fixed before anything named here was fetched

Development used zeros3.go, a build of it, random bytes and sympy 1.12/1.13. Nothing below was looked at before.

Contents (each a pair, base and next):
1. **Object**: uncompressed tar of the wheel files of `networkx` 3.2.1 and 3.4.1 (PyPI), names sorted, dates and owners zero.
2. **Object, binary**: the largest `.so` of the wheels `scikit-learn` 1.5.0 and 1.5.1 (cp312, manylinux x86_64).
3. **Volume, sparse**: a 512 MiB raw ext4 image with the files of `Django` 5.0.6; the next generation has those of 5.0.9 written over them (mke2fs -d,
   debugfs or a loop-free tool; if the image cannot be edited in place, a second image of the same UUID and hash seed).
4. **Tree file**: an SQLite database of the rows (name, size, SHA-256, text) of `Django` 5.0.6's files; next: updated to 5.0.9 by SQL.

Task: server A has both; server B has the base only, as another kind of root than on A (object 1, 2 -> file of a tree; volume 3 -> object; file 4 -> volume). B
gets the next content. Both on loopback. 3 repetitions, order of the arms changed each time, medians.

Arms:
- `whole`: GET from A, PUT/write to B (the present way between unlike roots).
- `xdelta3`: GET both from A, `xdelta3 -e -B 1G`, and at B: GET the base, `xdelta3 -d`, PUT. Default level. (What a user would do with existing tools.)
- `patch`: `zeros3 patch create`, `zeros3 patch apply`.
- For 1 also the incremental archive, which keeps the kind and needs the same snapshot at B: size only.

Measured: bytes that have to travel, bytes over both servers' sockets, seconds to make and to apply, bytes added to B's store after the apply, temporary bytes of the
client, and that the result is equal (SHA-256 by a reader outside, and xdelta3 -d of our patch gives the same).

Expectations, to be reported whether met or not:
- E1 every result exact, and every patch of ours read by xdelta3 3.1.0 and, in the plain form, by open-vcdiff.
- E2 our patches are at most 1.15 times as large as xdelta3's default for each pair.
- E3 making plus applying takes at most half of `xdelta3`'s time for each pair, and for 3 at most a quarter.
- E4 the server reads at most 40% of 3's allocated bytes to find the difference (hashing apart).
- E5 the store of B grows by no more than 1.3 times what it grows by with `whole`.

## Second set, fixed after the first round of the first and before its fetch

The first round (raw/heldout-first.jsonl) missed E2 for 3 and 4: holes that both sides have were RUNs between COPYs, and content that moved was looked for only
near its place. Both were changed, so the first set is development data from then on. The final engine is judged on this one, same task, arms and expectations:
1. `Scrapy` 2.11.0 and 2.12.0. 2. The largest `.so` of `lxml` 5.2.0 and 5.3.0 (cp312, manylinux x86_64). 3. and 4. `Sphinx` 7.2.6 and 7.4.7.
