package solvers

import (
	"math"
	"testing"
)

type testCase struct {
	pairs         int
	expectedTurns float64
}

type solverFunc func(int) float64

const tolerance = 0.01

func TestCorrectness(t *testing.T) {
	testCases := []testCase{
		{1, 1},
		{2, 2.667},
		{3, 4.333},
		{4, 5.924},
		{5, 7.552},
	}

	solvers := []solverFunc{BruteForce, Recursion, Memoization, DynamicProgramming}

	for _, tc := range testCases {
		want := tc.expectedTurns
		for _, solver := range solvers {
			got := solver(tc.pairs)
			if math.Abs(got-want) > tolerance {
				t.Errorf("solver %T failed for pairs=%d: expected %.3f, got %.3f", solver, tc.pairs, want, got)
			}
		}
	}
}
