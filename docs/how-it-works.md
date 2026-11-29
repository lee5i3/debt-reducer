---
title: How it works
nav_order: 9
---

# How it works
{: .no_toc }

How Debt Reducer works out your plan, and answers to common questions.

1. TOC
{:toc}

## How payments are worked out

Every month the plan pays, in this order:

1. **Every debt's minimum payment.** Minimums are always paid first, so no
   account falls behind.
2. **Deadlines.** If a promotional purchase would still be owed when its 0%
   period ends, or a debt wouldn't be paid off by its
   [payoff target](debts.md#pay-a-debt-off-sooner), it gets enough each month
   to make it in time, soonest deadline first. A target the plan would meet
   anyway changes nothing.
3. **Extra money**, to your [primary debt](debts.md#pay-one-debt-off-first-primary-debt)
   if you've chosen one, otherwise to the debt your strategy picks: the
   highest interest rate (Avalanche), the smallest balance (Snowball), or
   your own order (Custom).

Your monthly total stays the same. When a debt is paid off, the money that
went to it moves on to the next debt, so each debt is paid off faster than
the one before.

## How interest is worked out

- Interest is charged monthly at the APR divided by 12, on what's owed that
  month, rounded to the cent.
- A promotional purchase is charged no interest.
- A skipped payment still adds that month's interest to the balance.

Your lender may work interest out slightly differently (daily balances, for
example), so expect small differences from your statements. Updating a
debt's balance from a statement now and then keeps the plan close.

## Dates

- Each debt's first payment is its next due date on or after the plan's
  first month. A due day past the end of a month (say the 31st) falls on the
  month's last day.
- A debt's balance is as of its **As of** date. Payments you mark from that
  month on are taken off it to show what's left.
- Plans run for up to 50 years. If the payment doesn't cover the interest,
  the app tells you the debts would never be paid off.

## Questions

### Why is my first month's interest different from my statement?

The plan charges a full month of interest at APR ÷ 12. Card issuers usually
charge daily interest on each day's balance, so the amounts can differ
slightly.

### I paid a different amount than the plan said. What do I do?

Choose **Edit amount** on that debt in the current month, enter what you
paid, then mark it **Paid**. See
[Plan › Change a month's payment](plan.md#change-a-months-payment).

### I missed a payment. How do I fix the plan?

Mark that debt **Skip**. Nothing is paid on it that month, its interest is
added, and the rest of the plan adjusts.

### Can I change my strategy after I've started?

Yes. Choose **Change plan setup** on the Plan page. Months you've marked stay
as they are, and the new strategy applies from the next unmarked month.

### A debt isn't in my plan.

Check that it's **Active** on the [Debts](debts.md) page and has something
left to pay. Inactive and paid-off debts are left out of the plan.

### Does the app send my data anywhere?

No. Everything stays in one file on your computer. There's no account and
nothing is uploaded. See [Settings › Data](settings.md#data) for where the
file is.

### Windows says "Windows protected your PC". Is it safe?

Windows shows that for any installer that isn't signed with a paid
code-signing certificate, and Debt Reducer's isn't yet. It doesn't mean
anything was found in the file. Choose **More info**, then **Run anyway**.
See [Install › Windows warns about the installer](install.md#windows-warns-about-the-installer)
for the browser warning too, and how to check the file matches the one on
GitHub.

### How do I back up my data?

Choose **File › Back Up Data…** in the desktop app, or **Back up now** in
[Settings › Data](settings.md#back-up). It saves everything in one `.zip`
file. To bring it back, use [Restore](settings.md#restore). You can also keep
your data in a synced folder (Dropbox, OneDrive, iCloud Drive), also in
[Settings › Data](settings.md#data).

## Desktop shortcuts

| Action | Windows and Linux | macOS |
|--------|-------------------|-------|
| Add a debt | Ctrl+N | Cmd+N |
| Settings | Ctrl+, | Cmd+, |
| Back up data | Ctrl+Shift+S | Cmd+Shift+S |
| Plan | Ctrl+1 | Cmd+1 |
| Simulate | Ctrl+2 | Cmd+2 |
| Reports | Ctrl+3 | Cmd+3 |
| Debts | Ctrl+4 | Cmd+4 |
| Back / Forward | Alt+Left / Alt+Right | Cmd+[ / Cmd+] |

The **File** menu also has **Plan Setup**, **Restore from Backup…**, **Open
Data Folder** and **Open Log** (useful when reporting a problem). **Help › Check for Updates** looks
for a newer version (the app also looks each time it opens, unless turned off under Settings › Updates) (see [Install › Update](install.md#update)).

## Report a problem

Open an issue on [GitHub](https://github.com/lee5i3/debt-reducer/issues).
Say what you did, what you expected and what happened, and attach the log
from **File › Open Log** if you can. Leave out your real balances.
