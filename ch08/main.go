package main

import (
	"fmt"
	"time"
)

func main() {
	go fmt.Println("hello")
	fmt.Println("go")
	time.Sleep(time.Second)

	//如果开启了多个协程 通过管道来解决问题
	ch := make(chan string) //chan是关键字 表示是channel类型 string表示channel里的数据是string类型
	//接收 <- chan
	//发送 chan <-
	//没有设置容量 只是用来传输数据

	go func() {
		fmt.Println("hello tls")
		ch <- "goroutine 完成"
	}()

	fmt.Println("我是main goroutine")
	//如果ch里面没有值 则阻塞等待
	v := <-ch
	fmt.Println("接受到的值为:", v)

	//创建一个有缓冲通道
	cacheCh := make(chan int, 5)
	//内部是一个队列 先进先出
	//如果队列满了 则阻塞等待 然后出一个 就能再进一个
	cacheCh <- 2
	cacheCh <- 3
	fmt.Println(cap(cacheCh), len(cacheCh))

	//关闭管道 关闭之后就不能往里面发送数据
	close(cacheCh)
}
