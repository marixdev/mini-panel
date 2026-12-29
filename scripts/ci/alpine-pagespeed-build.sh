#!/bin/sh
# Experimental native build probe only; never installs any panel module.
set -eu
test "$(uname -m)" = "$EXPECT_MACHINE"
cat /etc/os-release
apk add --no-cache bash build-base linux-headers openjdk21-jdk python3 unzip zip git \
  curl ca-certificates clang lld binutils file patch cmake ninja make m4 perl \
  autoconf automake libtool pkgconf bison flex nasm yasm rsync \
  nginx=1.30.9-r0 nginx-mod-dev=1.30.9-r0 pcre2-dev openssl-dev zlib-dev
if apk info -e gcompat || apk info -e glibc; then
  echo "Refusing glibc compatibility layer"
  exit 1
fi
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

mkdir -p /work/bazel /work/pagespeed
cd /input
sha256sum -c SHA256SUMS
cd /work/bazel
unzip -q /input/bazel-dist.zip
# Bazel 8 still refers to glibc large-file aliases. Linux musl off_t and stat
# are already 64-bit on both target architectures. Adapt only the known sites;
# if the source layout changes, stop rather than silently applying half a patch.
python3 - <<'PY'
from pathlib import Path
def replace(path, old, new):
    p = Path(path)
    s = p.read_text()
    if s.count(old) != 1:
        raise SystemExit("unexpected bootstrap source: " + path)
    p.write_text(s.replace(old, new, 1))
replace("src/main/native/unix_jni.h", "typedef struct stat64 portable_stat_struct;", "typedef struct stat portable_stat_struct;")
replace("src/main/native/unix_jni.h", "#define portable_stat ::stat64", "#define portable_stat ::stat")
replace("src/main/native/unix_jni.h", "#define portable_lstat ::lstat64", "#define portable_lstat ::lstat")
replace("src/main/native/unix_jni_linux.cc", "return fstatat64(dirfd, name, statbuf, flags);", "return fstatat(dirfd, name, statbuf, flags);")
replace("src/tools/singlejar/port.h", 'static_assert(sizeof(off64_t) == 8', '#if defined(__linux__) && !defined(__GLIBC__)\ntypedef off_t off64_t;\n#endif\nstatic_assert(sizeof(off64_t) == 8')
PY
export JAVA_HOME=/usr/lib/jvm/java-21-openjdk
test -x "$JAVA_HOME/bin/javac"
export EXTRA_BAZEL_ARGS="--jobs=2 --java_runtime_version=local_jdk --tool_java_runtime_version=local_jdk"
export EMBED_LABEL=8.8.1
bash ./compile.sh
test -x output/bazel
install -m 0755 output/bazel /usr/local/bin/bazel
bazel --version
test "$(bazel --version)" = "bazel 8.8.1"
echo ALPINE_PAGESPEED_BAZEL_PASS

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
export NGINX_PATH=/work/nginx CC=clang CXX=clang++
# First attempt at upstream native dependency/build graph. The remote Java or
# prebuilt protobuf toolchains may need further musl-specific porting.
bazel --output_user_root=/work/ps-bazel build \
  --config=clang -c opt --jobs=2 \
  --java_runtime_version=local_jdk --tool_java_runtime_version=local_jdk \
  --repo_env=CC=clang --repo_env=CXX=clang++ --repo_env=NGINX_PATH=/work/nginx \
  //pagespeed/nginx:ngx_pagespeed_module.so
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
