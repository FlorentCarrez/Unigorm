package query

import "database/sql"

type CloserTypes[C Config] interface {
	*RawQuery[C] | *RawStmt[C] | *ReturningRawStmt[C]
}

type Closer[C Config, CloserT CloserTypes[C]] interface {
	Prev() Clause
	Err() error
	SetPrev(prev Clause)
	DB() *sql.DB
	End() CloserT
}

type GenericBasicClause[P, N Clause] struct {
	prev P
	next N
}

type BasicClause = GenericBasicClause[Clause, Clause]

type closingSQL[C Config, Closing CloserTypes[C]] struct {
	BasicClause
}

func newClosingSQL[C Config, Closing CloserTypes[C]](p Clause) *closingSQL[C, Closing] {
	return &closingSQL[C, Closing]{
		BasicClause: BasicClause{
			prev: p,
		},
	}
}

func (c *closingSQL[C, Closing]) End() Closing {
	var (
		closing Closing
		a       any = &closing
	)

	switch closing := a.(type) {
	case **RawQuery[C]:
		prev := c.prev
		var selectClause *Selecter[C]

		for prev != nil && selectClause == nil {
			selectClause, _ = prev.(*Selecter[C])

			prev = prev.Prev()
		}

		if selectClause == nil {
			panic("no select clause found")
		}

		*closing = &RawQuery[C]{
			last:      c.prev,
			returning: selectClause.selections,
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

func (c *GenericBasicClause[P, N]) Err() error          { return c.prev.Err() }
func (c *GenericBasicClause[P, N]) Prev() Clause        { return c.prev }
func (c *GenericBasicClause[P, N]) Next() Clause        { return c.next }
func (c *GenericBasicClause[P, N]) setNext(next N)      { c.next = next }
func (c *GenericBasicClause[P, N]) setPrev(prev P)      { c.prev = prev }
func (c *GenericBasicClause[P, N]) SetNext(next Clause) { c.setNext(next.(N)) }
func (c *GenericBasicClause[P, N]) SetPrev(prev Clause) { c.setPrev(prev.(P)) }
func (c *GenericBasicClause[P, N]) DB() *sql.DB         { return c.prev.DB() }
