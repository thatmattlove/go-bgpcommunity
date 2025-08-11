package bgpcommunity_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mdl.wtf/bgpcommunity"
)

func Test_ParseLarge(t *testing.T) {
	t.Run("base", func(t *testing.T) {
		result, err := bgpcommunity.ParseLarge("65000:65001:65002")
		require.NoError(t, err)
		exp := "65000:65001:65002"
		assert.Equal(t, exp, result.String())
	})
	t.Run("second zero", func(t *testing.T) {
		result, err := bgpcommunity.ParseLarge("65000:0")
		require.NoError(t, err)
		exp := "65000:0:0"
		assert.Equal(t, exp, result.String())
	})
	t.Run("missing second", func(t *testing.T) {
		result, err := bgpcommunity.ParseLarge("65000")
		require.NoError(t, err)
		exp := "65000:0:0"
		assert.Equal(t, exp, result.String())
	})
	t.Run("equal", func(t *testing.T) {
		one, err := bgpcommunity.ParseLarge("65000:65001:65002")
		require.NoError(t, err)
		two, err := bgpcommunity.ParseLarge("65000:65001:65002")
		require.NoError(t, err)
		assert.True(t, one.Equal(two))
	})
	t.Run("nequal", func(t *testing.T) {
		one, err := bgpcommunity.ParseLarge("65000:65001:65002")
		require.NoError(t, err)
		two, err := bgpcommunity.ParseLarge("65001:65002:65003")
		require.NoError(t, err)
		assert.False(t, one.Equal(two))
	})
	t.Run("global admin", func(t *testing.T) {
		comm, err := bgpcommunity.ParseLarge("65000:65001:65002")
		require.NoError(t, err)
		assert.Equal(t, "65000", comm.GlobalAdministratorString())
	})

	t.Run("local1", func(t *testing.T) {
		comm, err := bgpcommunity.ParseLarge("65000:65001:65002")
		require.NoError(t, err)
		assert.Equal(t, "65001", comm.LocalData1String())
	})
	t.Run("local2", func(t *testing.T) {
		comm, err := bgpcommunity.ParseLarge("65000:65001:65002")
		require.NoError(t, err)
		assert.Equal(t, "65002", comm.LocalData2String())
	})
	t.Run("json marshal", func(t *testing.T) {
		comm := bgpcommunity.MustParseLarge("65001:65002:65003")
		type D struct {
			Community bgpcommunity.Large
		}
		d := D{
			Community: comm,
		}
		b, err := json.Marshal(&d)
		require.NoError(t, err)
		assert.Contains(t, string(b), "65001:65002:65003")
	})
	t.Run("json unmarshal", func(t *testing.T) {
		comm := bgpcommunity.MustParseLarge("65001:65002:65003")
		type D struct {
			Community bgpcommunity.Large
		}
		var d D
		b := []byte(`{"Community":"65001:65002:65003"}`)
		err := json.Unmarshal(b, &d)
		require.NoError(t, err)
		assert.True(t, comm.Equal(d.Community))
	})
}
