# DF191 state

- Status: ACTIVE.
- Owner token: df191-f41a0301cbdf. Lease expires 2026-12-25T17:03:13Z; renewed about every 45 to 60 minutes.
- Baseline pin: research/next bf6bbafe2f3f4a64895639abbf55a23ae186c085 (DF184_COMPLETE DF185_COMPLETE DF186_COMPLETE DF187_COMPLETE
  DF184_DF185_DF186_DF187_INTEGRATED, all leases released), engine blob 3ffafc0f1eff5536af3eed923a7f96b7bd604fae.
- Predecessor slot DF187: COMPLETE, released, published at the pin. No recovery needed.
- Role: integrator of DF188-DF191 and only owner of the final gates.
- **Selected scope: restore while the store serves.** Every exact restore (archive import, bundle import, owner restore) needs the server stopped, so one lost
  bucket, volume or snapshot costs everybody's reads and writes. An archive or bundle is to be received by the running server: staged with a bound, proven, content held
  against maintenance until the roots are published, budgets and owners respected, cut imports continued.
- Baselines: stop, `archive import`, start; import into a second store and `transfer`/`replicate`; a client that writes the objects again.
- Invariant: nothing is published before all it needs is durable and verified; nothing of others changes; same IDs, versions and commitments as the offline import.
- Seam: section 15n2/16b importer, one native path; no store format planned. Peers: please leave online import to this slot.
- Own part complete at engine f5f8c265 (README, raw/). Merged, each READY on the pin with its lease released: DF188 6fe12d6f, DF189 2a92a7ce, DF190 d00eb1a3.
- Now: frozen integrated candidate = the commit that adds this line. Next: `scripts/validate.sh fast` on it, once; then `scripts/validate.sh authority`, once (logs in /tmp/zeros3-validate);
  then report, STATE and raw/gate.txt in one commit, markers, fast-forward of research/next.
