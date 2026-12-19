package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsRegionEndpoint(t *testing.T) {
	tests := []struct {
		endpoint string
		want     bool
	}{
		{"", false},
		{"openapi-rdc.aliyuncs.com", false},
		{"https://openapi-rdc.aliyuncs.com/", false},
		{"devops.aliyun.com", false},
		{"devops.cn-hangzhou.aliyuncs.com", false},
		{"demeter-cn-shanghai.devops.aliyuncs.com", true},
		{"https://demeter-cn-shanghai.devops.aliyuncs.com/", true},
		{"custom.example.com", true},
	}

	for _, tc := range tests {
		if got := IsRegionEndpoint(tc.endpoint); got != tc.want {
			t.Errorf("IsRegionEndpoint(%q) = %v, want %v", tc.endpoint, got, tc.want)
		}
	}
}

func TestFlowPath(t *testing.T) {
	central, err := NewClientWithToken("openapi-rdc.aliyuncs.com", "test-token")
	if err != nil {
		t.Fatalf("NewClientWithToken central: %v", err)
	}
	if got := central.flowPath("org1", "/pipelines"); got != "/oapi/v1/flow/organizations/org1/pipelines" {
		t.Errorf("central flowPath = %q", got)
	}

	region, err := NewClientWithToken("demeter-cn-shanghai.devops.aliyuncs.com", "test-token")
	if err != nil {
		t.Fatalf("NewClientWithToken region: %v", err)
	}
	if got := region.flowPath("org1", "/pipelines"); got != "/oapi/v1/flow/pipelines" {
		t.Errorf("region flowPath = %q", got)
	}

	// Explicit override
	region.SetRegionEdition(false)
	if got := region.flowPath("org1", "/pipelines"); got != "/oapi/v1/flow/organizations/org1/pipelines" {
		t.Errorf("overridden central flowPath = %q", got)
	}
	central.SetRegionEdition(true)
	if got := central.flowPath("", "/pipelines"); got != "/oapi/v1/flow/pipelines" {
		t.Errorf("overridden region flowPath = %q", got)
	}
}

func regionTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := NewClientWithToken("demeter-cn-shanghai.devops.aliyuncs.com", "test-token")
	if err != nil {
		t.Fatalf("NewClientWithToken: %v", err)
	}
	c.baseURLOverride = srv.URL
	return c
}

func TestListPipelinesRegionEdition(t *testing.T) {
	c := regionTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oapi/v1/flow/pipelines" {
			t.Errorf("path = %s, want /oapi/v1/flow/pipelines", r.URL.Path)
		}
		w.Header().Set("x-page", "1")
		w.Header().Set("x-total-pages", "1")
		json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"pipelineId":      1424478,
				"pipelineName":    "fledger-web-prod",
				"createAccountId": "user-uuid-1",
				"createTime":      float64(1797601357000),
			},
		})
	})

	pipelines, err := c.ListPipelines("")
	if err != nil {
		t.Fatalf("ListPipelines: %v", err)
	}
	if len(pipelines) != 1 {
		t.Fatalf("len(pipelines) = %d, want 1", len(pipelines))
	}
	p := pipelines[0]
	if p.PipelineID != "1424478" || p.Name != "fledger-web-prod" {
		t.Errorf("unexpected pipeline: %+v", p)
	}
	if p.Creator != "user-uuid-1" || p.CreatorName != "user-uuid-1" {
		t.Errorf("creator = %q / %q, want user-uuid-1", p.Creator, p.CreatorName)
	}
}

func TestListPipelinesWithCallbackRegionEdition(t *testing.T) {
	c := regionTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oapi/v1/flow/pipelines" {
			t.Errorf("path = %s, want /oapi/v1/flow/pipelines", r.URL.Path)
		}
		w.Header().Set("x-page", "1")
		w.Header().Set("x-total-pages", "1")
		json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"pipelineId":      1424477,
				"pipelineName":    "fledger-api-prod",
				"createAccountId": "user-uuid-2",
				"createTime":      float64(1797601356000),
			},
		})
	})

	var got []Pipeline
	err := c.ListPipelinesWithCallback("", func(pipelines []Pipeline, page, totalPages int, isComplete bool) error {
		got = append(got, pipelines...)
		return nil
	})
	if err != nil {
		t.Fatalf("ListPipelinesWithCallback: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1", len(got))
	}
	if got[0].PipelineID != "1424477" || got[0].Name != "fledger-api-prod" || got[0].Creator != "user-uuid-2" {
		t.Errorf("unexpected pipeline: %+v", got[0])
	}
}

func TestListPipelineGroupsRegionEdition(t *testing.T) {
	c := regionTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oapi/v1/flow/pipelineGroups" {
			t.Errorf("path = %s, want /oapi/v1/flow/pipelineGroups", r.URL.Path)
		}
		w.Header().Set("x-page", "1")
		w.Header().Set("x-total-pages", "1")
		json.NewEncoder(w).Encode([]map[string]interface{}{
			{"id": 12487, "name": "bases"},
		})
	})

	groups, err := c.ListPipelineGroups("")
	if err != nil {
		t.Fatalf("ListPipelineGroups: %v", err)
	}
	if len(groups) != 1 || groups[0].GroupID != "12487" || groups[0].Name != "bases" {
		t.Errorf("unexpected groups: %+v", groups)
	}
}

func TestGetAndUpdatePipelineDefinitionRegionEdition(t *testing.T) {
	var seenGet, seenPut bool
	c := regionTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oapi/v1/flow/pipelines/123" {
			t.Errorf("path = %s, want /oapi/v1/flow/pipelines/123", r.URL.Path)
		}
		switch r.Method {
		case http.MethodGet:
			seenGet = true
			json.NewEncoder(w).Encode(map[string]interface{}{
				"name": "deploy-service",
				"type": "PIPELINEASCODE",
				"pipelineConfig": map[string]interface{}{
					"flow": "stages: []\n",
				},
			})
		case http.MethodPut:
			seenPut = true
			json.NewEncoder(w).Encode(true)
		default:
			t.Errorf("unexpected method: %s", r.Method)
		}
	})

	if _, err := c.GetPipelineDefinition("", "123"); err != nil {
		t.Fatalf("GetPipelineDefinition: %v", err)
	}
	if err := c.UpdatePipelineYAML("", "123", "deploy-service", "stages: []\n"); err != nil {
		t.Fatalf("UpdatePipelineYAML: %v", err)
	}
	if !seenGet || !seenPut {
		t.Errorf("seenGet=%v seenPut=%v, want both true", seenGet, seenPut)
	}
}
