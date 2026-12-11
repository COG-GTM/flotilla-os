package flotilla

import (
	"bytes"
	"net/http/httptest"
	"testing"

	gklog "github.com/go-kit/kit/log"
	"github.com/stitchfix/flotilla-os/clients/middleware"
	"github.com/stitchfix/flotilla-os/config"
	flotillaLog "github.com/stitchfix/flotilla-os/log"
	"github.com/stitchfix/flotilla-os/services"
	"github.com/stitchfix/flotilla-os/state"
	"github.com/stitchfix/flotilla-os/testutils"
)

func setUpApp(t *testing.T) *App {
	confDir := "../conf"
	c, _ := config.NewConfig(&confDir)
	imp := testutils.ImplementsAllTheThings{
		T:           t,
		Definitions: map[string]state.Definition{"A": {DefinitionID: "A", Alias: "aliasA"}},
		Runs:        map[string]state.Run{},
		Qurls:       map[string]string{"A": "a/"},
		ClusterStates: []state.ClusterMetadata{
			{Name: "cluster1", Status: state.StatusActive},
		},
	}
	ds, _ := services.NewDefinitionService(c, &imp)
	es, _ := services.NewExecutionService(c, &imp, &imp, &imp, &imp)
	ls, _ := services.NewLogService(&imp, &imp)
	mwc, _ := middleware.NewClient()
	app := &App{}
	app.configure(c)
	app.configureRoutes(endpoints{definitionService: ds, executionService: es, eksLogService: ls, middlewareClient: mwc,
		logger: flotillaLog.NewLogger(gklog.NewNopLogger(), nil)})
	return app
}

func TestAPIRequiresAPIKey(t *testing.T) {
	t.Setenv("HTTP_SERVER_API_KEYS", "test-key-one,test-key-two")
	app := setUpApp(t)

	newDef := `{"alias":"cupcake", "memory":100, "group_name":"cupcake", "image":"someimage", "command":"echo 'hi'"}`
	cases := []struct {
		name   string
		method string
		path   string
		body   string
		header map[string]string
		want   int
	}{
		{"no credentials create definition", "POST", "/api/v6/task", newDef, nil, 401},
		{"no credentials execute", "PUT", "/api/v6/task/A/execute", `{"cluster":"cluster1"}`, nil, 401},
		{"no credentials list", "GET", "/api/v6/task", "", nil, 401},
		{"wrong key", "POST", "/api/v6/task", newDef, map[string]string{"X-Api-Key": "nope"}, 401},
		{"wrong bearer", "GET", "/api/v6/task", "", map[string]string{"Authorization": "Bearer nope"}, 401},
		{"valid header key", "GET", "/api/v6/task", "", map[string]string{"X-Api-Key": "test-key-one"}, 200},
		{"valid bearer token", "GET", "/api/v6/task", "", map[string]string{"Authorization": "Bearer test-key-two"}, 200},
		{"health check is public", "GET", "/api/v6/health", "", nil, 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			for k, v := range tc.header {
				req.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			app.handler.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Errorf("%s %s: expected %d, got %d", tc.method, tc.path, tc.want, w.Code)
			}
		})
	}
}

func TestAPIRejectsAllRequestsWithoutConfiguredKeys(t *testing.T) {
	t.Setenv("HTTP_SERVER_API_KEYS", "")
	app := setUpApp(t)

	req := httptest.NewRequest("GET", "/api/v6/task", nil)
	req.Header.Set("X-Api-Key", "")
	w := httptest.NewRecorder()
	app.handler.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Errorf("expected 401 when no API keys are configured, got %d", w.Code)
	}
}
