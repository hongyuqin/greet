# Go 第一天学习计划

适合人群：已经了解变量、函数、`if`、`for` 等基础语法，希望开始独立写 Go
代码。

总学习时间约 6 小时。重点不是记住所有语法，而是完成一个可运行、可测试的
小功能。

## 今日目标

完成今天的学习后，你应该能够：

- 看懂当前项目的主要目录和一次 HTTP 请求的调用流程。
- 熟练使用切片、映射、结构体、方法和指针。
- 使用 `error` 表达并处理业务错误。
- 编写并运行表格驱动测试。
- 独立给当前 go-zero 项目增加一个简单接口。

## 09:00-09:30：快速复习与热身

阅读：

- `docs/go-basics.md` 的第 2-7 节。
- `examples/basics/main.go`。

动手任务：

1. 在 `examples/basics/main.go` 中增加一个 `Student`。
2. 将多个学生放入 `[]Student` 切片。
3. 使用 `for range` 打印所有学生的姓名和成绩。

验收标准：

- 能解释 `var` 和 `:=` 的区别。
- 能解释数组和切片的区别。
- 能解释为什么修改结构体时常使用指针。

## 09:30-10:30：集合与数据建模

学习重点：

- 切片的创建、追加、遍历和容量。
- 映射的读取、写入、删除和键是否存在判断。
- 使用结构体表达业务数据。

动手任务：实现学生成绩统计。

```go
type Student struct {
	Name  string
	Score int
}
```

需要实现：

```go
func averageScore(students []Student) float64
func findStudent(students []Student, name string) (Student, bool)
func groupByLevel(students []Student) map[string][]Student
```

验收标准：

- 空切片不会导致程序崩溃。
- 找不到学生时返回 `false`。
- 能说明 map 查询的第二个返回值有什么作用。

休息 10 分钟。

## 10:40-11:40：函数、方法与错误处理

学习重点：

- 多返回值。
- 值接收者和指针接收者。
- 创建、返回和处理 `error`。
- 使用 `%w` 包装错误，保留错误链。

动手任务：

为学生增加修改成绩的业务逻辑：

```go
func (s *Student) UpdateScore(score int) error
```

规则：

- 成绩必须在 `0-100` 之间。
- 非法成绩返回错误，不能修改原成绩。
- 合法成绩成功写入结构体。

思考题：

- 为什么 `UpdateScore` 使用 `*Student`？
- 哪些错误应该返回给调用方，哪些错误只应该记录日志？

## 11:40-12:30：编写 Go 测试

阅读：

- `examples/basics/main_test.go`。
- `internal/logic/greetlogic_test.go`。

学习重点：

- `_test.go` 文件和 `TestXxx` 函数。
- `got` 与 `want` 的测试写法。
- 表格驱动测试。

为 `UpdateScore` 编写表格驱动测试：

```go
tests := []struct {
	name      string
	score     int
	wantScore int
	wantErr   bool
}{
	{name: "normal", score: 80, wantScore: 80},
	{name: "too low", score: -1, wantScore: 60, wantErr: true},
	{name: "too high", score: 101, wantScore: 60, wantErr: true},
}
```

验收标准：

- 正常、边界和错误场景都有测试。
- 一个测试失败时，错误信息能说明输入、实际结果和期望结果。

午休。

## 14:00-15:00：理解当前 go-zero 项目

按下面的顺序阅读代码：

1. `greet.api`
2. `greet.go`
3. `internal/handler/routes.go`
4. `internal/handler/greethandler.go`
5. `internal/logic/greetlogic.go`
6. `internal/types/types.go`

画出或口述一次请求的流程：

```text
GET /from/you
  -> route
  -> handler 解析参数
  -> logic 执行业务逻辑
  -> response 转成 JSON
```

验收标准：

- 能说明 handler 和 logic 各自负责什么。
- 能找到 API 路径、请求参数和响应结构在哪里定义。
- 能解释为什么业务逻辑应该主要放在 logic 层。

## 15:00-16:30：今日项目实战

目标：新增一个学生成绩评价接口。

建议接口：

```text
GET /student/:name/score/:score
```

建议响应：

```json
{
  "name": "xiaoming",
  "score": 88,
  "level": "good"
}
```

业务规则：

- `0-59`：`failed`
- `60-79`：`passed`
- `80-89`：`good`
- `90-100`：`excellent`
- 不在 `0-100` 范围内时返回错误

实施顺序：

1. 在 `greet.api` 中定义请求、响应和路由。
2. 使用 goctl 生成或手动补充对应代码。
3. 在 logic 层实现成绩评价。
4. 为 logic 层添加表格驱动测试。
5. 启动服务并手动访问接口。

验收标准：

- 合法成绩返回正确等级。
- 非法成绩返回明确错误。
- 核心业务规则拥有测试。
- handler 中没有堆积成绩判断逻辑。

休息 10 分钟。

## 16:40-17:20：并发基础体验

阅读 `examples/basics/main.go` 中的 `sumConcurrently`。

尝试回答：

- goroutine 在哪里启动？
- channel 在哪里发送、接收和关闭？
- `WaitGroup` 解决了什么问题？
- 如果不关闭 channel，`for range` 会发生什么？

动手任务：

分别用普通循环和 goroutine 计算一组数字的平方。观察实现差异，不要求并发
版本更快。

今天只需要理解基本协作方式，不需要急着在业务接口中使用并发。

## 17:20-18:00：复盘与提交

完成下面的复盘：

1. 用自己的话解释切片、结构体、指针和接口。
2. 写下今天遇到的三个错误，以及如何定位它们。
3. 写下当前项目请求流程。
4. 检查学习代码是否有对应测试。
5. 将今日代码提交到 `learning/day-1` 分支。

推荐提交信息：

```text
Complete day 1 Go exercises
```

## 今日完成清单

- [ ] 完成学生切片与成绩统计练习
- [ ] 实现带校验的 `UpdateScore`
- [ ] 编写至少一个表格驱动测试
- [ ] 理解当前 go-zero 请求流程
- [ ] 完成学生成绩评价接口
- [ ] 为接口核心逻辑添加测试
- [ ] 阅读并修改一次并发示例
- [ ] 完成复盘并提交代码

## 学习建议

- 每学习 40-50 分钟，休息 5-10 分钟。
- 遇到错误时先完整阅读错误信息，再定位第一条属于自己代码的报错。
- 不要一次写完全部代码。每完成一个小函数就运行或测试一次。
- 今天不追求掌握所有 Go 特性，重点是建立“建模、实现、测试、复盘”的循环。
