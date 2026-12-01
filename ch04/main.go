package main

import "fmt"

func main() {
	array := [5]string{"a", "b", "c", "d", "e"}

	for i := 0; i < 5; i++ {
		fmt.Println(array[i])
	}

	for i, v := range array {
		fmt.Println(i, v)
	}

	//切片
	slice := array[2:5]
	fmt.Println(slice)
	//切片的底层是数组 修改切片会修改数组
	slice[1] = "f"
	fmt.Println(array)

	//切片可以直接声明
	slice1 := make([]string, 4, 8) //数据类型 长度 容量 容量必须大于等于长度
	//容量是多余的空间 空着 方便以后append 当切片的长度要超过容量的适合会自动扩容
	fmt.Println(len(slice1), cap(slice1))
	slice2 := append(slice, "f")
	fmt.Println(slice2)

	//映射  map 键值对
	nameAgeMap := make(map[string]int)
	nameAgeMap["senen"] = 19

	age := nameAgeMap["senen"]
	fmt.Println(age)

	//map的[]操作可以返回两个值 一个是对应的value 一个是是否存在
	age, ok := nameAgeMap["sensen"]
	if ok {
		fmt.Println(age)
	} else {
		fmt.Println("不存在")
	}
	nameAgeMap["tls"] = 18
	nameAgeMap["lui"] = 20

	for k, v := range nameAgeMap {
		fmt.Println(k, v)
	}
	//删除
	delete(nameAgeMap, "senen")
	//获取长度
	fmt.Println(len(nameAgeMap))

}
