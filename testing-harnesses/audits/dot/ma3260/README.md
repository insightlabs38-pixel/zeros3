# MA3260: Both hedge slots can duplicate the very same page

On the exact unedited DF97/98 owner, hold a verified local-loopback
prefetch, then start 16 demand reads of the same 4 KiB interval in
one pending page. Both available hedge slots fetched the **same
16 KiB range**, and both hedges won before releasing the owner.
The origin observed three requests: the held prefetch plus two
identical hedges. Total hedge bytes were 32,768.

All 16 reads matched the source exactly; the original fill
published normally and held/pending state drained. Normal and
race produced the same counts. This is a loopback duplication
witness, not cloud-provider timing, a correctness failure,
or a global byte-budget violation.

[MA3263](../ma3263/PLAN.md) now tests whether one in-flight result
can be shared for the identical cohort without publishing its
bytes to the cache. Preserve independent-page behavior, failed
hedge fallback, owner-wins, and close/drain checks.
