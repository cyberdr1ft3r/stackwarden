package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	shared "github.com/m0b3u/stackwarden/pkg"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestAPIDockerDiscoveryMediatesAndReferencesHostListeners(t *testing.T) {
	body := `{"status":"available","containers":[{"id":"docker:0123456789abcdef","name":"web","image_reference":"web@sha256:abc","state":"running","running":true,"published_ports":[{"host_ip":"0.0.0.0","host_port":8080,"container_port":80,"protocol":"tcp"}],"compose_hint":{"source":"compose_labels","project":"site","service":"web"}}]}`
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.URL.Path != "/docker/apps" {
			t.Fatalf("unexpected agent request: %s %s", req.Method, req.URL.Path)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}

	rr := httptest.NewRecorder()
	handleDockerDiscovery(rr, httptest.NewRequest(http.MethodGet, "/v1/read/docker/apps", nil), &auditLog{}, client)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var result shared.DockerDiscovery
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != shared.DockerStatusAvailable || result.HostListenersEndpoint != "/v1/read/ports" || len(result.Containers) != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestAPIDockerDiscoveryDistinguishesUnavailableFromEmpty(t *testing.T) {
	t.Run("unavailable", func(t *testing.T) {
		client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("agent down")
		})}
		rr := httptest.NewRecorder()
		handleDockerDiscovery(rr, httptest.NewRequest(http.MethodGet, "/v1/read/docker/apps", nil), &auditLog{}, client)
		if !strings.Contains(rr.Body.String(), `"status":"unavailable"`) || !strings.Contains(rr.Body.String(), `"reason":"agent_unavailable"`) {
			t.Fatalf("unexpected unavailable response: %s", rr.Body.String())
		}
	})

	t.Run("empty", func(t *testing.T) {
		client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"status":"available","containers":[]}`)),
			}, nil
		})}
		rr := httptest.NewRecorder()
		handleDockerDiscovery(rr, httptest.NewRequest(http.MethodGet, "/v1/read/docker/apps", nil), &auditLog{}, client)
		if !strings.Contains(rr.Body.String(), `"status":"available"`) || !strings.Contains(rr.Body.String(), `"containers":[]`) {
			t.Fatalf("unexpected empty response: %s", rr.Body.String())
		}
	})
}

func TestAPIDockerDiscoveryRejectsMalformedAgentData(t *testing.T) {
	body := `{"status":"available","containers":[{"id":"docker:0123456789abcdef","state":"running","compose_hint":{"source":"ownership","project":"site"}}]}`
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	rr := httptest.NewRecorder()
	handleDockerDiscovery(rr, httptest.NewRequest(http.MethodGet, "/v1/read/docker/apps", nil), &auditLog{}, client)
	if !strings.Contains(rr.Body.String(), `"status":"unknown"`) || !strings.Contains(rr.Body.String(), `"reason":"agent_validation_failed"`) {
		t.Fatalf("unexpected validation response: %s", rr.Body.String())
	}
}

func TestAPIDockerDiscoveryIsReadOnly(t *testing.T) {
	rr := httptest.NewRecorder()
	handleDockerDiscovery(rr, httptest.NewRequest(http.MethodPost, "/v1/read/docker/apps", strings.NewReader("{}")), &auditLog{}, &http.Client{})
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Code)
	}
}

func TestAPIDockerDiscoveryReadsAfterAgentFlushesHeaders(t *testing.T) {
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		// Ensure the client receives headers before the response body arrives.
		time.Sleep(50 * time.Millisecond)
		_, _ = io.WriteString(w, `{"status":"available","containers":[]}`)
	}))
	defer agent.Close()
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		req = req.Clone(req.Context())
		req.URL.Scheme = "http"
		req.URL.Host = strings.TrimPrefix(agent.URL, "http://")
		return http.DefaultTransport.RoundTrip(req)
	})}
	rr := httptest.NewRecorder()
	handleDockerDiscovery(rr, httptest.NewRequest(http.MethodGet, "/v1/read/docker/apps", nil), &auditLog{}, client)
	var result shared.DockerDiscovery
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != shared.DockerStatusAvailable || result.Containers == nil || len(result.Containers) != 0 {
		t.Fatalf("expected a successful empty inventory, got %s", rr.Body.String())
	}
}

func TestAPIDockerDiscoveryAcceptsLargeBoundedInventory(t *testing.T) {
	running := true
	ports := make([]shared.DockerPublishedPort, shared.MaxDockerPortsPerContainer)
	for i := range ports {
		ports[i] = shared.DockerPublishedPort{HostIP: "127.0.0.1", HostPort: 10000 + i, ContainerPort: 8080, Protocol: "tcp"}
	}
	containers := make([]shared.DockerContainer, shared.MaxDockerContainers)
	for i := range containers {
		containers[i] = shared.DockerContainer{ID: fmt.Sprintf("docker:%064x", i+1), State: "running", Running: &running, PublishedPorts: ports}
	}
	body, err := json.Marshal(shared.DockerDiscovery{Status: shared.DockerStatusAvailable, Containers: containers})
	if err != nil {
		t.Fatal(err)
	}
	if len(body) <= 256<<10 {
		t.Fatalf("fixture must exceed the previous agent response limit, got %d bytes", len(body))
	}
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})}
	rr := httptest.NewRecorder()
	handleDockerDiscovery(rr, httptest.NewRequest(http.MethodGet, "/v1/read/docker/apps", nil), &auditLog{}, client)
	var result shared.DockerDiscovery
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != shared.DockerStatusAvailable || len(result.Containers) != shared.MaxDockerContainers {
		t.Fatalf("status = %q, reason = %q, containers = %d", result.Status, result.Reason, len(result.Containers))
	}
}
