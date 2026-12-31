// 题目：给定 s := []int{10, 20, 30, 40, 50}，分别打印 s[1:4]、s[:3]、s[2:]、s[:]，对照注释里的预期结果核对。

package main

import "fmt"

func main() {
	s := []int{10, 20, 30, 40, 50}
	fmt.Println(s[1:4]) // 20 30 40
	fmt.Println(s[:3])  // 10 20 30
	fmt.Println(s[2:])  // 30 40 50
	fmt.Println(s[:])   // 10 20 30 40 50
}
