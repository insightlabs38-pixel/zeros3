# MA3744: reuse FIFO backing, with an independent shrink trigger

The initial trial failed the wide-to-small capacity gate and is
retained. After the MA3760 correction, real quiet-churn allocation
was about 69–74 KB over 65,536 updates, versus 8.45–8.48 MB with
copied compaction and 20.20 MB stock. In-place passed all five
pairs against both stocks and separately all five against copied
compaction for each quiet shape.

The full bound also passed: a visible 76,361-slot backing shrank to
940 versus 321 for copied compaction (16-root end controls in
normal/race). Exact root identity, FIFO charge, and surviving objects
held. This is a trade between backing slack and churn allocation,
not a proof about hidden prefixes or end-to-end signed throughput.
MA3776 qualifies it as an alternative clean root FIFO artifact.
