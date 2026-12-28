
# Go Basics

This module contains a sequence of small, standalone Go programs. Each numbered folder demonstrates one language feature or pattern and can be run independently.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Folder Structure](#folder-structure)
- [Running Examples](#running-examples)
- [Topic Guide](#topic-guide)
- [Useful Go Commands](#useful-go-commands)
- [Learning Path](#learning-path)

## Prerequisites

- Install a Go toolchain compatible with the module declared in [`go.mod`](./go.mod).
- Run commands from this folder.
- Every example directory contains a `main.go` file with a `main()` function.

Check the installed toolchain:

```powershell
go version
```

## Folder Structure

```text
1_golang_basics/
├── 01_setup_first-program/
├── 02_variables_and_types/
├── 03_packages_imports/
├── 04_var_vs_short_declare/
├── 05_basic_types_string/
├── 06_basic_types_int_float/
├── 07_basic_types_boolean/
├── 08_constants/
├── 09_if_and_else/
├── 010_if_with_shortstatement/
├── 011_for_classic_loop/
├── 012_switch_statement/
├── 013_arrays/
├── 014_slice_literals/
├── 015_len_and_capacity_of_slice/
├── 016_for_range_over_slice/
├── 017_map/
├── 018_read_value_ok/
├── 019_functions/
├── 020_named_return_values/
├── 021_variadic_functions/
├── 022_error_return_pattern/
├── 023_defer_basics/
├── 024_pointers/
├── 025_structs/
├── 026_methods_val_receiver/
├── 027_methods_pointer_receiver/
├── go.mod
└── README.md
```

## Running Examples

Download or verify dependencies and run the first example:

```powershell
cd 1_golang_basics
go mod tidy
go run ./01_setup_first-program
```

Run another example by changing the folder name:

```powershell
go run ./017_map
go run ./021_variadic_functions
go run ./027_methods_pointer_receiver
```

To build an executable instead of running directly:

```powershell
go build -o basics.exe ./01_setup_first-program
.\basics.exe
```

## Topic Guide

| Folder | Topic | Key concepts |
|---|---|---|
| `01_setup_first-program` | First program | Package `main`, `main()`, `fmt.Println` |
| `02_variables_and_types` | Variables | Declaration and typed values |
| `03_packages_imports` | Packages | Importing packages and organizing code |
| `04_var_vs_short_declare` | Declarations | `var` declarations and `:=` short declarations |
| `05_basic_types_string` | Strings | String values and formatting |
| `06_basic_types_int_float` | Numbers | Integer and floating-point types |
| `07_basic_types_boolean` | Booleans | Boolean values and conditions |
| `08_constants` | Constants | Values that cannot change after declaration |
| `09_if_and_else` | Conditions | `if`, `else`, and boolean branches |
| `010_if_with_shortstatement` | Short if statements | Initializing a value in an `if` statement |
| `011_for_classic_loop` | Loops | Classic `for` initialization, condition, and post statements |
| `012_switch_statement` | Switches | Multi-branch selection |
| `013_arrays` | Arrays | Fixed-length sequences |
| `014_slice_literals` | Slices | Dynamic sequences declared with literals |
| `015_len_and_capacity_of_slice` | Slice internals | `len`, `cap`, and growth behavior |
| `016_for_range_over_slice` | Range loops | Iterating over values and indexes |
| `017_map` | Maps | Key/value storage and lookup |
| `018_read_value_ok` | Map lookups | Using the second boolean value to detect missing keys |
| `019_functions` | Functions | Parameters, return values, and calls |
| `020_named_return_values` | Named results | Naming and updating function return values |
| `021_variadic_functions` | Variadic parameters | Accepting zero or more arguments with `...` |
| `022_error_return_pattern` | Errors | Returning and checking `error` values |
| `023_defer_basics` | Defer | Running cleanup logic when a function exits |
| `024_pointers` | Pointers | Addresses, dereferencing, and pointer assignment |
| `025_structs` | Structs | Grouping related fields into custom types |
| `026_methods_val_receiver` | Value receivers | Methods that operate on a struct copy |
| `027_methods_pointer_receiver` | Pointer receivers | Methods that modify the original struct |

## Key Examples

### Short declaration and `var`

```go
var name string = "Sangam"
age := 25
```

Use `var` when a declaration benefits from an explicit type or initialization outside a function. Use `:=` for concise declarations inside functions.

### Slice and capacity

```go
numbers := []int{10, 20, 30}
fmt.Println(len(numbers))
fmt.Println(cap(numbers))
```

`len` reports the number of accessible elements. `cap` reports the underlying array capacity available to the slice.

### Map lookup

```go
value, ok := scores["Go"]
if !ok {
	fmt.Println("score not found")
}
```

The boolean result distinguishes a missing key from a stored zero value.

### Variadic function

```go
func sum(values ...int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}
```

A variadic function can be called with individual arguments or a slice expanded with `...`.

### Pointer receiver

```go
type Counter struct {
	Value int
}

func (c *Counter) Increment() {
	c.Value++
}
```

Pointer receivers modify the original value; value receivers receive a copy.

## Useful Go Commands

Format source files:

```powershell
gofmt -w .
```

Fetch and record module dependencies:

```powershell
go mod tidy
```

Build all packages in this module:

```powershell
go build ./...
```

Run the package in a specific directory:

```powershell
go run ./024_pointers
```

Remove build cache data:

```powershell
go clean
```

## Learning Path

Recommended order:

1. Start with setup, variables, types, constants, and control flow.
2. Continue through arrays and slices before maps.
3. Practice functions, named returns, variadic parameters, errors, and `defer`.
4. Finish with pointers, structs, and value versus pointer receivers.
5. Move to [`2_golang_module/`](../2_golang_module/) to learn packages and internal imports.