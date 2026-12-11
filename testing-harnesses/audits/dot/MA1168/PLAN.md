# MA1168: reuse only accepted recompression work in the verified writer

Distinguish estimation accuracy from the cost of repeating an accepted
sample's compression. For ordinary hot, non-preset, non-blocked serial
repack only, hold at most 512 KiB of already-produced independent payloads
or raw-decision metadata. Retain candidates only when their source pack
passes the existing screen. Do not bypass source reads or the replacement
proof, or alter any other encoder context. Freeze a single source store
per case; compare output pack identities on cloned stores, original
counters, read verification, process CPU, and hit bytes. Rejected and
other encoder modes are controls. This is a narrow measured prototype.
