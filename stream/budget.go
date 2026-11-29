package stream

import (
	"io"

	"github.com/malivvan/binco"
)

// BudgetUnmarshaler is implemented by streaming serializers that enforce a
// decode budget.
type BudgetUnmarshaler[T any] interface {
	Serializer[T]
	UnmarshalBudget(r Reader, budget *binco.Budget) (T, int, error)
}

// BudgetSkipper is implemented by streaming serializers that charge a budget
// while skipping.
type BudgetSkipper interface {
	SkipBudget(r Reader, budget *binco.Budget) (int, error)
}

// UnmarshalBudget decodes through s, charging budget when s supports it.
func UnmarshalBudget[T any](s Serializer[T], r Reader, budget *binco.Budget) (T, int, error) {
	if u, ok := any(s).(BudgetUnmarshaler[T]); ok {
		return u.UnmarshalBudget(r, budget)
	}
	return s.Unmarshal(r)
}

// SkipBudget skips through s, charging budget when s supports it.
func SkipBudget[T any](s Serializer[T], r Reader, budget *binco.Budget) (int, error) {
	if u, ok := any(s).(BudgetSkipper); ok {
		return u.SkipBudget(r, budget)
	}
	return s.Skip(r)
}

// DecodeBudget is Decode with a per-decode budget.
func DecodeBudget[T any](s Serializer[T], r io.Reader, budget *binco.Budget) (T, int, error) {
	return UnmarshalBudget(s, NewReader(r), budget)
}
