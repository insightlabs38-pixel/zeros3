# MA3630: actual persisted prune plan projection transfers
A real ext4 checkpoint/overlay view (main prefix 163 disk
keys and 11 overlay keys) projects selected binary facts
without first hydrating the entire history. All result
scopes/keys/versions and examined counts exactly match
ordinary and race. Single-key fallback stays unchanged.

Median cumulative allocation per ten whole plan calls:
- Mostly protected, 11 selected: 4.442 MB to 0.070 MB.
- Strict empty: 4.427 MB to 0.025 MB.
- Dense, 1,055 selected: 5.901 MB to 5.396 MB.
Projected whole plans beat both stocks in all five time
pairs in each non-single-key lane, on this small mixed
checkpoint; mostly protected 4.29–4.41 to 0.575 ms.
Prior dense-by-date method counterexample remains real.
No bytes reclaimed or large-store throughput claim.
MA3644 qualifies the same pinned view on a larger actual
archive and existing replay/snapshot/prune paths.
