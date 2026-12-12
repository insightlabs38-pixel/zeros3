# MA1931: Qualify private scratch for disposable verified-run directories

In pure generation verification and old query runs that already
discard their decoded directory, reuse private raw and typed directory
storage and a bounded reader. A successful run never aliases this
scratch. The reader drops the old input when the proof ends, and
the same newest directories stay resident. Exact header, SHA, CRC,
ordinal and posting validation remain in place.

[MA1930](../MA1930/) found 5.07→2.91 MB allocated in a 40-run query open;
median CPU 49.93→39.94 ms in four fresh pairs. This is not a peak-RSS
or service-latency claim. Eight focused and seven race tests passed,
covering whole generation proof, fresh queries, native geometry,
retention bounds, inventory and publication. Both Linux targets
built; the exact producer stamp and zero-fuzz patch are recorded.
