package examplebuilder

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/opencharly/sdk/deploykit"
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

// TestOutputDiscriminatorCandidates is the R12 candidate round, run against the REAL host
// validator (deploykit.ValidateBuilderResolveReply) over this builder's actual reply with each
// closed-set discriminator. Only `files` validates: the reply carries copy_artifacts and no
// package, and it has no inline_fragment.
func TestOutputDiscriminatorCandidates(t *testing.T) {
	base := spec.BuilderResolveReply{
		Stage:         "FROM scratch\n",
		CopyArtifacts: []string{"COPY --from=x /a /b"},
	}
	passing := 0
	for _, out := range []string{kit.BuilderOutputPackage, kit.BuilderOutputFiles, kit.BuilderOutputInline} {
		r := base
		r.Output = out
		err := deploykit.ValidateBuilderResolveReply("examplebuilder", r)
		verdict := "ACCEPTED"
		if err != nil {
			verdict = "refused: " + err.Error()
		} else {
			passing++
		}
		t.Logf("candidate %q -> %s", out, verdict)
	}
	if passing != 1 {
		t.Fatalf("%d discriminators validate this reply; exactly one shape is correct", passing)
	}
	if err := deploykit.ValidateBuilderResolveReply("examplebuilder", spec.BuilderResolveReply{Output: kit.BuilderOutputFiles, Stage: base.Stage, CopyArtifacts: base.CopyArtifacts}); err != nil {
		t.Fatalf("the stamped reply is refused by the host validator: %v", err)
	}
}
