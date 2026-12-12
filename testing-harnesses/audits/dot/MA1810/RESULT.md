# MA1810: a tight cap can retire dead packs, and a relaxed cap resumes

Uses the already-qualified MA1802 patch, actual native packed storage, and the same Store instance across both passes. An explicit 1 KiB stage cap retired one wholly dead pack, did not stage any replacement bytes, and deferred two partial rewrites. The store was not marked as idle. Raising the stage cap to 256 KiB on the same store retired those two sources and wrote 82,680 B of replacements. All retained objects matched after reopen. No additional engine changes.

Add the test to the pinned root after applying MA1802 and run `go test -short -v -count=1 -run '^TestMA1810StageTightThenRelaxed$'`.
