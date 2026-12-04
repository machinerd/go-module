package clause

import (
	"strings"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

func SetOrder(sortList []string, sortMap map[string]string, defaultSorts []string) []exp.OrderedExpression {
	orders := make([]exp.OrderedExpression, 0, len(sortList)+len(defaultSorts))

	usedFields := make(map[string]struct{})

	appendOrder := func(sort string) {
		isDesc := strings.HasPrefix(sort, "-")
		key := strings.TrimPrefix(sort, "-")

		// Allowlist 검증
		field, ok := sortMap[key]
		if !ok || field == "" {
			return
		}

		// 동일한 컬럼의 중복 정렬 방지
		if _, exists := usedFields[field]; exists {
			return
		}

		ie := goqu.I(field)

		if isDesc {
			orders = append(orders, ie.Desc().NullsLast())
		} else {
			orders = append(orders, ie.Asc().NullsLast())
		}

		usedFields[field] = struct{}{}
	}

	// 사용자 정렬 조건 우선 적용
	for _, sort := range sortList {
		appendOrder(sort)
	}

	// 기본 정렬 조건 추가
	for _, sort := range defaultSorts {
		appendOrder(sort)
	}

	return orders
}
