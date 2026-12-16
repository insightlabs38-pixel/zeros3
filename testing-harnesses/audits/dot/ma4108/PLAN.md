# MA4108: qualify only the exact CLR layout capacity change

MA4078's layout-only arm on the actual Roslyn payload cut allocation
by 14.68 MB with the least ambiguous timing among the sizing variants.
Hold the more complex body growth changes, even though they also reduce
allocation, because their elapsed controls regressed. The clean patch
only counts the exact validated layout entries before append; no change
to parsing, ordering, limits, producer, or body caches. Keep single
pristine-owner stamp, real replay with exact work, managed lifecycle,
ordinary/race, both Linux builds and inverse. In a separate test count
actual distinct/duplicate method body offsets in the original fixture
to decide whether a later body-sharing investigation is justified.
