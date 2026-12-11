# MA1473: independent preset flights and race validation

Two separate native preset packs handled signed bursts concurrently, with warm manifests and cold dictionaries. Each test executed 320 exact GETs normally and another 320 with the race detector. The coordinated arm performed precisely one full validated load per pack in every bracket, not one across both packs. An injected 3 ms delay affected only the first pack's owner.

In the healthy no-added-delay native controls, median index bytes fell **210,632→127,248**. With delay on one pack they fell **517,680→127,248**. The other pack completed normally in both cases, so the mechanism does not introduce a shared global wait between paths. Timings were noisy, especially with race instrumentation; the strongest result is duplicate validation elimination, not a latency claim. An owner that reports failure is still not shared as success. This remains an experimental path, separate from the bounded layout allocation patch.
