package manager

import (
	"fmt"
	"time"

	"powerloom/internal/features/payroll"
)

type WorkerChartDaily struct {
	Date       string `json:"date"`
	SareeCount int    `json:"saree_count"`
	Earnings   int    `json:"earnings"`
}

type WorkerChartByLoom struct {
	LoomNo     int `json:"loom_no"`
	SareeCount int `json:"saree_count"`
	Earnings   int `json:"earnings"`
}

type WorkerPerformanceChart struct {
	WorkerID int64  `json:"worker_id"`
	Name     string `json:"name"`
	Summary  struct {
		TotalSarees   int `json:"total_sarees"`
		TotalEarnings int `json:"total_earnings"`
		ActiveDays    int `json:"active_days"`
		LoomsWorked   int `json:"looms_worked"`
	} `json:"summary"`
	Daily  []WorkerChartDaily  `json:"daily"`
	ByLoom []WorkerChartByLoom `json:"by_loom"`
}

type WorkerListItem struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	TotalSarees   int    `json:"total_sarees"`
	TotalEarnings int    `json:"total_earnings"`
}

func (r *Repository) ListWorkersForPerformance() ([]WorkerListItem, error) {
	rows, err := r.db.Query(`
		SELECT w.id, w.name, COALESCE(SUM(wp.saree_count), 0)
		FROM workers w
		LEFT JOIN worker_production wp ON wp.worker_id = w.id
		WHERE w.admission_status = 'admitted'
		GROUP BY w.id, w.name
		ORDER BY w.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []WorkerListItem
	for rows.Next() {
		var w WorkerListItem
		if err := rows.Scan(&w.ID, &w.Name, &w.TotalSarees); err != nil {
			return nil, err
		}
		w.TotalEarnings, _ = payroll.CalcWorkerTotalEarnings(r.db, w.ID)
		out = append(out, w)
	}
	return out, nil
}

func (r *Repository) GetWorkerPerformanceChart(workerID int64) (*WorkerPerformanceChart, error) {
	var name string
	err := r.db.QueryRow("SELECT name FROM workers WHERE id = ?", workerID).Scan(&name)
	if err != nil {
		return nil, fmt.Errorf("worker not found")
	}

	rows, err := r.db.Query(`
		SELECT wp.loom_month_id, wp.saree_count, wp.production_date, l.loom_no
		FROM worker_production wp
		JOIN looms l ON l.id = wp.loom_id
		WHERE wp.worker_id = ?
		ORDER BY wp.production_date ASC, wp.created_at ASC`, workerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cumulative := make(map[int64]int)
	dailyMap := make(map[string]*WorkerChartDaily)
	loomMap := make(map[int]struct {
		sarees   int
		earnings int
	})
	loomSet := make(map[int]bool)

	out := &WorkerPerformanceChart{WorkerID: workerID, Name: name}

	for rows.Next() {
		var monthID int64
		var count, loomNo int
		var prodDate time.Time
		if err := rows.Scan(&monthID, &count, &prodDate, &loomNo); err != nil {
			return nil, err
		}
		dateStr := prodDate.Format("2006-01-02")
		before := cumulative[monthID]
		amount, _ := payroll.CalcMarginalEarnings(r.db, int(monthID), before, count)
		cumulative[monthID] = before + count

		out.Summary.TotalSarees += count
		out.Summary.TotalEarnings += amount
		loomSet[loomNo] = true

		if d, ok := dailyMap[dateStr]; ok {
			d.SareeCount += count
			d.Earnings += amount
		} else {
			dailyMap[dateStr] = &WorkerChartDaily{Date: dateStr, SareeCount: count, Earnings: amount}
		}

		l := loomMap[loomNo]
		l.sarees += count
		l.earnings += amount
		loomMap[loomNo] = l
	}

	out.Summary.ActiveDays = len(dailyMap)
	out.Summary.LoomsWorked = len(loomSet)

	for _, d := range dailyMap {
		out.Daily = append(out.Daily, *d)
	}
	sortDaily(out.Daily)

	for loomNo, l := range loomMap {
		out.ByLoom = append(out.ByLoom, WorkerChartByLoom{
			LoomNo: loomNo, SareeCount: l.sarees, Earnings: l.earnings,
		})
	}
	sortByLoom(out.ByLoom)

	if out.Daily == nil {
		out.Daily = []WorkerChartDaily{}
	}
	if out.ByLoom == nil {
		out.ByLoom = []WorkerChartByLoom{}
	}
	return out, nil
}

func sortDaily(d []WorkerChartDaily) {
	for i := 0; i < len(d); i++ {
		for j := i + 1; j < len(d); j++ {
			if d[j].Date < d[i].Date {
				d[i], d[j] = d[j], d[i]
			}
		}
	}
}

func sortByLoom(b []WorkerChartByLoom) {
	for i := 0; i < len(b); i++ {
		for j := i + 1; j < len(b); j++ {
			if b[j].LoomNo < b[i].LoomNo {
				b[i], b[j] = b[j], b[i]
			}
		}
	}
}
