# F46 state

Status: active
Owner token: 6afdebd1dc9afd7f11d479cbbd0b13e2
Lease: expires 2026-12-22T10:49:59Z (renewed every <=45 min)
Branch: audit/f46-typed-roots-sparse-volume, directory testing-harnesses/audits/F46 only. Branch base 71678f1da (audit base used by F31-F45).
Engine pin: research/next acf2bf82de896654b4f975ba9620f85de9106e7e (DF125_COMPLETE, engine blob ced17be5). PARTIALLY qualified:
validate.sh fast failed 1 (TestDF125PlanSegments, fixed, fast not rerun); authority on 32305cb8 failed 1 (TestDF107ZipSeekFeature,
test-only correction, not rerun); native lane 114 pass. Chosen because it is the planning anchor and the latest closed published
research/next; the previous closed tree f6020da0 (DF123/124) also has a failed authority gate (TestDF80Readahead), so no cleaner pin exists.
Focused baseline sanity checks on the pin are recorded in raw/.
Predecessor: F45_COMPLETE close a6071fc0f (results c75e29b43, freeze 58638a9dc), lease released 2026-12-16T11:58Z, renewer stopped,
only testing-harnesses/audits/F45/ changed over 71678f1da, author/committer insightlabs38-pixel, no trailers; verified 2026-12-22T07:09:37Z.
Checkpoint: native volume prototype (patches/wip-01) + lab; FROZEN.md written before held-out. Next: dev geometry selection, then held-out.

## Remaining obligations
- Cost/semantic map and root contract; baselines (namespace snapshot+bundle, raw sparse file, qcow2 via qemu-img if present, reference).
- Native volume prototype (map families, overlay log, lifecycle, crash/reopen), measured on dev and frozen held-out workloads.
- Read-only pinned file view on real trees; cross-modal sharing; backup/restore to empty scratch.
- Patches + focused tests, README/IDEAS/raw, close with F46_COMPLETE.
