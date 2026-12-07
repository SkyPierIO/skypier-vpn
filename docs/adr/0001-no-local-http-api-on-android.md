# Android has no local HTTP API

On desktop the user interface controls the Go core through an HTTP API, but on Android it calls the core through a native Capacitor plugin and no port is opened. On Android every installed app can reach loopback, so an HTTP server would let other apps control the VPN unless we built authentication for it. The core therefore exposes one transport-neutral control API, with an HTTP adapter for desktop and a plugin adapter for Android.

## Considered Options

- Run the existing HTTP server on loopback inside the app. Less work, since the React app would barely change, but rejected for the reason above.
