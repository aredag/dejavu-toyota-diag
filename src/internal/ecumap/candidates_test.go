package ecumap

import (
	"reflect"
	"testing"
)

func TestCandidateRunnerStopsOnlyOnIdentity(t *testing.T) {
	plan := Candidates(489)
	if len(plan) != 3 || plan[0].TxExt == nil || *plan[0].TxExt != 0xb8 || plan[1].TxExt == nil || *plan[1].TxExt != 0x1c || plan[2].RequestCAN != "727" {
		t.Fatalf("unexpected order: %v", plan)
	}
	var observed []int
	err := ExecuteCandidates(plan, func(candidate Candidate) (bool, error) {
		observed = append(observed, candidate.Order)
		return candidate.Order == 2, nil
	})
	if err != nil || !reflect.DeepEqual(observed, []int{1, 2}) {
		t.Fatalf("order %v: %v", observed, err)
	}
}
