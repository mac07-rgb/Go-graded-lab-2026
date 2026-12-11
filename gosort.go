// MOHAMMAD ANAS 251ADB003
// Resources used: Tour of Go, Go standard library documentation (pkg.go.dev), Gemini (link: https://share.gemini.google/RAWZAUQvsmqZ)

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "MOHAMMAD"
	StudentSurname = "ANAS"
	StudentID      = "251ADB003"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// Used math.Ceil and math.Sqrt to calculate the minimum chunk count of 4.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	c := int(math.Ceil(math.Sqrt(float64(n))))
	if c < 4 {
		return 4
	}
	return c
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// Used quotient and remainder distribution to place larger chunks first.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	n := len(nums)
	baseSize := n / k
	remainder := n % k

	start := 0
	for i := 0; i < k; i++ {
		size := baseSize
		if i < remainder {
			size++
		}
		end := start + size
		if nums == nil {
			chunks[i] = []int{}
		} else {
			chunks[i] = nums[start:end]
		}
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// Used two-pointer merge into a pre-allocated slice without mutating a or b.
func MergeTwo(a, b []int) []int {
	res := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			res = append(res, a[i])
			i++
		} else {
			res = append(res, b[j])
			j++
		}
	}
	res = append(res, a[i:]...)
	res = append(res, b[j:]...)
	return res
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// Used pairwise merging in rounds for O(N log k) performance on large inputs.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	current := make([][]int, len(chunks))
	copy(current, chunks)

	for len(current) > 1 {
		var next [][]int
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}
		current = next
	}
	return current[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// Used sync.WaitGroup to run sortFn concurrently on each chunk.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// Copied nums before splitting so in-place chunk sorting does not mutate the original slice.
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// Used strings.Split, strings.TrimSpace, and strconv.Atoi with 1-based line tracking.
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	nums := make([]int, 0, len(lines))

	for i, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		val, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, trimmed)
		}
		nums = append(nums, val)
	}
	return nums, nil
}
