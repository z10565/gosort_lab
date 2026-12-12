// Zarina Alliyarova - 251ADB103
// ChatGPT conversation: https://chatgpt.com/share/6b1d6ddb-0854-83eb-b8c6-5f7355077b3f
// SplitChunks implementation - https://stackoverflow.com/questions/35179656/slice-chunking-in-go
// Used when SortChunks is implemented - https://www.geeksforgeeks.org/go-language/defer-keyword-in-golang/
// https://www.geeksforgeeks.org/go-language/goroutines-concurrency-in-golang/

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
	StudentName    = "Zarina"
	StudentSurname = "Alliyarova"
	StudentID      = "251ADB103"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.     
// AI (ChatGPT) - check the implementaion of ChunkCount based on the assignment formula
func ChunkCount(n int) int {
	if n<= 16 {
		return 4
	}
	root := int(math.Sqrt(float64(n)))
	// round up if n isn't a perfect square
	if uint64(root)*uint64(root) < uint64(n) {
		root++
	}
	return root
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  
// AI (ChatGPT) - edit the implementation of SplitChunks using division and remainder
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		// limit each chunk's capacity to its length
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.       
// AI (ChatGPT) - edit the implementation of MergeTwo using the required two-index merge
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
	// one slice is exhausted, add the remaining elements
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  
// AI (ChatGPT) - create implementation of MergeAll using balanced recursive merging
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil)
	}
	mid := len(chunks) / 2
	left := MergeAll(chunks[:mid])
	right := MergeAll(chunks[mid:])
	return MergeTwo(left, right)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// WaitGroup pattern                 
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
// nums itself must not change.    
// AI (ChatGPT) - assist in implementation of ConcurrentSort that copies the input before sorting                                  
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)
	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. 
// AI (ChatGPT): prompt "check it ... and suggest what I can
// write in README.md"; used to debug the ParseNumbers function.
func ParseNumbers(text string) ([]int, error) {
    var nums []int
    lines := strings.Split(text, "\n")

    for i, line := range lines {
        line = strings.TrimSpace(line)

        if line == "" {
            continue
        }

        n, err := strconv.Atoi(line)

        if err != nil {
            return nil, fmt.Errorf(
                "line %d: invalid integer %q", i+1, line)
        }

        nums = append(nums, n)
    }

    return nums, nil
}
