load(":dist.bzl", "dist")

package(default_visibility = ["//visibility:public"])

cc_library(
    name = "cmark",
    srcs = glob(["third_party/cmark/src/*.c", "third_party/cmark/src/*.h", "third_party/cmark/src/*.inc"], exclude = ["third_party/cmark/src/main.c"]),
    hdrs = glob(["third_party/cmark/src/cmark-gfm*.h", "generated/unix/*.h"]),
    copts = ["-Ithird_party/cmark/src", "-Igenerated/unix"],
    includes = ["generated/unix", "third_party/cmark/src"],
)

cc_library(
    name = "extensions",
    srcs = glob(["third_party/cmark/extensions/*.c", "third_party/cmark/extensions/*.h"]),
    hdrs = ["third_party/cmark/extensions/cmark-gfm-core-extensions.h"],
    includes = ["third_party/cmark/extensions"],
    deps = [":cmark"],
)

cc_binary(
    name = "cmark-gfm",
    srcs = ["third_party/cmark/src/main.c"],
    deps = [":cmark", ":extensions"],
)

dist(
    name = "dist",
    srcs = [":cmark-gfm", ":cmark", ":extensions"] + glob(["third_party/cmark/src/cmark-gfm*.h"]),
)
