# Debt Reducer

**[User guide](https://lee5i3.github.io/debt-reducer/)** ·
[Download](https://github.com/lee5i3/debt-reducer/releases/latest)

Debt Reducer works out the fastest and cheapest way to pay off your debts,
then helps you stick to the plan month by month.

![Debt Reducer's Plan page: your debt-free date, progress, and what to pay each month](docs/images/plan.png)

Add your credit cards, loans and other balances, choose how to pay them down,
and it lays out every monthly payment until you're debt free: what each debt
gets, how much interest you pay, and when each one is paid off.

- **Plan:** pick a strategy and pay your minimums, or your minimums plus an
  extra amount each month. Each month shows what to pay on every debt, with
  the extra listed separately so you know exactly where it goes. Mark each
  month Paid or Skipped as you go, and the rest of the plan adjusts.
- **Simulate:** try a one-time payment (a bonus or tax refund) or a bigger
  monthly payment, and see how much interest and time it saves before you
  add it to your plan.
- **Reports:** see every debt at a glance: what you owe, when it's paid off,
  and what it costs in interest.
- **Debts:** keep every balance in one place, including promotional 0% APR
  purchases. Pause a debt to leave it out of the plan without deleting it,
  or make one your primary debt to pay it off first.
- **Private:** everything stays on your computer. There's no account, and
  nothing is sent anywhere. Back it all up to one file, and restore it, from
  the File menu.

| Strategy      | Extra money goes to       | Best for                  |
|---------------|---------------------------|---------------------------|
| Avalanche     | Highest interest rate     | Paying the least interest |
| Snowball      | Smallest balance          | Quick wins                |
| Minimums only | Nothing extra             | Seeing what you'd save    |

When a debt is paid off, its minimum payment rolls into the next one.

## User guide

The [user guide](https://lee5i3.github.io/debt-reducer/) walks through every
page with screenshots:

- [Getting started](https://lee5i3.github.io/debt-reducer/getting-started.html):
  add your debts and set up your first plan
- [Debts](https://lee5i3.github.io/debt-reducer/debts.html),
  [Plan](https://lee5i3.github.io/debt-reducer/plan.html),
  [Simulate](https://lee5i3.github.io/debt-reducer/simulate.html),
  [Reports](https://lee5i3.github.io/debt-reducer/reports.html) and
  [Settings](https://lee5i3.github.io/debt-reducer/settings.html)
- [How it works](https://lee5i3.github.io/debt-reducer/how-it-works.html):
  how payments and interest are worked out, and common questions

## Install

Download the latest version from the
[Releases page](https://github.com/lee5i3/debt-reducer/releases).

### Windows

1. Download `Debt-Reducer-Setup-<version>-x64.exe`.
2. Run it and follow the steps. You can choose where to install it, and it
   adds Debt Reducer to the Start Menu and the desktop.

Windows will show "Windows protected your PC", because the installer isn't
signed yet. Choose **More info**, then **Run anyway**. The
[install guide](https://lee5i3.github.io/debt-reducer/install.html#windows-warns-about-the-installer)
explains the warning and how to check the download.

### Linux

1. Download `Debt-Reducer-<version>-x86_64.AppImage`.
2. Make it executable and run it:

   ```sh
   chmod +x Debt-Reducer-*.AppImage
   ./Debt-Reducer-*.AppImage
   ```

   Or right-click the file, open **Properties**, allow it to run as a
   program, then double-click it.

AppImages need FUSE 2. If it doesn't start, install it (Ubuntu and Debian:
`sudo apt install libfuse2`, or `libfuse2t64` on Ubuntu 24.04 and later).

### macOS

1. Download the `.dmg` for your Mac: `Debt-Reducer-<version>-arm64.dmg` for
   Apple Silicon (M1 and later), or `Debt-Reducer-<version>-x64.dmg` for
   Intel. (Apple menu › About This Mac shows which you have.)
2. Open it and drag **Debt Reducer** into **Applications**.

The app isn't notarized by Apple yet, so the first time you open it macOS
says it can't verify the developer. Open **System Settings › Privacy &
Security**, scroll down, and choose **Open Anyway** next to Debt Reducer. If
macOS says the app is damaged, run
`xattr -cr "/Applications/Debt Reducer.app"` in Terminal, then open it again.

## Your data

Your debts and plan are saved in a single file on your computer:

| System  | Folder                                       |
|---------|----------------------------------------------|
| Windows | `%APPDATA%\Debt Reducer`                     |
| Linux   | `~/.config/Debt Reducer`                     |
| macOS   | `~/Library/Application Support/Debt Reducer` |

To keep it somewhere else, for example a Dropbox, OneDrive or iCloud Drive
folder as a backup, open **Settings › Data** and choose **Change folder**.
Debt Reducer moves your data there. If the folder already has Debt Reducer
data, you can use that data instead, or replace it (the old file is kept as a
backup).

To back up, choose **File › Back Up Data…**. It saves everything in one
`.zip` file named with the date and time. **File › Restore from Backup…**
brings a backup back, after showing what's in it. Both are also under
**Settings › Data**, which is where they are when you use Debt Reducer in a
browser.

## Update

Debt Reducer looks for a newer version each time it opens and only tells
you when there is one (turn this off under **Settings › Updates**). To look
yourself, choose **Help › Check for Updates**. If there's a newer version, Debt Reducer
offers to download and install it (on Windows the installer asks to close
the running app, then updates it). Or download the new version from the
Releases page and install it the same way. Your data stays where it is and
is updated automatically the first time the new version opens.

## Uninstall

- **Windows:** Settings › Apps › Installed apps › Debt Reducer › Uninstall.
  It asks whether to delete your data too; the default keeps it.
- **macOS:** drag Debt Reducer from Applications to the Trash.
- **Linux:** delete the AppImage.

On macOS and Linux, uninstalling doesn't delete your data. To remove it too,
delete the data folder above (or the folder you chose in Settings).

## Build from source

You need [Go](https://go.dev/dl/) (see `go.mod` for the version),
[Node.js](https://nodejs.org/) 24 and `make`.

```sh
git clone https://github.com/lee5i3/debt-reducer.git
cd debt-reducer
make init            # download dependencies
make desktop         # build and open the desktop app
```

To build an installer instead:

```sh
make desktop-dist PLATFORMS="--linux AppImage" ARCHS="--x64"   # Linux AppImage
make desktop-dist PLATFORMS="--mac dmg" ARCHS="--arm64"        # macOS (on a Mac)
```

The result is in `bin/dist/`. You can also run it as a web app in your
browser with `make run` (then open http://localhost:8080).

For development (tests, live reload, project layout, the JSON API), see
[DEVELOPMENT.md](DEVELOPMENT.md).

## License

[GNU Affero General Public License v3.0](LICENSE). You can use, change and
share Debt Reducer, but if you share a changed version, or run one for other
people over a network, you must make its source code available under the
same license.

The bundled [Phosphor icons](https://phosphoricons.com) are MIT licensed
([their license](web/static/vendor/phosphor/LICENSE)).
