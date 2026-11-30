# Photos Export for Proton Drive

Simple open source tool to download all your photos from Proton Drive to a local folder.

This is not an official Proton product, and is not affiliated with Proton.

<p align="center">
  <img src="screenshots/sign-in.png" alt="Sign-in screen" width="400">
  <img src="screenshots/downloading.png" alt="Downloading screen" width="400">
</p>

As of writing, the only official way to download all your photos from Proton Drive is to manually select them in the web interface and download them. This doesn't work well when you have a lot of photos, so I wrote this tool to automate the process.

## About this fork

This repository is a fork of [tom-barone/proton-drive-photos-export](https://github.com/tom-barone/proton-drive-photos-export).

**Changes compared to the original repository:**

1. `proton-photos-export-desactiver-prefixe.patch` — a patch file (the sources are left untouched by it) that removes the `YYYYMMDD_HHMMSS_` timestamp prefix from exported photo file names: `core/naming.go` (`photoPath`) keeps the original file name instead of prefixing it with the UTC capture time, and the tests in `core/naming_test.go` and `core/service_test.go` are updated accordingly.
2. Applied directly in `core/ports/out` and `adapters/out/protondrive`: the size shown after a scan is now an estimate of the listed items' own sizes instead of the whole volume's `UsedSpace`, which also counts trashed links and old revisions (e.g. 400 GB shown for a 320 GB library). The exact sum is used when the photos listing carries sizes; otherwise a bounded, timeout-protected sample of 1000 links is statted and extrapolated to the whole list, with the volume total kept as a last-resort fallback.

**AI attribution:** the changes in this fork, and this documentation, were made by an AI — **Mistral Vibe**, the coding agent built by **Mistral AI** (https://mistral.ai). (The "AI Disclaimer" at the bottom of this README refers to the original upstream code, not to this fork.)

## Features

- Already downloaded files are skipped if you stop the app and restart it later, as long as you save to the same folder. The folder is remembered between launches.
- Files are saved under their original name: this fork removes the `YYYYMMDD_HHMMSS_` timestamp prefix that the original repository adds (see `proton-photos-export-desactiver-prefixe.patch`).
- Supports TOTP Two Factor Authentication (2FA).

## Install

Downloads are on the [releases page of this fork](https://github.com/dylem29/proton-drive-photos-export/releases).

The macOS / Windows binaries aren't signed, so you may need to bypass some security settings to run them.

## Privacy

You are authenticated with Proton via the official [Proton API](https://github.com/ProtonMail/go-proton-api), and photos are downloaded straight from Proton's servers. The app makes no other network connections. You are signed out of the session when you close the app.

## AI Disclaimer

I used Fable 5 to help write this. Do with that information what you will.
