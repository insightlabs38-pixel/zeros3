# MA1115: directly parse the 88-byte Parquet projection (staged)

Populate raw recipe offsets and replay fields from the same verified parser cursor. Compare regular, intermediate compact, and projected cold allocations, plus same-cap actual signed projected conversion-after-parse versus direct projection. All validation remains in force. No generic charge change is bundled.
