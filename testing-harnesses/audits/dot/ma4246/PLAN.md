# MA4246: native verification of the Arrow client layout reversal

Replay the two observed PyArrow 26.0.1 wide-footer range pairs from
LR1024 against the exact MA4230 four native layouts. Keep native
metering and signed paths separate, twice each with verified parsed
caches disabled or populated. Pair 64 KiB terminal alignment against
the 16,376-byte client-specific tail; cross-check layout footprint
and the separately published DuckDB two-version results. No new
format or policy. Compare source and frame counts, not device
I/O or elapsed. Confirm the sign of the modeled 16,376 B penalty.
