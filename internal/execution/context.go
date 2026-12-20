package execution

import (
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/discovery"
	"github.com/nashabanov/testolint/internal/model"
)

// Context owns the lazy inputs for one package analysis. Rules share read-only results, never
// traversal state, bindings, or configuration-dependent helper summaries.
type Context struct {
	Pass  *analysis.Pass
	build Builders

	suiteOnce sync.Once
	suiteList []*model.Suite
	factsOnce sync.Once
	callFacts *calls.Facts
	localOnce sync.Once
	bodies    calls.Local
	runsOnce  sync.Once
	runList   []*model.Run
}

// Builders supplies the analysis inputs. Each builder runs at most once per pass.
type Builders struct {
	Suites     func(*analysis.Pass) []*model.Suite
	CallFacts  func(*analysis.Pass) *calls.Facts
	LocalCalls func(*analysis.Pass) calls.Local
	Runs       func(*analysis.Pass, *calls.Facts, func() []*model.Suite) []*model.Run
}

func defaultBuilders() Builders {
	return Builders{
		Suites:     discovery.Suites,
		CallFacts:  calls.Collect,
		LocalCalls: calls.IndexLocal,
		Runs:       discovery.Runs,
	}
}

// NewContext prepares lazy inputs for a pass with an existing diagnostic sink.
func NewContext(p *analysis.Pass) *Context {
	return &Context{Pass: p, build: defaultBuilders()}
}

func (ctx *Context) Suites() []*model.Suite {
	ctx.suiteOnce.Do(func() { ctx.suiteList = ctx.build.Suites(ctx.Pass) })
	return ctx.suiteList
}

func (ctx *Context) CallFacts() *calls.Facts {
	ctx.factsOnce.Do(func() { ctx.callFacts = ctx.build.CallFacts(ctx.Pass) })
	return ctx.callFacts
}

func (ctx *Context) LocalCalls() calls.Local {
	ctx.localOnce.Do(func() { ctx.bodies = ctx.build.LocalCalls(ctx.Pass) })
	return ctx.bodies
}

func (ctx *Context) Runs() []*model.Run {
	ctx.runsOnce.Do(func() {
		ctx.runList = ctx.build.Runs(ctx.Pass, ctx.CallFacts(), ctx.Suites)
	})
	return ctx.runList
}
