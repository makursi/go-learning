// 题目：读写锁代码示例

package main

import (
	"fmt"
	"sync"
)

// 定义Counter结构体

type Counter struct {
	count int
	mu    sync.RWMutex
}

// 读取数据
func (c *Counter) Get() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.count

}

// 写入数据

func (c *Counter) Add() {
	c.mu.Lock()         //获取写入锁
	defer c.mu.Unlock() //释放写入锁
	c.count++
}

func main() {

	var wg sync.WaitGroup

	counter := Counter{}

	// 100个读取
	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			counter.Get()
		}()
	}

	//10个写入
	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			counter.Add()
		}()
	}

	wg.Wait()

	fmt.Print("最终访问量", counter.Get())
}
