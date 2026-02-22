# array-first (Go)

Get the first element or first n elements of a slice. Go port of [js-array-first-clone](https://github.com/mattstrick/js-array-first-clone).

## Usage

```go
import "github.com/mattstrick/array-first-go"

arr := []string{"a", "b", "c", "d", "e", "f"}

arrayfirst.First(arr)
// => "a", true

arrayfirst.FirstN(arr, 1)
// => "a", true

arrayfirst.FirstN(arr, 3)
// => []string{"a", "b", "c"}, true
```

## API

- **`First[T any](slice []T) (T, bool)`** — Returns the first element; second return is false if slice is empty.
- **`FirstN[T any](slice []T, n int) ([]T, bool)`** — Returns the first n elements (or single element when n is 1 as one-element slice).

## Running tests

```bash
go test ./...
```

## License

MIT
