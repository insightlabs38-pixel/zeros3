# MA3266: Standalone DF97/98 same-range hedge sharing patch

The exact MA3263 prototype passed normal/race: 16 same-page
readers joined one hedge, both failure and shutdown controls
remained exact, and no new cache publication was needed.
Qualify one clean owner patch with no trial flags or counters.
Keep the existing retry policy; MA3265 measures that separately.
Do not merge an old producer stamp or another candidate here.

Run the original DF98 matrix and dedicated clustered success/
failure controls. Require all successful clustered readers
to complete before the original fill and verify the original
cache page is still pending. Preserve original disjoint-bound,
owner-wins, unknown-failure and closing-read behavior.
Produce an exact new stamp, inverse, normal/race and both
Linux builds; no real-provider latency guarantee.
