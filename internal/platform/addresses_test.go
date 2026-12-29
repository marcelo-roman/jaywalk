package platform

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddressesAreTakenInsideTheSystemCall(t *testing.T) {
	source := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(source, "go.mod")); err != nil {
		t.Skip("the source code is not here")
	}
	files := token.NewFileSet()
	err := filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return err
		}
		for _, at := range looseAddresses(file) {
			t.Errorf("%s: this address goes stale when Go moves the stack; convert it inside the arguments of the system call", files.Position(at))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestALooseAddressIsFound(t *testing.T) {
	for body, loose := range map[string]int{
		"at := uintptr(unsafe.Pointer(&m)); proc.Call(at)":         1,
		"help(uintptr(unsafe.Pointer(&m)))":                        1,
		"proc.Call(uintptr(unsafe.Pointer(&m)), 0)":                0,
		"unix.Syscall(1, 2, 3, uintptr(unsafe.Pointer(&m)))":       0,
		"proc.Call(help(uintptr(unsafe.Pointer(&m))))":             1,
		"x := r{at: uint64(uintptr(unsafe.Pointer(&m)))}; _ = x":   1,
		"pin.Pin(&m); x := uint64(uintptr(unsafe.Pointer(&m)))":    0,
		"proc.Call(uintptr(w), uintptr(unsafe.Pointer(&all[0])))":  0,
		"held(1, uintptr(unsafe.Pointer(&m)))":                     0,
		"proc.Call(uintptr(1)); at := uintptr(unsafe.Pointer(&m))": 1,
	} {
		file, err := parser.ParseFile(token.NewFileSet(), "x.go", "package x\n//go:uintptrescapes\nfunc held(a ...uintptr) {}\nfunc f() {"+body+"}", parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(looseAddresses(file)); got != loose {
			t.Errorf("%q: found %d loose addresses, want %d", body, got, loose)
		}
	}
}

func looseAddresses(file *ast.File) []token.Pos {
	var loose []token.Pos
	holds := map[string]bool{"Call": true}
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Doc != nil {
			for _, line := range f.Doc.List {
				holds[f.Name.Name] = holds[f.Name.Name] || line.Text == "//go:uintptrescapes"
			}
		}
	}
	for _, d := range file.Decls {
		pinned, safe := map[string]bool{}, map[ast.Node]bool{}
		ast.Inspect(d, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch name := called(call); {
			case name == "Pin":
				pinned[root(call.Args[0])] = true
			case holds[name] || strings.HasPrefix(name, "Syscall") || strings.HasPrefix(name, "RawSyscall"):
				for _, a := range call.Args {
					safe[a] = true
				}
			case name == "uintptr" && len(call.Args) == 1 && !safe[call]:
				if inner, ok := call.Args[0].(*ast.CallExpr); ok && called(inner) == "Pointer" && !pinned[root(inner.Args[0])] {
					loose = append(loose, call.Pos())
				}
			}
			return true
		})
	}
	return loose
}

func called(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

func root(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.UnaryExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.SelectorExpr:
			e = x.X
		case *ast.Ident:
			return x.Name
		default:
			return ""
		}
	}
}
