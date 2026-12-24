package protoenum_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/protoenum"
	"github.com/yylego/protoenum/protos/protoenumstatus"
)

func TestEnums_ResolveByBasic(t *testing.T) {
	enums := protoenum.NewEnums(
		protoenum.NewEnum(protoenumstatus.StatusEnum_SUCCESS, "success"),
	)

	t.Run("case-1", func(t *testing.T) {
		res, err := enums.ResolveByBasic("success")
		require.NoError(t, err)
		require.Equal(t, protoenumstatus.StatusEnum_SUCCESS, res.Proto())
	})

	t.Run("case-2", func(t *testing.T) {
		// Naming the enum and the value is the job of this method
		// 点名枚举和值正是这个方法的本职
		_, err := enums.ResolveByBasic("pending")
		require.EqualError(t, err, `ENUM protoenumstatus.StatusEnum HAS NO ELEMENT WITH BASIC VALUE "pending"`)
	})
}
