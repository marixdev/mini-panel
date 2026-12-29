#!/bin/sh
# Cache only the native CI tool, never a release binary or a PageSpeed module.
set -eu
mkdir -p /cache
if [ -s /cache/bazel ] && [ -s /cache/SHA256SUMS ]; then
  cd /cache
  sha256sum -c SHA256SUMS
  readelf -h bazel
  if readelf -d bazel | grep -Eq 'libc\.so\.6|ld-linux'; then exit 1; fi
  install -m 0755 bazel /usr/local/bin/bazel
  test "$(bazel --version)" = "bazel 8.8.1"
  echo ALPINE_PAGESPEED_BAZEL_CACHE_HIT
  echo ALPINE_PAGESPEED_BAZEL_PASS
  exit 0
fi
mkdir -p /work/bazel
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
readelf -h output/bazel
if readelf -d output/bazel | grep -Eq 'libc\.so\.6|ld-linux'; then exit 1; fi
install -m 0755 output/bazel /usr/local/bin/bazel
bazel --version
test "$(bazel --version)" = "bazel 8.8.1"
cd /cache
cp /usr/local/bin/bazel bazel
sha256sum bazel > SHA256SUMS
sha256sum -c SHA256SUMS
echo ALPINE_PAGESPEED_BAZEL_PASS

