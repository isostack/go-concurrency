# Go Algorithms & Systems

A collection of concurrent and algorithmic implementations in Go, built as part of my Computer Science coursework.  
This repo demonstrates my ability to design **parallel/concurrent systems**, implement **automata theory**, and write **unit/benchmark tests** in idiomatic Go.

## Projects

### 1. Nondeterministic Finite Automata (NFA)
- Implements an NFA reachability algorithm using recursion + goroutines + sync.WaitGroup.
- Includes multiple transition functions (DAG, cyclic, language-preserving examples).
- Fully tested with table-driven tests and benchmarks.

**Files**: `nfa/nfa.go`, `nfa/nfa_test.go`

---

### 2. Smash – Concurrent Word Counter
- Reads from an `io.Reader`, splits input into words, and applies a user-defined hash/smash function.
- Uses goroutines + mutexes for safe concurrent map updates.
- Includes tests for different smasher functions (`len`, `zero`, FNV hash).

**Files**: `smash/smash.go`, `smash/smash_test.go`