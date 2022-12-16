package googlecompute

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/go-hclog"
	"gitlab.com/gitlab-org/fleeting/fleeting/provider"
	"google.golang.org/api/compute/v1"
)

type fakeServer struct {
	srv *httptest.Server
	ig  InstanceGroup
}

func newFakeServer(t *testing.T) (*fakeServer, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("/projects/test-project/zones/us-west-2/instanceGroupManagers/listManagedInstances", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(compute.InstanceGroupManagersListManagedInstancesResponse{ManagedInstances: []*compute.ManagedInstance{}})
	})

	ts := httptest.NewServer(mux)

	return &fakeServer{
		srv: ts,
		ig: InstanceGroup{
			Project:                 "test-project",
			Zone:                    "us-west-2",
			Endpoint:                ts.URL,
			testingNoAuthentication: true,
		},
	}, nil
}

func (fs *fakeServer) InstanceGroup() InstanceGroup {
	return fs.ig
}

func (fs *fakeServer) Close() {
	fs.srv.Close()
}

func TestInit(t *testing.T) {
	t.Run("context cancels init", func(t *testing.T) {
		fs, err := newFakeServer(t)
		if err != nil {
			t.Fatal(err)
		}
		defer fs.Close()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		group := fs.InstanceGroup()
		_, err = group.Init(ctx, hclog.Default(), provider.Settings{})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected %v, got %v", context.Canceled, err)
		}
	})

	t.Run("context cancels after init still has working client", func(t *testing.T) {
		fs, err := newFakeServer(t)
		if err != nil {
			t.Fatal(err)
		}
		defer fs.Close()

		ctx, cancel := context.WithCancel(context.Background())

		group := fs.InstanceGroup()
		_, err = group.Init(ctx, hclog.Default(), provider.Settings{})
		if err != nil {
			t.Error(err)
		}

		cancel()

		err = group.Update(context.Background(), func(id string, state provider.State) {})
		if err != nil {
			t.Error(err)
		}
	})
}
