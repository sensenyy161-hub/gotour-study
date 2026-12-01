package main

import "fmt"

type person struct {
	name string
	age  int
	add  addr
}

type addr struct {
	province string
	city     string
}

// 接口 定义一个接口
type Stringer interface {
	String() string
}

// 重写接口里面的string方法给person类型
func (p person) String() string {
	return fmt.Sprintf("name : %s,age : %d", p.name, p.age)
}

// 定义一个可以打印这个接口的函数
func printString(s fmt.Stringer) {
	fmt.Println(s.String())
}

func main() {
	sensen := person{
		name: "sensenyy",
		age:  19,
		add: addr{
			province: "jiangsu",
			city:     "zhangjiagang",
		},
	}
	fmt.Println(sensen.add.city)

	printString(sensen)
}
