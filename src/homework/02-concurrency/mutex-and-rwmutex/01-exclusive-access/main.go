// 题目：互斥锁代码示例

package main

import (
	"fmt"
	"sync"
)

var (
	count int
	mu    sync.Mutex
) //定义锁和全局计数变量

func add() {
	mu.Lock()   //获取锁
	count++     //修改共享数据
	mu.Unlock() //释放锁
}

func main() {
	//定义waitgroup进行并发操作
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			add()
		}() //创建匿名函数, 当goroutine结束时，就进行计数
	}
	//谁启动的 goroutine，谁就负责在这个 goroutine 内部调用 Done()。
	//defer 必须写在真正执行工作的那个函数里。
	wg.Wait()

	fmt.Println("最终结果", count) // 不加锁保护会出现计数小于1000
}
