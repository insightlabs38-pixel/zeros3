# MA3459: correctly reject empty native test selections
Four queued signed-transfer lab stages inherited another test name.
MA3453's successful exit ran zero tests, and its negative required
marker already stopped promotion. Repair the exact selectors and
independently refuse a Go "no tests to run" message for ordinary
or race receipt creation/reuse. Preserve the audit attempt logs
rather than silently calling them successes. The legitimate
completed phases of other stages remain reusable.

The recovery receipt enumerator also ignores any older shape-valid
marker whose log shows that nothing actually ran.
