ALTER TABLE loom_month
ADD COLUMN upcoming_warp_total INT NULL,
ADD COLUMN upcoming_price INT NULL DEFAULT NULL,
ADD COLUMN upcoming_start DATE NULL;
