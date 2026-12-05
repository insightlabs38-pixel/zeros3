# MA40 reproduction

Use Go 1.27.0, Zstd 1.5.7, bash, GNU tar/patch/time, Python 3 and a Linux scratch volume. First obtain the verified LR28 fixture directory described in the preceding unit. Then run:

    bash MA40/code/run.sh /path/to/zeros3 /empty/scratch/ma40 /path/to/verified/lr28/fixtures

The stock lane is closed DF38 plus the verified LR28 core. Given the same Go distribution, the held-out net/http archives reproduce the published source, compressed and plaintext evidence. Tests use no production store or endpoint. Candidate diffs are research artifacts, not edits to this branch's tracked engine.
