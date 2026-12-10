# MA778: Integrated snapshot and archive row ownership

One exact add-on to [MA764](../MA764/RESULT.md) on closed DF63 `ed7845dbe22cbea82ff60203d6208f77333a4e24`. It composes four checked source regions from three independently qualified candidates: [MA766](../MA766/RESULT.md) descriptor-only output selection, [MA771](../MA771/RESULT.md) per-page owned decoded rows, and [MA775](../MA775/RESULT.md) raw archive scratch reuse. The composition script verifies each old source region before replacement. Single regenerated source fingerprint; exact source/binary SHA-256 receipts.

Twelve scoped race tests passed: descriptor wrappers, long-key ownership, repeated exact archive checks, canonical ordering, page/index/bundle compatibility, randomized sweep, checkpoint and journal tail, snapshot session, graph deletion, and producer identity. Exact zero-fuzz patch reapplication and Linux amd64/arm64 standalone builds passed.

[MA767](../MA767/RESULT.md) remains separate because its fresh-page CPU cost rose; [MA777](../MA777/SCREEN.md) is a separate legacy read experiment. Also excludes the MA745/749 namespace bundle and MA768 journal patch. No combined performance estimate, full-suite claim or production merge.

Apply MA764 to pristine DF63 first, then the MA778 patch. Copy test sources into the engine root only when reproducing, renaming .go.txt to .go; restore the pinned FB11 golden fixture.
