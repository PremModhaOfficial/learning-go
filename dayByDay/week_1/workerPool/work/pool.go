package work

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type Executor interface {
	Execute() error
	OnError(error)
}

type Pool struct {
	numWorkers int
	tasks      chan Executor
	start      sync.Once
	stop       sync.Once
	quit       chan struct{}
	wg         sync.WaitGroup
}

func (p *Pool) Wait() {
	p.wg.Wait()
	fmt.Printf("\nDONE")
}

func NewPool(numWorkers, taksChannelSize int) (*Pool, error) {
	if numWorkers <= 0 {
		return nil, errors.New("need Positive and non zero workers")
	}
	if taksChannelSize <= 0 {
		return nil, errors.New("need channel size to be non zero positive")
	}

	return &Pool{
		numWorkers: numWorkers,
		tasks:      make(chan Executor, taksChannelSize),
		start:      sync.Once{},
		stop:       sync.Once{},
		quit:       make(chan struct{}),
	}, nil
}

func (p *Pool) Stop() {
	p.stop.Do(func() {
		close(p.quit)
		p.wg.Wait()
	})
}

func (p *Pool) Start(ctx context.Context) {
	p.start.Do(func() {
		p.StartWorker(ctx)
	})
}

func (p *Pool) StartWorker(ctx context.Context) {
	for i := 0; i < p.numWorkers; i++ {
		go func(workerNum int) {
			p.wg.Add(1)
			defer p.wg.Done()
			// fmt.Printf("worker %d started Work\n", workerNum)
			for {
				select {
				case <-ctx.Done():
					return
				case <-p.quit:
					return
				case task, ok := <-p.tasks:
					if !ok {
						return
					}
					if err := task.Execute(); err != nil {
						task.OnError(err)
					}
					fmt.Printf("worker %d finished Work\n", workerNum)
				}
			}
		}(i)
	}
}

func (p *Pool) AddTask(t Executor) {
	select {
	case p.tasks <- t:
	case <-p.quit:

	}
}
