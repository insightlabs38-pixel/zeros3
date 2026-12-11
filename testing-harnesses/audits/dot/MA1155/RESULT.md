# MA1155: advance combined legacy JSON allocation projection

The latest closed DF69/70 binary matched legacy parse values, optional predecessor, escaped-key fallback and namespace key on 512 legitimate records. DF69's independent JSON equivalence test also passed. Timed four-arm parser replay, 16,384 records per cohort, four counterbalanced rounds. This is parse-only, not persisted replay or a patch qualification.

- Predecessor projection **alone** increased allocated bytes about 4%, so do not advance it alone. Joint namespace-key construction alone used ~8% fewer bytes, with timing crossing parity.
- **Both** used 0.799–0.802× allocated bytes across the four pairs and ~0.914× allocation count, with 0.905–0.961× time. The combined result is an interaction, not a sum of independent wins.
- MA1157 advances only the combined option on exact live-vs-reopen namespace and retained history over actual legacy JSON journals; the compact binary path is untouched.
