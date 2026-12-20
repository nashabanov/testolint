package calls

import "go/types"

// Symbol identifies a package function or a method on a declared receiver.
type Symbol struct {
	Package  string
	Function string
	Receiver string
	Method   string
}

func SymbolOf(fn *types.Func) Symbol {
	if fn == nil || fn.Pkg() == nil {
		return Symbol{}
	}
	s := Symbol{Package: fn.Pkg().Path()}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() == nil {
		s.Function = fn.Name()
		return s
	}
	t := types.Unalias(sig.Recv().Type())
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	if named, ok := t.(*types.Named); ok {
		s.Receiver = named.Obj().Name()
		s.Method = fn.Name()
	}
	return s
}
