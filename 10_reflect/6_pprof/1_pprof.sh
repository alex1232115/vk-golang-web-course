#!/bin/sh
set -eu

curl -fsS 'http://127.0.0.1:8080/debug/pprof/heap' -o mem.out
curl -fsS 'http://127.0.0.1:8080/debug/pprof/profile?seconds=5' -o cpu.out

go tool pprof -svg -alloc_objects mem.out > mem.svg
go tool pprof -svg cpu.out > cpu.svg
