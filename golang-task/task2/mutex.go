package task2

import (
	"fmt"
	"sync"
)

// 题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ： sync.Mutex 的使用、并发数据安全。

type Count struct {
	value int
	mutex sync.Mutex
}

func (c *Count) increment() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.value++
}

func (c *Count) getValue() int {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.value
}

// 题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ：原子操作、并发数据安全。
func addOneThTimes(c *Count, wg *sync.WaitGroup) {
	singleCs := 1000
	defer wg.Done()
	for i := 1; i <= singleCs; i++ {
		c.increment()
	}
}

func PrintNum(c *Count) {
	fmt.Println(c.getValue())
}
