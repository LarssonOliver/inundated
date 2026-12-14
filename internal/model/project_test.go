package model

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestEffectiveTagIdsIncludesFlexDeposit(t *testing.T) {
	deposit, withdrawal, projectTag := uuid.New(), uuid.New(), uuid.New()
	project := Project{
		TagId: projectTag,
		Flex:  &ProjectFlex{DepositTagId: deposit, WithdrawalTagId: withdrawal},
	}

	ids := project.EffectiveTagIds()

	require.Contains(t, ids, deposit)
	require.Contains(t, ids, projectTag)
	require.NotContains(t, ids, withdrawal)
}
