package model

import (
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"
)

const AllureImportPath = "github.com/ozontech/testo-allure"

const TestoImportPath = "github.com/ozontech/testo"

func IsTestoSuiteType(t types.Type) bool {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}

	named, ok := t.(*types.Named)
	if !ok {
		return false
	}

	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return false
	}

	return obj.Pkg().Path() == TestoImportPath &&
		obj.Name() == "Suite"
}

// TestoTType uses Testo's private suite-interface marker rather than
// reconstructing Go's embedding and promotion rules. The selected method's
// receiver is the instantiated testo.Suite[T], even for indirect embedding.
func TestoTType(methodSet *types.MethodSet) types.Type {
	for selection := range methodSet.Methods() {
		f := selection.Obj().(*types.Func)
		if f.Name() != "private" || f.Pkg() == nil || f.Pkg().Path() != TestoImportPath {
			continue
		}
		sig := f.Type().(*types.Signature)
		if !IsTestoSuiteType(sig.Recv().Type()) {
			continue
		}
		t := types.Unalias(sig.Recv().Type())
		if ptr, ok := t.(*types.Pointer); ok {
			t = types.Unalias(ptr.Elem())
		}
		args := t.(*types.Named).TypeArgs()
		if args.Len() == 1 {
			return args.At(0)
		}
	}
	return nil
}

func StandardTestoT(t types.Type) bool {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	return ok && named.Obj().Pkg() != nil &&
		named.Obj().Pkg().Path() == TestoImportPath && named.Obj().Name() == "T"
}

func IsStructType(t types.Type) bool {
	_, ok := t.Underlying().(*types.Struct)
	return ok
}

func IsSliceType(t types.Type) bool {
	_, ok := t.Underlying().(*types.Slice)
	return ok
}

func IsHookMethod(name string) bool {
	switch name {
	case "BeforeAll", "BeforeEach", "AfterEach", "AfterAll":
		return true
	default:
		return false
	}
}

func CasesName(method *Method) string {
	return strings.TrimPrefix(
		method.Func.Name(),
		"Cases",
	)
}

func IsValidPrefixedName(name, prefix string) bool {
	if !strings.HasPrefix(name, prefix) {
		return false
	}

	if len(name) == len(prefix) {
		return true
	}

	r, _ := utf8.DecodeRuneInString(name[len(prefix):])
	return !unicode.IsLower(r)
}

// CasesSignature returns the provider's slice or the reason its signature is
// invalid. A non-signature type has no slice and no diagnostic reason.
func CasesSignature(t types.Type) (*types.Slice, string) {
	sig, ok := t.(*types.Signature)
	if !ok {
		return nil, ""
	}
	if sig.Params().Len() != 0 {
		return nil, "cases provider must not accept parameters"
	}
	if sig.Results().Len() != 1 {
		return nil, "cases provider must return exactly one slice"
	}
	slice, ok := sig.Results().At(0).Type().Underlying().(*types.Slice)
	if !ok {
		return nil, "cases provider must return a slice"
	}
	return slice, ""
}

func ValidParallelSignature(sig *types.Signature, context types.Type, name string) bool {
	if sig.Variadic() || sig.Results().Len() != 0 {
		return false
	}
	switch sig.Params().Len() {
	case 1:
	case 2:
		if !IsValidPrefixedName(name, "Test") || !IsStructType(sig.Params().At(1).Type()) {
			return false
		}
	default:
		return false
	}
	return types.Identical(sig.Params().At(0).Type(), context)
}

// ValidParams reports whether parameter checks have a meaningful runtime target.
func (t *Test) ValidParams(suite *Suite) bool {
	sig := t.Func().Type().(*types.Signature)
	return IsValidPrefixedName(t.Func().Name(), "Test") &&
		sig.Params().Len() == 2 && !sig.Variadic() && sig.Results().Len() == 0 &&
		types.Identical(sig.Params().At(0).Type(), suite.TType) &&
		IsStructType(sig.Params().At(1).Type())
}
