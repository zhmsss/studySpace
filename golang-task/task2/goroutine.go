package task2

import (
	"fmt"
	"sync"
	"time"
)

// 题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
// 考察点 ： go 关键字的使用、协程的并发执行。

func Printer() {
	fmt.Println("starting to print")
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i += 2 {
			fmt.Printf("print odd: %d \n", i)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		for i := 2; i <= 10; i += 2 {
			fmt.Printf("print even: %d \n", i)
		}
	}()

	wg.Wait()
	fmt.Print("print end")

}

// 题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
// 考察点 ：协程原理、并发任务调度。

type Task func()

type TaskResult struct {
	TaskId    int
	StartTime time.Time
	EndTime   time.Time
	Duration  time.Duration
	Success   bool
	Error     error
}

type Scheduler struct {
	tasks     []Task
	results   []TaskResult
	wg        sync.WaitGroup
	mu        sync.Mutex
	startTime time.Time
	endTime   time.Time
}

func NewSchedual() *Scheduler {
	return &Scheduler{
		tasks:   make([]Task, 0),
		results: make([]TaskResult, 0),
	}
}

func (s *Scheduler) addTask(task Task) {
	s.tasks = append(s.tasks, task)
}

func (s *Scheduler) Run() {
	s.startTime = time.Now()
	s.results = make([]TaskResult, len(s.tasks))
	for i, task := range s.tasks {
		s.wg.Add(1)
		go func(id int, ta Task) {
			defer s.wg.Done()

			result := TaskResult{
				TaskId:    id,
				StartTime: time.Now(),
			}

			defer func() {
				result.EndTime = time.Now()
				result.Duration = result.EndTime.Sub(result.StartTime)
				if r := recover(); r != nil {
					result.Success = false
					result.Error = fmt.Errorf("task paniced: %v", r)
				}
				s.mu.Lock()
				s.results[id] = result
				s.mu.Unlock()

			}()
			ta()
			result.Success = true

		}(i, task)
	}

	s.wg.Wait()
	s.endTime = time.Now()

}

func (s *Scheduler) PrintResult() {

	for _, result := range s.results {
		status := "成功"
		if !result.Success {
			status = "失败"
		}

		fmt.Printf("任务%d: %s，耗时: %v", result.TaskId, status, result.Duration)
		if result.Error != nil {
			fmt.Printf(", 错误：%v ", result.Error)
		}
		fmt.Println()
	}
}

func task1() {
	time.Sleep(500 * time.Millisecond)
	fmt.Println("任务1执行完成")
}

func task2() {
	time.Sleep(1100 * time.Millisecond)
	fmt.Println("任务2执行完成")
}

func task3() {
	time.Sleep(3300 * time.Millisecond)
	fmt.Println("任务3执行完成")
}

func task4() {
	time.Sleep(5000 * time.Millisecond)
	panic("任务执行出错")
}
