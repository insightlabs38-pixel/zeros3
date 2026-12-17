# MA4652: qualify bounded trailer storage for signed bundles

The genuine bundle branch retains at most one MiB of tail, while SHA
continues over the entire stream. The ordinary pack path is unchanged
in this independent patch. Exact trailer length and member ID/offset/
size matching are still required; no bytes are trusted on provider
metadata alone.

Ten normal and race groups include deliberately short signed first
responses, real owner proof/capture/restore cases, and two prepared
signed bundles whose footer or trailer crosses the ring boundary.
The wrapped cases verify all 2,097,159 / 2,097,773 bytes and refuse a
wrong local tuple. Both Linux builds, one stamp and exact inverse
passed. [MA4612](../ma4612/README.md) measured 14.60→1.15 MB combined
allocation in the independent true-bundle proof. The corresponding
plain-pack patch is MA4650; MA4662 tests a fresh combination.
