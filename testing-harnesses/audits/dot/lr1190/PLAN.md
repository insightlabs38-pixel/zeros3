# LR1190: disjoint signed compression holdout

LR1188 found a slow-link benefit on a repeated-key mix. Replace that with
three disjoint native descriptor members and real ingest from independent
bounded streams. Demand at least 97% unique digest references. Retain the
known-length raw pair, raw unknown length control, and transparent gzip.
Test 100, 400, and 1,000 Mbit/s paced local transport. Reject an undersized
reader bound identically on all modes. Hold enough real ext4 headroom for
160 MiB of distinct payload. This is still paced loopback, not measured WAN,
and changes neither public protocol nor default policy.
