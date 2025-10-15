package task2

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func Counter() {
	var counter int64

	var wg sync.WaitGroup

	numGoroutines := 10
	incrementsPerRoutine := 1000

	for i := 0; i < numGoroutines; i++ {

		wg.Add(1)

		go func(id int) {
			defer wg.Done()
			for j := 0; j < incrementsPerRoutine; j++ {
				atomic.AddInt64(&counter, 1)
			}
			fmt.Printf("协程：%d,完成任务\n", id)
		}(i)

	}

	wg.Wait()
	fmt.Printf("end, count:%d", counter)
	var value int64 = 100
	swapped := atomic.CompareAndSwapInt64(&value, 100, 200)
	fmt.Printf("比较交换（100-》200）成功：%t,新值：%d\n", swapped, value)

}
