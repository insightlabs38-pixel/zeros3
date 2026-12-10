# MA1060: exact small ranking and float narrowing

Qualified independent patch on integrated DF65/66 097a411. Use zero-allocation key residual score only at ranking's small sample (wide structured evaluations unchanged); reject impossible first-word narrowing before allocation; prove exact binary16 normal bits directly, retain the original roundtrip for other values.

- All mathematical Float64 scoring bits and valid narrowing acceptance/output matched original code. Tests covered normalized blocks, all half bit patterns expanded with immediate neighbors, and expanded bfloat16 special values.
- Five focused and three race checks passed including native model retention/history and exact format fallback. Linux amd64 and arm64 standalone builds passed.
- MA1058's no-allocation sample result and normal binary16 CPU win were isolated measurements. MA1060 intentionally retains the accepted bfloat16 tight loop and does not change whole-tensor scoring behavior.
