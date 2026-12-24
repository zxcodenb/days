#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT/DaysNSGo"
go tool nsgo build -embed -target ios -output "$ROOT/DaysNSGo/dist"
go tool nsgo build -embed -target ios_simulator -output "$ROOT/DaysNSGo/dist"
