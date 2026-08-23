package charlie003

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	httpadapter "github.com/example/asset-maintenance-service/internal/adapter/http"
	"github.com/example/asset-maintenance-service/internal/application"
	"github.com/example/asset-maintenance-service/internal/domain"
	"github.com/example/asset-maintenance-service/internal/infrastructure/memory"
	"github.com/example/asset-maintenance-service/internal/platform/httpx"
	"github.com/example/asset-maintenance-service/internal/platform/observability"
)

func TestDomainNotFoundMatchesWrappedError(t *testing.T) {
	if !domain.IsNotFound(fmt.Errorf("lookup: %w", domain.ErrNotFound)) {
		t.Fatal("wrapped not-found error was not classified")
	}
}

func TestHTTPErrorMapsWrappedNotFound(t *testing.T) {
	recorder := httptest.NewRecorder()
	httpx.Error(recorder, fmt.Errorf("repository: %w", domain.ErrNotFound))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", recorder.Code)
	}
}

func TestHTTPErrorMapsWrappedConflict(t *testing.T) {
	recorder := httptest.NewRecorder()
	httpx.Error(recorder, fmt.Errorf("repository: %w", domain.ErrConflict))
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", recorder.Code)
	}
}

func service() *application.Service {
	return application.NewService(memory.NewAssetRepository(), memory.NewStrategyRepository(), memory.NewTemplateRepository(), memory.NewPlanRepository(), memory.NewTaskRepository(), memory.NewFindingRepository(), memory.NewHistoryRepository(), memory.NewPublisher())
}

func assetResponse(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	metrics := &observability.Metrics{}
	handler := httpadapter.NewHandler(service(), metrics)
	wrapped := httpx.Chain(handler, slog.New(slog.NewTextHandler(io.Discard, nil)), metrics, time.Second, 100)
	request := httptest.NewRequest(http.MethodGet, "/assets/missing", nil)
	recorder := httptest.NewRecorder()
	wrapped.ServeHTTP(recorder, request)
	return recorder
}

func TestAssetHandlerReturnsNotFound(t *testing.T) {
	if got := assetResponse(t).Code; got != http.StatusNotFound {
		t.Fatalf("GET /assets/missing status = %d, want 404", got)
	}
}

func TestAssetHandlerKeepsNotFoundBody(t *testing.T) {
	body := assetResponse(t).Body.String()
	if !strings.Contains(body, domain.ErrNotFound.Error()) || !strings.Contains(body, `"status":404`) {
		t.Fatalf("unexpected response body: %s", body)
	}
}
