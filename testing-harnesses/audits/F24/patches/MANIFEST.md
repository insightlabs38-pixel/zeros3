# F24 patches

Nothing here is integrated. Base for every file: `a43758fb9a605e0da132f2e5d9fc9589ea12a7dc` (DF49 close),
`zeros3.go` sha256 `125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f`.
`git apply --check` was rerun at close on a pristine detached worktree of the base: every file below
applies (M1 on top of the F24-001 patch); receipt raw/tests/p49/apply-check-close.txt (13:56Z).

## Candidate fix

| file | sha256 | scope |
|---|---|---|
| F24-001-versionid-refusal.patch | b7e426e21cc2647cc91010a651be85eff4862af6ad7ce1c32e0e6a3b5b3edda5 | `zeros3.go` (dispatch check in `Server.ServeHTTP` + source-map line shift) and `zeros3_test.go` (`TestObjectVersionIDQueryRefused`); 2 files, +103/-40 |
| F24-001-versionid-refusal.logic-only.patch | ec833ef99f773bbd2d575003929c3edd40d699f8fedf179585529570b81e3f6d | the same check and test without the source-map shift (+63/-0), for heads whose map moved |
| tocshift.py | - | regenerates the source-map line numbers after the insertion (validate.sh checks them) |

Behaviour: a single-object GET, HEAD or DELETE whose query names `versionId` with a value other than empty or
`null` (or names it twice) gets 400 InvalidArgument ("ZeroS3 does not support addressing a specific object
version ..."; HEAD status only). `null` still names the current object, as DeleteObjects already treats it.
Copy-source and DeleteObjects refusals are unchanged.

Before/after (raw/vid49.txt, raw/vidprune/vidprune.txt vs vidprune-patched.txt): baseline DELETE
?versionId=nonexistent-0000 -> 204 and the object is gone for good after the next passes; patched -> 400 and
the object survives 4 pruning passes.

Tests on the patched tree (raw/tests/p49/, go1.27.0): `go vet` rc 0; targeted
`TestObjectVersionIDQueryRefused|TestDF39|TestDF48|TestDF49|TestFB01R|TestDF38` ok 34.9 s; `TestAuthority`
ok 174.5 s; `scripts/validate.sh vectors fast`: run 1 FAIL in fast (source-map entries 16-28 no longer
pointed at section dividers; the map had not been shifted), run 2 after tocshift.py PASS (vectors 58 s,
fast 92 s). The receipts directly under raw/tests/ (outside p49) do not record which tree they ran on, so
they are kept as history and not counted as patch evidence.

Applicability: on the DF50 close `75e1846b` (research/next tip at 13:52Z) the logic-only patch applies and the
full patch does not (source-map hunk); raw/tests/p49/apply-check-df50.txt. Not tested on DF50.

Missing production gates: race on the touched path (dispatch only, no shared state: not run), Q1 root and
both authority lanes on the integration head, real SDK replay (boto3 or aws-sdk-go) of version-addressed calls.

## Counterexample mutants (unsafe, scratch only, never apply outside a disposable worktree)

| file | sha256 | removes | caught by |
|---|---|---|---|
| mutants/M1.diff | bd43deebb36bf591f9c672a2015ad8bce91c31fc642f475d128c4e566ebca509 | the F24-001 refusal (applies on the patched tree) | TestObjectVersionIDQueryRefused FAIL |
| mutants/M2.diff | 8d94f28224251d2d6e3409b40c65c191a8c88a94ae98ab5cdcc53253a9de1623 | frame CRC checks in scanJournalRange and journalGroupFrames | missed by the frozen case; 217/251 positions in the post-freeze sweep (F24-012) |
| mutants/M3.diff | 757c0f47ca85892814b89305e20be299c5ade6dd49e76cb90594aa256fa72a84 | the fsync after a group's write in appendFrames (moved before the write) | power model: 9 of 18 images lose acknowledged writes |
| mutants/M4.diff | 9cc18a3702f9d5388f1b1e93c1d35fd45f3a36da402674eb68ad873c65c25448 | registry digest refusal in remoteCollect | registry-garbage and wrong-repository delete payload |
| mutants/M5.diff | d1146f938560b24d97ab902edaa35433b7b8cd3927d8c8a84a6439e22cc04b20 | explicit/scheduled distinction in passWith (explicit pass reuses the memo) | 8 of 9 damage rows delete before detecting |
