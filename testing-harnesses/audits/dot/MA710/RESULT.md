# MA710: native race check for the hosted-first retry audit

After publishing the hosted MA709 model, attached the cloud computer only for native qualification. Reused exact DF61-derived MA708 diagnostic source (embedded source SHA-256 `6419821916674bbf9a49ee737fd2b4555504666e64397b2c7a8d5348c915e124`). A race-enabled build took 54.386 s; the selected tests took 2.020 s wall. Three repeats of two signed simultaneous deletes both produced 204 and no rejected key. No race reports. No stale-release retry, repeated ENOSPC remains bounded, and all MA705 signed reserve paths passed. Outputs retain exact reopened-object checks for the signed MA705 cases.

No full suite, clean producer reseal, native mixed-transport concurrency, or multi-process qualification claimed. This does not select the retry candidate for integration or revise the separate DF60 qualified orphan-reclaim patch. Publication is via the existing verified audit branch connector.
