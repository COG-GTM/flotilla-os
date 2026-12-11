package engine

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/stitchfix/flotilla-os/state"
)

type noClustersManager struct{ state.Manager }

func (noClustersManager) ListClusterStates(ctx context.Context) ([]state.ClusterMetadata, error) {
	return nil, nil
}

func TestEKSExecute_RejectsDisallowedServiceAccount(t *testing.T) {
	ee := &EKSExecutionEngine{log: nopLogger{}, jobSA: "default-sa", allowedSAs: []string{"default-sa"}}
	manager := noClustersManager{}
	run := state.Run{RunID: "run", ClusterName: "c1", ServiceAccount: aws.String("cluster-admin")}

	_, retryable, err := ee.Execute(context.Background(), nil, run, manager)
	if err == nil {
		t.Fatal("expected Execute to fail for a non-allowlisted service account")
	}
	if retryable {
		t.Error("expected a disallowed service account to be non-retryable")
	}
}
