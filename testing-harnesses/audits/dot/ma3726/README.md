# MA3726: qualified one-pass planning only with app cache off

This optional clean patch on the pinned DF104/105 owner keeps the
projected verified rows and uses the segmented one-pass result only
when the captured namespace page cache is disabled. Existing nonzero
cache, cutoff and no-table paths keep their prior sizing behavior.
No disk or journal format change.

Ten ordinary and nine race groups passed including actual checkpoint
and overlay scopes, no journal mutation, replay and apply checks,
and both Linux builds. In the deliberate zero-cache case the clean
planner selected 3,902 versions in exactly 24 checked pages in both
lanes. Exact replay/cross-arch and forward/inverse verify against one
producer stamp. MA3716 separately prices dense planning allocation;
neither receipt classifies these as physical cold-device reads.
