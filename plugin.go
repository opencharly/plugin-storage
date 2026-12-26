// Package storage serves the capability type `storage`: how much disk space a deployment gets.
//
// cmd/serve starts the server as a process of its own. A charly binary that carries the plugin calls NewServer in
// its own process (D-CORE-4, D-PROTO-3).
package storage

import (
	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// NewServer is the plugin's method-table server. The driver of the deployment grants the capability itself, so the type has no `bind` (D-ROLE-1).
func NewServer() pb.CharlyServer {
	return sdk.NewTypeServer("github.com/opencharly/plugin-storage", "storage", nil)
}
