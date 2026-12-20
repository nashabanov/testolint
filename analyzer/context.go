package analyzer

import (
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/discovery"
	"github.com/nashabanov/testolint/internal/model"
)

// Each invocation owns its lazy inputs. Rules share read-only results, never
// traversal state, bindings, or configuration-dependent helper summaries.
type analysisContext struct {
	pass  *analysis.Pass
	build analysisBuilders

	suiteOnce sync.Once
	suiteList []*model.Suite
	factsOnce sync.Once
	callFacts *calls.Facts
	localOnce sync.Once
	bodies    calls.Local
	runsOnce  sync.Once
	runList   []*model.Run
}

type analysisBuilders struct {
	suites     func(*analysis.Pass) []*model.Suite
	facts      func(*analysis.Pass) *calls.Facts
	localCalls func(*analysis.Pass) calls.Local
	runs       func(*analysis.Pass, *calls.Facts, func() []*model.Suite) []*model.Run
}

func defaultBuilders() analysisBuilders {
	return analysisBuilders{
		suites:     discovery.Suites,
		facts:      calls.Collect,
		localCalls: calls.IndexLocal,
		runs:       discovery.Runs,
	}
}

func newAnalysisContext(p *analysis.Pass, build analysisBuilders) *analysisContext {
	return &analysisContext{pass: p, build: build}
}

func (ctx *analysisContext) suites() []*model.Suite {
	ctx.suiteOnce.Do(func() { ctx.suiteList = ctx.build.suites(ctx.pass) })
	return ctx.suiteList
}

func (ctx *analysisContext) facts() *calls.Facts {
	ctx.factsOnce.Do(func() { ctx.callFacts = ctx.build.facts(ctx.pass) })
	return ctx.callFacts
}

func (ctx *analysisContext) localCalls() calls.Local {
	ctx.localOnce.Do(func() { ctx.bodies = ctx.build.localCalls(ctx.pass) })
	return ctx.bodies
}

func (ctx *analysisContext) runs() []*model.Run {
	ctx.runsOnce.Do(func() {
		ctx.runList = ctx.build.runs(ctx.pass, ctx.facts(), ctx.suites)
	})
	return ctx.runList
}
