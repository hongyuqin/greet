package main

import (
	"errors"
	"fmt"
	"sync"
)

const courseName = "Go 基础入门"

type Student struct {
	Name  string
	Score int
}

func (s Student) Level() string {
	if s.Score >= 60 {
		return "及格"
	}
	return "需要继续练习"
}

type Greeter interface {
	Greet() string
}

func (s Student) Greet() string {
	return fmt.Sprintf("你好，我是 %s", s.Name)
}

func printGreeting(g Greeter) {
	fmt.Println(g.Greet())
}

func increaseScore(s *Student, points int) {
	s.Score += points
}

func add(a, b int) int {
	return a + b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("除数不能为 0")
	}
	return a / b, nil
}

func sumConcurrently(numbers []int) int {
	results := make(chan int, len(numbers))
	var wg sync.WaitGroup

	for _, number := range numbers {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			results <- n * n
		}(number)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	total := 0
	for result := range results {
		total += result
	}
	return total
}

func main() {
	fmt.Println("==", courseName, "==")

	name := "小明"
	age := 18
	fmt.Printf("变量: name=%s, age=%d\n", name, age)

	if age >= 18 {
		fmt.Println("流程控制: 已成年")
	}

	for i := 1; i <= 3; i++ {
		fmt.Printf("循环: 第 %d 次练习\n", i)
	}

	fmt.Println("函数: 2 + 3 =", add(2, 3))

	scores := []int{80, 90, 75}
	scores = append(scores, 95)
	fmt.Println("切片:", scores)

	cities := map[string]string{
		"北京": "Beijing",
		"上海": "Shanghai",
	}
	fmt.Println("映射:", cities["北京"])

	student := Student{Name: name, Score: 88}
	increaseScore(&student, 2)
	fmt.Printf("结构体和方法: %+v, 评价=%s\n", student, student.Level())
	printGreeting(student)

	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("错误:", err)
	} else {
		fmt.Println("错误处理: 10 / 2 =", result)
	}

	fmt.Println("并发: 平方和 =", sumConcurrently([]int{1, 2, 3, 4}))
}
