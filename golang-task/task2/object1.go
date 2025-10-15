package task2

import (
	"fmt"
	"math"
)

// 题目 ：定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。
// 考察点 ：接口的定义与实现、面向对象编程风格。

type Sharp interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Length float64
	Width  float64
}

type Circle struct {
	Radius float64
}

func (r Rectangle) Area() float64 {
	return r.Length * r.Width

}
func (r Rectangle) Perimeter() float64 {
	return r.Length*2 + r.Width*2
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * c.Radius * math.Pi
}

func printInfo(s Sharp) {
	// rect := Rectangle{Length: 3.5,Width: 7}
	fmt.Printf("面积：%.2f,周长：%.2f \n", s.Area(), s.Perimeter())
}
