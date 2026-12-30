# Native Alpine PageSpeed follow-up

Isolated branch based on the exact RC commit that passed all 14 review
workflows. The previous native musl build passed Bazel, the AV1 dependency
and most of the PSOL graph; both architectures failed while compiling nginx
integration because the pinned upstream `bazel/nginx.BUILD` did not declare
QUIC headers or expose the HTTP/3 include directory. Preserve the Alpine
nginx 1.30.9 HTTP/3 ABI, add the missing Bazel sandbox headers and compile a
small actual C++ header target before the expensive build. The resulting
module still needs ABI/load and live HTTP optimization validation. This is
not an installable release artifact. Keep separate from the tested RC until
the experiment passes.
