# MA2545: screen the whole-proof invalid-chunk mask

DF87's whole-object proof allocates one boolean per chunk even when
there are no invalid chunks. Compare A/A eager booleans with lazy
booleans, an optional packed bitmap, and a sorted sparse roster.
Preserve exact membership for common healthy controls and pathological
counts. This models mask creation and membership only; it is not a
Verify or disk benchmark and does not change treatment of corrupt
or missing objects.

Result: 60 timed arms preserved exact memberships. The packed bitmap
eliminated the unused ~1 MiB allocation in the clean million-digest
case and used 128 KiB with invalid entries. It also beat eager flags
and sparse sorted search in the controlled queried lanes. Native
report and race equivalence checks are separate (MA2548).
