# DF208 held-out plan, written before the data is fetched

Three real states of one program, of which two go on from the first: a release, the next feature release (ours), and the last patch release of the first one's branch (theirs).
- `kubernetes`: Go module k8s.io/kubernetes v1.29.0; v1.30.0; v1.29.8 (proxy.golang.org).
- `matplotlib`: source distribution 3.8.0; 3.9.0; 3.8.4 (PyPI).
Development used synthetic trees only. The states are directories, so the two sides reach the store by `tree sync`.

Arms, 3 rounds, interleaved, each on a store of its own, medians. Every arm ends with a tree that has ours, plus what theirs changed, ours where both changed one file differently:
- **native**: import base; fork; sync ours into the tree and theirs into the fork; `merge -plan`; `merge -prefer ours`.
- **pin**: import base; fork; both syncs; then what a user of the pin can do: export base, ours and theirs, merge the directories by path (threeway.py, in one process), sync the result.
- **git**: repository with the three states as commits on two branches (not timed), `git merge -s ort -X ours --no-renames`, on a worktree on disk. Git merges lines, so its result is another one; only time and bytes are compared.
- **copy**: `cp -a` of the base directory, for what a branch costs without the store.

Oracle: threeway.py, on the three source directories, by bytes, mode and link target of every path. It says what the result is and which paths conflict.

Expected
1. The native result and the list of conflicts equal the oracle's, for both data sets, all rounds, also after closing, collecting the deleted fork and a repack.
2. The native merge command takes at most a quarter of the pin's way (exports, merge, sync), both commands with their starts.
3. The merge writes at most 2% of the bytes that the pin's way writes, as /proc/PID/io counts them.
4. A fork takes under 20 ms with the command and under 64 KiB written; `cp -a` takes more than ten times as long.
5. Working copies: a directory that holds at least 100 files is renamed in the fork's working copy (`export -track`, `sync -track`), and one file in it is written. Theirs merges into
   it with exactly the conflicts it had before. Without -track there are more, one for each file of the directory that theirs changed.
