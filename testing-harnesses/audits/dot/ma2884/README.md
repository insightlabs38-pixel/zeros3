# MA2884 — Qualified combined local locator changes on closed DF91

Independently reconstructed the eleven changed root files from the
read-only DF91 Git compare. All matched GitHub blob IDs. The combined
patch targets only closed DF91 at `9bbd2c9e`, engine
`95cb6df0d13e450dc925e13f1a1676e4a137261c`. It composes the dense
fence, exact descriptor reserve, and large buffered run decoder.
Compact bucket residency and parallel readers are not included.

Ten focused groups passed normal and race, including native grouped
default, existing locator recovery, exact natural million-row
signed reads on verified ext4 and the original source producer.
Both runs matched the exact pack tree and all 24 signed ranges
each, both Linux builds passed, and the combined patch reapplied
without fuzz. [Patch](sealed-df91-local-locator-suite.patch) ·
[Byte proof](raw/byte-proof.txt) · [Builds](raw/build-artifacts.txt).

Only the audit branch was written. This is a requalified port, not a
new timing or format claim and not a merge to research/next.
