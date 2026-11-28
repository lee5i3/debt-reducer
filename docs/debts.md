---
title: Debts
nav_order: 4
---

# Debts
{: .no_toc }

The **Debts** page holds every balance you're paying off. The plan and
Simulate work from what's here.

1. TOC
{:toc}

![The Debts page](images/debts.png)

The line under the title sums it up: how many debts, how much you owe, what
the minimums add up to each month, and how many debts are inactive. Use
**Search debts** to find one by name.

Each card shows:

- **Left**: what you still owe, after the payments you've marked on the plan
- **Started at**: the balance you entered and its **As of** date
- **APR** and **Minimum**
- Buttons to **edit** (pencil) and **delete** (bin) the debt
- An **Inactive** or **Primary** label when the debt is
  [paused](#pause-a-debt-inactive) or [paid off first](#pay-one-debt-off-first-primary-debt)

## Add a debt

Choose **Add debt** (**Ctrl+N** or **Cmd+N** in the desktop app).

![Adding a debt](images/debt-add.png)

| Field | What to enter |
|-------|---------------|
| Type | **Credit Card**, **Loan** or **Promotional Purchase**. The type changes which fields are shown and how the minimum is calculated. |
| Name | Anything that tells you which account it is, for example "Visa" or "Car loan". |
| Balance | What you owe, from your statement. |
| As of | The date that balance is from, usually the statement date. Plan months from this month on are taken off it. |
| Interest (%) | The APR, for example `24.99`. |
| Monthly payment | The minimum payment from your statement. |
| Due Day | The day of the month the payment is due. Leave it at **Not set** to treat it as the 1st. |
| Active | Leave this on to include the debt in your plan. |

### Working out the minimum payment

If you don't have the minimum handy, choose the calculator button at the end
of the **Monthly payment** box. It estimates the minimum from the type:

| Type | Estimate |
|------|----------|
| Credit Card | 1% of the balance plus the month's interest, at least $25 |
| Loan | What pays the loan off by its end date (enter the term) |
| Promotional Purchase | The balance spread over the months left before the promotion ends, at least $25 |

The estimate is never more than the balance plus a month's interest. Your
statement's figure is always the better one to use.

## Promotional purchases

Store cards and financing offers often carry 0% interest until a date, then
charge interest on what's left. Choose **Promotional Purchase** as the type,
then add each purchase with what's left on it and when its promotion expires.

![A promotional purchase account with two purchases](images/debt-promo.png)

- **Add another purchase** for each separate offer on the same account.
- **Current balance** is the total of the purchases.
- Payments go to the purchase that expires first.

Your plan makes sure each purchase is paid off before its promotion ends,
when your monthly payment allows it. If it can't, the Plan page warns you and
suggests how much more a month would do it. See
[Plan › Promotions ending](plan.md#promotions-ending).

## Debt details

Choose a debt's card to see its details: how much of your total debt it is,
how its minimum splits between interest and paying down the balance, and the
month it's paid off on your plan.

![Details of a credit card](images/debt-details.png)

Below that you can choose to [pay it off sooner](#pay-a-debt-off-sooner), and
at the bottom are two switches:

- **Active**: whether the debt is in your plan (see
  [Pause a debt](#pause-a-debt-inactive)).
- **Pay this off first**: makes it your primary debt (see
  [below](#pay-one-debt-off-first-primary-debt)).

## Pay a debt off sooner

Want a debt gone by a certain month? Open its details and use **Pay it off
sooner**. Choose **−** or **+** to pick how many months sooner than your plan
pays it off now. Your monthly payment doesn't change: the plan works out what
the debt needs each month and takes it from the extra that would go to your
other debts.

![Car Loan three months sooner, paid from the same monthly payment](images/debt-target.png)

- **Paid off**: the new month, and when it would be paid off otherwise
- **Plan pays it**: what the plan will pay this debt each month, and what it
  pays now
- **Saves**: the interest saved on this debt

Your other debts get that much less extra until then. Choose **Pay it off by
…** to set the target.

If your monthly payment can't get there, even with all of your extra going to
it, it says so: how much would still be owed at the target, and how much
more a month would do it.

![Visa Rewards twelve months sooner can't be done from the same monthly payment](images/debt-target-short.png)

- **Raise my monthly payment by …** sets the target and opens
  [Plan setup](plan.md#set-up-or-change-the-plan) with that increase
  suggested.
- **Set it anyway** sets the target as it is. The plan pays the debt as much
  as it can, and the Plan page shows how far short it is (see
  [Plan › Deadlines you can't meet](plan.md#deadlines-you-cant-meet)).

Once a target is set, the details say so, with **Change** and **Remove
target**. A target only steers the plan when it needs to: if the plan would
pay the debt off by then anyway, nothing changes. Under Avalanche the
highest-rate debt already gets all the extra, so it usually can't go any
faster without a bigger monthly payment.

## Pay one debt off first (primary debt)

Your plan's strategy decides which debt gets the extra money. To put one
debt ahead of that, whatever its rate or balance, open its details and turn
on **Pay this off first**. It becomes your **primary** debt:

![Visa Rewards set as the primary debt](images/debt-primary.png)

- It gets all the extra money until it's paid off. Then the extra goes back
  to your strategy's order.
- Only one debt can be primary. Turning it on for another debt replaces the
  current one (its details tell you which).
- Its card shows a **Primary** label, and the Plan page says which debt is
  paid first, for example "Avalanche · Visa Rewards first".
- Minimum payments, and money needed to clear a promotion before it ends,
  are still paid first.

Turn the switch off to go back to your strategy's order. Pausing or deleting
the debt also stops it being primary.

## Update a debt

When a new statement arrives, you don't have to change anything: the plan
already takes your marked payments off. Edit a debt (pencil button, or
**Edit debt** in its details) when something has really changed, such as a
new APR, a new minimum or a new purchase.

If you enter a new balance, set **As of** to that statement's date so the
payments you've already marked before then aren't taken off twice.

{: .note }
Months you've already marked keep the amounts they were marked with. Editing
a debt only changes the plan from the next unmarked month on.

## Pause a debt (inactive)

Open a debt's details and turn off **Active** to leave it out of your plan,
Simulate and the totals without deleting it, for example a medical bill
you're disputing. It stays on the list, greyed out and labelled
**Inactive**. You can also untick **Active** when editing the debt.

Turn **Active** back on to put it back. It joins the plan from the next
unmarked month with the balance it had; earlier months aren't changed.
A primary debt that's paused stops being primary.

## Delete a debt

Choose the bin button on a card (or **Delete** in its details) and confirm.

![Confirming a delete](images/debt-delete.png)

{: .warning }
Deleting can't be undone. To stop planning for a debt but keep its history,
pause it instead.

## Paid-off debts

When a debt is paid off it stays on the list with nothing left, so you can
see your progress. You can delete it once you no longer want it there.
