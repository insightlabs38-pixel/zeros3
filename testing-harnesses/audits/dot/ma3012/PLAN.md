# MA3012 · Scope shared-manifest omission to sparse delta exports

MA3011 saved 1.75 MB in unchanged and sparse 8,192-object
snapshots, but dense timing regressed despite no corresponding
work increase. Keep the old dense path. Test only when the
existing edit count is at most one eighth of target refs
(including unchanged). Import still retains shared rows and
revalidates them. Rerun the exact native matrix and add a
threshold-boundary check; do not claim a general CPU benefit.
