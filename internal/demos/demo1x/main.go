package main

import (
	"github.com/yylego/protoenum"
	"github.com/yylego/protoenum/protos/protoenumstatus"
	"github.com/yylego/rese"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// StatusType represents a Go native enum of status
// StatusType 代表状态的 Go 原生枚举
type StatusType string

const (
	StatusTypeUnknown StatusType = "unknown"
	StatusTypeSuccess StatusType = "success"
	StatusTypeFailure StatusType = "failure"
)

// Build status enum collection; CheckComplete makes sure no declared value is left out
// 构建状态枚举集合；CheckComplete 保证 proto 声明的值一个不漏
var enums = protoenum.NewEnums(
	protoenum.NewEnum(protoenumstatus.StatusEnum_UNKNOWN, StatusTypeUnknown),
	protoenum.NewEnum(protoenumstatus.StatusEnum_SUCCESS, StatusTypeSuccess),
	protoenum.NewEnum(protoenumstatus.StatusEnum_FAILURE, StatusTypeFailure),
).CheckComplete()

func main() {
	// Protobuf enum to Go native enum, e.g. when saving a request
	// protobuf 枚举转 Go 原生枚举，如保存请求时
	basic := rese.P1(enums.ResolveByProto(protoenumstatus.StatusEnum_SUCCESS)).Basic()
	zaplog.LOG.Debug("basic", zap.String("msg", string(basic)))

	// Go native enum to protobuf enum, e.g. when building a response
	// Go 原生枚举转 protobuf 枚举，如组装响应时
	proto := rese.P1(enums.ResolveByBasic(StatusTypeFailure)).Proto()
	zaplog.LOG.Debug("proto", zap.String("msg", proto.String()))
}
