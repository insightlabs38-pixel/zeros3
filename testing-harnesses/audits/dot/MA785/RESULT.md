# MA785 — One-pass archive confirmation holds

Exact MA775 baseline. Shared descriptor, archive binding and scratch remove nearly all extra fallback bytes observed in MA783. Under normal GC with 32 verifications per interleaved arm, 960 producer rows used 0.892× CPU and 2,880 producer rows (32 buckets) 0.840×, with ~1.004× allocated bytes. The 960-row fixture missed the original 12% CPU gate. The large reordered control measured 1.104× CPU, 1.000× bytes. All reports were exact, with valid reordered archives accepted through the old path in every attempt.

The fast path is plausible, not a qualified patch. Preserve both implementations and controls. Do not infer cold-device benefit, bounded whole-store heap, or a new constraint on valid physical archive order.