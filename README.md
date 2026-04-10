# container-diff

Go library to compare two Docker images and report differences in layers, environment variables, labels, and size.

## Installation

```bash
go get github.com/stef41/container-diff
```

## Usage

```go
diff, err := containerdiff.Compare("myapp:v1", "myapp:v2")
fmt.Printf("Size diff: %d bytes\n", diff.SizeDiff)
fmt.Printf("Added env: %v\n", diff.AddedEnv)
```

## License

MIT
