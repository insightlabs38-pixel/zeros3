# MA4072: resume the verified ext4 kind-8 comparison

The old attempt correctly refused every store on tmpfs. A parent
`t.Setenv("TMPDIR", ...)` does not determine directories when the test
harness execs the binary with an existing private test temp directory
override. Instantiate each authLab with a directory from explicit
`os.MkdirTemp(storeTmp, "store-")` instead. Recheck the actual opened
store's filesystem and retain the refusal receipt. Continue unrelated
native stages; this alias retries the same two incomplete phases.
