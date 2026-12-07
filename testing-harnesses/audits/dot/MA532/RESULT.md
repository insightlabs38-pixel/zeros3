# MA532: keep exact raw-page overlap patch but do not select it

Candidate `dcf2177a10d1bf7c2a5229a49c045226d473cd0e53cdd118feaeb588e8f96428` above MA519, not MA524. Seven real files, four sizes, six mirrored processes including baseline aliases: **48,384 exact ranges**, same input, root and recipe identity across variants. All direct cut boundaries and ordinary parallel replay exact, plus 17 unchanged producer witnesses.

- **4 KiB allocations:** HAR16 138,111→130,022 B/op (−5.86%); HAR128 −3.22%; HAR561 −1.18%; independent PyArrow 180,244→168,312 (−6.62%).
- **8 KiB:** HAR16 −4.39%, HAR128 −2.76%, HAR561 −1.10%, PyArrow −5.21%. Compressed and 64 KiB allocation controls effectively flat.
- The memory gate passed in two independent paths but the CPU control did not. HAR16 64 KiB, outside the changed branch, was **1.171× and 1.173×** the matched alias; HAR16 Zstd at 4 KiB was **1.186× and 1.083×**. Other unchanged lanes varied in both directions. That does not establish which codegen/layout difference produced the cost. It does rule out selection on these controls. No targeted race/standalone qualification undertaken for this rejected patch.

Instead of pursuing the smaller final page copy again, [MA539](../MA539/PLAN.md) tests whether a larger sampled cost, walking individual fixed-width value records, can be reduced while preserving every group fetch and cursor boundary. Raw logs: `base64 -d FILE | gzip -d`.
