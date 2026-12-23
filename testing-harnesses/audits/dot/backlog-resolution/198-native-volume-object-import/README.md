# 198: direct native object-to-volume import

**Accepted independent functional improvement.** Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, original engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, candidate and replay 96e88e77d4ccdeec3ebc56260a2d1c1ad7ca969f.

DF140-I3 and the range-sharing investigations identify a missing ordinary conversion. The offline local command now accepts a current store object directly without exporting to an external image first:

    zeros3 volume import-object -store STORE -bucket B -key K [-block N]

It uses the existing fixed-block volume generation format; this is not zero-copy sharing, a new server API, a new representation, or a claim that source CDC and volume block digests coincide. The source entry and exact manifest are acquired using the native read epoch, verified served-reader path, length check and whole-object SHA-256 before the volume generation is committed. The ordinary file/stream import paths are unchanged. The source and destination remain independent afterwards.

Native tests convert 4097-byte, 4 MiB and 24 MiB object content from real source fixtures, read the exact bytes, modify the volume, export the modified volume as a new object, verify the original source remains unchanged, and reopen/deep verify. Observed import wall 0.80 ms, 32.7 ms and 140.3 ms respectively; no paired throughput comparison or zero-copy claim. The missing-source and explicit precommit refusal controls publish no volume. Actual CLI test creates a 1 MiB object, runs the built command, reads the new generation and compares every byte to the input; missing object refused. Focused race suite passed the three source-size cases and three concurrent local source overwrite/prune/collection cases, with complete captured-generation bytes intact.

Reproduce using the patch on the exact owner source; compile ordinary and -race versions with the retained test file. Set ZEROS3_LZRC131_ROOT to the supplied corpus root (ingest84/corpus/real-cldr-crd-concat). Run TestBacklogVolume198Object and TestBacklogVolume198ConcurrentSource. For the CLI, build the native executable then run cli-test.sh <executable> <ordinary-test-binary> <corpus-root>. The compiled producer identity and exact source replay pass. Standalone focused binaries do not establish full-suite or strict retire-all coverage. Raw receipts accompany this record.

Native typed range sharing remains a separate format, lifecycle and round-trip study (181/191/193), not represented by this patch.
