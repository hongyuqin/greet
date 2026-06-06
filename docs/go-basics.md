# Go 基础学习笔记

这份文档配合项目中的代码学习：

- `examples/basics/main.go`：Go 基础语法的可运行示例。
- `examples/basics/main_test.go`：基础单元测试示例。
- `internal/logic/greetlogic.go`：当前 go-zero 项目的实际业务逻辑。
- `internal/logic/greetlogic_test.go`：业务逻辑测试。

## 1. 如何运行

在项目根目录执行：

```powershell
go run ./examples/basics
go test ./...
go run greet.go
```

服务启动后，可以访问：

```text
http://localhost:8888/from/you
http://localhost:8888/from/me
```

接口会返回类似：

```json
{"message":"Hello, you!"}
```

## 2. 包、模块与入口

`go.mod` 定义了当前模块名：

```go
module greet
```

因此项目内部可以使用 `greet/internal/logic` 这样的导入路径。

每个 Go 文件都属于一个包。可执行程序使用 `package main`，并从
`func main()` 开始运行。目录通常对应一个包，同一目录中的 Go 文件应使用
相同的包名。

## 3. 变量、常量与基本类型

常用基本类型包括：

- `bool`：布尔值。
- `string`：UTF-8 字符串。
- `int`、`int64`：整数。
- `float64`：浮点数。
- `byte`：`uint8` 的别名，常用于字节。
- `rune`：`int32` 的别名，常用于表示 Unicode 字符。

常见声明方式：

```go
var age int = 18
name := "小明"
const courseName = "Go 基础入门"
```

`:=` 只能在函数内部使用。Go 变量声明后必须使用，否则编译器会报错。

## 4. 流程控制

Go 使用 `if`、`for` 和 `switch` 控制流程。条件外面不写括号：

```go
if age >= 18 {
	fmt.Println("已成年")
}

for i := 0; i < 3; i++ {
	fmt.Println(i)
}
```

Go 没有 `while` 关键字，可以使用只有条件的 `for`：

```go
for count < 3 {
	count++
}
```

## 5. 函数、多个返回值与错误

函数参数的类型写在参数名后面：

```go
func add(a, b int) int {
	return a + b
}
```

Go 函数可以返回多个值。错误通常作为最后一个返回值：

```go
result, err := divide(10, 2)
if err != nil {
	// 处理错误
}
```

Go 通常不使用异常处理普通业务错误，而是显式检查 `error`。这会让错误处理
路径清晰可见。

## 6. 数组、切片与映射

数组长度固定，并且长度是类型的一部分：

```go
numbers := [3]int{1, 2, 3}
```

切片 `slice` 是更常用的动态序列：

```go
scores := []int{80, 90, 75}
scores = append(scores, 95)
```

映射 `map` 存储键值对：

```go
cities := map[string]string{"北京": "Beijing"}
value, exists := cities["北京"]
```

读取不存在的键会得到该类型的零值，因此需要区分“键不存在”时，应检查
第二个返回值 `exists`。

## 7. 结构体、方法与指针

结构体把相关字段组合成一个类型：

```go
type Student struct {
	Name  string
	Score int
}
```

方法是带接收者的函数：

```go
func (s Student) Level() string {
	return "及格"
}
```

指针保存值的地址。使用指针参数可以修改原对象：

```go
func increaseScore(s *Student, points int) {
	s.Score += points
}
```

调用时使用 `increaseScore(&student, 2)`。`&student` 获取地址，`*Student`
表示指向 `Student` 的指针。

## 8. 接口

接口描述行为，不要求类型显式声明“实现了接口”：

```go
type Greeter interface {
	Greet() string
}
```

只要某个类型拥有 `Greet() string` 方法，它就自动实现了 `Greeter`。
这种隐式实现让代码更容易组合，也便于测试。

## 9. goroutine 与 channel

在函数调用前添加 `go`，会启动一个轻量级并发任务：

```go
go doWork()
```

channel 用于 goroutine 之间传递数据：

```go
results := make(chan int)
results <- 10
value := <-results
```

`examples/basics/main.go` 中的 `sumConcurrently` 同时使用了：

- goroutine：并发计算平方。
- channel：收集计算结果。
- `sync.WaitGroup`：等待任务完成。
- `close`：通知接收方不会再有数据。

并发不一定更快。只在任务可以独立执行、并且并发收益大于调度成本时使用。
共享数据存在并发写入时，还需要使用锁或其他同步方式避免数据竞争。

## 10. defer

`defer` 会让函数调用延迟到当前函数返回前执行，常用于释放资源：

```go
file, err := os.Open("data.txt")
if err != nil {
	return err
}
defer file.Close()
```

示例中的 `defer wg.Done()` 确保 goroutine 结束时更新等待计数。

## 11. 测试

测试文件以 `_test.go` 结尾，测试函数以 `Test` 开头：

```go
func TestAdd(t *testing.T) {
	got := add(2, 3)
	if got != 5 {
		t.Fatalf("got %d, want 5", got)
	}
}
```

常用命令：

```powershell
go test ./...
go test -v ./examples/basics
go test -race ./...
```

`-race` 用于检查数据竞争。它会增加运行开销，适合在开发和 CI 中使用。

## 12. 当前项目的请求流程

这个项目使用 go-zero。一次 `GET /from/you` 请求的大致流程是：

1. `greet.go` 加载 `etc/greet-api.yaml` 并启动 HTTP 服务。
2. `internal/handler/routes.go` 注册路由。
3. `internal/handler/greethandler.go` 解析请求参数。
4. `internal/logic/greetlogic.go` 执行业务逻辑。
5. handler 把 `types.Response` 编码成 JSON 返回。

职责划分：

- `handler`：处理 HTTP 输入输出。
- `logic`：编写业务规则。
- `svc`：保存配置、数据库连接等共享依赖。
- `types`：定义请求和响应结构。
- `config`：定义配置结构。

## 13. 推荐学习顺序

1. 运行并逐行修改 `examples/basics/main.go`。
2. 给 `divide` 和 `Student.Level` 增加更多测试用例。
3. 修改 `Greet` 返回内容，并运行 `go test ./...`。
4. 给当前 API 增加一个新字段或新路由。
5. 学习标准库中的 `context`、`net/http`、`encoding/json` 和 `time`。

练习时尽量保持一个小循环：修改代码、运行、观察结果、补测试。Go 编译器和
`go test` 会很直接地告诉你哪里需要调整。
