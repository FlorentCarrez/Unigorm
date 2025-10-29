package query

import "database/sql"

type CloserTypes[C Config] interface {
	*RawQuery[C] | *RawStmt[C] | *ReturningRawStmt[C]
}

type Closer[C Config, CloserT CloserTypes[C]] interface {
	Prev() State
	Err() error
	SetPrev(prev State)
	DB() *sql.DB
	End() CloserT
}

type closingSQL[C Config, Closing CloserTypes[C]] struct {
	prev State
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

func (c *closingSQL[C, Cl]) Err() error         { return c.prev.Err() }
func (c *closingSQL[C, Cl]) Prev() State        { return c.prev }
func (c *closingSQL[C, Cl]) SetPrev(prev State) { c.prev = prev }
func (c *closingSQL[C, Cl]) DB() *sql.DB        { return c.prev.DB() }
