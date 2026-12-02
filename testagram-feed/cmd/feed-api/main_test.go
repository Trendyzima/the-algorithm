package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testToken = "test-internal-token-with-at-least-32-characters"
const validRequest = "{\"limit\":1,\"candidates\":[{\"id\":\"post-1\",\"authorId\":\"author-1\",\"source\":\"native\",\"visible\":true,\"createdAt\":\"2026-11-06T12:00:00Z\"}]}"

func sendRequest(handler http.Handler, body string, token bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/feed/rank", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Testagram-API-Version", "1")
	req.Header.Set("X-Request-ID", "test-request-1")
	if token {
		req.Header.Set("Authorization", "Bearer "+testToken)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	return response
}

func TestRankRequiresInternalBearerToken(t *testing.T) {
	if got := sendRequest(newHandler(testToken), validRequest, false).Code; got != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", got)
	}
}
func TestRankResponseDoesNotExposeCandidateFeaturesOrRemoteIdentity(t *testing.T) {
	body := strings.Replace(validRequest,
		`"visible":true,`,
			`"visible":true,"sourceIdentity":"https://remote.example/users/private-actor","features":{"quality":0.9,"reportRisk":0.1},`,
			1,
	)
	response := sendRequest(newHandler(testToken), body, true)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	for _, forbidden := range []string{"sourceIdentity", "remote.example", "features", "reportRisk", "interestAffinity", "negativeFeedback"} {
		if strings.Contains(response.Body.String(), forbidden) {
			t.Errorf("ranker response leaked internal candidate field %q: %s", forbidden, response.Body.String())
		}
	}
	for _, required := range []string{"post-1", "author-1", "score", "reasons"} {
		if !strings.Contains(response.Body.String(), required) {
			t.Errorf("ranker response omitted required result field %q: %s", required, response.Body.String())
		}
	}
}

func TestRankAcceptsValidRequestAndSetsSecurityHeaders(t *testing.T) {
	response := sendRequest(newHandler(testToken), validRequest, true)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "no-store" || response.Header().Get("X-Content-Type-Options") != "nosniff" || response.Header().Get("X-Testagram-API-Version") != "1" || response.Header().Get("X-Request-ID") == "" {
		t.Fatalf("security headers missing: %#v", response.Header())
	}
}
func TestRankRejectsWrongContentType(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/v1/feed/rank", strings.NewReader(validRequest))
	req.Header.Set("Authorization", "Bearer "+testToken)
	req.Header.Set("X-Testagram-API-Version", "1")
	req.Header.Set("X-Request-ID", "wrong-content-type")
	req.Header.Set("Content-Type", "text/plain")
	response := httptest.NewRecorder()
	newHandler(testToken).ServeHTTP(response, req)
	if response.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415, got %d", response.Code)
	}
}
func TestRankRejectsUnknownAndTrailingJSON(t *testing.T) {
	cases := map[string]string{
		"unknown field":  strings.TrimSuffix(validRequest, "}") + ",\"unexpected\":true}",
		"trailing value": validRequest + " {}",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			response := sendRequest(newHandler(testToken), body, true)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", response.Code, response.Body.String())
			}
		})
	}
}
func TestRankRejectsOutOfRangeLimitsAndCandidateCounts(t *testing.T) {
	cases := map[string]string{
		"zero limit":  "{\"limit\":0,\"candidates\":[{\"id\":\"p\",\"authorId\":\"a\",\"visible\":true}]}",
		"empty batch": "{\"limit\":1,\"candidates\":[]}",
		"too many":    fmt.Sprintf("{\"limit\":1,\"candidates\":[%s]}", strings.TrimSuffix(strings.Repeat("{\"id\":\"p\",\"authorId\":\"a\",\"visible\":true},", 201), ",")),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			response := sendRequest(newHandler(testToken), body, true)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", response.Code)
			}
		})
	}
}
func TestRankRejectsOversizedBody(t *testing.T) {
	body := "{\"limit\":1,\"candidates\":[{\"id\":\"p\",\"authorId\":\"a\",\"visible\":true}],\"padding\":\"" + strings.Repeat("x", maxRequestBody) + "\"}"
	req := httptest.NewRequest(http.MethodPost, "/v1/feed/rank", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+testToken)
	req.Header.Set("X-Testagram-API-Version", "1")
	req.Header.Set("X-Request-ID", "oversized-body")
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	newHandler(testToken).ServeHTTP(response, req)
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", response.Code)
	}
}

