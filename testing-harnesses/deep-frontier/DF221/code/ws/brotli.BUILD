load(":dist.bzl", "dist")

package(default_visibility = ["//visibility:public"])

cc_library(
    name = "brotlicommon",
    srcs = glob(["c/common/*.c"]),
    hdrs = glob(["c/common/*.h", "c/include/brotli/*.h"]),
    includes = ["c/include"],
)

cc_library(
    name = "brotlidec",
    srcs = glob(["c/dec/*.c"]),
    hdrs = glob(["c/dec/*.h"]),
    deps = [":brotlicommon"],
)

cc_library(
    name = "brotlienc",
    srcs = glob(["c/enc/*.c"]),
    hdrs = glob(["c/enc/*.h"]),
    linkopts = ["-lm"],
    deps = [":brotlicommon"],
)

cc_binary(
    name = "brotli",
    srcs = ["c/tools/brotli.c"],
    deps = [":brotlidec", ":brotlienc"],
)

dist(
    name = "dist",
    srcs = [":brotli", ":brotlienc", ":brotlidec", ":brotlicommon"] + glob(["c/include/brotli/*.h"]),
)
