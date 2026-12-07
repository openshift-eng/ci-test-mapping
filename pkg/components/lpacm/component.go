package lpacm

import (
	"regexp"

	v1 "github.com/openshift-eng/ci-test-mapping/pkg/api/types/v1"
	"github.com/openshift-eng/ci-test-mapping/pkg/config"
)

type Component struct {
	*config.Component
}

var LPacmComponent = Component{
	Component: &config.Component{
		Name:                 "LP--ACM",
		Operators:            []string{},
		DefaultJiraComponent: "LP--ACM",
		Matchers: []config.ComponentMatcher{
			// Legacy flat suite, kept solely because maintainer direction
			// (etirta, PR 908 comment 2026-10-30 22:34Z) named this one entry
			// for restoration; every other legacy LP matcher stays removed.
			// It carries no rows today and cannot acquire any: "ACM-lp-interop"
			// has 0 rows in both committed snapshots (ci_analysis_us,
			// ci_analysis_qe) at this head and at the merge base, and the US
			// ingestion filter never admits the name (it is absent from
			// includeSuites and matches none of includeSuitePatterns), so the
			// matcher is inert here and map-verify is unaffected either way.
			// Declared intent only; retirable when the maintainer says so
			// (INTEROP-9629 lineage).
			{Suite: "ACM-lp-interop"},
			{SuiteRegEx: regexp.MustCompile(`^lp-ocp-compat--ACM--`)},
			{SuiteRegEx: regexp.MustCompile(`^lp-chaos--ACM--`)},
			//  LP Interop Test Suites: Capability is used to group Runtime Env.
			// Suite names keep the producer-emitted plus form (regex-escaped
			// ACM\+Virt; per the 2026-11-19 meeting agreement, only the
			// capability label is renamed, so no producer-side prefix change
			// is required): lp-interop--ACM--ACM+Virt--<ote-suite-id>.
			{SuiteRegEx: regexp.MustCompile(`^lp-interop--ACM--ACM\+Virt--`), Capabilities: []string{"ACM-Virt"}},
			{SuiteRegEx: regexp.MustCompile(`^lp-interop--ACM--OPP--`), Capabilities: []string{"OPP"}},
			// Platform-infra smoke suite, routed to the existing ACM component
			// (INTEROP-9630): both the runtime-first lp-interop--OPP--smoke and
			// the canonical lp-interop--OCP--OPP--smoke forms carry the
			// acm-connectivity case, so the claim is scoped by suite and test
			// name and does not collide with the canonical OPP matchers above.
			{SuiteRegEx: regexp.MustCompile(`^lp-interop--(OCP--)?OPP--smoke$`), IncludeAny: []string{"acm-connectivity"}},
			// Runtime-first emission from interop-opp-observability-odf, which
			// still writes the literal suite name in openshift/release (the
			// canonical matcher above does not cover it). Restored so the live
			// acm-obs-odf rows stay mapped instead of falling to Unknown; drop
			// together with the exclusion narrowing once that step migrates
			// (INTEROP-9629).
			{Suite: "lp-interop--OPP--acm-obs-odf", Capabilities: []string{"OPP"}},
			// Bare CLC suites from acm/tests suites (INTEROP-9630): when MAP_TESTS is
			// false or the carrier is empty they emit without the lp-interop prefix,
			// so no prefix regex can catch them. Exact match avoids Unknown.
			{Suite: "acm-tests-clc-smoke", Capabilities: []string{"OPP"}},
			{Suite: "acm-tests-clc-create", Capabilities: []string{"OPP"}},
			// Cross-gate platform-infra suites (INTEROP-9630): lp-interop--OPP--policies
			// asserts ACM policy governance (21 cases) and lp-interop--OPP--skip-gate
			// is the program-level skip-ratio gate; both pre-date OPP product-prefix
			// renaming and have no narrow platform owner, so they route to the
			// existing LP--ACM component rather than minting a new one.
			{Suite: "lp-interop--OPP--policies", Capabilities: []string{"OPP"}},
			{Suite: "lp-interop--OPP--skip-gate", Capabilities: []string{"OPP"}},
		},
	},
}

func (c *Component) IdentifyTest(test *v1.TestInfo) (*v1.TestOwnership, error) {
	if matcher := c.FindMatch(test); matcher != nil {
		jira := matcher.JiraComponent
		if jira == "" {
			jira = c.DefaultJiraComponent
		}
		return &v1.TestOwnership{
			Name:          test.Name,
			Component:     c.Name,
			JIRAComponent: jira,
			Priority:      matcher.Priority,
			Capabilities:  append(matcher.Capabilities, identifyCapabilities(test)...),
		}, nil
	}

	return nil, nil
}

func (c *Component) StableID(test *v1.TestInfo) string {
	// Look up the stable name for our test in our renamed tests map.
	if stableName, ok := c.TestRenames[test.Name]; ok {
		return stableName
	}
	return test.Name
}

func (c *Component) JiraComponents() (components []string) {
	components = []string{c.DefaultJiraComponent}
	for _, m := range c.Matchers {
		components = append(components, m.JiraComponent)
	}

	return components
}
