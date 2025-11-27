package query

import (
	"github.com/jmoiron/sqlx"
)

type CloserTypes[C Config] interface {
	*RawQuery[C] | *RawStmt[C] | *ReturningRawStmt[C]
}

type Closer[C Config, CloserT CloserTypes[C]] interface {
	Prev() Clause
	Err() error
	SetPrev(prev Clause)
	DB() *sqlx.DB
	End() CloserT
}

type GenericBasicClause[P, N Clause] struct {
	prev P
	next N
}

type BasicClause = GenericBasicClause[Clause, Clause]

type ClosingSQL[C Config, Closing CloserTypes[C]] struct {
	BasicClause
}

func NewClosingSQL[C Config, Closing CloserTypes[C]](p Clause) *ClosingSQL[C, Closing] {
	return &ClosingSQL[C, Closing]{
		BasicClause: BasicClause{
			prev: p,
		},
	}
}

func (c *ClosingSQL[C, Closing]) End() Closing {
	var (
		closing Closing
		a       any = &closing
	)

	switch closing := a.(type) {
	case **RawQuery[C]:
		prev := c.prev
		var returned returnedValue

		for prev != nil && returned == nil {
			returned, _ = prev.(returnedValue)

			prev = prev.Prev()
		}

		if returned == nil {
			panic("no value to be returned")
		}

		*closing = &RawQuery[C]{
			last:      c.prev,
			returning: returned.GetReturnedValues(),
		}
	case **RawStmt[C]:
		*closing = &RawStmt[C]{
			last: c.prev,
		}
	case **ReturningRawStmt[C]:
		*closing = &ReturningRawStmt[C]{
			RawStmt[C]{
				last: c.prev,
			},
		}
	default:
		panic("unreachable")
	}

	return closing

}

// Helper method. Overriding one of them means overriding all of them

// prev method related => needs to be re-implemented

func (c *GenericBasicClause[P, N]) Err() error {
	if Clause(c.prev) == nil {
		return nil
	}

	return c.prev.Err()
}
func (c *GenericBasicClause[P, N]) DB() *sqlx.DB        { return c.prev.DB() }
func (c *GenericBasicClause[P, N]) Prev() Clause        { return c.prev }
func (c *GenericBasicClause[P, N]) setPrev(prev P)      { c.prev = prev }
func (c *GenericBasicClause[P, N]) SetPrev(prev Clause) { c.setPrev(prev.(P)) }

func (c *GenericBasicClause[P, N]) Next() Clause        { return c.next }
func (c *GenericBasicClause[P, N]) setNext(next N)      { c.next = next }
func (c *GenericBasicClause[P, N]) SetNext(next Clause) { c.setNext(next.(N)) }
