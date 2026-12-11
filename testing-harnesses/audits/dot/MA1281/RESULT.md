# MA1281: qualified snapshot proof for one already-buffered pack

An add-on to MA1257, or one standalone patch against DF69/70 engine
Git blob `a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`. Reconstructing both
forms with zero fuzz produced engine SHA-256
`ab4fa8458d133df23bf899d07ede6d2253b968b1e8fbf5c8b4ea2d173dccb8f7`.
Use one form, not both. Linux amd64 and arm64 built, producer keys unchanged.

For a single eligible pack at most 16 MiB, evaluate body-ID and signed
upload digests over the same private, immutable input using one SHA state.
The sidecar derives from that input after ordinary independent HEAD and
full SHA readback. The existing held file must agree on body identity
and supplies the header/index/footer for the staged stub. Raw views are
bounded to the snapshot body; layout, record/page hashes, and the staged
stub verifier remain. Nothing changes for bundle or multipart sidecars.
No extra worker, cache default, format, or remote protocol is introduced.

Five targeted normal and race groups passed, including 12 signed
range responses per mode on single, bundle and multipart, recall,
reopen, deep verification, cache restart and exact scan-window recall.
This implements the synchronous version of MA1279, not MA1277's overlap.
End-to-end timings and the cost of holding the snapshot through readback
are separate measurements. Do not treat this as a heap optimization,
or apply as a default without checking those lifecycle tradeoffs.

Further normal and race checks of the same engine SHA kept exact
raw and blocked signed ranges, read-index parse checks and native
recode/offload. See the [additional qualification](supplement/RESULT.md).
