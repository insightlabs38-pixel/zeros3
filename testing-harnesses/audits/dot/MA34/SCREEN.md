# MA34 initial exact screen

All seven isolated/combined alternatives matched the same 15 development byte receipts after standalone valid length and prior-reset tests; exact native restart tests compared one vs three workers under explicit and normally predicted headers. The dropped-next-link variant has no output identity drift in this screening.

The existing-window model slot is the clearest result: 5,391 B per isolated state to ~8 B/op including pool activity, and native Lua with many short units 8.86→2.88 MB/op, nginx 5.74→3.29 MB/op. Fresh-seed copies speed isolated initialization but do not cut native allocations. The wider first combination regressed short-unit Lua CPU in this tape despite allocation savings; it is not the selected confirmation stack. Lookup and hoisted-link controls stay separate.

A direct *prepend* before the range coder's finish was wrong: finish deliberately strips one byte. Ordinary native exact decode caught that immediately. The corrected independent unitwire variant reuses the existing stripped leading byte **after** finalization; no extra final copy, same validated stored units and range seek offsets. It made smaller additional native heap cuts. Confirm model-ownership-only and model+unitwire separately.

Header append reduced native allocation modestly. In the isolated first header benchmark the 32 KiB fixture scratch escaped only in the candidate, an artificial B/op asymmetry; do not use that line to evaluate native allocations. Repeat the phase with preallocated reusable scratch outside the timed loop. The loop retains the original test-facing dynamic-header helper as a wrapper.
