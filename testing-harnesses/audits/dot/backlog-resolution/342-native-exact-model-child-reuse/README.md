# 342: Reuse an already-proven exact model tensor child
Owner DF147 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de, zeros3.go de6605d6d733d87d1abbf3f839be305e9b36b86d. Independent native patch candidate 06eea3a0ce1c5ddf80e23d1c5249dfa1292abe7f. At existing selected-base construction, native streamed plaintext SHA is computed exactly as before. When it equals the selected base plaintext SHA, reuse the digest-named child rather than creating a new model XOR representation of the same exact tensor with all-zero residual. Root's ordinary closure/whole proof unchanged; selected base still decoded through native bounded path; no claim of encoder work savings (zero residual may still be written before decision). New root uses existing wire grammar and can be read by owner decoder. All-changed controls unchanged in representation shape and closure; initial eight stock/candidate panels exact. Genuine ERSST F32 and NCEP I16 data wrapped in controlled safetensors histories. Unique stable children and model dependency hops both 3→1, logical representation closure 3411675→3149101 B, settled retained pack −648 B, root metadata smaller. All-pack bytes roughly neutral because stage/metadata churn and orphan material; no major physical space claim.
Earlier initial and cold panels used default CDC on reopen; they are retained, not advertised as representation performance. Corrected Prefer-mode panels explicitly disable window cache, count actual native range reads, prove no fallbacks and verify all bytes; separate paired349 test-only switch in same binary on two real native isolated stores supplies robust paired range CPU evidence (four opposite-order paired comparisons per size, 32 cold ranges per arm).
| family | requested size | baseline median CPU | reuse median CPU |
|---|---:|---:|---:|
| ERSST | 4 KiB | 65.234 ms | 46.225 ms |
| ERSST | 64 KiB | 87.749 ms | 51.325 ms |
| NCEP | 4 KiB | 99.628 ms | 46.985 ms |
| NCEP | 64 KiB | 141.432 ms | 91.628 ms |
The pair is not a server-wide GET benchmark or storage reduction claim. Exact native independent source and all controls, post-delete history prune and physically placed authority archive, reopen and full proof; no new retention policy or representation format. Replay patch with zero fuzz on exact owner source. Fixture root specified by ZEROS3_BACKLOG_251_ROOT. Original, cold, and corrected mode test source are independently preserved in candidate; copy mode-test.txt to the test filename for the focused corrected test. Candidate compiled identity test runs in candidate source directory.

Focused race: all six corrected native Prefer-mode panels and compiled DF45 producer identity passed, 321.27 s + 45.23 s on this constrained host. Exact owner patch replay matched candidate byte for byte and git blob. Accepted independently (#106); remote publication remains pending, not claimed as committed to audit/dot.


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 abc8e23173379bd64b2102db8df774f1f2cdb6bcf888f9937cf3a4e432bb325e, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.

The standalone native.patch is the same exact original patch as candidate/native.patch in the evidence archive.
