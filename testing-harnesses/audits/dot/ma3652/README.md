# MA3652: direct JSON for large history CLI output

Clean forward and reverse patches target DF104/105 close
`b82b981af56f90bbc8201e3eb055948b738b2ffa`. This supersedes
MA3614 on this owner; the text path is unchanged relative to
MA3614. Large JSON writes use the original field order and
Go timestamp encoding, with bounded streaming buffers and
matching escaped/unescaped string conventions. Small lists
still use the original CLI formatting path.

The compiled CLI reopened actual stores with 4,102 persisted
versions and emitted exactly the old JSON and text. A separate
oracle also matched malformed UTF-8, escaped Unicode, timestamp
precision, and empty output against encoding/json. Five focused
groups, four race groups, Linux amd64 and arm64 builds, and
exact forward/reverse patch application passed.

The isolated MA3640 formatter used 0.067 MB rather than 15.8 MB
for 65,536 plain rows, and 4.25 MB for heavily escaped rows;
this is not a claim about full-command memory or history decode.
