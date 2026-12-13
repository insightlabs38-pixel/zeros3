# MA2646: size the next real describe request from its fitting prefix

An actual over-limit describe can report the number of
complete descriptors that fit before reaching its cap. Use
the advisory when its response is an actual describe 413
and the prefix is a positive strict reduction. Preserve
old half-width fallback for missing, invalid or defeated
hints. If both descriptions give limits, use the smaller
supported width. Do not infer a completed mutation or use
the response to change any write retry policy.

Exercise 420 real replacement keys with identical legacy
full-descriptor behavior except for stripping or preserving
the exact same server hint. Require the same bytes and
history, unchanged transport fallback, and actual 413
counts at the real receiver limit. The experiment does
not enable automatic upward width probing.

Four focused and four race groups passed. The real server
reported 183 fitting descriptors. The half-width control
used six signed describes and five native commits; the
prefix-aware path used four and three. Both had one 413,
zero point requests, and exactly the same 420 bodies and
one prior version per key. The actual receiver cap remains
in force if a once-correct hint becomes stale.

Apply after MA2644's standalone projection build, which
keeps the existing fallback semantics. No upward resizing
or on-disk changes are included.