func TestRankRequiresSupportedVersionAndRequestID(t *testing.T) {
	for name, headers := range map[string]map[string]string{
		"missing version":     {"X-Request-ID": "request-1"},
		"unsupported version": {"X-Testagram-API-Version": "2", "X-Request-ID": "request-1"},
		"missing request ID":  {"X-Testagram-API-Version": "1"},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/feed/rank", strings.NewReader(validRequest))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+testToken)
			for key, value := range headers {
				req.Header.Set(key, value)
			}
			response := httptest.NewRecorder()
			newHandler(testToken).ServeHTTP(response, req)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", response.Code)
			}
		})
	}
}

func TestRankRejectsDuplicateOrIneligibleCandidates(t *testing.T) {
	cases := map[string]string{
		"duplicate IDs":       "{\"limit\":2,\"candidates\":[{\"id\":\"p1\",\"authorId\":\"a1\",\"source\":\"native\",\"visible\":true},{\"id\":\"p1\",\"authorId\":\"a2\",\"source\":\"native\",\"visible\":true}]}",
		"missing author":      "{\"limit\":1,\"candidates\":[{\"id\":\"p1\",\"authorId\":\" \",\"source\":\"native\",\"visible\":true}]}",
		"invisible candidate": "{\"limit\":1,\"candidates\":[{\"id\":\"p1\",\"authorId\":\"a1\",\"source\":\"native\",\"visible\":false}]}",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			response := sendRequest(newHandler(testToken), body, true)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestRankAcceptsBackendCandidateProvenanceAndOpaqueIDBounds(t *testing.T) {
	longAuthor := strings.Repeat("a", 256)
	body := "{\"limit\":1,\"candidates\":[{\"id\":\"remote-post-" + strings.Repeat("x", 180) + "\",\"authorId\":\"" + longAuthor + "\",\"source\":\"activitypub\",\"sourceIdentity\":\"https://remote.example/users/" + strings.Repeat("u", 160) + "\",\"visible\":true,\"createdAt\":\"2026-11-06T12:00:00Z\"}]}"
	response := sendRequest(newHandler(testToken), body, true)
	if response.Code != http.StatusOK {
		t.Fatalf("Backend candidate contract must accept bounded remote provenance, got %d: %s", response.Code, response.Body.String())
	}
}

func TestRankRejectsUnsupportedCandidateSource(t *testing.T) {
	body := strings.Replace(validRequest, "\"source\":\"native\"", "\"source\":\"untrusted\"", 1)
	response := sendRequest(newHandler(testToken), body, true)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported candidate source, got %d", response.Code)
	}
}

func TestRankAcceptsNamedFeedProfilesAndRejectsLatest(t *testing.T) {
	for _, mode := range []string{"for_you", "following", "media", "discover"} {
		body := strings.Replace(validRequest, "\"limit\":1", "\"feedMode\":\""+mode+"\",\"limit\":1", 1)
		response := sendRequest(newHandler(testToken), body, true)
		if response.Code != http.StatusOK {
			t.Fatalf("feed mode %q: expected 200, got %d: %s", mode, response.Code, response.Body.String())
		}
	}
	for _, mode := range []string{"latest", "admin"} {
		body := strings.Replace(validRequest, "\"limit\":1", "\"feedMode\":\""+mode+"\",\"limit\":1", 1)
		response := sendRequest(newHandler(testToken), body, true)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("feed mode %q: expected 400, got %d", mode, response.Code)
		}
	}
}

func TestRankRejectsDuplicateAndWhitespaceAuthorization(t *testing.T) {
	cases := [][]string{
		{"Bearer " + testToken, "Bearer " + testToken},
		{"Bearer invalid", "Bearer " + testToken},
		{" Bearer " + testToken},
		{"Bearer " + testToken + " "},
		{"Bearer " + testToken + " extra"},
	}
	for _, values := range cases {
		req := httptest.NewRequest(http.MethodPost, "/v1/feed/rank", strings.NewReader(validRequest))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Testagram-API-Version", "1")
		req.Header.Set("X-Request-ID", "auth-ambiguity")
		for _, value := range values {
			req.Header.Add("Authorization", value)
		}
		rr := httptest.NewRecorder()
		newHandler(testToken).ServeHTTP(rr, req)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("Authorization values %#v status=%d, want 401", values, rr.Code)
		}
	}
}
