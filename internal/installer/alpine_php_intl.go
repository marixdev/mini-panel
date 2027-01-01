package installer

import (
    "fmt"
    "runtime"
)

// The ABI-matched intl add-ons are independently hashed. They are installed
// into existing source runtimes without replacing the PHP binary or its config.
var alpineSourceIntlPins = map[string]string{
    	"8.1/amd64": "a97af88d2df119a35e91359e2282f27248acc6f85b73fdd02d607ed5515a285c",
	"8.1/arm64": "0bd762450241a8acbe4a94beb18d7ea091b4dac014fe024a339d4f17a932efa5",
	"8.2/amd64": "83132943d920188ea7d8a395049a32e848da58545681a5af9cbab42b2c0f4e03",
	"8.2/arm64": "12fdfe49aaf12f4b8326195eea98239752867eb3b79dee9f945f3e97140e9058",
}

const alpineSourceIntlURL = "https://github.com/marixdev/mpn-packages/releases/download/alpine-php-intl-3.25-rc1/"

func AlpineSourceIntlStep(v string) (Step, error) {
    key := v + "/" + runtime.GOARCH
    pin, ok := alpinePHPSourcePins[key]
    sum := alpineSourceIntlPins[key]
    if !ok || sum == "" {
        return Step{}, fmt.Errorf("Alpine source PHP %s has no verified intl add-on for %s", v, runtime.GOARCH)
    }
    url := alpineSourceIntlURL + "php-" + pin.version + "-alpine3.25-" + runtime.GOARCH + "-intl.so"
    return Step{Name: "Install verified PHP intl add-on", Actions: []Action{
        Run("sh", "-ec", alpineSourceIntlInstall, "mpn-alpine-intl", v, pin.version, url, sum),
    }}, nil
}

const alpineSourceIntlInstall = `set -eu
version=$1; full=$2; url=$3; sum=$4
prefix=/opt/mpn/php/$version
php=$prefix/bin/php
fpm=$prefix/sbin/php-fpm
test -d "$prefix" && test ! -L "$prefix"
test "$( "$php" -r 'echo PHP_VERSION;' )" = "$full"
if "$php" -r 'exit(extension_loaded("intl") && class_exists("IntlDateFormatter") ? 0 : 1);'; then exit 0; fi
apk add --no-cache icu-libs icu-data-full
tmp=$(mktemp -d "$prefix/.intl.XXXXXXXX")
module=$prefix/lib/mpn-intl.so
ini=$prefix/etc/conf.d/20-mpn-intl.ini
moved=0
success=0
cleanup() {
    if [ "$moved" = 1 ] && [ "$success" = 0 ]; then rm -f "$ini" "$module"; fi
    rm -rf "$tmp"
}
trap cleanup EXIT
test ! -e "$module" && test ! -L "$module"
test ! -e "$ini" && test ! -L "$ini"
curl -fsSL --retry 3 --proto '=https' --proto-redir '=https' "$url" -o "$tmp/intl.so"
printf '%s  %s\n' "$sum" "$tmp/intl.so" | sha256sum -c -
"$php" -d "extension=$tmp/intl.so" -r 'exit(extension_loaded("intl") && class_exists("IntlDateFormatter") ? 0 : 1);'
moved=1
install -m 0644 -o root -g root "$tmp/intl.so" "$module"
printf 'extension=%s\n' "$module" > "$tmp/intl.ini"
install -m 0644 -o root -g root "$tmp/intl.ini" "$ini"
"$php" -r 'exit(extension_loaded("intl") && class_exists("IntlDateFormatter") ? 0 : 1);'
"$fpm" -t
success=1
`
