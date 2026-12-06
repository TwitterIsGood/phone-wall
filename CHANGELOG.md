# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Type directly into a tile: click it, then use the keyboard. Backspace,
  Delete, Enter, Tab, Escape, arrow keys and Home/End are forwarded as key
  events, and `Ctrl+V` / `Cmd+V` pastes.
- Unicode-aware text input and paste via scrcpy's set-clipboard control
  message with the paste flag (`KEYCODE_PASTE`). This replaces the per-commit
  `adb shell am broadcast` round-trip for pasted or non-ASCII text.
- ADBKeyboard fallback for Unicode on devices without a control channel, with
  the active IME queried at most once every 15 seconds.
- `kc=` numeric key codes on `POST /key/{key}` and a `paste=1` flag on
  `POST /text/{key}`.
- A keyboard button in the single-device view, and a click-to-type hint in
  the grid, localized in all four UI languages.

### Changed

- The client batches typed text for ~60 ms before sending, so fast typing
  produces one control message instead of one per key.
- The grid header hint and tile selection (blue outline) make the active
  keyboard target explicit.

### Fixed

- A stalled viewer no longer freezes the whole device: every WebSocket now has
  its own bounded write queue and deadline, so a backgrounded or half-open tab
  cannot block the video pump for the other viewers.
- A dead upstream session now closes every subscriber instead of leaving them
  on the last frame; clients reconnect within ~1 s and get the cached keyframe.
- Added ping/pong and application-level heartbeats on the server, plus a
  freshness watchdog in the browser. A half-open connection or a growing
  decoder backlog now triggers a reconnect instead of showing an old frame
  indefinitely; stale tiles show a "stream stalled" badge.
- Partial H.264 NAL units are no longer flushed on a read timeout, which
  corrupted the stream and caused decode errors.
- Raised the soft memory limit (64 MiB to 256 MiB) and stopped forcing extra GC
  cycles; several open tile sessions could make the runtime GC-thrash.

## [0.1.1] - 2026-11-24

### Added

- Japanese (`ja`) and Vietnamese (`vi`) UI locales, with automatic browser
  detection and `?lang=ja` / `?lang=vi` overrides.

### Changed

- CI blocks on Linux and Windows. macOS moved to a manual workflow because
  hosted macOS runners are often unavailable; the release workflow still builds
  darwin/amd64 and darwin/arm64.

## [0.1.0] - 2026-11-23

### Added

- Multi-device grid and single-device view, both interactive.
- Direct `scrcpy-server` client: raw H.264 over WebSocket, WebCodecs decoding.
- Shared per-device tile session with keyframe cache and 30-second idle teardown.
- Touch, swipe, key and text input over the scrcpy control channel, with HTTP
  fallbacks for devices that cannot start a modern server.
- `screenrecord` fallback for old Android devices.
- Device auto-discovery, USB/wireless merge by `ro.serialno`, model names, rename.
- Loopback-by-default binding, mandatory token for LAN binds, POST-only mutations,
  same-origin WebSocket checks.
- English and Simplified Chinese UI with automatic browser detection, a manual
  language menu, and a `?lang=` override, embedded in a single binary.
- CI on Linux, macOS and Windows; cross-platform release builds.

[Unreleased]: https://github.com/TwitterIsGood/phone-wall/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/TwitterIsGood/phone-wall/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/TwitterIsGood/phone-wall/releases/tag/v0.1.0
