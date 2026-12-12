package nocrosspackageglobalassignment_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-analyzer-no-cross-package-global-assignment/nocrosspackageglobalassignment"
)

func TestAssigningAnotherPackagesVariableOrPartOfItsStorageIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nocrosspackageglobalassignment.NewAnalyzer(), "example.com/user")
}

func TestReadingAnotherPackagesVariableAndWritingThroughWhatItPointsToPass(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nocrosspackageglobalassignment.NewAnalyzer(), "example.com/clean")
}

func TestTheStandardLibrarysAssignmentsAreNotReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nocrosspackageglobalassignment.NewAnalyzer(), "flag", "strconv")
}
