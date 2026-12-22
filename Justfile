import '.lint/go.just'

# The newest Xcode that runs on macOS 15.6
xcode := "26.3"

# List every recipe
default:
    @just --list

# Install Go and the iOS simulator, and set up the Xcode in /Applications. Safe to run again
setup:
    #!/usr/bin/env bash
    set -euo pipefail
    brew bundle --no-upgrade
    if [ ! -d /Applications/Xcode.app ]; then
        echo "Download Xcode {{xcode}} from Apple, open the .xip, move Xcode to /Applications, then run this again:"
        echo "https://developer.apple.com/download/all/?q=Xcode%20{{xcode}}"
        exit 1
    fi
    sudo xcode-select -s /Applications/Xcode.app
    sudo xcodebuild -license accept
    sudo xcodebuild -runFirstLaunch
    if ! xcrun simctl list runtimes | grep -q '^iOS'; then xcodebuild -downloadPlatform iOS; fi

# Play in the terminal, e.g. `just play hard`
play level="easy":
    go run ./cmd/sudoku -level {{level}}

test:
    go test ./...

# Fail if the core can reach the network
offline:
    ! go list -deps ./pkg/mobile | grep -E '^net(/|$)'

check: lint offline test

# The bridge game's logic: `just bridge <recipe>`, e.g. `just bridge build`
mod bridge

# Compile the Go core into ios/Mobile.xcframework (needs Xcode); a failure leaves the last one
core:
    GOBIN="$PWD/bin" go install tool
    PATH="$PWD/bin:$PATH" gomobile bind -target ios,iossimulator -iosversion 17.0 -o ios/build/Mobile.xcframework ./pkg/mobile
    rm -rf ios/Mobile.xcframework
    mv ios/build/Mobile.xcframework ios/Mobile.xcframework

# Build the core and open the app in Xcode
ios: core
    open ios/nook.xcodeproj
