# ZeroS3 Dot research state

- Status: READY. MA15 closed; MA16 next.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (DF32 tested); close: 195bb29bddad93460d34be24b7adeec53f66a140. Same engine at close.
- No current lease. Duet F19 remains active for write-time representation at latest inspected fd59d2a; F18 closed 0639bd8.
- Last completed: MA15 EFFECTIVE. Seven exact scan/resource improvements with independent tests; 32,768-ref decoder composition on the observed path demonstrates strong interaction with prior MA1's decoder without adopting it here.
- Next: MA16 DF32 lines 29963–32117, offline compact/pack staging and carry. Reflect LR7/LR8 placement and metadata controls and avoid F19's write-time representation scope.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
