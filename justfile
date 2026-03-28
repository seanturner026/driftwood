_default:
  just --list --alias-style left --list-heading ''

set quiet

# go
# -------------------------------------------------------------------
alias b := build
[doc("build driftwood binary")]
[group('go')]
build:
  go build -o bin/driftwood ./cmd/driftwood/

alias r := run
[doc("run driftwood")]
[group('go')]
run *args:
  go run ./cmd/driftwood/ {{ args }}

alias t := tidy
[doc("tidy go modules")]
[group('go')]
tidy:
  go mod tidy

