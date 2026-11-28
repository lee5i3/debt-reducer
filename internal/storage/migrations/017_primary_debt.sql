-- The primary debt gets the plan's extra money first, whatever the strategy
-- says; the strategy orders the rest. One column, so there can only ever be
-- one. Deleting that debt clears it.
ALTER TABLE settings ADD COLUMN primary_debt_id INTEGER REFERENCES debts (id) ON DELETE SET NULL;
