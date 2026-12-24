# Desktop app

`desktop/` holds the desktop app: a [Tauri 2](https://tauri.app) shell, in Rust, around the interface a lum serves. It targets Linux; Windows waits for an installer built with kita.

- **The interface stays in `web/`.** The window opens the address of a lum, which serves the interface matching its own API. Never copy, bundle or restyle a screen of lum here: what a screen needs goes in `web/`, and reaches browsers too.
- **A server's pages get no command.** `capabilities/shell.json` allows the app's commands to the shell's own pages (`shell/`) and names no `remote`, so no page of a lum, not even a hostile server's, reaches Tauri's IPC. Never add a `remote` entry, and list every new command in `build.rs`, which is what puts it under the capability.
- `src/local_library.rs` runs the lum of the local library, in local mode (`LUM_LOCAL_SECRET`). The app finds `lum` beside its own executable, or where `LUM_BINARY` says: `LUM_BINARY=$(nix build .#lum --print-out-paths --no-link)/bin/lum cargo run`.
- `shell/` holds the few pages the app shows by itself, plain HTML, CSS and JavaScript with no build. Their text lives in `shell/messages.js`, in every locale of `web/messages/`, and they follow `DESIGN.md` and the accessibility rules of `ARCHITECTURE.md` as the interface does.
- Work in the `desktop` shell (`nix develop .#desktop`), from `desktop/`: `cargo run -- http://localhost:8080` opens a running lum, and `cargo fmt`, `cargo clippy --all-targets -- -D warnings` and `cargo test` are what CI checks.
- End-to-end tests live in `e2e/`, on Node.js's own test runner, and drive the app through WebKitWebDriver (`webdriver.mjs`, a small W3C WebDriver client) with `e2e/run.sh`, on a virtual screen. Each test file starts a lum of its own (`lum.mjs`) and gives the app a home of its own, so no test touches the user's files. `LUM_E2E_BINARY` names the lum to test with; without it, `run.sh` builds one with Nix. The reader replaces its frame while a book opens, so a script for the book enters the frame again each time (`inBook`).
- The code style of the repository applies to Rust too: names over comments, functions in call order.
