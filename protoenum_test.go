package protoenum_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/protoenum"
	"github.com/yylego/protoenum/protos/protoenumstatus"
)

// TestNewEnum tests an Enum without metadata
//
// 验证不带元数据的 Enum
func TestNewEnum(t *testing.T) {
	type StatusType string
	const (
		StatusTypeSuccess StatusType = "success"
	)

	enum := protoenum.NewEnum(protoenumstatus.StatusEnum_SUCCESS, StatusTypeSuccess)

	require.Equal(t, protoenumstatus.StatusEnum_SUCCESS, enum.Proto())
	require.Equal(t, int32(1), enum.Code())
	require.Equal(t, "SUCCESS", enum.Name())
	require.Equal(t, StatusTypeSuccess, enum.Basic())
}

// TestNewEnumWithDesc tests an Enum with a description
//
// 验证带描述的 Enum
func TestNewEnumWithDesc(t *testing.T) {
	type StatusType string
	const (
		StatusTypeSuccess StatusType = "success"
	)

	enum := protoenum.NewEnumWithDesc(protoenumstatus.StatusEnum_SUCCESS, StatusTypeSuccess, "任务完成")

	require.Equal(t, protoenumstatus.StatusEnum_SUCCESS, enum.Proto())
	require.Equal(t, StatusTypeSuccess, enum.Basic())
	require.Equal(t, "任务完成", enum.Meta().Desc())
}

// TestNewEnumWithMeta tests an Enum with a custom metadata type
//
// 验证带自定义元数据的 Enum
func TestNewEnumWithMeta(t *testing.T) {
	type StatusType string
	const (
		StatusTypeSuccess StatusType = "success"
	)

	// MetaI18n represents a custom metadata type with English/Chinese descriptions
	// MetaI18n 代表带有中英文描述的自定义元数据类型
	type MetaI18n struct {
		zh string // Chinese description // 中文描述
		en string // English description // 英文描述
	}

	enum := protoenum.NewEnumWithMeta(
		protoenumstatus.StatusEnum_SUCCESS,
		StatusTypeSuccess,
		&MetaI18n{
			zh: "成功",
			en: "Success",
		},
	)

	require.Equal(t, protoenumstatus.StatusEnum_SUCCESS, enum.Proto())
	require.Equal(t, StatusTypeSuccess, enum.Basic())
	require.Equal(t, "成功", enum.Meta().zh)
	require.Equal(t, "Success", enum.Meta().en)
}
