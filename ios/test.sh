#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
xcodegen generate
id=$(xcrun simctl list devices available -j | python3 -c 'import json,sys
print(next(d["udid"] for devices in json.load(sys.stdin)["devices"].values() for d in devices if d["name"].startswith("iPhone")))')
xcodebuild test -scheme Salmon -project Salmon.xcodeproj -destination "platform=iOS Simulator,id=$id" CODE_SIGNING_ALLOWED=NO
