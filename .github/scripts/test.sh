#!/usr/bin/env bash
# Keep the Go test output and surface failures in the check annotations
# even when the full job log isn't available.
set -euo pipefail
log=$(mktemp)
trap 'rm -f "$log"' EXIT
if ! go test -race "$@" 2>&1 | tee "$log"; then
  awk '
    function report() {
      if (!failed) return
      gsub(/%/, "%25", details)
      gsub(/\r/, "", details)
      gsub(/\n/, "%0A", details)
      print "::error::" details
      failed = 0
    }
    /^--- FAIL:|^panic:|^WARNING: DATA RACE|^# / {
      report()
      failed = 1
      details = ""
    }
    failed && length(details) < 1500 { details = details $0 "\n" }
    /^FAIL[[:space:]]/ { report(); print "::error::" $0 }
    END { report() }
  ' "$log"
  exit 1
fi
