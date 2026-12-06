package main

import (
	"fmt"
	"sync"
)

var (
	sum   int
	mutex sync.Mutex
	wg    sync.WaitGroup
)

func add(i int) {
	mutex.Lock()
	defer mutex.Unlock()
	sum += i
}

func doOnce() {
	var once sync.Once
	onceBody := func() {
		fmt.Println("only once")
	}
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			once.Do(onceBody)
			done <- true
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}
}
func main() {
	wg.Add(100)
	for i := 0; i < 100; i++ {
		go func() {
			defer wg.Done()
			add(10)
		}()
	}
	wg.Wait()
	fmt.Println(sum)

	//channel是并发安全的 因为有互斥锁 这个案例没有使用channel 演示资源竞争 不安全
	//要解决的话要确保同时只有一个协程在进行 使用sync.Mutex互斥锁

	//sync.once
	doOnce()
}
