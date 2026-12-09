package transaction

import (
	"context"
	"sync"
)

type WorkerPool struct {
	processor TransactionProcessor
	workerNum int
}

func NewWorkerPool(
	processor TransactionProcessor,
	workerNum int,
) *WorkerPool {
	return &WorkerPool{
		processor: processor,
		workerNum: workerNum,
	}
}

func (p *WorkerPool) worker(
	ctx context.Context,
	id int,
	jobs <-chan Transaction,
	results chan<- ProcessResult,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return

		case tx, ok := <-jobs:
			if !ok {
				return
			}

			err := p.processor.Process(ctx, tx)

			result := ProcessResult{
				TxHash: tx.Hash,
				Err:    err,
			}

			select {
			case results <- result:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (p *WorkerPool) Run(
	ctx context.Context,
	jobs <-chan Transaction,
	results chan<- ProcessResult,
) {
	var wg sync.WaitGroup

	for i := 1; i <= p.workerNum; i++ {
		wg.Add(1)
		go p.worker(ctx, i, jobs, results, &wg)
	}

	wg.Wait()
	close(results)
}
