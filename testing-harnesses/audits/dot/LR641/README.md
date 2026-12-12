# LR641: bounded verified hot copy after restoring a historical version

Replayed the three LR638/LR639 historical promotion fixtures.
Instead of rewriting the entire mixed cold pack, this prototype
copies only the promoted body's unique chunks into a staged hot
pack, with a 1 MiB budget. Uses the engine's ordinary verified CAS
reads and pack publisher. The prior cold copy is left in place.

All three disposable ext4 fixtures gave the same result for the
685,073-byte promoted part:

- 688,128 backend response bytes to build the hot copy.
- Zero remote upload bytes.
- 692,224 more local allocated file bytes.
- Exact signed reads after reopen, with zero remote GETs.
- Deep reachability verification passed.

For contrast, LR639's immediate full curl rebalance downloaded
25.23 MB and uploaded 12.60 MB. The hot-copy experiment trades
extra local bytes and temporary duplication for much less transfer.
This is not a new default or CLI option, and is not a claim that
subsequent maintenance or pruning will keep the duplication.
A follow-up should run normal placement and a backup/restore after
the copy before proposing integration.

Reproduce like LR638 with the LR641_EXT4 path and
TestLR641BoundedVerifiedHotCopyAfterPromotion. All operations occur
in disposable stores against a signed loopback endpoint.
