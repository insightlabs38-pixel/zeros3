# MA1490: compact projections of the remote read index

The stock parsed cache adds a 40-byte row per serialized entry on amd64, outside its reported charge. Compare the existing decoded rows, a 16-byte key/start pair, and an 8-byte start position with keys read from the already-verified wire headers. Payloads are immutable in each comparator. Two synthetic native-layout fixtures × three sizes confirmed 148,480 exact rows against stock, plus near misses for each projected layout.

At 65,536 raw entries, wire bytes are 7.34 MB and the stock decoded slice adds 2.62 MB. Keyed projection adds 1.05 MB, offsets only 0.52 MB. That is −60%/−80% of row bytes, or −15.8%/−21.1% of total wire plus rows, not a disk-space saving. The mixed case had larger metadata bodies and smaller overall savings.

Warm lookup medians on six tape/size combinations: offsets-only 56–136 ns versus stock 74–177 ns, with every same-fixture median lower. Keyed was faster on five of six panels than offsets, but used twice the projection memory. The test changes the search implementation as well as row layout (sort.Search versus slices.BinarySearchFunc), so do not attribute all CPU movement to the layout. No latency or cache-default claim. Reuse the same comparator on native sidecars and isolate the search loop before choosing a patch.

Reproduce with the supplied Go test at DF71/72. The fixture is structurally valid and synthetic; no decoder input is fabricated or decoded.
