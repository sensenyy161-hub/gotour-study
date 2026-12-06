package main

import (
	"errors"
	"fmt"
	"strconv"
)

type MyError struct {
	err error
	msg string
}

func moreDefer() {
	defer fmt.Println(1)
	defer fmt.Println(2)
	defer fmt.Println(3)
}

func (e MyError) Error() string {
	return e.err.Error() + e.msg
}

// 函数
func add(a, b int) (int, error) {
	if a < 0 || b < 0 {
		return 0, errors.New("a b 不能为负数")
	} else {
		return a + b, nil
	}
}

func main() {
	i, err := strconv.Atoi("a")
	if err != nil {
		newError := MyError{err, "数据上传问题"}
		fmt.Println(newError.Error())
	} else {
		fmt.Println(i)
	}

	a, err := add(1, 3)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(a)
	}
	//defer有一个调用栈 越早定义的在栈底 晚调用
	moreDefer()
}
