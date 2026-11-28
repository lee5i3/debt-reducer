-- Each debt in a month is marked Paid or Skipped on its own. A month is
-- done (plan_months.status set) once every debt in it is marked; until then
-- its marked debts are kept here with plan_months.status = ''.
ALTER TABLE plan_month_debts ADD COLUMN status TEXT NOT NULL DEFAULT '' CHECK (status IN ('', 'paid', 'skip'));

-- Months marked before this were marked as a whole: every debt in them
-- shares the month's status.
UPDATE plan_month_debts
   SET status = COALESCE((SELECT m.status FROM plan_months m WHERE m.month = plan_month_debts.month), '');
