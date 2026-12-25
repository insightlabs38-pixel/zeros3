# Independent #284 / 1374 native S3 HEAD byte range compatibility
Exact DF187 owner engine3ffafc0f1eff5536af3eed923a7f96b7bd604fae. Satisfiable simple HEAD range returns HTTP200 with adjusted Content-Length only, no body and no Content-Range; unsatisfiable returns416. Existing malformed/multiple range behavior and ETag precondition precedence preserved. Native ordinary empty/nonempty and structured tree cases plus 64 concurrent HEAD/GET against a wide 1MiB source, exact bytes preserved. Final normal/race and producer guard pass, exact no-fuzz patch replay. Initial holdout test build unused import error corrected and preserved, no source change from that correction. No full authority gate or cumulative claim.


Exact original historical artifact sha256: 4c033af607c3e34c51678956796de7f79e26dcf0b391f577ee0bdd530882060a. Independent study or checkpoint; not a cumulative patch.
