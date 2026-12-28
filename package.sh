#!/bin/sh
set -eu

deb=zerotier-one_1.16.2_arm64.deb
sha256=e6c71707d8db57dd9bc6d6a4d5d5b8343ad244f48ff1ebd288f5f588fbdb10a4

cd "$(dirname "$0")"
rm -rf build
mkdir -p build dist
curl -fsSL --retry 5 --retry-all-errors --connect-timeout 30 \
	-o "build/$deb" "https://download.zerotier.com/debian/trixie/pool/main/z/zerotier-one/$deb"
echo "$sha256  build/$deb" | shasum -a 256 -c -
(cd build && ar x "$deb" data.tar.xz && tar -xJf data.tar.xz ./usr/sbin/zerotier-one ./usr/share/doc/zerotier-one/copyright)
cp build/usr/share/doc/zerotier-one/copyright build/zerotier-one.copyright
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o dist/aircast-zerotier ./cmd/aircast-zerotier
zip -q -j -FS dist/zerotier.zip extension.json icon.svg dist/aircast-zerotier build/usr/sbin/zerotier-one build/zerotier-one.copyright
