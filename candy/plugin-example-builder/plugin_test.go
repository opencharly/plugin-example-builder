package examplebuilder

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/opencharly/sdk/kit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// TestInvokeStampsOutputDiscriminator proves the reply carries the shape discriminator the
// host validates (opencharly/sdk#615): without it, an otherwise decodable reply is refused at
// image generation. The example contributes a spliced stage plus COPY --from artifacts, so its
// output is `files`, which the host also requires to carry copy_artifacts.
func TestInvokeStampsOutputDiscriminator(t *testing.T) {
	res, err := NewProvider().Invoke(context.Background(), &pb.InvokeRequest{Op: opResolve})
	if err != nil {
		t.Fatalf("Invoke: %v", err)
	}
	var reply spec.BuilderResolveReply
	if err := json.Unmarshal(res.ResultJson, &reply); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if reply.Output != kit.BuilderOutputFiles {
		t.Errorf("output = %q, want %q", reply.Output, kit.BuilderOutputFiles)
	}
	if len(reply.CopyArtifacts) == 0 {
		t.Error("a `files` reply must carry copy_artifacts")
	}
	if reply.Stage == "" {
		t.Error("the example must still splice its stage")
	}
}
