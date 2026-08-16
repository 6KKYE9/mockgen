package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: mockgen 接口.go [包名]")
		fmt.Println("  从源文件里解析接口，生成 mock 桩代码到 stdout")
		os.Exit(2)
	}
	path := os.Args[1]
	pkg := "mocks"
	if len(os.Args) >= 3 {
		pkg = os.Args[2]
	}

	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ifaces, err := parseInterfaces(string(src))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(ifaces) == 0 {
		fmt.Fprintln(os.Stderr, "没找到接口")
		os.Exit(1)
	}
	fmt.Print(genMock(pkg, ifaces))
}

// genMock 把接口渲染成 mock 代码。
func genMock(pkg string, ifaces []iface) string {
	var sb strings.Builder
	sb.WriteString("package " + pkg + "\n\n")
	sb.WriteString("// 本文件由 mockgen 生成，手写改动会被覆盖\n\n")
	for _, it := range ifaces {
		sb.WriteString(genOne(it))
	}
	return sb.String()
}

func genOne(it iface) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("type Mock%s struct {\n", it.name))
	for _, m := range it.methods {
		sb.WriteString(fmt.Sprintf("\t%sFunc func(%s) %s\n", m.name, m.params, m.results))
	}
	sb.WriteString("}\n\n")
	for _, m := range it.methods {
		ret := ""
		if m.results != "" {
			ret = " " + m.results
		}
		sb.WriteString(fmt.Sprintf("func (m *Mock%s) %s(%s)%s {\n", it.name, m.name, m.paramsNamed, ret))
		sb.WriteString(fmt.Sprintf("\tif m.%sFunc == nil {\n", m.name))
		sb.WriteString(fmt.Sprintf("\t\tpanic(\"Mock%s.%s 未设置\")\n", it.name, m.name))
		sb.WriteString("\t}\n")
		sb.WriteString(fmt.Sprintf("\treturn m.%sFunc(%s)\n", m.name, m.paramNames))
		sb.WriteString("}\n\n")
	}
	return sb.String()
}
