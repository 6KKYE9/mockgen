package main

import (
	"strings"
	"testing"
)

const sample = `package demo

type Store interface {
	Get(id string) (int, error)
	Put(id string, v int)
	Close() error
}

type NotIface struct { x int }
`

func TestParseInterfaces(t *testing.T) {
	ifaces, err := parseInterfaces(sample)
	if err != nil {
		t.Fatal(err)
	}
	if len(ifaces) != 1 {
		t.Fatalf("应解析出 1 个接口，实际 %d", len(ifaces))
	}
	it := ifaces[0]
	if it.name != "Store" {
		t.Fatalf("接口名应为 Store，实际 %s", it.name)
	}
	if len(it.methods) != 3 {
		t.Fatalf("应有 3 个方法，实际 %d", len(it.methods))
	}
	// 检查参数名生成
	get := it.methods[0]
	if get.paramNames != "a0" {
		t.Fatalf("Get 的实参名应为 a0，实际 %q", get.paramNames)
	}
}

func TestGenMock(t *testing.T) {
	ifaces, _ := parseInterfaces(sample)
	out := genMock("mocks", ifaces)
	for _, want := range []string{
		"package mocks",
		"type MockStore struct {",
		"func (m *MockStore) Get(a0 string) (int, error) {",
		"return m.GetFunc(a0)",
		"panic(\"MockStore.Get 未设置\")",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("生成代码里缺 %q\n---\n%s", want, out)
		}
	}
}
