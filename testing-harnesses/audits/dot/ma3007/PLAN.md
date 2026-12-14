# MA3007 · Full export holdout beyond planning-only evidence

Compare the stock exporter, the bounded dedup + verified binary
planner, and A/A on the same reopened snapshots. Include a
duplicate archive family, modified objects mixing official
release slices with unique tails, and a mostly unique control.
Time both full and changes-only delta export through a hash
sink: this bounds native scratch and retains exact bytes, but
does not stand in for disk/network throughput. Check absolute
whole-export CPU, wall, allocation, and the unchanged report.
Both candidate changes must pass the earlier native correctness
gates. Do not change the bundle writer or import format.
