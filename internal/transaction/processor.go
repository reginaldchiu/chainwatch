package transaction

import "context"

type TransactionProcessor interface {
	Process(ctx context.Context, tx Transaction) error
}

type DefaultTransactionProcessor struct{}

func NewDefaultTransactionProcessor() *DefaultTransactionProcessor {
	return &DefaultTransactionProcessor{}
}

func (p *DefaultTransactionProcessor) Process(
	ctx context.Context,
	tx Transaction,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := tx.Validate(); err != nil {
		return err
	}

	return nil
}

var _ TransactionProcessor = (*DefaultTransactionProcessor)(nil)
