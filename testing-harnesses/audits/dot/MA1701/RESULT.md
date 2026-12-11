# MA1701 | Qualified large-history step staging on the portfolio

Pin DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`, engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`. Complete patch or incremental to the exact MA1697 source. When no locality observer or online mark is requested, use 512-row temporary blocks for historical roots and flatten them once. Preserve exact decoder, errors, root order and snapshot hashes. The empty case retains the incumbent slice. Online/observed ordering is unchanged.

18 focused tests, 17 race tests, both Linux builds, exact zero-fuzz replay against both inputs. Dedicated tests prove the empty case, a partial final block, current checkpoint plus journal overlay, and the exact live proof against the observed path. All prior packed scratch and GC integrity checks still pass. Producer checksum table unchanged.

[MA1699](../MA1699/RESULT.md) isolated the history stage and [MA1702](../MA1702/RESULT.md) repeats the allocation benefit on large even and skewed history. This exact qualified artifact is aimed at history-heavy scans; it stages one whole block on the first nonempty history, so MA1703 tests a smaller-start variant before changing the preferred general-purpose bundle. No new format or retention default.
