-- Round each payment up to whole dollars (each debt's minimum and the
-- money that clears promotions in time) so the plan doesn't pay cents.
-- On by default, existing plans included.
ALTER TABLE settings ADD COLUMN round_up INTEGER NOT NULL DEFAULT 1 CHECK (round_up IN (0, 1));
