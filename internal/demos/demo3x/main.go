package main

import (
	"github.com/yylego/protoenum"
	"github.com/yylego/protoenum/protos/protoenumstatus"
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

// MetaI18n represents a custom metadata type with English/Chinese descriptions
// MetaI18n 代表带有中英文描述的自定义元数据类型
type MetaI18n struct {
	zh string // Chinese description // 中文描述
	en string // English description // 英文描述
}

func (c *MetaI18n) Chinese() string { return c.zh }
func (c *MetaI18n) English() string { return c.en }

// NewMetaI18n creates the metadata from both descriptions
// NewMetaI18n 用两种描述创建元数据
func NewMetaI18n(zh string, en string) *MetaI18n {
	return &MetaI18n{
		zh: zh,
		en: en,
	}
}

// Build enum collection with custom metadata; WithDefault fixes the first element as the fallback
// 构建带自定义元数据的枚举集合；WithDefault 把首元素固定为兜底默认值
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
	// 表里没有的代码，显示成“未知”
	if item, ok := enums.GetByCodeFallbackDefault(999); ok {
		zaplog.LOG.Debug("fallback", zap.String("msg", item.Meta().English()))
	}

	for _, item := range enums.ListNonDefaultEnums() {
		zaplog.LOG.Debug("option", zap.String("msg", item.Meta().English()))
	}
}
