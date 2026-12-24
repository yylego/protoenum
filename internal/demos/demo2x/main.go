package main

import (
	"github.com/yylego/protoenum"
	"github.com/yylego/protoenum/protos/protoenumresult"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// ResultType represents a Go native enum of result
// ResultType 代表结果的 Go 原生枚举
type ResultType string

const (
	ResultTypePass ResultType = "pass"
	ResultTypeMiss ResultType = "miss"
	ResultTypeSkip ResultType = "skip"
)

// UNKNOWN (zero) means "not set" and stays unmapped; CheckNonZeroComplete makes sure of that
// UNKNOWN（零值）表示没传，不登记；CheckNonZeroComplete 负责检查
var enums = protoenum.NewEnums(
	protoenum.NewEnumWithDesc(protoenumresult.ResultEnum_PASS, ResultTypePass, "通过"),
	protoenum.NewEnumWithDesc(protoenumresult.ResultEnum_MISS, ResultTypeMiss, "出错"),
	protoenum.NewEnumWithDesc(protoenumresult.ResultEnum_SKIP, ResultTypeSkip, "跳过"),
).CheckNonZeroComplete()

func main() {
	// Validate a request value: a value that is not set and a value that is not declared both miss
	// 校验请求里的值：没传的、没声明的都查不到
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
	// 列出每个可选项，如给下拉框用
	for _, item := range enums.ListEnums() {
		zaplog.LOG.Debug("option", zap.Int32("code", item.Code()), zap.String("desc", item.Meta().Desc()))
	}
}
