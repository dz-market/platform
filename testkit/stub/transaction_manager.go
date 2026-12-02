package stub

import "context"

type TransactionManager struct {
	Err error
}

func (m TransactionManager) Do(ctx context.Context, fn func(context.Context) error) error {
	if m.Err != nil {
		return m.Err
	}

	return fn(ctx)
}
