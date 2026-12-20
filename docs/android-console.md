# Android console

This is the design for using an Android device as the streamer's second screen and control surface, in place of a Stream Deck and a separate chat window. None of it is built yet.

## Purpose

The streamer works on one monitor and always will. The second screen sits beside it and shows what the monitor has no room for: chat, a preview of what viewers see, audio levels and stream health, with large buttons for the common actions.

## Devices

The second screen can be anything that runs Android: a phone, a tablet or both at once. It is the same app on every device.

- Each device is paired on its own with its own credential, so one can be revoked without affecting the other.
- The layout adapts to the screen. A tablet in landscape shows chat, the preview and the buttons side by side. A phone shows one area at a time, with a quick way to switch between them.
- With two devices, each can show something different, for example chat on the phone and the buttons on the tablet.
- An older spare phone is enough, as long as it runs an Android version the app supports (Android 10 or newer today).

## Layout

On a large screen in landscape there are three areas:

- Chat on one side, read directly from Twitch.
- A preview of the program output with audio meters and stream status.
- A grid of large buttons for scenes, sources, mute and macros, in pages like Stream Deck folders.

The app is dark only. Buttons are large, give haptic feedback and put risky actions behind a confirmation.

## Where each part gets its data

- Buttons, preview, meters and status come from `activeirld` over the home network. The daemon never connects to the internet.
- Chat and alerts come from Twitch directly. The device has the internet and the daemon does not, so the app connects to Twitch itself. Reading chat needs no login. Moderating from the device (timeouts, bans) needs the streamer to sign in to Twitch in the app.
- Because the two connections are independent, chat keeps working if the daemon is down, and the buttons keep working if Twitch is down.

## Buttons and macros

- A button runs one command from the daemon's fixed list.
- A macro is a fixed sequence of commands from that list, for example switch to BRB, mute the microphone and show a source. The daemon validates and runs it. Nothing can run an arbitrary program or send arbitrary keystrokes; that would break the rule that the API is a fixed list of named commands.
- The button layout and macros are stored on the daemon, so a replacement device or a second device shows the same pages.

## Kiosk mode

- Keep the screen on and use immersive full screen.
- Support Android screen pinning so a stray swipe cannot leave the app.
- The charge limit matters for a device that stays plugged in for years; a smart plug on a schedule is one way to protect the battery.

## Trust

These are the streamer's own devices with the owner's credential. Because they sit out in the room, dangerous actions such as restarting OBS ask for a fingerprint or PIN even on the owner's devices. A lost or stolen device is revoked like any other. See [`docs/trust-and-moderators.md`](trust-and-moderators.md) for how this differs from moderator access.

## Compared with a Stream Deck

- Gains: preview, chat, meters and buttons in one place, shared layouts stored on the daemon, and no extra hardware beyond a cheap Android device.
- Loses: physical keys you can press without looking, and the ability to launch other programs or send hotkeys to other software.

## Open questions

- Which devices, and do they have Google Play services? An Amazon Fire tablet would need sideloading.
- How large should the buttons be, and how many pages are enough?
- How does the phone layout switch between chat, preview and buttons?
- Should moderators get a reduced version of the same screen?
