package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	var i int = 10
	fmt.Println(i)

	var (
		j int = 0
		k int = 1
	)

	fmt.Println(k, j)

	var s1 string = "Hello"
	var s3 string = "world"

	fmt.Println("s1 + s2 =", s1+" "+s3)
	//指针 pi指向i的地址 所以*pi = i
	pi := &i
	fmt.Println(*pi)

	i = 20 //赋值

	fmt.Println("i的新值为:", i)

	const name = "senenyy" //常量

	//iota常量生成器
	// const(
	// 	one = 1
	// 	two = 2
	// 	three = 3
	// )
	const (
		one = iota + 1
		two
		three
	)

	fmt.Println(one, two, three)

	//类型转换
	//通过包strconv的Itoa函数可以把一个int类型转为string类型，Atoi函数则用来把string类型转为int类型。
	i2s := strconv.Itoa(i)
	s2i, err := strconv.Atoi(i2s)
	fmt.Println(i2s, s2i, err)

	//数字类型之间 可以强制转换
	f64 := 10.3456
	i2f := float64(i)
	f2i := int(f64)
	fmt.Println(i2f, f2i)

	//strings包
	fmt.Println(strings.HasPrefix(s1, "H")) //s1的前缀是否是H
	fmt.Println(strings.Index(s1, "o"))     //查找s1中的o
}
