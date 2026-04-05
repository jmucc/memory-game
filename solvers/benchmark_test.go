package solvers

import (
	"testing"
)

const (
	pairs      = 5
	largePairs = 300
)

func BenchmarkSimulation(b *testing.B) {
	for range b.N {
		Simulation(pairs)
	}
}

func BenchmarkBruteForce(b *testing.B) {
	for range b.N {
		BruteForce(pairs)
	}
}

func BenchmarkRecursion(b *testing.B) {
	for range b.N {
		Recursion(pairs)
	}
}

func BenchmarkMemoization(b *testing.B) {
	for range b.N {
		Memoization(pairs)
	}
}

func BenchmarkDynamicProgramming(b *testing.B) {
	for range b.N {
		DynamicProgramming(pairs)
	}
}

func BenchmarkSimulationLarge(b *testing.B) {
	for range b.N {
		Simulation(largePairs)
	}
}

func BenchmarkMemoizationLarge(b *testing.B) {
	for range b.N {
		Memoization(largePairs)
	}
}

func BenchmarkDynamicProgrammingLarge(b *testing.B) {
	for range b.N {
		DynamicProgramming(largePairs)
	}
}

// joseph.mucci@canonical.com:solvers$ go test -bench=. -benchmem
// goos: linux
// goarch: amd64
// pkg: memory/solvers
// cpu: Intel(R) Core(TM) Ultra 7 265H
// BenchmarkSimulation-16                       535           1990900 ns/op         1075310 B/op        201 allocs/op
// BenchmarkBruteForce-16                         4         289934530 ns/op              80 B/op          1 allocs/op
// BenchmarkRecursion-16                    4276270               249.5 ns/op             0 B/op          0 allocs/op
// BenchmarkMemoization-16                  1000000              1008 ns/op             532 B/op         27 allocs/op
// BenchmarkDynamicProgramming-16            311751              3813 ns/op            1648 B/op         86 allocs/op
// BenchmarkSimulationLarge-16                  174           7395980 ns/op         4851439 B/op       2802 allocs/op
// BenchmarkMemoizationLarge-16                  73          17937151 ns/op         5688210 B/op     416581 allocs/op
// BenchmarkDynamicProgrammingLarge-16           55          18307976 ns/op         6277266 B/op     528425 allocs/op
// PASS
// ok      memory/solvers  11.540s
