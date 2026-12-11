# MA1680 | Qualified compact decode allocation on the LIST bundle

Pinned DF77/78: `6f3505b4ce112793e6ea6245bd2485b0f8933416`, engine `4eda202b6796f965c3d532772ecff10648ae3a61`. Either apply the complete patch to that base or apply the small incremental patch to the exact tested MA1675 source, not both.

Includes the qualified bounded first plain page and capped private raw-record buffer. The additional change places the legacy generic JSON unmarshal target in its own helper, so a compact decode no longer allocates a generic target object. Load selection, authenticated content, hash comparison, decoder semantics, output, and reporting all stay the same.

17 focused tests, 16 race tests, both Linux architectures, concurrent compact/legacy signed reads and the incumbent manifest-error/pagination controls. Unchanged producer checksum table and exact zero-fuzz replay through both patch inputs. [MA1677](../MA1677/RESULT.md) measures all three together without adding percentages: about 46% lower allocated bytes compact/raw, 43% legacy/raw, and 4% legacy/compressed on those fixtures. No compressed output reuse in this patch, no format change, no generalized throughput claim.
