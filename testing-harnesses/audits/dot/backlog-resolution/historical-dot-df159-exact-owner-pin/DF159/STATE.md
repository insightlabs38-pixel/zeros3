# DF159 state

- Status: DF156_COMPLETE DF157_COMPLETE DF158_COMPLETE DF159_COMPLETE DF156_DF157_DF158_DF159_INTEGRATED. Published to
  research/next by fast-forward.
- Owner token: df159-70f397761f07. Lease released at publication, 2026-12-23T22:49:22Z; renewal stopped.
- Baseline pin: research/next 16ab8f1f80e07d4b36c4376aeb911611d374c025 (DF152_COMPLETE DF153_COMPLETE DF154_COMPLETE DF155_COMPLETE
  DF152_DF153_DF154_DF155_INTEGRATED, all leases released), engine blob 3a9ca639dd7df6047f59a6286b6a68e7cbfae909.
- Predecessor slot DF155: COMPLETE, released, published at the pin. No recovery was needed.
- Merged, each READY on that pin with its lease released: DF156 fa3e0e6c, DF157 e0649a74, DF158 00efcf4a.
- Source: 2fc7223de5ac8b7e9af8c965a78ee2ea05142d11, engine blob 6e979bc3fb2b6cc7b3405e43341d73991972dd74; later commits hold only this report.
- Gates: validate.sh fast passed, also on the final engine. validate.sh authority, once, **exit 1**: one test, a defect of the engine, fixed; every test that reaches
  protection sets then passed in both strict lanes; authority as a whole was not run again (README.md, Gates).
- Taken by this group: store feature `packjoin1`; `PROTECT.json` version 2 and the domain field `group`; `<set>/meta/`, `gen-*.zpg`, table magic `ZPT1`; command `archive`, first bytes `zeros3-a`;
  `/_zeros3/v1/repair`; staging prefix `protect-`; section numbers 15n, 16j2, 16k; report fields `joined_packs`, `moved_bytes`, `sets_short_of_the_groups`.
- For the next group: 305 of 3198 tests have no recorded cost, 9.5% against fast's limit of 10%.
- Nothing pending.
