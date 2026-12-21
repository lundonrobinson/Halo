<p align="center"><img src="docs/images/hero.png" alt="Halo's widget and details card, showing 42% of a session and 18% of a week used"></p>

<p align="center">
  <a href="https://github.com/lundonrobinson/Halo/releases/latest"><b>Download for Windows</b></a>
</p>

<p align="center">
  <a href="https://github.com/lundonrobinson/Halo/actions/workflows/ci.yml"><img src="https://github.com/lundonrobinson/Halo/actions/workflows/ci.yml/badge.svg?branch=main" alt="Build status"></a>
  <a href="https://github.com/lundonrobinson/Halo/releases/latest"><img src="https://img.shields.io/github/v/release/lundonrobinson/Halo" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licence-MIT-blue" alt="MIT licence"></a>
</p>

Halo is a tiny Windows widget that shows how much of your Claude session and weekly limits you have used, and when they reset. It gets the numbers from Claude Code.

- **Always in view.** A small pill that stays on top. Drag it anywhere and it snaps near screen edges.
- **Live in the tray.** Close the widget and the tray icon keeps showing both limits.
- **Tells you your pace.** Click for reset times and whether you will hit the session limit first.
- **Light.** About 14 MB of private memory in our Windows test, with no browser engine. It redraws only when something changes.
- **Private.** It makes no network requests and never reads your Claude login.

<p align="center"><img src="docs/images/demo.webp" width="480" alt="The widget filling from 6% to 94%, turning amber, then red"></p>

## Install

You need 64-bit Windows 10 (version 1703 or later) or Windows 11, and [Claude Code](https://code.claude.com/docs) signed in with a Claude subscription.

1. Download the `.zip` from the [latest release](https://github.com/lundonrobinson/Halo/releases/latest) and extract it. Keep the files together.
2. Run `Halo.exe`.
3. Click the widget, then **OK**, to connect it to Claude Code.
4. Send a message in Claude Code in a terminal. Your numbers appear with the reply.

Halo is not code-signed, so Windows may say it protected your PC. If you trust the download, choose **More info**, then **Run anyway**. You can [check the download](#check-a-download) first.

## Use

<p align="center"><img src="docs/images/states.png" alt="The widget and tray icon under 75%, from 75%, from 90% and before setup"></p>

The outer ring is your 5-hour session. The inner ring, or the centre of the tray icon, is your week. Each turns amber at 75% and red at 90%.

| To | Do this |
| --- | --- |
| Move the widget | Drag it |
| See details | Click the widget or the tray icon |
| Hide it to the tray | Point at the widget and click **×** |
| Bring it back | Click the tray icon, then **Show widget** |
| Start with Windows, reset the position, disconnect or quit | Right-click the widget or the tray icon |

## How it works

Claude Code can run a [status line](https://code.claude.com/docs/en/statusline) command and passes it your plan's usage percentages. When you connect, Halo:

1. saves a copy of Claude Code's `settings.json` as `settings.json.halo-backup`
2. sets the status line to `halo-bridge.exe`, which saves the percentages for the widget and then runs your previous status line, if you had one.

**Disconnect** puts your previous status line back.

### What to expect

- Numbers change only when Claude Code replies in a terminal. Use on claude.ai, in the apps or on another computer shows up with the next reply.
- The pace is a simple projection from your average so far in the session.

### What it stores

Everything stays in `%LOCALAPPDATA%\Halo` on your computer: the latest percentages and reset times, the widget's position, your previous status line, copies of the two programs and a crash log. Halo has no telemetry and does not check for updates.

## Remove

Right-click Halo and choose **Disconnect from Claude Code**. Untick **Start with Windows** if it is on, then choose **Quit**. Delete the folder you extracted and `%LOCALAPPDATA%\Halo`.

## If something is wrong

| Problem | Try |
| --- | --- |
| It says "Waiting for Claude" | Send a message in Claude Code in a terminal. API-key accounts have no plan limits to show. |
| It never updates | Run `/statusline` in Claude Code to see whether another status line replaced Halo's, then reconnect. |
| The widget has disappeared | Right-click the tray icon and choose **Reset position**. |
| It says settings.json could not be read | Fix the JSON error it names. Halo changes nothing until the file is valid. |

Still stuck? [Open an issue](https://github.com/lundonrobinson/Halo/issues/new/choose).

## Check a download

Each release lists a SHA-256 checksum and carries a signed record that GitHub built it from this repository. With the [GitHub CLI](https://cli.github.com):

```
gh attestation verify Halo-1.0.0-windows-x64.zip --repo lundonrobinson/Halo
```

## Build it yourself

With [Go](https://go.dev/dl/) 1.24 or later on Windows:

```powershell
git clone https://github.com/lundonrobinson/Halo
cd Halo
.\build.ps1
```

The programs and the release zip appear in `dist`. See [CONTRIBUTING.md](CONTRIBUTING.md) for how the code is laid out.

## Licence

[MIT](LICENSE): free to use, change and sell, including commercially, as long as you keep the licence notice. See [third-party licences](LICENSES/README.md) for the font and Go.

Halo is an independent project. It is not made, endorsed or supported by Anthropic. Claude and Claude Code are trademarks of Anthropic.
