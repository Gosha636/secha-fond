package company

import "sort"

// TopByRevenue возвращает до limit крупнейших компаний по выручке.
func TopByRevenue(companies []Company, limit int) []Company {
	result := append([]Company(nil), companies...)

	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Revenue() > result[j].Revenue()
	})

	if limit < len(result) {
		result = result[:limit]
	}

	return result
}

// Revenue возвращает выручку в млн руб. (0, если её нет).
func (c Company) Revenue() float64 {
	if c.Report.GainSum == nil {
		return 0
	}

	return *c.Report.GainSum / 1000
}
