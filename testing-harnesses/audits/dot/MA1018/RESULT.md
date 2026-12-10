# MA1018: qualify the exact target-filtered bit-patch index

Standalone patch against integrated DF65/66 at `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. Two deterministic probes gate the source index on every byte-aligned target seed; exact keys and original first/latest offsets still choose and verify the COPY. False positives only retain unused source rows. Either side below 128 KiB takes the stock path. Source stride, body and record formats, and decoder policy do not change.

Current clean race build matched stock source positions for every target-reachable key, verified the small fallback, and produced the exact incumbent record and frame programs on the public jq/nginx validation pairs. It restored the native output bytes and passed the existing shifted control. Producer identity, DF64 descriptor, both Linux targets and the exact zero-fuzz patch reconstruction passed. No full test suite run.

The preparatory MA1009/MA1014 screens measured the narrow planner scope, not complete service, ingestion or global optimization. Independent large curl: roughly 2.02 → 0.29 s paired and 163 → 29 MB of cumulative preparation allocation, same program. Dense stored-gzip control likewise matched. No change on production branches.
