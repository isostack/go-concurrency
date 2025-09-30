package nfa

import (
	"sync"
)

// A nondeterministic Finite Automaton (NFA) consists of states,
// symbols in an alphabet, and a transition function.

// A state in the NFA is represented as an unsigned integer.
type state uint

// Given the current state and a symbol, the transition function
// of an NFA returns the set of next states the NFA can transition to
// on reading the given symbol.
// This set of next states could be empty.
type TransitionFunction func(st state, sym rune) []state

// Helper Function for reachable
func reachableRecurse(transitions TransitionFunction, curState, final state, input []rune, result chan bool) {
	// Check if current state is final state, if there's no more input
	if len(input) == 0 {
		if curState == final {
			// REACHED END!
			result <- true
		}

		// EXIT CHECK
		return
	}

	// Get the next states
	nextStates := transitions(curState, input[0])
	if len(nextStates) == 0 {
		// EXIT CHECK
		return
	}

	// Create waitgroup
	var wg sync.WaitGroup

	// Go through next states
	for _, nextState := range nextStates {
		wg.Add(1)
		go func(nextState state) {
			// Waitgroup done, decrement
			defer wg.Done()

			// Iterate through each input (from next state)
			reachableRecurse(transitions, nextState, final, input[1:], result)
		}(nextState)
	}

	// WAIT for goroutines
	wg.Wait()
}

// Reachable returns true if there exists a sequence of transitions
// from `transitions` such that if the NFA starts at the start state
// `start` it would reach the final state `final` after reading the
// entire sequence of symbols `input`; Reachable returns false otherwise.
func Reachable(
	// `transitions` tells us what our NFA looks like
	transitions TransitionFunction,
	// `start` and `final` tell us where to start, and where we want to end up
	start, final state,
	// `input` is a (possible empty) list of symbols to apply.
	input []rune,
) bool {
	// Create waitgroup and channel
	var wg sync.WaitGroup
	ch := make(chan bool, 1)

	// Increment waitgroup
	wg.Add(1)
	go func() {
		// Waitgroup done, decrement
		defer wg.Done()

		// Iterate through each input
		reachableRecurse(transitions, start, final, input, ch)
	}()

	go func() {
		// WAIT for goroutines
		wg.Wait()
		close(ch)
	}()

	// RESULT is either TRUE or FALSE
	return <-ch
}
