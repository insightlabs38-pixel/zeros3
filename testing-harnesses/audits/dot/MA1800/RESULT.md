# MA1800: full online maintenance is already selective in the 7 MiB lane

Follow the LR598 direct-carry result into the real native online maintenance owner. With raw local replacement, 23 MiB source cap, 7 MiB stage cap, and 99% maximum live use, compare stock maintenance against a test-only stage-aware skip at selection. Two repeats per synthetic or overlapping recent-Go-source cohort, signed 4 KiB survivor verification (392 total).

- Independent: both retire 2 packs and publish 3,940,698 B, leaving 34,832,384 B allocated, about 14.99 MB regained.
- Source-derived: both retire 3 packs and publish 4,411,006 B, leaving 26,652,672 B allocated, about 9.90 MB regained.
- No deferral in either version. Unlike the earlier direct-carry trial, the normal maintenance 99% eligibility gate excluded almost entirely live packs before choosing sources. No improvement in this control, so the earlier result does not generalize to this full online setting.

No product or default change. MA1801 brackets lower staging caps / the 100% eligibility edge and retains a compression control. Use LR596's exact source tar and disposable pinned source with this generator; gofmt; add root test, set both **LR596_CORPUS** and ext4 **GOTMPDIR**, then `go test -short -v -count=1 -run '^TestMA1800StageProgressOnline$'`.
