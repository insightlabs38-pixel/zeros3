# MA4794: qualified standalone predecessor suffix

DF123/124 owner f6020da0439d4ae0cfb017bd66b943afba88cefd;
one new source stamp ce288fa2e3f4628eab3403476858517ac1153ff0.
Ten normal and ten race groups passed. Concurrent signed
live deletes in transaction mode retained the exact 32-byte
direct pread suffix. One-barrier, lost-journal replay,
torn unit, real interrupted writes, frame failure, panic,
sealing and shared-view controls all passed. All three focused
retire-all groups passed. Linux amd64 and arm64 binaries,
forward and reverse patches were fingerprinted and verified.
Arm64 used regular alternate storage to avoid an interrupted
final file copy. No test lanes were removed.

Preserve MA4790's qualified memory claim: the detached suffix
does not retain an entire copied frame group. The measurement
does not establish live latency or device-write savings. Do
not stack this producer stamp with MA4786 or any other.
