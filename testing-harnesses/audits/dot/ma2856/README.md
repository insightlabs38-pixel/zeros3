# MA2856 — Same identity decode, less scratch allocation

Read the same header then footer at the same offsets. With one
reusable 64-byte scratch array per serial batch, fresh identity checks
allocated 8.4% fewer bytes and 25.0% fewer objects, with 6.9% lower median
CPU (six of seven pairs) than stock. Warm identity-cache allocation and
allocation counts were exactly unchanged, while CPU was mixed. The
one-buffer-per-file variant allocated 19.5% more on the warm path.

The full native 4,096-pack batch matched every identity and byte length;
read errors, short reads, edited headers and footers, and native V1/V2
matched exactly. On first fixture attempt, V1 was accidentally seeded
with the new-store V2 default; the final run explicitly selects both
versions. Keep this test-only pending composed evidence; no signed or
whole-open timing claim.
