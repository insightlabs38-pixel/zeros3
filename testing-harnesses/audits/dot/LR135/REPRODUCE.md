# Reproduce LR135
1. Restore the selected MA207 source from ../RECENT_DF45.md. In a
   disposable tree with the same root go.mod, apply code/variable-window.patch.
   Copy all three code/*.go.txt files to native *_test.go paths. Include
   root store_test.go for fixture helpers. Build once with go test -c.
2. Use a real ext4 work directory, validate using df -T. Build genuine J2
   stores with ZEROS3_JOURNAL_FORMAT=j2 MA207_BUILD=1 MA207_STORE=<dir>
   MA207_N=<1024,4096,16384> <binary> -test.run '^TestMA207NativeOpen$' -test.v.
   Remove only MA207_BUILD for repeated opens; set LR135_W and MA207_VARIANT
   to each of 16,64,256,1024, rotate four times (10 opens each).
3. TestLR135Window: set LR135_ROOT=<ext4 dir>, optionally LR135_FILE=<native
   store>/journal/visibility.log. Without LR135_FILE builds the deterministic
   mixed-group log. Run LR135_COLD=0 with workers 1 and 4, then 1/1. Workers
   share one read-only file, no filesystem cache dropping privileges needed.
   Test rotates by sample and checks every visited sequence against its cursor.
4. TestLR135CheckpointOpen: LR135_BUILD=1 LR135_STORE=<dir> LR135_TAIL=16
   or 512 writes an exact 2048-object V4 base. Then unset LR135_BUILD, rotate
   LR135_W through all four sizes three times (8 opens each). It checks
   checkpoint adoption, final cursor, and exact reads across both lanes.
5. Heap is runtime.TotalAlloc delta, not RSS. The panel's ReaderAt bytes
   measure returned application I/O, not physical storage. The advised-cold
   run requests Linux page-cache eviction with FADV_DONTNEED only. Do not
   infer host or device cache state. See raw/ for exact repetitions.
