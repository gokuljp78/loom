ALTER TABLE loom_month
ADD COLUMN warp_total INT NOT NULL DEFAULT 0;

UPDATE loom_month lm
SET warp_total = (
    SELECT COALESCE(MAX(saree_to), 0)
    FROM loom_price_slab lps
    WHERE lps.loom_month_id = lm.id
)
WHERE warp_total = 0;
