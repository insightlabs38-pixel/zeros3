# MA3896: clean wide-only CAR index sort and owned records
MA3876 measures comparative generic sort, caller-owned scratch and
composition independently. Select only the verified differences at
4,096 or more records, where repeated controls support them. Smaller
indices keep stable reflection sorting and copy semantics. Only two
production callsites surrender fresh index rows; the helper's ordinary
API still copies. Keep exact CID-derived fields, duplicate tie bytes
and analysis fallback. Verify public and wide native signed v2,
normal/race, producer, both Linux builds and exact patch inverse.
