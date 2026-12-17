# MA4838: bound the paged-row slice reservation after real progress
The paged descriptor loader knows a declared count but currently grows the
typed slice during the entire walk. Don't reserve from a count-only index at
admission: the CRC and count ceiling are not proof of a complete page walk.
Test a single reservation for 4,096–32,768 rows only after 1,024 rows passed
the unchanged paged walker in order. No new checks, on-disk format, retentions,
or changed response writing. Huge, tiny, legacy, and early failed reads should
keep original allocation behavior. Any late failure still rejects all use.

The experiment compares rotated controls with full signed inventories under
ordinary and race. Extra case exercises a valid snapshot and two synthetic
descriptor-count inconsistencies around the guard, keeping identical readable
and rejected outcomes. Keep allocation bytes separate from wall and retained.
