---
title: Settings
nav_order: 8
---

# Settings
{: .no_toc }

Open **Settings** at the bottom of the sidebar (**Ctrl+,** or **Cmd+,** in
the desktop app). Choose a section on the left, or type in **Search
settings** to find a setting in any section. Choose **Save settings** to keep
your changes.

1. TOC
{:toc}

## Data

![Settings: Data](images/settings-data.png)

**Location** is the folder your debts and plan are saved in, as a single
file called `debt-reducer.db`.

- **Change folder** moves your data to another folder and restarts the app.
  Put it in a synced folder (Dropbox, OneDrive, iCloud Drive) to keep a
  backup.
- If the folder you pick already has Debt Reducer data (from another
  computer, say), you can use that data, or replace it with yours. Replacing
  keeps the old file as a backup.
- **Open folder** shows the folder in your file manager.

{: .tip }
Close Debt Reducer on one computer before opening the same synced folder on
another, so the two don't save over each other.

### Back up

**Back up now** saves everything (your debts, your plan and its marked
months, and your settings) as one `.zip` file named with the date and time,
like `debt-reducer-backup-2026-11-29-1430.zip`.

- In the desktop app, choose where to save it. It's the same as **File ›
  Back Up Data…** (**Ctrl+Shift+S**, or **Cmd+Shift+S** on a Mac). A message
  says where the file went, with **Show in folder**.
- In a browser, the file goes to your downloads.

### Restore

**Restore from backup…** replaces all your data with a backup. In the desktop
app it's the same as **File › Restore from Backup…**.

Choose the backup's `.zip` file. Before anything changes, Debt Reducer shows
what's in it next to the data you have now (when it was made, how many debts
and marked months, what's owed), so you can check it's the one you want.

![Restore from backup: the backup next to your data now](images/restore.png)

- **Back up my current data first** is on by default. It saves what you have
  now as `debt-reducer-before-restore-<date>.zip` in your data folder, so you
  can go back if you picked the wrong file.
- **Restore backup** replaces your data and opens the Plan page.

A backup from an older version of Debt Reducer is updated to work with this
one. A backup from a newer version can't be restored until you
[update the app](install.md#update). A file that isn't a Debt Reducer backup,
or is damaged, is refused. In each case nothing changes.

## Appearance

![Settings: Appearance](images/settings-appearance.png)

- **Theme**: **Dark** (the default) or **Light**.
- **Close "saved" messages after**: how long a message like "Visa added"
  stays on screen: 3, 5, 10 or 30 seconds, or until you close it. Error
  messages always stay until you close them.

![The Plan page in the light theme](images/plan-light.png)

## Plan

![Settings: Plan](images/settings-plan.png)

- **Open the current month**: show the current month's payments when you
  open the Plan page. On by default.
- **Round payments up to whole dollars**: pay each debt's minimum rounded up
  to the next dollar, so payments have no cents (for example $62.39 becomes
  $63.00). A final payment that clears a debt is still the exact amount. On
  by default.

Your strategy and monthly payment are set on the Plan page, under
[Change plan setup](plan.md#set-up-or-change-the-plan).

## Updates

Only in the desktop app.

![Settings: Updates](images/settings-updates.png)

- **Check for updates when the app starts**: each time Debt Reducer opens,
  it looks for a newer version. You only hear about it when there is one
  (nothing shows when you're up to date or offline). On by default; turn it
  off to check only when you choose to.
- **Check now** looks right away, the same as **Help › Check for Updates**.

See [Install › Update](install.md#update) for what happens when a new version
is found.
