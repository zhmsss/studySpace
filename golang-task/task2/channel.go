package task2

import (
	"fmt"
)

// 题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
// 考察点 ：通道的基本使用、协程间通信。
func Generate() {
	nums := make(chan int)
	go func() {
		for i := 1; i <= 10; i++ {
			nums <- i
		}
		close(nums)

	}()

	for num := range nums {
		fmt.Printf("接收到的数字： %d \n", num)
	}
}

// 题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
// 考察点 ：通道的缓冲机制。
func Producer(ch chan<- int, num int) {
	for i := 0; i < num; i++ {
		ch <- i
		fmt.Printf("发送：%d \n", i)
	}
	close(ch)
}

func Consumer(ch <-chan int) {
	for num := range ch {
		fmt.Printf("接收：%d \n", num)
	}
}
