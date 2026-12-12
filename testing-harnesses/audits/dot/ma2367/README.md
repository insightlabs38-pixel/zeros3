# MA2367: clean in-place offload hint refresh

Candidate clean port of MA2364. Once the current mark is verified, preserve old negative hints with live manifests using the same full usage enumeration and ID-across-tiers semantics. Only the in-memory hint is changed, with no new allocation or authoritative scan. A separate complete offload pass still decides admission, permission and verification. Fresh, still-live, incomplete mark and snapshot retention controls are scoped to pinned DF82/83. Exact patch reapplication, focused and race tests, producer stamps and both Linux builds must pass before reuse. Pending.

## Qualification

Patched source `e34bc484ece486c65239d2c3bf1eeb387acd15ac`: normal root-retirement and valid snapshot pin/expiry cases, eight other focused tests, four focused race checks, exact patch reapplication, producer stamps and Linux amd64/arm64 builds. The first snapshot capture used a key as a directory prefix; that fixture did not create the intended root. The corrected scoped retry captures both objects and proves the cold metadata is retained until the snapshot itself is deleted. The no-snapshot and other successful focused tests were kept rather than rerun. Full focus/race reproduction runs `bash ma2367/run.sh` from a fresh source. The retry provenance and first attempted focus are preserved separately.

No default tier policy, storage format, verification or external service was changed. Works independently of the binary-planner work. MA2371 adds a complete placement-pass integration fixture.
