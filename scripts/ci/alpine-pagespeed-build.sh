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
# Alpine's nginx is built with HTTP/3. The upstream Bazel header-only
# target lists HTTP/3 headers but omits their include directory and the
# QUIC headers entirely. Declare both as sandbox inputs; do not disable
# QUIC or alter nginx's generated ABI configuration.
test -f /work/nginx/src/event/quic/ngx_event_quic.h
test -f /work/nginx/src/http/v3/ngx_http_v3.h
python3 - <<'PY'
from pathlib import Path
p = Path("bazel/nginx.BUILD")
s = p.read_text()
# Patch only the full nginx target used by the PageSpeed module.
changes = [
    ('        "src/event/modules/*.h",', '        "src/event/modules/*.h",\n        "src/event/quic/*.h",'),
    ('        "src/http/v2",', '        "src/http/v2",\n        "src/http/v3",'),
    ('        "src/event/modules",', '        "src/event/modules",\n        "src/event/quic",'),
]
for old, new in changes:
    if s.count(old) != 1:
        raise SystemExit("unexpected pinned nginx BUILD: " + old)
    s = s.replace(old, new, 1)
p.write_text(s)
PY
echo ALPINE_PAGESPEED_QUIC_HEADERS_PATCHED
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
readelf --version-info "$so" >/tmp/versions
if grep -Eq 'GLIBC_[0-9]' /tmp/versions; then exit 1; fi
if readelf -d "$so" | grep -Eq 'libc\.so\.6|ld-linux'; then exit 1; fi
# A successful link is not a supported module. Require actual nginx load;
# full ABI relink, HTTP rewrite and panel lifecycle remain separate gates.
printf 'load_module %s;\nevents {}\nhttp {}\n' "$(readlink -f "$so")" >/tmp/nginx-pagespeed.conf
nginx -t -c /tmp/nginx-pagespeed.conf
echo ALPINE_PAGESPEED_NATIVE_BUILD_PASS
