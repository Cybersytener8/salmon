#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
[[ $APPLE_TEAM_ID =~ ^[A-Z0-9]{10}$ && $BUNDLE_ID =~ ^[a-zA-Z0-9.-]+$ ]]
[[ $ASC_KEY_ID =~ ^[A-Z0-9]+$ && $ASC_ISSUER_ID =~ ^[a-fA-F0-9-]+$ ]]
[[ -z $SALMON_API_URL || $SALMON_API_URL =~ ^https://[a-zA-Z0-9.:-]+$ ]]
umask 077
dir=$(mktemp -d)
trap 'rm -f "$dir/key.p8"' EXIT
printf '%s' "$ASC_KEY_P8" > "$dir/key.p8"
unset ASC_KEY_P8
auth=(-allowProvisioningUpdates -authenticationKeyPath "$dir/key.p8" -authenticationKeyID "$ASC_KEY_ID" -authenticationKeyIssuerID "$ASC_ISSUER_ID")
xcodegen generate
xcodebuild archive -project Salmon.xcodeproj -scheme Salmon -configuration Release \
  -destination 'generic/platform=iOS' -archivePath "$dir/Salmon.xcarchive" \
  DEVELOPMENT_TEAM="$APPLE_TEAM_ID" PRODUCT_BUNDLE_IDENTIFIER="$BUNDLE_ID" \
  CODE_SIGN_STYLE=Automatic CURRENT_PROJECT_VERSION="$GITHUB_RUN_NUMBER" \
  SALMON_API_URL="$SALMON_API_URL" "${auth[@]}"
plist="$dir/Salmon.xcarchive/Products/Applications/Salmon.app/Info.plist"
[[ $(plutil -extract SalmonAPIURL raw "$plist") == "$SALMON_API_URL" ]]
cat > "$dir/Export.plist" <<EOF
<plist version="1.0"><dict>
<key>method</key><string>app-store-connect</string>
<key>destination</key><string>upload</string>
<key>teamID</key><string>$APPLE_TEAM_ID</string>
<key>signingStyle</key><string>automatic</string>
<key>manageAppVersionAndBuildNumber</key><true/>
</dict></plist>
EOF
xcodebuild -exportArchive -archivePath "$dir/Salmon.xcarchive" \
  -exportPath "$dir/export" -exportOptionsPlist "$dir/Export.plist" "${auth[@]}"
