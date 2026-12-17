# DF81 state

- Owner token: released
- Role: DF81 contributor (similarity discovery, option generation, matcher and trial pricing). Integrator: DF80 (research/df80-81-integration).
- Baseline: research/next 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1 (DF79_COMPLETE)
- Lease: released (DF81_COMPLETE)
- Checkpoint: DF81_COMPLETE DF80_DF81_INTEGRATED. DF81_READY candidate 515897daa665c1381ee3d33d9e34c371ec156684 integrated by DF80 with DF80_READY candidate f0cf7552 on research/df80-81-integration; validated once on the frozen tree b285df1b8 (see DF80/raw/validation.txt) and published to research/next.
- Integrator notes: zeros3.go §16 delta envelopes (xdEncOpts gains full and lay; xdEncodeOpsPol fills lay; xdEncodeExt wraps the new xdEncodeFramed; xdResidProgram also returns its ops; xdFramePayload gains lean and returns the chosen ops; the ZW3 segment coder calls it with lean false) and §16e1/16e2 graph (layoutDelta and deltaOpt take frame copies; rgTrial.copies; memOptsPar and the discovery encoder set lay). Producer sums 'O'/'P' changed: regenerate rgProducerSums and rgProducerSource from the combined source (ZEROS3_PRODUCER_UPDATE=1 TestDF45ProducerIdentity), and the source map (toc_check) if lines move. DF80 interaction: trial layouts come from in-memory encoder output and never read through the remote path; base loads, the authProveContext proof decode and cached 'L' layouts read as before. New test file: zeros3_df81_test.go (not env-gated).
- Remaining: none (future work in IDEAS.md).
