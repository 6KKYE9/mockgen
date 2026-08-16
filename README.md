# mockgen

写单元测试要给接口造个假实现，手写 mock 又臭又长。mockgen 读一个 Go 源文件，把里面的接口解析出来，生成带 `Func` 字段的 mock 桩：

```bash
mockgen store.go mocks > store_mock.go
```

生成的样子：

```go
type MockStore struct {
	GetFunc  func(id string) (int, error)
	PutFunc  func(id string, v int)
	CloseFunc func() error
}
func (m *MockStore) Get(a0 string) (int, error) {
	if m.GetFunc == nil {
		panic("MockStore.Get 未设置")
	}
	return m.GetFunc(a0)
}
```

测试里直接 `m.GetFunc = func(id string) (int, error) { return 1, nil }` 就能控制行为。用标准库 `go/ast` 解析，不依赖 `goimports` 之类外部工具。

## License

MIT
