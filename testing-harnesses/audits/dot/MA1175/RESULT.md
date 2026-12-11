# MA1175: both independent patches compile for Linux amd64 and arm64

Each exact stamped MA1173 and MA1174 source matched its zero-fuzz
reconstruction before building. Go 1.27.0 with CGO disabled successfully
built each as a standalone single-file executable for Linux amd64 and
arm64. The four checks verified build metadata and recorded artifact
SHA-256. No arm64 execution, combined-stack qualification or new
performance result. The logs normalize workspace paths to binary names.
