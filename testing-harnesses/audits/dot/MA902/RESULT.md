# MA902: qualified SQLite body-only short range patch on DF64
One exact patch for pristine closed DF64 `3089901d308b78e293f0abfff2a24fd3626db12c`. Applies only to SQLite pages ≥16 KiB and requests ≤4 KiB wholly on the verified split-body side. It verifies the original component size and reconstructed header bounds, then writes the requested span without allocating a new page. It does not change ordinary pages, header-touching/long ranges, the whole-object path, prefetch ordering, or any disk format.

Three scoped race groups passed: 40 actual local signed responses (36 partial and four whole across verified source SQLite layouts), direct verified-split spans against assembled bytes, existing native SQLite round-trip control, and strict producer identity. The complete patch reapplied at zero fuzz to an identical source; both Linux standalone builds passed, arm64 cross-built only.

[MA899](../MA899/RESULT.md) separately measured about 16 and 64 KiB saved per short signed request when the fast path applied. Do not infer a universal CPU benefit. Not included in the SST range portfolio and not deployed.
