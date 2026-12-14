# MA2916 · Read newly appended authority suffixes, not the established prefix

The open peer's active-group refresh sees file size change and reads
the entire group even though it parses starting after its previous
validated end. Test reading from that validated end (not the old
observed size, which can include incomplete trailing bytes). The
scanner must retain absolute locations, damage diagnostics, CRCs and
tail cut-offs. If the file got shorter or cursor is invalid, keep
the original read path. No refresh, checksum or lock removal.

Use true ext4 DF91 writer and two independent reader handles
observing each same single-record update on a mostly full active
group, then drive one actual group rollover. Alternate which peer
goes first, charge only reload work, compare exact generation and
ordered retained entries including post-rollover, and check signed
ranges. Keep no default for unusual damaged trajectories until
existing fault, cross-process and race suites plus an independent
tiny-tail control pass.

The suffix is equivalent for bytes already parsed by the original
scanner. It intentionally does not perform an incidental read of
older validated prefixes; media errors there still surface on
native point reads or deep Verify. Do not claim a full scrub.

Compare with [NVLog (FAST 2025), recovery and committed-tail design](https://www.usenix.org/system/files/fast25-wang.pdf)
and [LogDrive (OSDI 2026), sequencing versus durable state](https://www.usenix.org/system/files/osdi26-vickers.pdf).
Those systems separate physical growth from a trusted logical
boundary in different settings. ZeroS3's boundary here is merely
this reader's previously validated frame end, not a persistent
commit pointer or permission to omit validation of new frames.
