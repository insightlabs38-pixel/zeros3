# Real short-object authority pins under online GC

The general MA2755 authority workloads did not have the pathological
fully-live short-record shape. Use a frozen native bucket with
1,536 actual 64-byte objects and their one-piece authority pins.
Prepare under stock, use the same state on both copies, and run
three online GC passes for all-live and actual deletion/prune
controls. Compare exact whole-object bodies, selected signed
ranges, deep verify after reopen, physical group bytes and
record-copy reports. Hold a 16 KiB group target here (the native
default 1 MiB record-file control remains MA2750/MA2754).
Isolate only MA2754 versus exact owner, not the other two changes.
