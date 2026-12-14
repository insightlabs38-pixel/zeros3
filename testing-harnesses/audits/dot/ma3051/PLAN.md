# MA3051 · Exact six-byte anchor cells for medium in-memory inputs

Test full-tag, full-offset cells with unaligned-safe loads; disable
under 512 KiB, above the 24-bit offset+1 bound, and whenever the builder
accepts recycled wide tables. Keep live cache byte accounting and exact
slot ordering. Require true Go heap saving, identical candidates and
matched copy plans on release corpora, and no sustained >5% CPU regression
on either matched or negative-heavy lookups. Windowed tables unchanged.
