# Active multipart resume checkpoint (Dec 12, 22:52 UTC)

This checkpoint preserves staged test inputs, not results. Use later phase receipts first; do not overwrite newer local or published files and do not replay certified phases. Prior pinned DF84/85 source, compiler, corpus and 42-file multipart restore remain as documented in DF84-85-RESUME.md. Run one native stage at a time through its existing runner and phase locks. All publication is within audit/dot.

- MA2423: proven multipart reference allocation. The first setup missed the opt-in J2 environment; the updated fixture supplies it. The separate stock regressions already ran in the partial attempt, but the full gate was not certified. Use the corrected run, not the attempt receipt.
- MA2428: clean scoped stats qualification. Staged from MA2421 after MA2424 pressure passed. Reuse verified producer, focus, race or build receipts if later present. No compile, race or patch promotion claimed in this checkpoint.
- MA2429: sidecar exact revision-checked roster, native experiment only.
- MA2430: independent signed raw XML direct-writer experiment. Requires the exact MA2417 probe source and checksum. Use its clean-XML generator only after validating the experimental result; no production flag approved.

MA2427 rendering bench is independently complete; repeat only missing native verification for the distinct signed-HTTP experiment. If generated MA2417 or MA2421 inputs disappear, follow their run.sh setup commands up through gofmt, and verify the exact source blob required by the downstream runner. Skip completed benchmark/test commands during such regeneration. Scratch Go cache is disposable and separately monitored.
