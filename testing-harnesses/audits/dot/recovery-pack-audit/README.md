# Recover the pinned pack audit, not the mutable development tip

The source archive is the [read-only pinned commit](https://github.com/insightlabs38-pixel/zeros3/tree/690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd).
`python3 check-root.py SOURCE.tar.gz ROOT --verify-only` verifies the existing
root Go inputs. Omit the last flag to restore missing files without replacing
different inputs. The independently fetched Git tree supplies each blob
identity. The verifier neither runs the source nor writes any Git ref.

The three libarchive fixture byte hashes are in
[MA2777](../ma2777/raw/archive-input.sha256). Resume the first absent native
phase on Go 1.27 using its existing input receipt. A paused desktop status or
a partial local log is not proof of success. Branch writes remain connector
commits on `audit/dot`, with the expected parent and the established identity.
