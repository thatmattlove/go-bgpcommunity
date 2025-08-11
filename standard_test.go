package bgpcommunity_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mdl.wtf/bgpcommunity"
)

func Test_ParseStandard(t *testing.T) {
	t.Run("base", func(t *testing.T) {
		result, err := bgpcommunity.ParseStandard("65000:65001")
		require.NoError(t, err)
		exp := "65000:65001"
		assert.Equal(t, exp, result.String())
	})
	t.Run("second zero", func(t *testing.T) {
		result, err := bgpcommunity.ParseStandard("65000:0")
		require.NoError(t, err)
		exp := "65000:0"
		assert.Equal(t, exp, result.String())
	})
	t.Run("missing second", func(t *testing.T) {
		result, err := bgpcommunity.ParseStandard("65000")
		require.NoError(t, err)
		exp := "65000:0"
		assert.Equal(t, exp, result.String())
	})
	t.Run("equal", func(t *testing.T) {
		one, err := bgpcommunity.ParseStandard("65000:1")
		require.NoError(t, err)
		two, err := bgpcommunity.ParseStandard("65000:1")
		require.NoError(t, err)
		assert.True(t, one.Equal(two))
	})
	t.Run("nequal", func(t *testing.T) {
		one, err := bgpcommunity.ParseStandard("65000:1")
		require.NoError(t, err)
		two, err := bgpcommunity.ParseStandard("65001:1")
		require.NoError(t, err)
		assert.False(t, one.Equal(two))
	})
	t.Run("asn", func(t *testing.T) {
		comm, err := bgpcommunity.ParseStandard("65000:1")
		require.NoError(t, err)
		assert.Equal(t, "65000", comm.ASNString())
	})
	t.Run("final", func(t *testing.T) {
		comm, err := bgpcommunity.ParseStandard("65000:1")
		require.NoError(t, err)
		assert.Equal(t, "1", comm.FinalString())
	})
	t.Run("reserved no-export", func(t *testing.T) {
		comm, err := bgpcommunity.ParseStandard("65535:65281")
		require.NoError(t, err)
		assert.True(t, comm.IsReserved())
	})
	t.Run("reserved no-advertise", func(t *testing.T) {
		comm, err := bgpcommunity.ParseStandard("65535:65282")
		require.NoError(t, err)
		assert.True(t, comm.IsReserved())
	})
	t.Run("reserved no-export-subconfed", func(t *testing.T) {
		comm, err := bgpcommunity.ParseStandard("65535:65283")
		require.NoError(t, err)
		assert.True(t, comm.IsReserved())
	})
	t.Run("json marshal", func(t *testing.T) {
		comm := bgpcommunity.MustParseStandard("65000:1")
		type D struct {
			Community bgpcommunity.Standard
		}
		d := D{
			Community: comm,
		}
		b, err := json.Marshal(&d)
		require.NoError(t, err)
		assert.Contains(t, string(b), "65000:1")
	})
	t.Run("json unmarshal", func(t *testing.T) {
		comm := bgpcommunity.MustParseStandard("65000:1")
		type D struct {
			Community bgpcommunity.Standard
		}
		var d D
		b := []byte(`{"Community":"65000:1"}`)
		err := json.Unmarshal(b, &d)
		require.NoError(t, err)
		assert.True(t, comm.Equal(d.Community))
	})
}
