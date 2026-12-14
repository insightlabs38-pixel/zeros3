# MA3107 · Bound transaction groups with one scan

The standalone queue patch stops at the first whole submission that
does not fit, while taking the first positive-data submission whole.
The empty and single-request cases return immediately. No automatic
split within a submission and no durability or format change.

Fifteen focused and fifteen race groups passed. The real bounded
transaction fixture verified 18 authenticated journal members across
groups no larger than three, with exact payloads after seal and reopen.
Existing cut, write-failure and panic paths passed; both Linux builds
and exact reapplication passed. Engine: `ef25bc654e9efae80dcee250ff1464adb1f9961b`.
MA3103 measures only cutoff kernel cost, not transaction throughput.
