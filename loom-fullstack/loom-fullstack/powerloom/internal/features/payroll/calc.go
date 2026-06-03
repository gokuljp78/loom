package payroll

import (
	"database/sql"
	"fmt"
)

type SlabLine struct {
	Range  string `json:"range"`
	Count  int    `json:"count"`
	Price  int    `json:"price"`
	Amount int    `json:"amount"`
}

func CalcWorkerTotalEarnings(db *sql.DB, workerID int64) (int, error) {
	rows, err := db.Query(`
		SELECT lm.id, SUM(wp.saree_count)
		FROM worker_production wp
		JOIN loom_month lm ON lm.id = wp.loom_month_id
		WHERE wp.worker_id = ?
		GROUP BY lm.id`, workerID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	total := 0
	for rows.Next() {
		var monthID, sareeCount int
		if err := rows.Scan(&monthID, &sareeCount); err != nil {
			continue
		}
		total += calcMonthEarnings(db, monthID, sareeCount)
	}
	return total, nil
}

func calcMonthEarnings(db *sql.DB, loomMonthID, totalSaree int) int {
	slabRows, err := db.Query(`
		SELECT saree_from, saree_to, price FROM loom_price_slab
		WHERE loom_month_id = ? ORDER BY saree_from`, loomMonthID)
	if err != nil {
		return 0
	}
	defer slabRows.Close()

	remaining := totalSaree
	amount := 0
	for slabRows.Next() && remaining > 0 {
		var from, to, price int
		if err := slabRows.Scan(&from, &to, &price); err != nil {
			break
		}
		slabSize := to - from + 1
		count := slabSize
		if remaining < slabSize {
			count = remaining
		}
		amount += count * price
		remaining -= count
	}
	return amount
}

// CalcMarginalEarnings returns payment for addCount sarees when before sarees are already counted on this warp.
func CalcMarginalEarnings(db *sql.DB, loomMonthID, before, addCount int) (int, []SlabLine) {
	if addCount <= 0 {
		return 0, nil
	}
	after := calcMonthEarnings(db, loomMonthID, before+addCount)
	beforeAmt := calcMonthEarnings(db, loomMonthID, before)
	amount := after - beforeAmt

	slabRows, err := db.Query(`
		SELECT saree_from, saree_to, price FROM loom_price_slab
		WHERE loom_month_id = ? ORDER BY saree_from`, loomMonthID)
	if err != nil {
		return amount, nil
	}
	defer slabRows.Close()

	skipped := before
	remaining := addCount
	var lines []SlabLine
	for slabRows.Next() && remaining > 0 {
		var from, to, price int
		if err := slabRows.Scan(&from, &to, &price); err != nil {
			break
		}
		slabSize := to - from + 1
		if skipped >= slabSize {
			skipped -= slabSize
			continue
		}
		available := slabSize - skipped
		count := available
		if remaining < count {
			count = remaining
		}
		lineAmt := count * price
		lines = append(lines, SlabLine{
			Range:  fmt.Sprintf("%d-%d", from, to),
			Count:  count,
			Price:  price,
			Amount: lineAmt,
		})
		remaining -= count
		skipped = 0
	}
	return amount, lines
}
