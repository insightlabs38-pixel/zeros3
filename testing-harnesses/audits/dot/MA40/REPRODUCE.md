# MA40 reproduction

Use Go 1.27.0, Zstd 1.5.7, bash, GNU tar and patch, Python 3 and a Linux scratch volume. First obtain the verified LR28 fixture directory described in the preceding unit. Then run:

    bash MA40/code/run.sh /path/to/zeros3 /empty/scratch/ma40 /path/to/verified/lr28/fixtures

The stock lane is closed DF38 plus the verified LR28 core. Given the same Go distribution, the held-out net/http archives reproduce the published source, compressed and plaintext evidence. Tests use no production store or endpoint. Candidate diffs are research artifacts, not edits to this branch's tracked engine.

For composition qualification, start from a detached DF38 checkout with its ordinary test fixtures. Run MA40/code/qualify_source.sh against it, set LR28_FIXTURES to the new scoped fixture directory produced by run.sh, then run code/qualify.sh from the patched checkout with a scratch standalone output path. The single diff full-composition-from-df38.patch includes LR28 core and all MA40 retained sources; the incremental full-composition.patch starts on the pinned LR28 core instead. Do not apply both.

Native signed test uses the existing economic admission control to exercise archive form, not a change to integrity checks or default optimizer policy. CPU timer was Bash's process timing. CSVs retain all original sample values; MB in the reports uses 10^6 bytes.
