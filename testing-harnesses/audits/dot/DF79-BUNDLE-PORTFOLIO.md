# DF79 portable bundle audit

Pinned development source: `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`
and engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`.
Artifacts are published only under audit/dot, not deployed.
No accepted patch changes the canonical bundle formats.

| Independent patch | Evidence and trade |
|---|---|
| [MA1965](MA1965/) Single manifest parse during plan, exact SHA on emit | Small full/delta/changes-only phase allocated 20–30% less; exact archive bytes |
| [MA1968](MA1968/) Plan-bounded lazy reader scratch | Original reader size and all hash/codec checks preserved; valid mixed and zero-payload delta restore |
| [MA1970](MA1970/) In-place digest partition with bidirectional gate | Equation of complete sorted records; near-monotone and reversed inputs preserve stock |
| [MA1971](MA1971/) Compact owned retained plans | Real 730-copy pair live heap 11.57→0.84 MB; extra transient copy when needed |

[MA1975](MA1975/) combines these four exact changes with a single
source declaration stamp. Do not stack independent generated
stamp edits. Existing chunks, manifests, descriptor identity,
checksums and publication guards stay in place.

Separate investigations: [MA1976](MA1976/) qualified exact recurring
manifest vectors (still independent), and [LR627](LR627/) ext4
archive compression: using an ordinary wrapper reduced the
copy-heavy artifacts 68–74% without a new bundle format.
A bounded metadata-only container would need a real selective
decoding use case before accepting the added format cost.
