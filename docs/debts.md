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
- Buttons to **edit** (pencil) and **delete** (bin) the debt, and to
  **pause** it (top-right)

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

Choose the pause button on a card (or **Deactivate** in its details) to leave
a debt out of your plan, Simulate and the totals without deleting it, for
example a medical bill you're disputing. It stays on the list, greyed out
and labelled **Inactive**.

Choose the play button to make it active again. It joins the plan from the
next unmarked month with the balance it had; earlier months aren't changed.

## Delete a debt

Choose the bin button on a card (or **Delete** in its details) and confirm.

![Confirming a delete](images/debt-delete.png)

{: .warning }
Deleting can't be undone. To stop planning for a debt but keep its history,
pause it instead.

## Paid-off debts

When a debt is paid off it stays on the list with nothing left, so you can
see your progress. You can delete it once you no longer want it there.
