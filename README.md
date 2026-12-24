<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/protoenum/release.yml?branch=main&label=BUILD)](https://github.com/yylego/protoenum/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/protoenum)](https://pkg.go.dev/github.com/yylego/protoenum)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/protoenum/main.svg)](https://coveralls.io/github/yylego/protoenum?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/protoenum.svg)](https://github.com/yylego/protoenum/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/protoenum)](https://goreportcard.com/report/github.com/yylego/protoenum)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# protoenum

`protoenum` provides utilities to manage Protobuf enum metadata in Go. It bridges Protobuf enums with Go native enums (`type StatusType string`) via the `Basic()` method, and offers enum collections with simple code, name, and basic-value lookups.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

## Core Features

- 🎯 **Enum Wrapping**: Wrap Protobuf enums with Go native enums and custom metadata
- 🔗 **Go Native Enum Bridge**: Conversion via the `Basic()` method to Go native enum types
- ⚡ **Multi-Lookup Support**: O(1) lookups on proto, code, name, and basic value
- 🔄 **Type-Safe Operations**: Three generics keep type checks across protobuf, Go native enums, and metadata
- 🛡️ **Strict Design**: A duplicate value fails at startup, and so does a missing one once `CheckComplete` is chained; the message names the enum and the value
- 🎚️ **Opt-in Default**: A miss gives no result unless a default is set, just once, with `WithDefault`

## Installation

```bash
go get github.com/yylego/protoenum
```

## Quick Start

### Define Proto Enum

The project includes example proto files:

- `protoenumstatus.proto` - Basic status enum
- `protoenumresult.proto` - Test result enum

### Conversion in Both Directions

```go
package main

import (
	"github.com/yylego/protoenum"
	"github.com/yylego/protoenum/protos/protoenumstatus"
	"github.com/yylego/rese"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// StatusType represents a Go native enum of status
type StatusType string

const (
	StatusTypeUnknown StatusType = "unknown"
	StatusTypeSuccess StatusType = "success"
	StatusTypeFailure StatusType = "failure"
)

// Build status enum collection; CheckComplete makes sure no declared value is left out
var enums = protoenum.NewEnums(
	protoenum.NewEnum(protoenumstatus.StatusEnum_UNKNOWN, StatusTypeUnknown),
	protoenum.NewEnum(protoenumstatus.StatusEnum_SUCCESS, StatusTypeSuccess),
	protoenum.NewEnum(protoenumstatus.StatusEnum_FAILURE, StatusTypeFailure),
).CheckComplete()

func main() {
	// Protobuf enum to Go native enum, e.g. when saving a request
	basic := rese.P1(enums.ResolveByProto(protoenumstatus.StatusEnum_SUCCESS)).Basic()
	zaplog.LOG.Debug("basic", zap.String("msg", string(basic)))

	// Go native enum to protobuf enum, e.g. when building a response
	proto := rese.P1(enums.ResolveByBasic(StatusTypeFailure)).Proto()
	zaplog.LOG.Debug("proto", zap.String("msg", proto.String()))
}
```

⬆️ **Source:** [Source](internal/demos/demo1x/main.go)

### Request Validation

```go
package main

import (
	"github.com/yylego/protoenum"
	"github.com/yylego/protoenum/protos/protoenumresult"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// ResultType represents a Go native enum of result
type ResultType string

const (
	ResultTypePass ResultType = "pass"
	ResultTypeMiss ResultType = "miss"
	ResultTypeSkip ResultType = "skip"
)

// UNKNOWN (zero) means "not set" and stays unmapped; CheckNonZeroComplete makes sure of that
var enums = protoenum.NewEnums(
	protoenum.NewEnumWithDesc(protoenumresult.ResultEnum_PASS, ResultTypePass, "通过"),
	protoenum.NewEnumWithDesc(protoenumresult.ResultEnum_MISS, ResultTypeMiss, "出错"),
	protoenum.NewEnumWithDesc(protoenumresult.ResultEnum_SKIP, ResultTypeSkip, "跳过"),
).CheckNonZeroComplete()

func main() {
	// Validate a request value: a value that is not set and a value that is not declared both miss
	if _, ok := enums.GetByProto(protoenumresult.ResultEnum_UNKNOWN); !ok {
		zaplog.LOG.Debug("please choose a result")
	}

	if pass, ok := enums.GetByProto(protoenumresult.ResultEnum_PASS); ok {
		zaplog.LOG.Debug("basic", zap.String("msg", string(pass.Basic())))
	}

	if skip, ok := enums.GetByName("SKIP"); ok {
		zaplog.LOG.Debug("desc", zap.String("msg", skip.Meta().Desc()))
	}

	// List each option, e.g. to show in a select box
	for _, item := range enums.ListEnums() {
		zaplog.LOG.Debug("option", zap.Int32("code", item.Code()), zap.String("desc", item.Meta().Desc()))
	}
}
```

⬆️ **Source:** [Source](internal/demos/demo2x/main.go)

### Custom Metadata

```go
package main

import (
	"github.com/yylego/protoenum"
	"github.com/yylego/protoenum/protos/protoenumstatus"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// StatusType represents a Go native enum of status
type StatusType string

const (
	StatusTypeUnknown StatusType = "unknown"
	StatusTypeSuccess StatusType = "success"
	StatusTypeFailure StatusType = "failure"
)

// MetaI18n represents a custom metadata type with English/Chinese descriptions
type MetaI18n struct {
	zh string // Chinese description
	en string // English description
}

func (c *MetaI18n) Chinese() string { return c.zh }
func (c *MetaI18n) English() string { return c.en }

// NewMetaI18n creates the metadata from both descriptions
func NewMetaI18n(zh string, en string) *MetaI18n {
	return &MetaI18n{
		zh: zh,
		en: en,
	}
}

// Build enum collection with custom metadata; WithDefault fixes the first element as the fallback
var enums = protoenum.NewEnums(
	protoenum.NewEnumWithMeta(protoenumstatus.StatusEnum_UNKNOWN, StatusTypeUnknown, NewMetaI18n("未知", "Unknown")),
	protoenum.NewEnumWithMeta(protoenumstatus.StatusEnum_SUCCESS, StatusTypeSuccess, NewMetaI18n("成功", "Success")),
	protoenum.NewEnumWithMeta(protoenumstatus.StatusEnum_FAILURE, StatusTypeFailure, NewMetaI18n("失败", "Failure")),
).WithDefault().CheckComplete()

func main() {
	if success, ok := enums.GetByBasic(StatusTypeSuccess); ok {
		zaplog.LOG.Debug("zh", zap.String("msg", success.Meta().Chinese()))
		zaplog.LOG.Debug("en", zap.String("msg", success.Meta().English()))
	}

	// Show a code that is not in the table as "Unknown"
	if item, ok := enums.GetByCodeFallbackDefault(999); ok {
		zaplog.LOG.Debug("fallback", zap.String("msg", item.Meta().English()))
	}

	for _, item := range enums.ListNonDefaultEnums() {
		zaplog.LOG.Debug("option", zap.String("msg", item.Meta().English()))
	}
}
```

⬆️ **Source:** [Source](internal/demos/demo3x/main.go)

## API Reference

### Single Enum Operations

| Method                                        | Description                               | Returns                  |
| --------------------------------------------- | ----------------------------------------- | ------------------------ |
| `NewEnum(protoEnum, basicEnum)`               | Create enum instance without metadata     | `*Enum[P, B, *MetaNone]` |
| `NewEnumWithDesc(protoEnum, basicEnum, desc)` | Create enum instance with description     | `*Enum[P, B, *MetaDesc]` |
| `NewEnumWithMeta(protoEnum, basicEnum, meta)` | Create enum instance with custom metadata | `*Enum[P, B, M]`         |
| `enum.Proto()`                                | Get underlying protobuf enum              | `P`                      |
| `enum.Code()`                                 | Get numeric code                          | `int32`                  |
| `enum.Name()`                                 | Get enum name                             | `string`                 |
| `enum.Basic()`                                | Get Go native enum value                  | `B`                      |
| `enum.Meta()`                                 | Get custom metadata                       | `M`                      |

### Collection Creation

| Method               | Description                                                                                              | Returns           |
| -------------------- | -------------------------------------------------------------------------------------------------------- | ----------------- |
| `NewEnums(items...)` | Create collection; panics on a nil / duplicate (no default — chain WithDefault to fix the first element) | `*Enums[P, B, M]` |

### Existence Check (Get)

| Method                    | Description                             | Returns                  |
| ------------------------- | --------------------------------------- | ------------------------ |
| `enums.GetByProto(proto)` | Get via protobuf enum, check existence  | `(*Enum[P, B, M], bool)` |
| `enums.GetByCode(code)`   | Get via code, check existence           | `(*Enum[P, B, M], bool)` |
| `enums.GetByName(name)`   | Get via name, check existence           | `(*Enum[P, B, M], bool)` |
| `enums.GetByBasic(basic)` | Get via Go native enum, check existence | `(*Enum[P, B, M], bool)` |

### Strict Lookup (Resolve)

Same lookups as `Get`, but a miss comes back as an `error` naming the enum and the value. Use them where a miss is a fault: `rese.P1(enums.ResolveByBasic(v)).Proto()`.

| Method                        | Description        | Returns                   |
| ----------------------------- | ------------------ | ------------------------- |
| `enums.ResolveByProto(proto)` | Via protobuf enum  | `(*Enum[P, B, M], error)` |
| `enums.ResolveByCode(code)`   | Via code           | `(*Enum[P, B, M], error)` |
| `enums.ResolveByName(name)`   | Via name           | `(*Enum[P, B, M], error)` |
| `enums.ResolveByBasic(basic)` | Via Go native enum | `(*Enum[P, B, M], error)` |

### Fallback Access

| Method                                   | Description                                                                               | Returns                  |
| ---------------------------------------- | ----------------------------------------------------------------------------------------- | ------------------------ |
| `enums.GetByProtoFallbackDefault(proto)` | Get via protobuf enum (returns (default, true) if not found, (nil, false) if no default)  | `(*Enum[P, B, M], bool)` |
| `enums.GetByCodeFallbackDefault(code)`   | Get via code (returns (default, true) if not found, (nil, false) if no default)           | `(*Enum[P, B, M], bool)` |
| `enums.GetByNameFallbackDefault(name)`   | Get via name (returns (default, true) if not found, (nil, false) if no default)           | `(*Enum[P, B, M], bool)` |
| `enums.GetByBasicFallbackDefault(basic)` | Get via Go native enum (returns (default, true) if not found, (nil, false) if no default) | `(*Enum[P, B, M], bool)` |

### Enumeration (List)

| Method                         | Description                                | Returns            |
| ------------------------------ | ------------------------------------------ | ------------------ |
| `enums.ListProtos()`           | Returns a slice of each protoEnum value    | `[]P`              |
| `enums.ListBasics()`           | Returns a slice of each basicEnum value    | `[]B`              |
| `enums.ListNonDefaultProtos()` | Returns protoEnum values excluding default | `[]P`              |
| `enums.ListNonDefaultBasics()` | Returns basicEnum values excluding default | `[]B`              |
| `enums.ListEnums()`            | Returns a slice of each Enum instance      | `[]*Enum[P, B, M]` |
| `enums.ListNonDefaultEnums()`  | Returns Enum instances excluding default   | `[]*Enum[P, B, M]` |

### Default Value Management

The default is an explicit opt-in: `NewEnums` sets none. Chain `WithDefault` once to fix the first element; the default stays put and has no unset.

| Method                | Description                                              | Returns                  |
| --------------------- | -------------------------------------------------------- | ------------------------ |
| `enums.Default()`     | Returns (default, true) when set; (nil, false) otherwise | `(*Enum[P, B, M], bool)` |
| `enums.WithDefault()` | Chain: fix the first element as the default, just once   | `*Enums[P, B, M]`        |

### Completeness Check

Chain `CheckComplete` once during construction: each value the proto enum declares must have an element. A value added to the proto and not mapped here panics at startup, naming the missing values.

| Method                         | Description                                                          | Returns           |
| ------------------------------ | -------------------------------------------------------------------- | ----------------- |
| `enums.CheckComplete()`        | Chain: panic when a declared proto value has no element              | `*Enums[P, B, M]` |
| `enums.CheckNonZeroComplete()` | Chain: same, and the zero value must be unmapped (zero is "not set") | `*Enums[P, B, M]` |

## Examples

### Working with Single Enums

**Creating enhanced enum instance:**

```go
type StatusType string
const StatusTypeSuccess StatusType = "success"

statusEnum := protoenum.NewEnumWithDesc(protoenumstatus.StatusEnum_SUCCESS, StatusTypeSuccess, "操作成功")
fmt.Printf("Code: %d, Name: %s, Basic: %s, Description: %s\n",
    statusEnum.Code(), statusEnum.Name(), statusEnum.Basic(), statusEnum.Meta().Desc())
```

**Accessing underlying protobuf enum:**

```go
originalEnum := statusEnum.Proto()
if originalEnum == protoenumstatus.StatusEnum_SUCCESS {
    fmt.Println("Success status detected")
}
```

### Collection Operations

**Building enum collections:**

```go
type StatusType string
const (
    StatusTypeUnknown StatusType = "unknown"
    StatusTypeSuccess StatusType = "success"
    StatusTypeFailure StatusType = "failure"
)

statusEnums := protoenum.NewEnums(
    protoenum.NewEnumWithDesc(protoenumstatus.StatusEnum_UNKNOWN, StatusTypeUnknown, "未知状态"),
    protoenum.NewEnumWithDesc(protoenumstatus.StatusEnum_SUCCESS, StatusTypeSuccess, "成功"),
    protoenum.NewEnumWithDesc(protoenumstatus.StatusEnum_FAILURE, StatusTypeFailure, "失败"),
)
// Fix the first element (UNKNOWN) as the fallback default: GetByXxxFallbackDefault returns it on a miss, ListNonDefaultXxx skips it
statusEnums.WithDefault()
```

**Multiple lookup methods:**

```go
// Using numeric code - returns (default, true) if not found, (nil, false) if no default
if enum, ok := statusEnums.GetByCodeFallbackDefault(1); ok {
    fmt.Printf("Found: %s\n", enum.Meta().Desc())
}

// Using enum name
if enum, ok := statusEnums.GetByNameFallbackDefault("SUCCESS"); ok {
    fmt.Printf("Status: %s\n", enum.Meta().Desc())
}

// Using Go native enum value - type-safe lookup
if enum, ok := statusEnums.GetByBasicFallbackDefault(StatusTypeSuccess); ok {
    fmt.Printf("Basic: %s\n", enum.Basic())
}

// Existence check - returns (enum, bool)
if found, ok := statusEnums.GetByCode(1); ok {
    fmt.Printf("Found: %s\n", found.Meta().Desc())
}
```

**Listing values:**

```go
// Get a slice of each registered proto enum
protoEnums := statusEnums.ListProtos()
// > [UNKNOWN, SUCCESS, FAILURE]

// Get a slice of each registered basic Go enum
basicEnums := statusEnums.ListBasics()
// > ["unknown", "success", "failure"]

// Get non-default values (excluding the default)
validProtos := statusEnums.ListNonDefaultProtos()
// > [SUCCESS, FAILURE] (UNKNOWN is default, excluded)

validBasics := statusEnums.ListNonDefaultBasics()
// > ["success", "failure"]
```

### Default Values and Chain Configuration

**Set the default up front, once:**

```go
type StatusType string
const (
    StatusTypeUnknown StatusType = "unknown"
    StatusTypeSuccess StatusType = "success"
)

// NewEnums sets no default; chain WithDefault once to fix the first element (UNKNOWN) as the fallback
enums := protoenum.NewEnums(
    protoenum.NewEnumWithDesc(protoenumstatus.StatusEnum_UNKNOWN, StatusTypeUnknown, "未知"),
    protoenum.NewEnumWithDesc(protoenumstatus.StatusEnum_SUCCESS, StatusTypeSuccess, "成功"),
)
enums.WithDefault()

// Default returns (enum, bool)
if defaultEnum, ok := enums.Default(); ok {
    fmt.Println(defaultEnum.Basic())
}
```

**Fallback path:**

```go
// With a default set, GetByXxxFallbackDefault returns it on a miss
if notFound, ok := enums.GetByCodeFallbackDefault(999); ok {  // uses UNKNOWN (the default)
    fmt.Printf("Fallback: %s\n", notFound.Meta().Desc())
}

// The default is fixed once and has no unset. A second WithDefault panics.
// Without a default, GetByXxxFallbackDefault returns (nil, false) on a miss.
```

**Completeness check:**

```go
// CheckComplete passes: each value StatusEnum declares (UNKNOWN, SUCCESS, FAILURE) has an element
// Leave FAILURE out and it panics at startup, naming FAILURE
enums := protoenum.NewEnums(
    protoenum.NewEnum(protoenumstatus.StatusEnum_UNKNOWN, "unknown"),
    protoenum.NewEnum(protoenumstatus.StatusEnum_SUCCESS, "success"),
    protoenum.NewEnum(protoenumstatus.StatusEnum_FAILURE, "failure"),
).WithDefault().CheckComplete()
```

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
