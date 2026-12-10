# MA964: repeat the qualified cap on a compressible release workload with mixed pack codecs

Two compacted store configurations over identical release-derived inputs, 480 exact signed ranges and four whole replays. The early signed 4 KiB STORED request reduced local file reads from 103 to one in both configurations. Returned bytes fell from 8,307,856 to 25,714 with whole-record packing, and from 8,315,691 to 31,002 with block-enabled packing. For the middle lane, 3.72/3.75 MB fell to 177,789 bytes; DEFLATE and small-read counts were unchanged within each configuration.

Important control: 177 canonical records remained raw in each layout, and only five were conventional compressed (layout 0) or restartable (layout 12). The signed lanes were not explicitly anchored inside a blocked record. This confirms the result for compressible real TAR bytes and mixed packs, not a blocked-record-specific improvement. MA968 will isolate a proven blocked record. No cold-device or WAN conclusion.
