# MA1950: Qualify direct region posting construction

Scatter hashes and owners to their final arrays, restore the
directory from the advanced cursors, and stably sort short
buckets. Large buckets sort their paired arrays in place.
Identical directory geometry, equal-hash owner order, retained
payload and ranked candidates. No serialized format change.

[MA1947](../MA1947/) measured 51–57% less allocation and 11–27%
less construction CPU across two native source families and
dense-prefix controls. This standalone patch passed 8 focused
and 7 race tests, including a full reference comparison and
the multi-base plan/apply/reclaim/reopen path. Both Linux builds
passed (arm64 cross-compiled). The older private row type
remains available for the existing DF28 reference test.
