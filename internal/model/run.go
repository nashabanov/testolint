package model

import (
	"go/ast"
	"go/types"
)

// RunKind identifies a Testo suite execution entry point.
type RunKind uint8

const (
	RunSuite RunKind = iota
	RunSubSuite
)

// Run retains source expressions and the suite's static argument type.
// SuiteType may be nil when type information is incomplete.
type Run struct {
	// Suite is linked to an exact local non-generic suite by the rule pipeline.
	Suite     *Suite
	Kind      RunKind
	Call      *ast.CallExpr
	SuiteExpr ast.Expr
	SuiteType types.Type
	// EnclosingFunc is nil for calls in function literals or package initializers.
	EnclosingFunc *ast.FuncDecl
	// SuiteValue is SuiteExpr, or the initializer of an unchanged local
	// variable used directly as the argument. Nil denotes its zero value.
	// Initializers are resolved only one level; their type may differ from
	// SuiteType because of implicit conversions in the declaration.
	SuiteValue ast.Expr
}
