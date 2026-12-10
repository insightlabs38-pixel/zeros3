# MA1090: reciprocal cutter did not qualify in native encode

Five paired process-CPU rounds across four native Parquet files and both production group targets. All emitted component/class lists, hashes, serialized recipes and statistics matched, including unchanged cutter state and test-only divisor edges.

Fractional reciprocal was promising on 4 KiB LZ4 (ratios 0.71, 0.97, 1.07, 0.73, 0.96) and sometimes on wide plain. At 32 KiB wide plain three of five pairs were slower (1.17, 0.87, 0.96, 1.08, 1.18), while 4 KiB wide Snappy included first/last spikes even with tightly spaced unchanged controls. Warm encode/re-compression dominates the isolated arithmetic. Keep the proof and isolated result, but do not replace the native remainder path by default. No on-disk layout change.
