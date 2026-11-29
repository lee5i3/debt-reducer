---
title: Install
nav_order: 2
---

# Install
{: .no_toc }

Download the latest version from the
[Releases page](https://github.com/lee5i3/debt-reducer/releases/latest).

1. TOC
{:toc}

## Windows

1. Download `Debt-Reducer-Setup-<version>-x64.exe`.
2. Run it and follow the steps. You can choose where to install it, and it
   adds Debt Reducer to the Start Menu and the desktop.

{: .note }
Windows shows "Windows protected your PC" because the installer isn't signed
yet. Choose **More info**, then **Run anyway**. See
[Windows warns about the installer](#windows-warns-about-the-installer)
below.

### Windows warns about the installer

Windows SmartScreen warns about any program that isn't signed with a paid
code-signing certificate and hasn't yet been downloaded by many people. Debt
Reducer isn't signed yet, so you'll see one or both of these:

- **In Edge or Chrome:** "Debt-Reducer-Setup-…exe isn't commonly downloaded".
  In Edge, choose **…** next to the download, then **Keep**, then **Show
  more** › **Keep anyway**. In Chrome, choose **Keep**.
- **When you run it:** "Windows protected your PC" with only a **Don't run**
  button. Choose **More info**: the publisher shows as "Unknown publisher".
  Then choose **Run anyway**.

You only see this when installing. Once it's installed, Debt Reducer opens
normally.

To check that the file is the one published on GitHub, compare its SHA-256
with the one on the
[Releases page](https://github.com/lee5i3/debt-reducer/releases/latest) (next
to each download). In PowerShell:

```powershell
Get-FileHash "$env:USERPROFILE\Downloads\Debt-Reducer-Setup-*-x64.exe"
```

The **Hash** should match. Debt Reducer's
[source code](https://github.com/lee5i3/debt-reducer) is public, and each
release is built from it by GitHub Actions.

## macOS

1. Download the `.dmg` for your Mac: `Debt-Reducer-<version>-arm64.dmg` for
   Apple Silicon (M1 and later), or `Debt-Reducer-<version>-x64.dmg` for
   Intel. **Apple menu › About This Mac** shows which you have.
2. Open it and drag **Debt Reducer** into **Applications**.

{: .note }
The app isn't notarized by Apple yet, so the first time you open it macOS
says it can't verify the developer. Open **System Settings › Privacy &
Security**, scroll down, and choose **Open Anyway** next to Debt Reducer. If
macOS says the app is damaged, run
`xattr -cr "/Applications/Debt Reducer.app"` in Terminal, then open it again.

## Linux

1. Download `Debt-Reducer-<version>-x86_64.AppImage`.
2. Make it executable and run it:

   ```sh
   chmod +x Debt-Reducer-*.AppImage
   ./Debt-Reducer-*.AppImage
   ```

   Or right-click the file, open **Properties**, allow it to run as a
   program, then double-click it.

{: .note }
AppImages need FUSE 2. If the app doesn't start, install it: on Ubuntu and
Debian run `sudo apt install libfuse2` (`libfuse2t64` on Ubuntu 24.04 and
later).

## Where your data is kept

Your debts and plan are saved in one file, `debt-reducer.db`, in this folder:

| System  | Folder                                       |
|---------|----------------------------------------------|
| Windows | `%APPDATA%\Debt Reducer`                     |
| macOS   | `~/Library/Application Support/Debt Reducer` |
| Linux   | `~/.config/Debt Reducer`                     |

You can move it, for example into a Dropbox, OneDrive or iCloud Drive folder.
See [Settings › Data](settings.md#data). To keep a copy somewhere else, use
**File › Back Up Data…** ([Back up](settings.md#back-up)).

## Update

The desktop app looks for a newer version each time it opens and tells you
only when there is one (you can turn this off under
[Settings › Updates](settings.md#updates)). To look yourself, choose
**Help › Check for Updates**. If there's a newer version, Debt Reducer
says which one and offers to install it:

- **Windows:** choose **Download and Install**. The installer downloads and
  starts. When it gets to installing, it tells you Debt Reducer is running
  and needs to close: choose **OK** and it closes the app, removes the old
  version and installs the new one.
- **macOS:** choose **Download and Install**. The new version downloads and
  opens; drag **Debt Reducer** into **Applications** and replace the old
  one.
- **Linux:** choose **Open Release Page** and download the new AppImage.

**What's New** opens the release notes. You can also download a new version
from the [Releases page](https://github.com/lee5i3/debt-reducer/releases/latest)
and install it over the old one.

Updating never touches your data. It stays where it is and is updated
automatically the first time the new version opens.

## Uninstall

- **Windows:** Settings › Apps › Installed apps › Debt Reducer › Uninstall.
  It asks whether to delete your data too:
  - **No** (the default) keeps your debts and plan, ready for when you
    install Debt Reducer again.
  - **Yes** deletes them for good, including the copy in the folder chosen
    under [Settings › Data](settings.md#data) and the copies a restore kept
    there. Backups you saved yourself and other files in that folder aren't
    touched.
  - **Cancel** stops the uninstall.
- **macOS:** drag Debt Reducer from Applications to the Trash.
- **Linux:** delete the AppImage.

On macOS and Linux, uninstalling doesn't delete your data. To remove it too,
delete the data folder above (or the folder you chose in Settings).
