# LeetCode Solutions

A collection of LeetCode solutions written in **Go**.

## Structure

Each problem lives in its own folder, named in lowercase to match its Go package (e.g. `rotatedsortedarray`):

```
/problemname
  solution.go       // package problemname — the solution
  solution_test.go  // package problemname — test cases
```

## Running tests

Run everything:

```bash
go test ./...
```

Run a single problem:

```bash
go test ./problemname/...
```

Run with verbose output (useful to see each subtest):

```bash
go test -v ./problemname/...
```