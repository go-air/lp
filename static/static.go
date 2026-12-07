package static

import (
	"github.com/go-air/lp/static/addr"
	"github.com/go-air/lp/static/calls"
	"github.com/go-air/lp/static/finding"
	"github.com/go-air/lp/static/load"
	"github.com/go-air/lp/static/region"
	"github.com/go-air/lp/static/rule"
	"github.com/go-air/lp/static/site"
	"github.com/go-air/lp/static/summary"
	"github.com/go-air/lp/static/vocab"
)

// Options says what to read and how.
type Options struct {
	Dir      string   // the module to read
	Tags     string   // the build tags to read it with
	Patterns []string // the packages, as go list takes them
	// Recording is a recording to set beside the reading (LP_OUT), or "".
	Recording string
	Addr      addr.Options
}

// Reading is what each stage made of a program, kept so that whoever asked
// can look at any of it.
type Reading struct {
	Program    *load.Program
	Vocabulary *vocab.Vocabulary
	Sites      *site.Sites
	Regions    *region.Regions
	Flow       *addr.Flow
	Summary    *summary.Summary
	Accounts   []finding.Account
	Findings   []finding.Finding
	Breaches   []rule.Breach // the rules not kept, from every stage
}

// Read runs the stages in order.
func Read(o Options) (*Reading, error) {
	prog, err := load.Load(o.Dir, o.Tags, o.Patterns...)
	if err != nil {
		return nil, err
	}
	r := &Reading{Program: prog}
	var b []rule.Breach
	r.Vocabulary, b = vocab.Read(prog)
	r.Breaches = append(r.Breaches, b...)
	r.Sites, b = site.Find(prog, r.Vocabulary)
	r.Breaches = append(r.Breaches, b...)
	graph := calls.Build(prog)
	r.Regions, b = region.Find(prog, r.Sites)
	r.Breaches = append(r.Breaches, b...)
	r.Flow = addr.New(prog, graph, r.Vocabulary, o.Addr)
	r.Summary = summary.Build(prog, r.Vocabulary, r.Sites, r.Regions, graph, r.Flow)

	var rec finding.Recorded
	if o.Recording != "" {
		if rec, err = finding.ReadRecording(o.Recording); err != nil {
			return nil, err
		}
	}
	r.Accounts, r.Findings = finding.Compare(prog, r.Vocabulary, r.Sites, r.Summary, rec)
	return r, nil
}
