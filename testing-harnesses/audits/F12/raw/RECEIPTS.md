# F12 receipts

- Source: `e8e86c5`, zeros3.go sha256 `cf34fd574fb447731e8bb315b11fffa29d4a3516813ba5b5a253e2b3abedc9e7`
  (133,158 lines; identical to the qualified `fcc250c`).
- Toolchain `go1.27.0 linux/amd64`; host 4 vCPU Intel Xeon @ 2.10GHz, 15 GiB RAM, ext4 temp
  directories, kernel 6.18.44, open-file limit 20,000. Cloud container shared with the F11 audit
  session (co-located; CPU time and bytes read reported, wall time indicative only).
- Test binaries (local, not committed; rebuild with REPRODUCE.md):
  - f12.test `098d744c5cfd29231f480681734f0d569bb2ec2e304d97269fc77c6c39933f2e`: e8e86c5 + slice overlay; slice/pilot.jsonl, slice/scale.jsonl.
  - f12.test `d1429047a3ef750c104bf994fc39c7e6815d448fdb6aaca5b30fd41ed1858f25`: same plus the profile switch; slice/profile/.
  - f12b.test `ad73fc0ec0483987d1688b8dc0b98a99c71bf26aef4fba2b92e027f3ef61be32`: e8e86c5 + close overlay; lifecycle/close_remote_unpatched.log.
  - f12p.test `fa6dc33ccc74733187164eecc40e7ae27e2f0d730562a6a58042a503caefa989`: e8e86c5 + F12-001.patch + slice overlay; patch001/scale_patched.jsonl.
- `go test` runs (determinism.log, lifecycle/diskcache_handles*.log, patch00*/): built by `go test`
  in the worktree named in each patch section or in REPRODUCE.md.
- Outcomes kept as observed: patch002/before.log and patch004/before.log are the expected FAILs on
  the unpatched source; opt-in scale and bench tests SKIP in focused runs (patch001/focused.log);
  full suite NOT RUN.
