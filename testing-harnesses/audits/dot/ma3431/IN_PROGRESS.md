# Native runtime phases complete; architecture builds still queued
The exact 4,096-record signed response and ten ordinary/nine runtime
race groups passed. During this run the active shell had already
loaded the previous helper when the architecture-resume wrapper was
published. It exited before either build with shell status 127
(`run_executable_phase: command not found`). This is an audit tool
boundary, not a failed Go test. Restart uses the now-consistent
scripts and the same phase fingerprints for the completed work.
Do not promote the patch until both Linux builds pass.
