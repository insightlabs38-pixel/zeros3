# MA5036: full SHA-256 and active-carry cutoff holdout

The first isolated MA5024 panel used fixed-width values with a very
long common prefix. Real SHA-256 pack IDs need not resemble that shape;
the initial ~44× wide cell must not be generalized from that alone.
Extract the actual conservative MA5032 guard and compare stock on
full SHA-256 strings plus the deliberate common-prefix control.
Also vary true registered members independently of carry size, including
1, 31, 32 and 64 at 4,096 descriptors and just below the pack cutoff.
Compare exact ordinal bits and swapped entries normally and under race.
The real-store MA5032 crash/reader proof is separate from these timing
measurements. Do not retune the guarded threshold unless the full-digest
pilot supports a stable alternative. Keep all raw rows.
