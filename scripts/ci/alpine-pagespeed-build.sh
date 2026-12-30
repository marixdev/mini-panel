#!/bin/sh
# Experimental native build probe only; never installs any panel module.
set -eu
test "$(uname -m)" = "$EXPECT_MACHINE"
cat /etc/os-release
apk add --no-cache bash build-base linux-headers openjdk21-jdk python3 unzip zip git \
  curl ca-certificates clang lld binutils file patch cmake ninja make m4 perl \
  autoconf automake libtool pkgconf gperf bison flex nasm yasm rsync \
  nginx=1.30.9-r0 nginx-mod-dev=1.30.9-r0 pcre2-dev openssl-dev zlib-dev
if apk info -e gcompat || apk info -e glibc; then
  echo "Refusing glibc compatibility layer"
  exit 1
fi
gperf --version
cmake --version
ninja --version
make --version
pkg-config --version
nginx -V
clang++ --version
java -version
# Check C++20 and PIC on the actual musl target before the expensive bootstrap.
cat > /tmp/probe.cc <<'CPP'
#include <span>
#include <thread>
extern "C" int probe() {
  int values[] = {1, 2};
  std::span<int> s(values);
  std::jthread worker([]{});
  return s[0] + s[1];
}
CPP
clang++ -std=c++20 -fPIC -shared -pthread -o /tmp/probe.so /tmp/probe.cc
readelf -d /tmp/probe.so
if readelf -d /tmp/probe.so | grep -Eq 'libc\.so\.6|ld-linux'; then exit 1; fi
echo ALPINE_PAGESPEED_TOOLCHAIN_PASS

export JAVA_HOME=/usr/lib/jvm/java-21-openjdk
test -x "$JAVA_HOME/bin/javac"
sh /bootstrap.sh
mkdir -p /work/pagespeed

# The real Alpine nginx source/configuration, not a glibc nginx source tarball.
cp -a /usr/src/nginx-1.30.9 /work/nginx
cd /work/nginx
nginx -V 2>&1 | python3 -c 'import sys, shlex
line=next(x for x in sys.stdin if x.startswith("configure arguments: "))
for a in shlex.split(line.split(": ",1)[1]):
    if not a.startswith(("--add-", "--with-cc-opt=", "--with-ld-opt=", "--with-perl_modules_path=")) and not a.endswith("=dynamic") and not a.startswith(("--with-mail", "--with-stream")):
        print(a)
' >/tmp/nginx-args
bash -ec 'mapfile -t args < /tmp/nginx-args; ./configure "${args[@]}"'
test -f objs/ngx_auto_config.h
cp -a /source/. /work/pagespeed/
cd /work/pagespeed
# The pinned upstream Bazel nginx header target includes HTTP/3 headers in
# its glob but not in its include path, and omits QUIC headers entirely.
# Alpine's nginx has HTTP/3 enabled. Keep that ABI and declare the real
# source headers in the sandbox rather than suppressing NGX_HTTP_V3.
test -f /work/nginx/src/event/quic/ngx_event_quic.h
test -f /work/nginx/src/http/v3/ngx_http_v3.h
grep -Eq '^#define NGX_HTTP_V3[[:space:]]+1' /work/nginx/objs/ngx_auto_config.h
python3 - <<'PY'
from pathlib import Path
p = Path("bazel/nginx.BUILD")
s = p.read_text()
def insert_once(old, new):
    global s
    if s.count(old) != 1:
        raise SystemExit("unexpected pinned nginx header target: " + old)
    s = s.replace(old, new, 1)
insert_once('        "src/event/modules/*.h",', '        "src/event/modules/*.h",\n        "src/event/quic/*.h",')
insert_once('        "src/http/v2",', '        "src/http/v2",\n        "src/http/v3",')
insert_once('        "src/event/modules",', '        "src/event/modules",\n        "src/event/quic",')
p.write_text(s)
# Alpine nginx development dependencies expose optional compression libs.
# Match upstream's explicit macOS/reference curl feature set so its
# static archive does not acquire undeclared host-library references.
p = Path("bazel/BUILD")
s = p.read_text()
old = '            "CURL_USE_OPENSSL": "ON",\n            "OPENSSL_INCLUDE_DIR": "$$EXT_BUILD_DEPS/include",'
new = '            "CURL_USE_OPENSSL": "ON",\n            "CURL_BROTLI": "OFF",\n            "CURL_ZSTD": "OFF",\n            "USE_NGHTTP2": "OFF",\n            "USE_LIBIDN2": "OFF",\n            "OPENSSL_INCLUDE_DIR": "$$EXT_BUILD_DEPS/include",'
if s.count(old) != 1:
    raise SystemExit("unexpected pinned curl configuration")
