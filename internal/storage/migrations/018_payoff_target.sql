-- A payoff target: the month a debt should be paid off by (stored as the
-- first of that month). The plan pays the debt enough each month to meet it
-- out of the same monthly payment, like a promotion's deadline, and warns
-- when it can't. NULL: no target.
ALTER TABLE debts ADD COLUMN payoff_by TEXT;
