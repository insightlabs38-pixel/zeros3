# DF211: workspaces, a whole application forked, carried as its changes, and brought back

Integrator of DF208-DF211 (integration and gates: last sections). Baseline research/next 55807f47 (DF204-DF207, engine 367e0d4c). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. Used: DF150, 158, 163, 179, 181, 191, 204-207 and the current source; Btrfs' page on send and receive; of Oxbow (OSDI 26) only the abstract. perf-book was not consulted.

## What was missing (cost map on the pin)
- A tree or volume can be forked alone. **An application of trees, volumes and objects could not**, and nothing recorded that several forks belong together.
- **A fork's changes could not leave the store as a file.** Bundles need a base of the same identity; an archive's base is another archive file, which both sides must have kept. Between running servers `transfer` sends what is missing.
- **Nothing brought divergent work back**: a transaction takes a fork as the next generation if the head did not move; if it did, a person had to compare.
- Compared, not taken: paths for keys (G2: `a`, `a/` and `a//b` collide); a new kind of root (every scan, archive and repair would have to learn it).

## What was built (zeros3.go 16zj3; OPERATIONS "Workspaces")
1. **`workspace create`** forks a capture by one transaction: new trees and volumes, and a bucket of its own for objects. It is a series of captures whose record has the lineage. No store feature, format of roots or journal record is new.
2. **`export`** writes what a capture has and its base has not. The container is an archive's (feature `changes`), so its index, `protect` and `repair` work. Blocks are coded after what the base has in the same places. The base is named by commitment.
3. **`import`** opens the file as a sparse store and lets it be the source of an ordinary `capture send`. The receiver proves each root from its own content; the file is not believed. Refused before anything is sent: a missing base, another history, a copy that was changed there.
4. **`apply`, `update`**: three-way by member, against the newest state that both sides have had. One-sided changes are taken, objects by key; the rest are conflicts, listed, with nothing changed. One transaction, which `capture revert` undoes.
5. `diff`, `save`, `inspect`, `delete`; all online and on stopped stores, by the same requests.

## Held out (code/HOLDOUT.md, committed before the fetch; raw/held.jsonl; medians of 3)
streamlit 1.38 to 1.39 as a tree, celery on a 256 MiB ext4 image made anew, wagtail 6.1.1 to 6.2.1 as objects; 30.5 MB of changed chunks of 55. 18 176 comparisons of files a round, from four stores and after the way back: all equal.

| | changes, lzma | archive on a base's file | full archive, lzma | changes / full, gzip |
|---|---|---|---|---|
| file, MB | **3.61** | 6.07 | 12.86 | 8.40 / 16.34 |
| written in s (CPU) | **4.0** (11.5) | 4.9 (14.7) | 7.7 (27.0) | 0.51 / 0.41 |
| peak memory, MB | 389 | 185 | 224 | 107 / 103 |
| imported, ready for use, s | 0.74 | - | 0.54 | 0.58 / 0.42 |
| the store grows by, MB | 14.0 | - | 20.0 | 13.4 / 20.0 |
| all read back as files, s | 0.284 (at home 0.264) | - | 0.286 | |

Files straight out of the full archive, without a store: 0.83 s (gzip 0.51). The way back with one new file: 12 KB. `apply`: 0.107 s.

**Expectations.** Met: 1, 2 (0.594 of the archive on a base; the bound was 0.6), 5, the size of the way back. **Missed:** 3, gzip files took 1.24 times the full archive's time and imports 1.37 times; 4, growth is 0.703 (0.7);
6, applying took 0.107 s (0.1) and added 1.24 MB (1), two lists of 4000 objects.
**After the fact** (raw/after.jsonl, one round): content now goes ahead of the roots, from all members at once, and a file is not decoded a second time: import 0.51 s against 0.56, gzip export 0.30 against 0.36. Growth and `apply` did not change.

- Coding against the base was added on the development set: 8.9 to 2.6 MB in 0.4 of the CPU. An online export uses one core: 9 to 10 s.
- `-wire-link-mbit 0` stores what arrives as it is: 0.57 instead of 0.74 s, and 32 instead of 14 MB until a repack.

## Proof
- A model that knows only names and contents: 12 histories of 3 rounds, both directions; names such as `a`, `a/`, `a//b`, `..`, a line break.
- Copies of the store at up to 80 steps of fork, apply, import and delete, reopened: nothing or all; the same file or command completes the rest. 60 damaged files: none publishes a wrong or partial state.
- 40 planted defects are caught (raw/defects.txt), 6 only after the tests or the engine changed. One was a real gap: an older state of a workspace that is already in was reported as conflicts.
- Both storage modes, race detector, 102 tests of neighbours (raw/tests.txt); every command, online and offline (code/cli.sh, raw/cli.txt).

## Limits
- A volume that both sides changed is a conflict as a whole. Deciding a conflict of a member decides all of that member's.
- One workspace is one line: two copies that both went on do not merge; fork twice. Applications that crossed both ways are refused.
- The importing store needs the base. Blocks coded against it cannot be checked without it. Files with dictionaries need this build.
- Buckets with S3 versions, members in use, more than 31 trees and volumes, and an owner's address are refused. A client that writes all the time makes `apply` give up after three tries.
- One host, one virtual disk, copies at hooks, no power loss. Nothing here concerns kernels or devices.
