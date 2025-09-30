package smash

import (
	"bufio"
	"io"
	"sync"
)

type word string

// INPUTS:
// r io.Reader4 -- to read text data
// smasher function -- returns a uint32 given a word
// 		smasher may return the same output uint32 value for different input words.

// OUTPUT:
// a map[uint32]uint that stores the count of the number
// of words that are mapped to the same value by smasher.
// Words in a string are separated by whitespace and newline.
func Smash(r io.Reader, smasher func(word) uint32) map[uint32]uint {
	m := make(map[uint32]uint)

	// Create Mutex to protect data
	var mutex sync.Mutex
	var wg sync.WaitGroup

	// bufio.Scanner5 to read data from the io.Reader
	scanner := bufio.NewScanner(r)
	// Set the split function for the scanning operation.
	scanner.Split(bufio.ScanWords)

	// Go through each word from scanner
	for scanner.Scan() {
		// Get word from scanner
		x := word(scanner.Text())
		wg.Add(1)

		// GOROUTINE
		go func(x word) {
			defer wg.Done()

			// Run the smasher function on the word
			smashedWord := smasher(x)

			mutex.Lock()

			// MODIFY DATA IN THE LOCK
			m[smashedWord]++

			mutex.Unlock()
		}(x)
	}

	wg.Wait()
	return m
}