p.write_text(s.replace(old, new, 1))
PY
# Compile an actual C++ consumer of the nginx Bazel target before AV1 and
# thousands of PageSpeed sources. The source lives outside the upstream
# *.cc glob, so it is not linked into the real PageSpeed module.
mkdir -p pagespeed/nginx/mpn_ci
cat >pagespeed/nginx/mpn_ci/headers.cc <<'CPP'
extern "C" {
#include <ngx_http.h>
}
#if !NGX_HTTP_V3
#error "HTTP/3 configuration missing from the nginx header target"
#endif
static_assert(sizeof(ngx_http_request_t) > 0);
CPP
cat >>pagespeed/nginx/BUILD <<'BAZEL'

cc_library(
    name = "mpn_nginx_header_probe",
    srcs = ["mpn_ci/headers.cc"],
    deps = ["@nginx//:nginx"],
)
BAZEL
# NASM 3 supports -Ox but no longer lists it in -hf. The pinned upstream
# libaom still checks the help text. Prove the actual assembler operation
# first, then apply the same narrow workaround upstream uses for resolute.
if [ "$EXPECT_MACHINE" = x86_64 ]; then
  nasm -v
  printf 'bits 64\nglobal probe\nsection .text\nprobe:\n  mov eax, 0\n  ret\n' >/tmp/nasm-probe.asm
  nasm -Ox -f elf64 -o /tmp/nasm-probe.o /tmp/nasm-probe.asm
  test -s /tmp/nasm-probe.o
  echo ALPINE_PAGESPEED_NASM_PROBE_PASS
  nasm -hf >/tmp/nasm-help 2>&1 || true
  if ! grep -Fq -- '-Ox' /tmp/nasm-help; then
    python3 - <<'PY'
from pathlib import Path
import json
p = Path("bazel/repositories.bzl")
s = p.read_text()
old = '        commit = AOM_COMMIT,\n        build_file_content = _ALL_SRCS_BUILD_FILE,'
if s.count(old) != 1:
    raise SystemExit("unexpected pinned aom repository definition")
path = "build/cmake/aom_optimization.cmake"
cmd = """grep -Fq 'MATCHES "-Ox"' %s && sed -i 's/MATCHES "-Ox"/MATCHES ".*"/' %s""" % (path, path)
new = old + "\n        patch_cmds = [" + json.dumps(cmd) + "],"
p.write_text(s.replace(old, new, 1))
PY
    echo ALPINE_PAGESPEED_NASM_HELP_WORKAROUND
  fi
fi
export NGINX_PATH=/work/nginx CC=clang CXX=clang++
# Use APK-native host tools rather than rules_foreign_cc's prebuilt Linux
# archives (their glibc dynamic loader is not available on Alpine). Explicit
# extra_toolchains have priority over the registered binary defaults.
set -- --config=clang -c opt --jobs=2 --verbose_failures \
  --java_runtime_version=local_jdk --tool_java_runtime_version=local_jdk \
  --repo_env=CC=clang --repo_env=CXX=clang++ --repo_env=NGINX_PATH=/work/nginx \
  --extra_toolchains=@rules_foreign_cc//toolchains:preinstalled_cmake_toolchain \
  --extra_toolchains=@rules_foreign_cc//toolchains:preinstalled_ninja_toolchain \
  --extra_toolchains=@rules_foreign_cc//toolchains:preinstalled_make_toolchain \
  --extra_toolchains=@rules_foreign_cc//toolchains:preinstalled_m4_toolchain \
  --extra_toolchains=@rules_foreign_cc//toolchains:preinstalled_pkgconfig_toolchain \
  --extra_toolchains=@rules_foreign_cc//toolchains:preinstalled_autoconf_toolchain \
  --extra_toolchains=@rules_foreign_cc//toolchains:preinstalled_automake_toolchain
