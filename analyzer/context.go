package analyzer

import (
	"go/types"
	"sync"

	"golang.org/x/tools/go/analysis"
)

// Each invocation owns its lazy inputs. Rules share read-only results, never
// traversal state, bindings, or configuration-dependent helper summaries.
type analysisContext struct {
	pass  *analysis.Pass
	build analysisBuilders

	suiteOnce sync.Once
	suiteList []*suite
	factsOnce sync.Once
	callFacts *callFacts
	localOnce sync.Once
	bodies    localCalls
	runsOnce  sync.Once
	runList   []*runCall
}

type analysisBuilders struct {
	suites     func(*analysis.Pass) []*suite
	facts      func(*analysis.Pass) *callFacts
	localCalls func(*analysis.Pass) localCalls
	runs       func(*analysis.Pass, *callFacts) []*runCall
}

func defaultBuilders() analysisBuilders {
	return analysisBuilders{discoverSuites, collectCallFacts, indexLocalCalls, discoverRunsWithFacts}
}

func newAnalysisContext(p *analysis.Pass, build analysisBuilders) *analysisContext {
	return &analysisContext{pass: p, build: build}
}

func (ctx *analysisContext) suites() []*suite {
	ctx.suiteOnce.Do(func() { ctx.suiteList = ctx.build.suites(ctx.pass) })
	return ctx.suiteList
}

func (ctx *analysisContext) facts() *callFacts {
	ctx.factsOnce.Do(func() { ctx.callFacts = ctx.build.facts(ctx.pass) })
	return ctx.callFacts
}

func (ctx *analysisContext) localCalls() localCalls {
	ctx.localOnce.Do(func() { ctx.bodies = ctx.build.localCalls(ctx.pass) })
	return ctx.bodies
}

func (ctx *analysisContext) runs() []*runCall {
	ctx.runsOnce.Do(func() {
		ctx.runList = ctx.build.runs(ctx.pass, ctx.facts())
		if len(ctx.runList) > 0 {
			linkRuns(ctx.runList, ctx.suites())
		}
	})
	return ctx.runList
}

func linkRuns(runs []*runCall, suites []*suite) {
	models := make(map[types.Type]*suite, len(suites))
	for _, suite := range suites {
		models[suite.typ] = suite
	}
	for _, call := range runs {
		if call.suiteType != nil {
			t := types.Unalias(call.suiteType)
			if ptr, ok := t.(*types.Pointer); ok {
				t = types.Unalias(ptr.Elem())
			}
			call.model = models[t]
		}
	}
}
