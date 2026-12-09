// EMRECAN ULU 251ADB247
// Resources used: RTU Graded Lab instructions; ChatGPT (https://chatgpt.com/share/6b198161-38f8-83eb-9630-b25dd7a4a8d8)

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
	StudentName    = "EMRECAN"
	StudentSurname = "ULU"
	StudentID      = "251ADB247"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (ChatGPT): prompt "Bu odevi yapmamda yardimci
// olmani istiyorum. Adim adim beni yonlendir ve bu
// projeyi bitirelim."
// Link: https://chatgpt.com/share/6b198161-38f8-83eb-9630-b25dd7a4a8d8
// ChatGPT assisted with the implementation of ChunkCount.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	return int(math.Ceil(math.Sqrt(float64(n))))
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI (ChatGPT): prompt "Bu odevi yapmamda yardimci
// olmani istiyorum. Adim adim beni yonlendir ve bu
// projeyi bitirelim."
// Link: https://chatgpt.com/share/6b198161-38f8-83eb-9630-b25dd7a4a8d8
// ChatGPT assisted with the implementation of SplitChunks.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)

	baseSize := len(nums) / k
	remainder := len(nums) % k

	start := 0

	for i := 0; i < k; i++ {
		size := baseSize

		if i < remainder {
			size++
		}

		end := start + size
		chunks[i] = nums[start:end]
		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// AI (ChatGPT): prompt "Bu odevi yapmamda yardimci
// olmani istiyorum. Adim adim beni yonlendir ve bu
// projeyi bitirelim."
// Link: https://chatgpt.com/share/6b198161-38f8-83eb-9630-b25dd7a4a8d8
// ChatGPT assisted with the implementation of MergeTwo.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))

	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (ChatGPT): prompt "Bu odevi yapmamda yardimci
// olmani istiyorum. Adim adim beni yonlendir ve bu
// projeyi bitirelim."
// Link: https://chatgpt.com/share/6b198161-38f8-83eb-9630-b25dd7a4a8d8
// ChatGPT assisted with the pairwise implementation of MergeAll.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	for len(chunks) > 1 {
		merged := make([][]int, 0, (len(chunks)+1)/2)

		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				merged = append(merged, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				merged = append(merged, chunks[i])
			}
		}

		chunks = merged
	}

	return chunks[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (ChatGPT): prompt "Bu odevi yapmamda yardimci
// olmani istiyorum. Adim adim beni yonlendir ve bu
// projeyi bitirelim."
// Link: https://chatgpt.com/share/6b198161-38f8-83eb-9630-b25dd7a4a8d8
// ChatGPT assisted with the WaitGroup and goroutine implementation.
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
// AI (ChatGPT): prompt "Bu odevi yapmamda yardimci
// olmani istiyorum. Adim adim beni yonlendir ve bu
// projeyi bitirelim."
// Link: https://chatgpt.com/share/6b198161-38f8-83eb-9630-b25dd7a4a8d8
// ChatGPT assisted with combining the sorting functions
// and preserving the original input slice.
func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))

	chunks := SplitChunks(numsCopy, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (ChatGPT): prompt "Bu odevi yapmamda yardimci
// olmani istiyorum. Adim adim beni yonlendir ve bu
// projeyi bitirelim."
// Link: https://chatgpt.com/share/6b198161-38f8-83eb-9630-b25dd7a4a8d8
// ChatGPT assisted with integer parsing and error handling.
func ParseNumbers(text string) ([]int, error) {
	numbers := make([]int, 0)
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf(
				"line %d: invalid integer %q", i+1, line,
			)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
