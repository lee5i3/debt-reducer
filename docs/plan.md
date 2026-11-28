---
title: Plan
nav_order: 5
---

# Plan
{: .no_toc }

The **Plan** page is your month-by-month schedule: what to pay on each debt,
how much interest you'll pay, and when you'll be debt free. You follow it by
marking each payment as you make it.

1. TOC
{:toc}

{: .note }
Plan and Simulate need at least one active debt. Until you add one, they're
greyed out in the sidebar and the app opens on [Debts](debts.md).

![The Plan page](images/plan.png)

## The summary

- **Debt free**: the month your last debt is paid off, and how many payments
  are left
- **Paid so far**: what you've paid since the plan started, and how many
  months are done
- **Next payment**: the total for the current month
- The **progress bar** shows how much of what you owed at the start is paid
  off

The sidebar shows **Total owed**, the interest still to come, the interest
you've paid so far, and your debt-free month on every page.

## Set up or change the plan

The first time you open Plan it asks how you want to pay. Later, choose
**Change plan setup** at the top of the page.

![Plan setup](images/plan-setup.png)

- **Type**: which debt gets money beyond its minimum (see
  [Strategies](#strategies))
- **Monthly payment**: **Minimum** pays only the minimums. **Min + extra**
  pays the minimums plus the amount you enter. The extra stays the same when
  minimums change, so the total adjusts by itself.
- **First month**: the month the plan starts. It can't change once you've
  marked a month.

Months you've already marked stay as they are. Changes apply from the next
unmarked month.

### Strategies

| Type | Extra money goes to | Best for |
|------|---------------------|----------|
| Avalanche | The highest interest rate first | Paying the least interest |
| Snowball | The smallest balance first | Quick wins that keep you going |
| Minimum | Nothing extra; minimums only | Seeing what the other plans save |
| Custom | Your choice: by interest rate or balance, highest or lowest first | Anything else |

When a debt is paid off, its payment moves on to the next debt, so your
monthly total stays the same and the payoff speeds up as you go.

To pay one particular debt off before the rest, whatever the strategy, make
it your [primary debt](debts.md#pay-one-debt-off-first-primary-debt).

## Month by month

Each row is one month: the total payment, the interest charged, and what you
still owe after it. Choose a month to open it and see what each debt gets.

![The current month](images/plan-current-month.png)

- Each debt's line shows its payment, its interest, and what's left on it.
- Money beyond a minimum appears on its own line, **Extra to …**, so you know
  exactly where it goes.
- A month's note tells you when a debt is paid off, for example "Pays off
  Store Card".
- The current month opens on its own. You can turn that off in
  [Settings](settings.md#plan).

Paid and skipped months are hidden to keep the list short. Tick **Show
hidden** to see them. Only the next 12 months are listed at first; choose
**Show all … months** for the rest.

## Mark a payment

You mark each debt in the current month as you pay it. Choose the **Mark**
button next to a debt:

![Marking one debt](images/plan-debt-menu.png)

- **Paid**: you paid the planned amount. It's taken off what you owe.
- **Skip**: you didn't pay this debt this month. Nothing is paid on it, and
  its interest is added to the balance. The money isn't moved to other debts.
- **Edit amount**: you paid a different amount. This opens the month's
  payment editor (see [Change a month's payment](#change-a-months-payment)).

The month's status shows how far along it is, for example **Current · 2/5**.
To mark everything at once, use the month's own status button:

![The month's menu](images/plan-month-menu.png)

- **Mark the rest paid** or **Skip the rest** marks every debt you haven't
  marked yet.
- **Remove marks** clears the month's marks.
- **Edit payment** changes what each debt gets this month.

When every debt is marked, the month is done and the next month becomes
current.

### Undo a mark

Choose a marked debt's **Paid** or **Skipped** button, or the month's status
button, and remove the mark.

{: .note }
Months are marked in order, and only the latest one can be undone. To change
an older month, remove the marks on the months after it first.

## Change a month's payment

To pay more (or less) on a debt in a particular month, choose **Edit payment**
from the month's status button, or **Edit amount** from a debt's button.

![Changing December's payment](images/plan-edit-month.png)

For each debt choose **Minimum** or **Min + extra** and enter the extra. The
box at the top shows the month's new total and how it compares with your
plan. If a debt gets more than it owes, the rest goes to the debt your plan
pays down first.

**Save payment** updates the rest of the plan. **Reset to plan** puts the
month back to what the plan worked out.

## Promotions ending

If you have [promotional purchases](debts.md#promotional-purchases), the
plan puts enough toward each one to clear it before its promotion ends. That
money shows as **Extra to …** on the account. A debt with a
[payoff target](debts.md#pay-a-debt-off-sooner) is handled the same way: it
gets what it needs each month to be paid off by its target month.

## Deadlines you can't meet

If your monthly payment can't cover a promotion or a payoff target, the Plan
page shows a countdown for each one at risk: how many payments are left, how
much will still be owed at the deadline, and how much more a month would
clear it.

![A payoff target the plan can't meet](images/plan-target.png)

Choose **Fix my plan** to open Plan setup with that amount suggested, then
**Add … extra** to use it, or **Not now** to leave the plan as it is. For a
payoff target, **Change target** opens the debt's details to pick a later
month.
