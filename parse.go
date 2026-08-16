package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// iface 是解析出的接口信息。
type iface struct {
	name    string
	methods []method
}

type method struct {
	name        string
	params      string
	paramsNamed string // 带名字的签名，如 "a0 string, a1 int"
	paramNames  string // 调用 Func 时用的实参名，a0/a1...
	results     string
}

// parseInterfaces 从 Go 源文件里抠出所有接口定义。
func parseInterfaces(src string) ([]iface, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, err
	}
	var out []iface
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			it, ok := ts.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}
			out = append(out, ifaceFrom(ts.Name.Name, it))
		}
	}
	return out, nil
}

func ifaceFrom(name string, it *ast.InterfaceType) iface {
	var methods []method
	if it.Methods == nil {
		return iface{name: name}
	}
	for _, m := range it.Methods.List {
		ft, ok := m.Type.(*ast.FuncType)
		if !ok {
			continue
		}
		if len(m.Names) == 0 {
			// 嵌入的接口，跳过不展开
			continue
		}
		mn := m.Names[0].Name
		ps := paramsString(ft.Params)
		pn := paramNameList(ft.Params)
		methods = append(methods, method{
			name:        mn,
			params:      ps,
			paramsNamed: paramsNamedString(ft.Params),
			paramNames:  pn,
			results:     resultsString(ft.Results),
		})
	}
	return iface{name: name, methods: methods}
}

func paramsString(fl *ast.FieldList) string {
	if fl == nil {
		return ""
	}
	var parts []string
	for _, f := range fl.List {
		t := exprString(f.Type)
		if len(f.Names) == 0 {
			parts = append(parts, t)
		} else {
			for range f.Names {
				parts = append(parts, t)
			}
		}
	}
	return strings.Join(parts, ", ")
}

// paramsNamedString 生成带名字的签名，如 "a0 string, a1 int"。
func paramsNamedString(fl *ast.FieldList) string {
	if fl == nil {
		return ""
	}
	var parts []string
	idx := 0
	for _, f := range fl.List {
		t := exprString(f.Type)
		n := 1
		if len(f.Names) > 0 {
			n = len(f.Names)
		}
		for k := 0; k < n; k++ {
			parts = append(parts, fmt.Sprintf("a%d %s", idx, t))
			idx++
		}
	}
	return strings.Join(parts, ", ")
}

func resultsString(fl *ast.FieldList) string {
	if fl == nil || len(fl.List) == 0 {
		return ""
	}
	var parts []string
	for _, f := range fl.List {
		parts = append(parts, exprString(f.Type))
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

// paramNameList 给每个参数按顺序命名 a0/a1...，用于 mock 方法里的实参。
func paramNameList(fl *ast.FieldList) string {
	if fl == nil {
		return ""
	}
	var names []string
	n := 0
	for _, f := range fl.List {
		if len(f.Names) == 0 {
			names = append(names, fmt.Sprintf("a%d", n))
			n++
		} else {
			for range f.Names {
				names = append(names, fmt.Sprintf("a%d", n))
				n++
			}
		}
	}
	return strings.Join(names, ", ")
}

func exprString(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return exprString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + exprString(t.X)
	case *ast.ArrayType:
		return "[]" + exprString(t.Elt)
	case *ast.MapType:
		return "map[" + exprString(t.Key) + "]" + exprString(t.Value)
	case *ast.InterfaceType:
		if t.Methods == nil || len(t.Methods.List) == 0 {
			return "any"
		}
		return "interface{...}"
	case *ast.Ellipsis:
		return "..." + exprString(t.Elt)
	case *ast.FuncType:
		return "func(" + paramsString(t.Params) + ")" + resultsString(t.Results)
	default:
		return "any"
	}
}
