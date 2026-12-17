# MA4986: small quiet pack merge planner, exact comparator and window

The exact pinned planner sorts by stat-observed seal time and ID, then picks
the first lowest-total window of eight. Compare wide usage copies + map
lookups against compact ordinal/time sorting; independently compare an
incremental window. Keep pathname probes, error-as-zero-time, stable tie
order, filtering and gain/optional values. A pack index is unique in the
production usage inventory. No cached mtime across epochs. Use ext4 actual
mtimes, missing paths, already selected entries and equal time/size ties;
separate a no-stat bound from end-to-end filesystem planning. The scope is
isolated; an apparent allocation or CPU win is not yet a maintenance win.
