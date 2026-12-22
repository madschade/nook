# nook

Small, quiet games for iPhone. No ads, no accounts, no network: puzzles are made
on the phone, and saves stay there, left out of backups.

The games are Go (`pkg/`); the screens are SwiftUI (`ios/`).

```sh
just setup       # Go, the iOS simulator; says where to get Xcode
just play hard   # sudoku in the terminal
just check       # lint, check the core has no network code, test
just ios         # compile the Go core for iOS and open Xcode
```

Building in Xcode recompiles the Go core when it changed. The first time on
an iPhone, choose your team under Signing & Capabilities.

## Note

entirely written by claude, just made because i hate ads and only play phone games on planes :) 
