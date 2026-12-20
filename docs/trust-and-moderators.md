# Trust and moderators

This page explains how much you are trusting a moderator when you give them access to ActiveIRL. Read it before you add one. None of the access controls described here are built yet; this is the design they must meet.

## The short version

Moderators come in four levels, and each level trusts the person with more than the one before it. The software limits at the lower levels prevent mistakes and limit the damage of a lost phone or a stolen credential. They are not a defense against a moderator who is actively trying to harm you, and at the top two levels there is little or nothing to limit.

## Levels

| Level | What they get | What you are trusting them with |
| - | - | - |
| 1. Twitch moderator | Moderation in Twitch chat, with no access to ActiveIRL or your home network | Your chat and your community |
| 2. Stream manager | The Android app, limited to stream management commands | Your live stream, and everything visible in the app |
| 3. Network helper | Full Tailscale access to your private network, for fixing problems beyond the app | Your home network |
| 4. Physical helper | Physical access to your home, the network and the hardware, able to reboot it | Everything in your home, with no software limits |

Levels 3 and 4 are not limited by ActiveIRL. Your own shell and desktop access to the OBS machine is not a moderator level at all, and it stays with you.

### Level 1: Twitch moderator

Their power comes entirely from Twitch: timeouts, bans, and chat commands you have set up. They cannot see or touch ActiveIRL, OBS or your network. Most moderators should stay here.

### Level 2: Stream manager

They use the Android app, over the home network or Tailscale, to manage the stream through the daemon. Their credentials are limited to stream management:

- see the status of the stream and a preview of what viewers see
- switch scenes, show and hide sources and mute or unmute inputs
- anything else on the list of moderator commands, and nothing outside it

A level 2 credential can never restart OBS, change OBS settings, or reach a shell or the desktop of the OBS machine. If they use Tailscale, access rules limit them to the daemon's HTTPS port on the OBS machine and nothing else.

Assume a stream manager can see everything that appears in the app: your scene names, the preview of the program output, audio levels and your stream status. Do not put anything in a scene, a source name or a note that you would not tell them.

### Level 3: Network helper

When a stream breaks, the fix sometimes needs more than the app: the router, another device, the network itself. A level 3 helper has full access to your private network through Tailscale, without the scoping that limits level 2. Treat that person like a houseguest you have given the Wi-Fi password, and choose accordingly.

- The daemon's command limits no longer protect you from them. They can reach everything the network reaches.
- Network access is not the same as a login. They still need credentials for the OBS machine and your other devices, and you decide whether to give those. Do not hand out the owner credentials for the shell or the desktop.
- Because they reach everything, they are subject to the same care as anyone on your home network. The daemon does not treat the network as proof of identity, but your other devices might.

Most people who help you remediate stream problems end up here, which is why you should think hard about who you give it to.

### Level 4: Physical helper

Sometimes the only fix is to press a button: the OBS machine is frozen, the router needs a power cycle, a cable is loose. A level 4 helper is someone physically in your home who can do that. This is the ultimate level of trust, because physical access defeats every software limit in this document.

- They can reboot or unplug anything, reset the router, and boot the OBS machine from other media. Software settings and passwords do not stop someone who can touch the hardware, and full disk encryption only helps partly.
- Treat them like someone you would give a house key. Family or a housemate is the usual choice.
- They do not need your passwords. Give them a short written procedure instead: which device to restart, which button, in what order, and what to check afterward.
- A remotely controlled power plug that you operate yourself covers many power-cycle cases with no one in the house, so try that first.

## How access is given

- A stream manager reaches the daemon only over the home network or over Tailscale, never through a public address.
- Each moderator device has its own credential. You can revoke one device without affecting the others.
- Pairing uses a short-lived, single-use code. Do not post one in chat or show it on stream.
- Moving someone up a level is a separate, deliberate decision. Moving them down, or removing them, should take one step.

## What you are still exposed to

- A malicious moderator, or one whose account or phone is taken over, can do everything their level allows, such as cutting to the wrong scene on a live stream at level 2.
- At level 3, a taken-over account can reach your whole home network.
- At level 4, someone in your home can do anything to the hardware, and no software setting prevents it.
- The daemon cannot protect you from what a moderator does outside it with network access you gave them.

## Good habits

- Start every moderator at the lowest level that works and widen it only when a real problem needs it. Level 4 is for people you would trust with a house key.
- Remove a moderator's device and Tailscale access as soon as they stop helping.
- Check the command log after an incident. The daemon logs every command with the device that sent it.
- Ask moderators to keep their phones locked and updated, and to tell you right away if one is lost, so you can revoke it.
- Never show a pairing code, token or key on stream.

## Related

The rules these limits come from are in [`AGENTS.md`](../AGENTS.md) under the remote access, security and client access rules, and the planned command signing is described in [`protocol/protocol.md`](../protocol/protocol.md).
