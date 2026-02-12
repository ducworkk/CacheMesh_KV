package health

import "testing"

func TestCheck(t *testing.T) {
	st := Check("CacheMesh_KV")
	if !st.Healthy {
		t.Fatal("expected healthy status")
	}
}
