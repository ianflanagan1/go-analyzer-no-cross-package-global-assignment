// Command go-analyzer-no-cross-package-global-assignment reports code that assigns
// another package's variable, or takes the address of its storage, outside
// the standard library. Run it on the pattern all, with -test=false, to read
// every package the program builds.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-cross-package-global-assignment/nocrosspackageglobalassignment"
)

func main() {
	singlechecker.Main(nocrosspackageglobalassignment.NewAnalyzer())
}
