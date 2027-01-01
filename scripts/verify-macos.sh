#!/bin/sh
# Check that macOS accepts the programs inside signed release archives.
# Usage: scripts/verify-macos.sh ARCHIVE.tar.gz...
#
# Needs macOS and no secrets. It asks macOS itself, not the tool that signed them,
# and starts each program, since a signature can also stop one from running.
set -eu

[ "$#" -gt 0 ] || { echo "usage: $0 ARCHIVE.tar.gz..." >&2; exit 2; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

for archive in "$@"; do
    rm -rf "$work/files"
    mkdir "$work/files"
    tar -xzf "$archive" -C "$work/files" --strip-components 1
    program="$work/files/ntduckbox"
    codesign --verify --strict "$program"
    # Apple can take a moment to answer for a program that it has just accepted.
    try=1
    until codesign --verify --check-notarization -R=notarized "$program"; do
        [ "$try" -lt 6 ] || exit 1
        try=$((try + 1))
        sleep 10
    done
    "$program" </dev/null
    echo "macOS accepts and starts the program in $archive"
done
