#!/bin/sh
set -eu

version=1.16.2
pool=https://download.zerotier.com/debian/trixie/pool/main/z/zerotier-one

cd "$(dirname "$0")"
rm -rf build dist/zerotier.zip
mkdir -p build/zip dist

add() {
	arch=$1 goarch=$2 sha256=$3
	deb=zerotier-one_${version}_$arch.deb
	mkdir -p "build/$arch" "build/zip/$arch"
	curl -fsSL --retry 5 --retry-all-errors --connect-timeout 30 -o "build/$arch/$deb" "$pool/$deb"
	echo "$sha256  build/$arch/$deb" | shasum -a 256 -c -
	(cd "build/$arch" && ar x "$deb" data.tar.xz && tar -xJf data.tar.xz ./usr/sbin/zerotier-one ./usr/share/doc/zerotier-one/copyright)
	cp "build/$arch/usr/sbin/zerotier-one" "build/zip/$arch/"
	CGO_ENABLED=0 GOOS=linux GOARCH=$goarch GOARM=7 go build -trimpath -ldflags='-s -w' -o "build/zip/$arch/aircast-zerotier" ./cmd/aircast-zerotier
}

add arm64 arm64 e6c71707d8db57dd9bc6d6a4d5d5b8343ad244f48ff1ebd288f5f588fbdb10a4
add armhf arm 305a14c40b7bb5046000d29861b34b53ee201de72c0934e1d91b031ecfd4c5e2

cp build/arm64/usr/share/doc/zerotier-one/copyright build/zip/zerotier-one.copyright
cp extension.json openapi.json icon.svg build/zip/
(cd build/zip && zip -q -r ../../dist/zerotier.zip .)
