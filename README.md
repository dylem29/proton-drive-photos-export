# Photos Export for Proton Drive

**Fork version:** `v0.2.2` (build `21`), based on upstream `v0.2.1`.

Simple open source tool to download all your photos from Proton Drive to a local folder.

This is not an official Proton product, and is not affiliated with Proton.

<p align="center">
  <img src="screenshots/sign-in.png" alt="Sign-in screen" width="400">
  <img src="screenshots/downloading.png" alt="Downloading screen" width="400">
</p>

As of writing, the only official way to download all your photos from Proton Drive is to manually select them in the web interface and download them. This doesn't work well when you have a lot of photos, so I wrote this tool to automate the process.

## Features

- Already downloaded files are skipped if you stop the app and restart it later, as long as you save to the same folder. The folder is remembered between launches.
- Files keep their original name. Name collisions are disambiguated with a short link ID.
- Supports TOTP Two Factor Authentication (2FA).

Upgrading from upstream `v0.2.1`: files exported with the old timestamp prefix are not recognised as already downloaded. Start in an empty folder to avoid duplicates.

## Install

Downloads for this fork are on the [fork releases page](https://github.com/dylem29/proton-drive-photos-export/releases).

The macOS / Windows binaries aren't signed, so you may need to bypass some security settings to run them.

## Privacy

You are authenticated with Proton via the official [Proton API](https://github.com/ProtonMail/go-proton-api), and photos are downloaded straight from Proton's servers. The app makes no other network connections. You are signed out of the session when you close the app.

## AI Disclaimer

The upstream author states that Fable 5 helped write the original code. This fork's modifications were made with Mistral Vibe.
