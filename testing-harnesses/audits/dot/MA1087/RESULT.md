# MA1087: exact traced Brotli data movement, no promotion from Analyze timings

Bounded output sizing, overlap copying, and raw aligned literal spans preserved full decode traces and output across five valid shapes, six sizes, three producer qualities. Both native files (315 pages each) retained decoded bytes, recipe IDs and exact physical replay across rotated controls.

Analyze is noisy even measuring process CPU: it combines decode, predictor encode, and producer search. The first unchanged batch included expensive cold setup; one candidate arm then landed on independently variable predictor and heap work. Arrow Q6 bounded sizing measured 0.99×/0.83×/0.91× CPU but allocation varied across otherwise identical rounds. Raw-span and COPY modes were mixed. Hold the default; MA1091 warms the dictionary and times only the direct native traced decoder, without repeating exactness claims from that timing-only test.
