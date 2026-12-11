# MA1308: qualified byte-identical flat prune frame builder

Cumulative against DF69/70 engine Git blob
`a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`, or add-on to the exact
[MA1307](../MA1307/RESULT.md) source. Both reconstruct
`a333d63150d7e7370af44d40e3ef1ef44460938dc903b57b47edc8a472a23676`
at zero fuzz; producer keys unchanged. Use one form.

A sizing pass finds the same boundaries/groups; a single flat ID
slice supplies each frame's typed entries during marshal. The actual
engine replay parser and published JSON bytes are unchanged. The exact
legacy-frame oracle passed for 56 interleaved cells. Wide 4,096-ID
frames allocated about 1.37 MB → 841 KB and 4,263 → 70 allocations;
median builder wall was 1.85 → 1.56 ms. A one-ID-per-frame control
remained effectively unchanged. See [MA1306](../MA1306/RESULT.md)
for the initial engineering comparison.

Six focused normal and six race groups passed, including durable
prune/replay, crash-journal ordering, snapshot retention and restored
root pinning. Linux amd64 and arm64 builds passed. These are builder
results, not an fsync cost or whole-prune estimate.
