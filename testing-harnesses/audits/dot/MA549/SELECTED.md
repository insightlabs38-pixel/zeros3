# MA549: selected combined compact layouts and field-view replay

**Selected on audit only.** Exact MA541 + [MA537](../MA537/ma537-compact-segment-layout.patch) + [MA545](../MA545/ma545-layout-field-view.patch), in that order. [Cleanly re-applied](before-id.sha256) pre-generation ec11021d6a578ccf6a26fbc89391054cff23219576835aa5c4ec8316937a57d7. Producer guard regeneration was the only change after both patches. [Final source](source.sha256) fd7fc1a838dbf47ff66d63d22d5d0f5e0313b93b69e2e35cb884708bd8a0d63a. No pack or recipe format change.

| Native small windows, genuine data | 1KiB allocated B/read | 4KiB allocated B/read |
|---|---:|---:|
| wide Gisette 1,024 columns, uncompressed | 1,950,624 → 1,449,995 (−25.7%) | 1,959,035 → 1,467,507 (−25.1%) |
| wide HAR 561 columns, uncompressed | 632,098 → 501,024 (−20.7%) | 658,555 → 527,481 (−19.9%) |
| narrow HAR 16 columns, uncompressed | 80,607 → 76,255 (−5.4%) | 106,016 → 101,664 (−4.1%) |

Verified 93,312 exact physical ranges over original and two pinned panels. The initial unpinned wide 64KiB concern did not persist: 1,024-column uncompressed was 0.77–1.03× each corresponding stock-alias ratio across the four pinned mirrors; 64KiB dense 256-column dictionary 0.92–1.03×. The original HAR128 Zstd 4 KiB spike did not persist (0.81–1.06× pinned vs mirror alias). Some other read and producer lanes still had individual outliers in both directions. No blanket throughput improvement or CPU equivalence claim. Representative producer inputs, exact recipes and physical wire remained unchanged, including 17 prior raw witnesses.

All 490 signed loopback checks passed, including 480 native 1/4/64KiB windows with zero fallback and expected close counts; namespace reopen, Unicode/point and checkpoint controls passed on this exact stack. Race (30.654s), vet and standalone build passed. [Test matrix](QUALIFICATION.tsv) and exact [receipt bundle](full-receipts.log.gz.b64) (base64 then gzip). No whole-root suite, WAN, or other machine claim. [Rebuild current chain](../RECENT_DF50.md). MA552/MA554 are independent unselected follow-ups.
