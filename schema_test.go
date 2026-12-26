package storage

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestStorageHasASize(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#StorageType.key":   {`"root"`: true, `"data"`: false},
		"#StorageType.need":  {`{"size":"40G"}`: true, `{}`: false, `{"size":"much"}`: false},
		"#StorageType.use":   {`{"size":"1G"}`: true, `{"default":"1G"}`: false},
		"#StorageType.lease": {`true`: true, `false`: false},
	})
}