# Verify header paths and the actual configured HTTP/3 headers in Bazel's
# sandbox before attempting the long dependency graph.
bazel --output_user_root=/work/ps-bazel build "$@" //pagespeed/nginx:mpn_nginx_header_probe
echo ALPINE_PAGESPEED_NGINX_HEADER_PROBE_PASS
# Fail early on the previously failing AV1 dependency instead of waiting for
# thousands of unrelated C++ compile actions. Bazel reuses its outputs for
# the subsequent full module build.
bazel --output_user_root=/work/ps-bazel build "$@" //pagespeed/kernel/image:aom
echo ALPINE_PAGESPEED_AOM_PASS
bazel --output_user_root=/work/ps-bazel build "$@" //pagespeed/nginx:ngx_pagespeed_module.so
so=bazel-bin/pagespeed/nginx/ngx_pagespeed_module.so
test -s "$so"
readelf -h "$so"
readelf -d "$so"
# Capture actual undefined external symbols for diagnosing any remaining
# dependency or nginx ABI failure; nginx -t is still the mandatory gate.
nm -D --undefined-only "$so"
readelf --version-info "$so" >/tmp/versions
cat /tmp/versions
if readelf -d "$so" | grep -Eq 'libc\.so\.6|ld-linux'; then exit 1; fi
if grep -Eq 'GLIBC_[0-9]' /tmp/versions; then
  # Alpine's native AArch64 libgcc can retain two legacy weak unwind
  # symbol versions named GLIBC_2.0. Do not confuse those with a
  # dependency on glibc; prove the exact native provider and symbol
  # binding. All other GLIBC references remain a hard failure.
  test "$EXPECT_MACHINE" = aarch64
  gccso="$(readlink -f "$(gcc -print-file-name=libgcc_s.so.1)")"
  test -f "$gccso"
  apk info --who-owns "$gccso" | grep -E 'libgcc-[0-9]'
  readelf -d "$gccso" | grep -F 'libc.musl-aarch64.so.1'
  if readelf -d "$gccso" | grep -Eq 'libc\.so\.6|ld-linux'; then exit 1; fi
  readelf -W --dyn-syms "$so" >/tmp/ps-symbols
  readelf -W --dyn-syms "$gccso" >/tmp/gcc-symbols
  python3 - <<'PY'
from pathlib import Path
import re
versions = Path("/tmp/versions").read_text()
provider = None
found = False
for line in versions.splitlines():
    m = re.search(r"File: (\S+)", line)
    if m:
        provider = m.group(1)
    m = re.search(r"Name: (GLIBC_\S+)", line)
    if m:
        assert provider == "libgcc_s.so.1" and m.group(1) == "GLIBC_2.0", line
        found = True
assert found, "missing native GCC version provider"
allowed = {"__register_frame_info", "__deregister_frame_info"}
exports = Path("/tmp/gcc-symbols").read_text()
seen = set()
for line in Path("/tmp/ps-symbols").read_text().splitlines():
    if not re.search(r"@GLIBC_[0-9]", line):
        continue
    cols = line.split()
    name, ver = cols[7].split("@", 1)
    assert cols[4] == "WEAK" and cols[6] == "UND" and name in allowed and ver == "GLIBC_2.0", line
    assert any(len(fields := row.split()) >= 8 and fields[6] != "UND"
               and re.fullmatch(re.escape(name) + r"@@?GLIBC_2\.0", fields[7])
               for row in exports.splitlines()), name
    seen.add(name)
assert seen, "missing verified weak GCC symbol references"
PY
  echo ALPINE_PAGESPEED_NATIVE_GCC_VERSION_PASS
fi
# A successful link is not a supported module. Require actual nginx load;
# full ABI relink, HTTP rewrite and panel lifecycle remain separate gates.
printf 'load_module %s;\nevents {}\nhttp {}\n' "$(readlink -f "$so")" >/tmp/nginx-pagespeed.conf
nginx -t -c /tmp/nginx-pagespeed.conf
echo ALPINE_PAGESPEED_NATIVE_BUILD_PASS
