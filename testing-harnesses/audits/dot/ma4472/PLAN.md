# MA4472: clean authenticated Bloom-dense framing split
Use existing frame-component types only for a >64 KiB, <=2 MiB gap
mostly covered by disjoint validated Bloom intervals; cap boundaries.
Preserve exact frame bytes, member authentication and reader format.
Prove actual low ReadAt demand through new native structural recipe,
160 signed ranges across two real wide objects, normal/race, one
producer stamp, Linux amd64/arm64 and exact inverse. Old binary
compatibility, small inline and physical overhead tested separately.
