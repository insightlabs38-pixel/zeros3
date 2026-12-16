# MA4454: explicit repack resolves retained localized pack bytes
Actual MA4450 late-span fixtures, on ext4 with signed round trips and deep
verification after each repack. After prune + GC, localized rank-clustered
held 2,613,248 allocated bytes. The 50%-live pass rewrote one pack and
wrote 154,733 B of replacement data, leaving 1,400,832 allocated. Localized
fixed-prefix did not improve at 50%; the all-partly-live control reached
1,380,352 allocated but wrote ~1.35 MB of new packs to do it. These are
two explicit sequential test thresholds, not changes to production.
MA4456 tries a tighter standalone threshold without rerunning either
control intervention.
