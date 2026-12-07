# MA504: genuine multiblock extent boundary control
Six valid, checksum-bearing libzstd frames; 13–34 independently flushed blocks, ordinary Go replay. Plain bytes/encoded frames match exactly across all four model/history combinations.

At declared window=frame extent, the 48 KiB frame used 65,536 previous-position slots instead of 524,288 and 49,152 B instead of 577,536 B of history capacity. The exact 128 KiB eligible edge used 131,072 rather than 524,288 slots and 131,072 B history instead of 659,456 B. The one-byte-over extent and other three small-formal-window exclusions stayed on identical old capacities. This specifically validates model-bearing frames, not only a no-model control or one-block input. [Receipts](raw/results.log).
