// Package analyzers lists the checks shared by strictgo's drivers.
package analyzers

import (
	"github.com/strictgo/strictgo/internal/passes/badname"
	"github.com/strictgo/strictgo/internal/passes/blankparam"
	"github.com/strictgo/strictgo/internal/passes/boolswitch"
	"github.com/strictgo/strictgo/internal/passes/declnear"
	"github.com/strictgo/strictgo/internal/passes/declorder"
	"github.com/strictgo/strictgo/internal/passes/errcheck"
	"github.com/strictgo/strictgo/internal/passes/fieldcomment"
	"github.com/strictgo/strictgo/internal/passes/forcederef"
	"github.com/strictgo/strictgo/internal/passes/forint"
	"github.com/strictgo/strictgo/internal/passes/importname"
	"github.com/strictgo/strictgo/internal/passes/keepflat"
	"github.com/strictgo/strictgo/internal/passes/limitscope"
	"github.com/strictgo/strictgo/internal/passes/namedreceiver"
	"github.com/strictgo/strictgo/internal/passes/nilreceiver"
	"github.com/strictgo/strictgo/internal/passes/nilresult"
	"github.com/strictgo/strictgo/internal/passes/noelse"
	"github.com/strictgo/strictgo/internal/passes/nolocalfunc"
	"github.com/strictgo/strictgo/internal/passes/okcheck"
	"github.com/strictgo/strictgo/internal/passes/pkgprefix"
	"github.com/strictgo/strictgo/internal/passes/returnstruct"
	"github.com/strictgo/strictgo/internal/passes/scopesprawl"
	"github.com/strictgo/strictgo/internal/passes/singleassign"
	"github.com/strictgo/strictgo/internal/passes/singleusestring"
	"github.com/strictgo/strictgo/internal/passes/testingtb"
	"github.com/strictgo/strictgo/internal/passes/zeroinit"
	"golang.org/x/tools/go/analysis"
)

// All returns a fresh list of the strictgo analyzers.
func All() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		badname.Analyzer,
		blankparam.Analyzer,
		boolswitch.Analyzer,
		declnear.Analyzer,
		declorder.Analyzer,
		errcheck.Analyzer,
		fieldcomment.Analyzer,
		forcederef.Analyzer,
		forint.Analyzer,
		importname.Analyzer,
		keepflat.Analyzer,
		limitscope.Analyzer,
		namedreceiver.Analyzer,
		nilreceiver.Analyzer,
		nilresult.Analyzer,
		noelse.Analyzer,
		nolocalfunc.Analyzer,
		okcheck.Analyzer,
		pkgprefix.Analyzer,
		returnstruct.Analyzer,
		scopesprawl.Analyzer,
		singleassign.Analyzer,
		singleusestring.Analyzer,
		testingtb.Analyzer,
		zeroinit.Analyzer,
	}
}
