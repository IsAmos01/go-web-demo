package workerpool

import (
	"sync"
	"sync/atomic"
)

// Task represents a task to execute
type Task func()

// Pool is a high-performance goroutine pool
type Pool struct {
	capacity int32
	running  int32
	waiting  int32
	tasks    chan Task
	workers  chan struct{}
	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

// New creates a pool with given capacity and queue size
func New(capacity int, queueSize int) *Pool {
	if capacity <= 0 {
		capacity = 100
	}
	if queueSize <= 0 {
		queueSize = 1024
	}
	p := &Pool{
		capacity: int32(capacity),
		tasks:    make(chan Task, queueSize),
		workers:  make(chan struct{}, capacity),
		stopCh:   make(chan struct{}),
	}
	go p.dispatch()
	return p
}

// Submit 提交任务到协程池，若池已关闭返回false
func (p *Pool) Submit(task Task) bool {
	select {
	case <-p.stopCh:
		return false
	default:
	}
	atomic.AddInt32(&p.waiting, 1)
	select {
	case p.tasks <- task:
		return true
	case <-p.stopCh:
		atomic.AddInt32(&p.waiting, -1)
		return false
	}
}

// Running returns number of running workers
func (p *Pool) Running() int {
	return int(atomic.LoadInt32(&p.running))
}

// Waiting returns number of pending tasks
func (p *Pool) Waiting() int {
	return int(atomic.LoadInt32(&p.waiting))
}

// Cap returns pool capacity
func (p *Pool) Cap() int {
	return int(atomic.LoadInt32(&p.capacity))
}

// Resize 动态调整协程池容量
func (p *Pool) Resize(size int) {
	if size <= 0 {
		return
	}
	atomic.StoreInt32(&p.capacity, int32(size))
	// rebuild workers semaphore
	p.workers = make(chan struct{}, size)
}

// Stop 优雅关闭协程池，等待所有已提交任务执行完毕
func (p *Pool) Stop() {
	p.stopOnce.Do(func() {
		close(p.stopCh)
		close(p.tasks)
		p.wg.Wait()
	})
}

func (p *Pool) dispatch() {
	for {
		select {
		case task, ok := <-p.tasks:
			if !ok {
				return
			}
			atomic.AddInt32(&p.waiting, -1)
			p.workers <- struct{}{} // 占用一个worker槽位
			p.wg.Add(1)
			atomic.AddInt32(&p.running, 1)
			go p.execute(task)
		}
	}
}

func (p *Pool) execute(task Task) {
	defer func() {
		atomic.AddInt32(&p.running, -1)
		<-p.workers // 释放worker槽位
		p.wg.Done()
		// recover panic to prevent single task crash from affecting the pool
		recover()
	}()
	task()
}
