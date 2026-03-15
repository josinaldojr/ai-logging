package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/josinaldojr/ai-logging/internal/app"
	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/josinaldojr/ai-logging/internal/domain"
	"github.com/josinaldojr/ai-logging/internal/observability"
)

type Server struct {
	service       *app.Service
	otelBuffer    *observability.Buffer
	otelProcessor *observability.Processor
	otelConfig    config.ObservabilityConfig
	mux           *http.ServeMux
}

func NewServer(service *app.Service, otelBuffer *observability.Buffer, otelProcessor *observability.Processor, otelConfig config.ObservabilityConfig) *Server {
	server := &Server{
		service:       service,
		otelBuffer:    otelBuffer,
		otelProcessor: otelProcessor,
		otelConfig:    otelConfig,
		mux:           http.NewServeMux(),
	}

	server.mux.HandleFunc("GET /", server.handleIndex)
	server.mux.HandleFunc("POST /api/v1/analyze", server.handleAnalyze)
	server.mux.HandleFunc("GET /api/v1/analyses/{id}", server.handleGetAnalysis)
	server.mux.HandleFunc("POST /api/v1/analyses/{id}/notify/slack", server.handleNotifySlack)
	server.mux.HandleFunc("GET /api/v1/observability/status", server.handleObservabilityStatus)
	server.mux.HandleFunc("POST /api/v1/observability/process", server.handleProcessObservability)
	server.mux.HandleFunc("POST /api/v1/observability/otlp/logs", server.handleOTLPLogs)
	server.mux.HandleFunc("POST /otlp/v1/logs", server.handleOTLPLogs)

	return server
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	data := struct {
		Analyses          []domain.Analysis
		ObservabilityInfo observabilityView
	}{
		Analyses: s.service.ListRecent(10),
		ObservabilityInfo: observabilityView{
			PendingCount:    s.pendingOTELCount(),
			ProcessInterval: s.otelConfig.ProcessInterval.String(),
			SourceName:      s.otelConfig.SourceName,
		},
	}

	if err := pageTemplate.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(8 << 20); err != nil && !strings.Contains(err.Error(), "request Content-Type isn't multipart/form-data") {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	kind := domain.AnalysisKind(strings.TrimSpace(r.FormValue("kind")))
	if kind == "" {
		kind = domain.KindLog
	}

	content, sourceName, err := extractContent(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	analysisResult, err := s.service.Analyze(r.Context(), domain.AnalyzeRequest{
		Title:      strings.TrimSpace(r.FormValue("title")),
		Kind:       kind,
		Content:    content,
		SourceName: sourceName,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if isHXRequest(r) {
		if err := pageTemplate.ExecuteTemplate(w, "analysis", analysisResult); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusCreated, analysisResult)
}

func (s *Server) handleGetAnalysis(w http.ResponseWriter, r *http.Request) {
	analysisResult, err := s.service.GetAnalysis(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	if isHXRequest(r) {
		if err := pageTemplate.ExecuteTemplate(w, "analysis", analysisResult); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusOK, analysisResult)
}

func (s *Server) handleNotifySlack(w http.ResponseWriter, r *http.Request) {
	err := s.service.NotifySlack(r.Context(), r.PathValue("id"))
	if isHXRequest(r) {
		if err != nil {
			fmt.Fprintf(w, "<p>%s</p>", err.Error())
			return
		}
		_, _ = io.WriteString(w, "<p>Slack notification sent.</p>")
		return
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
}

func (s *Server) handleOTLPLogs(w http.ResponseWriter, r *http.Request) {
	if s.otelBuffer == nil {
		http.Error(w, "observability buffer is not configured", http.StatusServiceUnavailable)
		return
	}

	payload, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	entries, err := observability.ParseOTLPJSON(payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	count := s.otelBuffer.Add(entries)
	writeJSON(w, http.StatusAccepted, map[string]interface{}{
		"ingested": count,
		"pending":  s.otelBuffer.PendingCount(),
	})
}

func (s *Server) handleProcessObservability(w http.ResponseWriter, r *http.Request) {
	if s.otelProcessor == nil {
		http.Error(w, "observability processor is not configured", http.StatusServiceUnavailable)
		return
	}

	analysisResult, processed, err := s.otelProcessor.ProcessPending(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if processed == 0 {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"processed": 0,
			"pending":   s.pendingOTELCount(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"processed": processed,
		"analysis":  analysisResult,
		"pending":   s.pendingOTELCount(),
	})
}

func (s *Server) handleObservabilityStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, observabilityView{
		PendingCount:    s.pendingOTELCount(),
		ProcessInterval: s.otelConfig.ProcessInterval.String(),
		SourceName:      s.otelConfig.SourceName,
	})
}

func extractContent(r *http.Request) (string, string, error) {
	file, header, err := r.FormFile("file")
	if err == nil {
		defer file.Close()
		data, readErr := io.ReadAll(io.LimitReader(file, 5<<20))
		if readErr != nil {
			return "", "", readErr
		}
		if strings.TrimSpace(string(data)) == "" {
			return "", "", fmt.Errorf("uploaded file is empty")
		}

		return string(data), header.Filename, nil
	}

	raw := strings.TrimSpace(r.FormValue("raw_text"))
	if raw == "" {
		return "", "", fmt.Errorf("either file or raw_text is required")
	}

	return raw, "inline.txt", nil
}

func isHXRequest(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("HX-Request"), "true")
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) pendingOTELCount() int {
	if s.otelProcessor != nil {
		return s.otelProcessor.PendingCount()
	}
	if s.otelBuffer != nil {
		return s.otelBuffer.PendingCount()
	}
	return 0
}

type observabilityView struct {
	PendingCount    int    `json:"pending_count"`
	ProcessInterval string `json:"process_interval"`
	SourceName      string `json:"source_name"`
}
