# MA3383: independently bound DF104 shared-journal comparison reads

The shared reader needs exact bytes for authenticated units, not
arbitrary trailing journal space. Price the stock size, truncate
each read at the end of the last fully covered unit, then independently
price declining to read through large gaps. Count reads, bytes and
scratch capacity at the real read seam on dense and sparse ext4
fixtures. Preserve every comparison and contradiction. Re-run the
official native real-segment/shared-publish test for all three arms.
No claim about whole-store reopen time.
