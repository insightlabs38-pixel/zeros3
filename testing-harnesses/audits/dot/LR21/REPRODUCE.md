# Reproduce LR21

Use Linux amd64, Go 1.27.0, Git, Python 3 and a clean DF37 test package from `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356`. Keep unchanged zeros3.go next to this audit’s code/ in disposable scratch. Use authenticated replay only within the local disposable test store.

    python3 code/prepare.py /path/to/ZeroS3-git d168103a dev 35 160
    python3 code/prepare.py /path/to/Redis-git ff28c55fcc15a84016b2e5571713406d09b8fc01 holdout 0 130
    bash code/run.sh /path/to/DF37-root compile stock full overlap balanced
    bash code/run.sh /path/to/DF37-root sample dev git 1 dev-git stock overlap full balanced
    bash code/run.sh /path/to/DF37-root sample dev rotate 1 dev-rotate balanced full overlap stock
    bash code/run.sh /path/to/DF37-root sample dev steady 0 dev-steady stock overlap full balanced
    bash code/run.sh /path/to/DF37-root sample holdout git 1 holdout-git stock overlap
    bash code/run.sh /path/to/DF37-root sample holdout direct 0 holdout-direct overlap stock
    bash code/timing.sh /path/to/DF37-root holdout overlap
    bash code/qualify.sh /path/to/DF37-root overlap
    python3 code/summarize.py holdout-git > raw/holdout-git.tsv

Both source Git commits and each distinct sampled tree identity are preserved. The path-key hash and real blob/mode records are held constant across paired arms. The fixture payloads need no source bytes beyond the pinned Git tree entries. Reconstruct each native representation directly; verify the retained byte-exact object, run actual prune and GC at 8, 3, and 1 retained objects, reopen, and verify cold. The signed loopback forces the tested representation route and confirms deleted objects are not served. Direct SHA-256 is the hash/path control. Stage instrumented and uninstrumented variants separately: the tested rollover counter is only in the overlay, and the exact engine patch is also independently applied and built standalone.

Allocation counts st_blocks only for the disposable store’s actual files. A logical closure contains actual serialized sections, recipes, and all reachable targets, but a virtual component can use several physical records; never label its logical length as the OS disk size. The signed fixtures are local and contain no real credentials.

The post-holdout experimental resection and fresh identity receipts are separate from frozen results: `bash code/resection.sh /path/to/DF37-root` after stock and overlap overlays and both fixture sets exist. It must never be run against a production or user store. Its in-process fixture creates an exclusive disposable store for each case, and only exact proven replacements reach its normal atomic publication routine.
