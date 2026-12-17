# MA4888: exact sizing count on the live compact path

LR1184 improved an isolated render with CDC-shaped lengths. Compare the
same compact sender and same known signed HTTP/2 response, disabling
only the sizing count substitution for two duplicate controls. The
emission (including strconv.AppendInt for wire bytes), chunk count,
overruns, metadata, source lookup, and buffering remain identical.

Different input and sizes, 192 and 704 MiB logical with ext4 store. All
arms must match the signed held response and hit the same compact path,
with a counter proving only the sizing subbranch differs. This is a
test-only option, not a composed or qualified producer. Promote only if
the actual signed workload shows a repeatable advantage.
