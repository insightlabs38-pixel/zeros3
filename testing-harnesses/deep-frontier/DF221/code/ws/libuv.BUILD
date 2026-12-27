load(":dist.bzl", "dist")

package(default_visibility = ["//visibility:public"])

UNIX = ["async", "core", "dl", "fs", "getaddrinfo", "getnameinfo", "loop-watcher", "loop", "pipe", "poll", "process",
        "random-devurandom", "signal", "stream", "tcp", "thread", "tty", "udp", "proctitle", "linux", "procfs-exepath",
        "random-getrandom", "random-sysctl-linux"]

DEFINES = ["-D_GNU_SOURCE", "-D_POSIX_C_SOURCE=200112", "-D_FILE_OFFSET_BITS=64", "-D_LARGEFILE_SOURCE"]

cc_library(
    name = "uv",
    srcs = glob(["src/*.c", "src/*.h", "src/unix/*.h"], exclude = ["src/win/**"]) + ["src/unix/%s.c" % n for n in UNIX],
    hdrs = glob(["include/**/*.h"]),
    copts = DEFINES + ["-Isrc", "-Wno-unused-parameter"],
    includes = ["include"],
    linkopts = ["-lpthread", "-ldl", "-lrt"],
)

cc_library(
    name = "uv_text", # sources that tests include as text
    textual_hdrs = glob(["src/*.c", "src/*.h"]),
)

cc_binary(
    name = "uv_run_tests",
    srcs = glob(["test/*.c", "test/*.h"], exclude = ["test/benchmark-*", "test/run-benchmarks.c", "test/runner-win.*", "test/test-list.h"]) + ["test/test-list.h"],
    copts = DEFINES + ["-Wno-unused-parameter"],
    deps = [":uv", ":uv_text"],
)

dist(
    name = "dist",
    srcs = [":uv_run_tests", ":uv"] + glob(["include/uv/*.h", "include/uv.h"]),
)
