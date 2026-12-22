# nook

Small, quiet games for iPhone. No ads, no accounts, no network: puzzles are made
on the phone, and saves stay there, left out of backups.

The games are Go (`pkg/`); the screens are SwiftUI (`ios/`). Bridge is the
exception: `bridge/` is TypeScript over the bidding, card play and scoring of the
[bridge](https://github.com/madschade/bridge) repo. `just bridge build` bundles
it into `ios/nook/bridge/solo.js`, which runs in iOS's own JavaScript engine.

```sh
just setup       # Go, the iOS simulator; says where to get Xcode
just play hard   # sudoku in the terminal
just check       # lint, check the core has no network code, test
just ios         # compile the Go core for iOS and open Xcode
```

Building in Xcode recompiles the Go core when it changed.

## Install it on your iPhone

You need a Mac with [Homebrew](https://brew.sh), Xcode from the App Store, and
an Apple ID. A free one works, but the app stops opening after 7 days until you
install it again.

1. `brew install just`, then `just setup` and `just ios` in this folder.
2. In Xcode, add your Apple ID under Settings → Accounts.
3. Click the nook project, then the nook target → Signing & Capabilities. Choose
   your team, and change the bundle identifier to one of your own, such as
   `com.yourname.nook`.
4. Plug in your iPhone, choose it at the top of the window, and press ⌘R.
5. The phone asks for two things the first time: Developer Mode, under
   Settings → Privacy & Security, and trusting yourself, under Settings →
   General → VPN & Device Management.

### Updating

The app never updates itself: it has no network code to check with. To get a new
version, plug in your iPhone and run this, then press ⌘R in Xcode:

```sh
git pull --autostash   # keeps the signing changes you made in Xcode
just ios
```

It installs over the old one, and your games and best times stay. Deleting the
app, or changing its bundle identifier, starts you from nothing. With a free
Apple ID, pressing ⌘R again is also how you renew it after 7 days.

### Keeping your team out of git

Choosing a team in Xcode writes its ID into the project file. To commit without
it, leave the team alone in Xcode and run this once on each Mac, from this
folder, with your own ID:

```sh
echo "DEVELOPMENT_TEAM = YOURTEAMID" > ios/Local.xcconfig
```

Git ignores that file.

## Note

entirely written by claude, just made because i hate ads and only play phone games on planes :) 
