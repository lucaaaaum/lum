---
name: release
description: "How lum's branches, versions, CI and releases work (Git Flow without develop: release/vX.Y.Z and hotfix/vX.Y.Z into main, support/vN). Use when choosing a branch or a PR's base, preparing a release or hotfix, or changing .github/workflows or .github/scripts."
---

# Branches and releases

The repository follows Git Flow without a `develop` branch. Work for a version gathers in `release/vX.Y.Z`, branched from `main`, through ordinary PRs; urgent fixes go in `hotfix/vX.Y.Z`, branched from `main`. `main` only takes those two kinds of branch, and every merge into it is a release. From 1.0 on, a major that still needs fixes after the next one is out gets a `support/vN` branch, cut from the parent of its latest tag (the merge commit, so the branch stays `dev`), which only takes `hotfix/vN.Y.Z` branches created from it; 0.x gets none. Never bump a version by hand: the branch name is the version.

- `.github/scripts/release-version.sh` holds the release rules: `main` takes `release/` and `hotfix/` branches of a version greater than every tag, `support/vN` (N ≥ 1) only `hotfix/vN.Y.Z` of a version greater than every `vN.*` tag. It prints the version, the previous tag of the line (where release notes start) and whether the release is the latest, as step outputs.
- `.github/workflows/ci.yml` runs on every PR: `nix build .#lum` on `x86_64-linux` and `aarch64-linux` (so a release never builds a system for the first time after its tag is out) the tests through `nix develop .#ci --command .github/scripts/coverage.sh`, which requires the minimum coverage, the NixOS module in a virtual machine, the interface's formatting, type checks and unit tests in the `web` shell, and its end-to-end accessibility tests (Playwright and axe-core, in the `e2e` shell, against a lum built from the PR), all skipped when the PR only changes Markdown files at the root, the desktop app's formatting, lint and unit tests, its end-to-end tests and its Nix package, each in a job of its own, its other packages (`.github/workflows/desktop-packages.yml`, which release.yml calls too: the AppImage and the `.deb` built on Ubuntu 22.04 around the lum of the `build` job, then tried on 24.04), and, for PRs into `main` or `support/vN`, the release rules. The skips happen inside the jobs, not through `paths-ignore`, so the checks a ruleset requires are always reported.
- `.github/workflows/release.yml` runs when such a PR is merged: it requires the minimum coverage of the merged commit, checks the release rules again, commits the version into `nix/packages/lum/default.nix` and `nix/packages/lum-desktop/default.nix` on a commit of its own, off the merged branch, tags that commit `vX.Y.Z` (so a flake pinned to the tag builds that version, while the branch stays `dev`), builds the static binary and the desktop app's packages for `x86_64-linux` and `aarch64-linux`, and publishes the GitHub release with them and notes generated from the PRs merged since the line's previous tag, marked as the latest release only when it went into `main`.

## Screen readers, before each release

The end-to-end tests check what a browser exposes, not what a screen reader says. Before a release that touches the reader or the interface's structure, someone tries the reader with NVDA and JAWS on Windows, VoiceOver on macOS and iOS, TalkBack on Android and Orca on Linux, each with the browser it is mostly used with (NVDA and JAWS with Chrome and Firefox, VoiceOver with Safari, TalkBack with Chrome, Orca with Firefox), and notes what fails in an issue with the `accessibility` label:

1. Sign in, find a book with `/` and open it: the frame is named after the book and the first heading is read.
2. Read on with the screen reader's own reading: the page shown follows, and reloading opens where reading stopped.
3. Turn pages with the arrow keys: each turn is announced with its chapter, and nothing when the profile turns it off.
4. Move through the book's headings and landmarks: chapters, notes and the table of contents are announced with their roles.
5. Reach a note reference: its preview is read, `v` moves into it and `Escape` closes it.
6. Select a passage from the keyboard (caret browsing, or the screen reader's selection), press `h` to highlight it and `n` to write a note; the note's field takes focus and saving returns to the book.
7. Press `j` and `k`: each highlight is announced with its group and note, and `o` opens it.
8. Tab to the notes beside the page: each is named after the start of its passage.
9. Open a PDF without text: the document screen says so before the reader opens.
10. Open the cheat sheet with `?`, change a shortcut and turn single keys off in the settings.
