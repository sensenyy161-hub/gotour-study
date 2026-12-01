package main

import (
	"errors"
	"fmt"
)

func add(a int, b int) (int, error) {
	if a < 0 || b < 0 {
		return 0, errors.New("a,b不能小于0")
	}
	return a + b, nil
}

// 匿名函数和函数的闭包
func colsure() func() int {
	i := 1
	return func() int {
		i = i + 1
		return i
	}
}

// 方法 方法有接收者 接受者可以通过.方法名来调用方法
type Age uint

func (age Age) string() {
	fmt.Println("the age is ", age)
}

func main() {
	// a, err := add(1, 2)
	// if err != nil {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Println(a)
	// }
	c1 := colsure()
	fmt.Println(c1())
	fmt.Println(c1())
	fmt.Println(c1())

	age := Age(25)
	age.string()
}
