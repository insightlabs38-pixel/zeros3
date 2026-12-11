# LR455: isolate whether a foreground slot is worth its idle cost

[Hu et al. (NSDI '26)](https://www.usenix.org/system/files/nsdi26-hu-chaolei.pdf)
distinguish bandwidth contention during bursts from proxy/event-loop
waiting even when bandwidth is not saturated. They preserve service for
steady virtual-disk segments using a separate bucket, not a permanently
lower cluster cap. A fixed reserve in ZeroS3 is only a diagnostic: it can
protect narrow requests when the normal remote semaphore is full, but
it can forfeit up to its slot share when only scans are present.

[Jiang et al. (NSDI '25)](https://www.usenix.org/system/files/nsdi25-jiang.pdf)
show why reserving capacity and reserving I/O bandwidth are separate.
Translating that distinction, MA1244 changes neither slab memory budget
nor the service time of an admitted GET. It varies how many existing
origin slots the test-defined scan set can occupy, and measures both the
narrow-read tail and the scan-only completion cost. Mark a future adaptive
variant separately, and only if a fixed limit exhibits a repeatable benefit
that comes with a measurable idle penalty.

[Pang and Wang (SIGMOD '26)](https://cs.purdue.edu/homes/csjgwang/pubs/SIGMOD26_RaaS.pdf)
separate replay work from foreground reads in a cloud database. That is
not a directly portable recommendation for ZeroS3: moving verified read
work to other nodes adds deployment complexity. The local test should
identify a contested stage before contemplating separate worker groups.
