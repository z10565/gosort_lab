# Concurrent Chunk Sorting in Go

A concurrent integer sorting program developed as part of the Computer Systems programme at Riga Technical University (RTU).

## Overview

The project demonstrates concurrent programming in Go by dividing an integer slice into smaller chunks, sorting each chunk in a separate goroutine, and merging the sorted chunks into a single sorted slice.

## How It Works

1. Calculate the required number of chunks using the rounded-up square root of the input size, with a minimum of four chunks.
2. Divide the input into balanced chunks.
3. Sort each chunk concurrently using goroutines.
4. Synchronize goroutines using `sync.WaitGroup`.
5. Merge the sorted chunks using a balanced recursive merging algorithm.

The original input remains unchanged when using `ConcurrentSort`.

## Implemented Functions

| Function | Description |
|---|---|
| `ChunkCount` | Calculates the required number of chunks. |
| `SplitChunks` | Divides the input into balanced chunks. |
| `MergeTwo` | Merges two sorted slices. |
| `MergeAll` | Recursively merges all sorted chunks. |
| `SortChunks` | Sorts chunks concurrently using goroutines. |
| `ConcurrentSort` | Implements the complete sorting process. |
| `ParseNumbers` | Parses integers from text and handles invalid input. |

## Technologies and Concepts

- Go 1.22+
- Goroutines and concurrency
- Synchronization with `sync.WaitGroup`
- Slices and memory management
- Recursive algorithms
- Error handling
- Unit testing and race detection

## Running the Program

Sort 20 randomly generated integers:

`go run . -r 20`

Sort integers from the provided input file:

`go run . numbers.txt`

## Testing

Run all public tests with the race detector enabled:

`go test -race -v .`

Format the source code:

`gofmt -w gosort.go`

## Development Process

Each function was implemented and committed separately to document the development process and maintain a clear version history.

## Resources

- Course materials and starter code provided by RTU
- Stack Overflow
- GeeksforGeeks
- ChatGPT — implementation assistance, explanations and debugging

Detailed resource attribution is provided in `gosort.go`.

## Author

**Zarina Alliyarova**

Computer Systems | Riga Technical University