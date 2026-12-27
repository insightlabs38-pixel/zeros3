# A rule whose one output is a directory (a tree artifact): the remote cache keeps it as a Tree blob that names files.
def _dist(ctx):
    out = ctx.actions.declare_directory(ctx.label.name)
    files = ctx.files.srcs
    ctx.actions.run_shell(
        inputs = files,
        outputs = [out],
        command = "\n".join(["set -e", "mkdir -p %s/bin %s/include %s/lib" % (out.path, out.path, out.path)] + [
            "cp %s %s/%s/" % (f.path, out.path, "bin" if f.basename.find(".") < 0 else ("include" if f.extension == "h" else "lib"))
            for f in files
        ] + ["(cd %s && ls -R > MANIFEST)" % out.path]),
        mnemonic = "Dist",
    )
    return [DefaultInfo(files = depset([out]))]

dist = rule(implementation = _dist, attrs = {"srcs": attr.label_list(allow_files = True)})
