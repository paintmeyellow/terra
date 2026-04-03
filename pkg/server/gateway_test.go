package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
)

func TestNewGatewayServer(t *testing.T) {
	var (
		port     = "8111"
		grpcPort = "8112"
	)
	s := NewGatewayServer(port, grpcPort)

	assert.Equal(t, net.JoinHostPort("", port), s.httpServer.Addr)
	assert.Equal(t, net.JoinHostPort("", grpcPort), s.grpcAddr)
	assert.NotNil(t, s.swaggerDefs)
}

func TestGatewayServer_RegisterSwagger(t *testing.T) {
	s := NewGatewayServer("8111", "8112")

	tests := []struct {
		name    string
		content []byte
	}{
		{
			name:    "simple_json",
			content: []byte(`{"swagger": "2.0"}`),
		},
		{
			name:    "empty_content",
			content: []byte(""),
		},
		{
			name:    "large_file",
			content: make([]byte, 1024),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s.RegisterSwagger(tt.name, tt.content)

			assert.Contains(t, s.swaggerDefs, tt.name)
			assert.Equal(t, tt.content, s.swaggerDefs[tt.name])
		})
	}

	assert.Len(t, s.swaggerDefs, len(tests))
}

func TestGatewayServer_RegisterHandler(t *testing.T) {
	s := NewGatewayServer("8111", "8112")

	h1 := func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
		return nil
	}
	h2 := func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
		return nil
	}

	tests := []struct {
		name    string
		handler HTTPRegistrar
	}{
		{
			name:    "first_handler",
			handler: h1,
		},
		{
			name:    "second_handler",
			handler: h2,
		},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s.RegisterHandler(tt.handler)

			assert.NotNil(t, s.handlers)
			assert.Len(t, s.handlers, i+1)
			assert.NotNil(t, s.handlers[i])
		})
	}
}

func TestGatewayServer_SetupHandler_Swagger(t *testing.T) {
	s := NewGatewayServer("8111", "8112")
	mockHandler := func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
		return mux.HandlePath("GET", "/v1/test", func(w http.ResponseWriter, r *http.Request, pathParams map[string]string) {
			w.WriteHeader(http.StatusTeapot)
		})
	}
	s.RegisterHandler(mockHandler)

	const swaggerContent = `{"swagger":"2.0","info":{"title":"Test"}}`
	s.RegisterSwagger("api-v1", []byte(swaggerContent))

	handler, err := s.setupHandler(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, handler)

	tests := []struct {
		name       string
		url        string
		statusCode int
	}{
		{
			name:       "GRPC_Gateway_Route",
			url:        "/v1/test",
			statusCode: http.StatusTeapot,
		},
		{
			name:       "Swagger_Route",
			url:        "/swagger/api-v1/",
			statusCode: http.StatusOK,
		},
		{
			name:       "Not_Found_Route",
			url:        "/unknown",
			statusCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.statusCode, rr.Code)
		})
	}
}

func Test_withCORS(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := withCORS(h)

	var (
		allowedOrigin  = "*"
		allowedMethods = "GET, POST, PATCH, DELETE, OPTIONS"
		allowedHeaders = "Accept, Content-Type, Content-Length, Accept-Encoding, Authorization, X-CSRF-Token"
	)

	tests := []struct {
		name       string
		method     string
		statusCode int
	}{
		{
			name:       "Preflight OPTIONS request",
			method:     http.MethodOptions,
			statusCode: http.StatusOK,
		},
		{
			name:       "Regular GET request",
			method:     http.MethodGet,
			statusCode: http.StatusNoContent,
		},
		{
			name:       "Regular POST request",
			method:     http.MethodPost,
			statusCode: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/test", nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.statusCode, rec.Code)
			assert.Equal(t, allowedOrigin, rec.Header().Get("Access-Control-Allow-Origin"))
			assert.Equal(t, allowedMethods, rec.Header().Get("Access-Control-Allow-Methods"))
			assert.Equal(t, allowedHeaders, rec.Header().Get("Access-Control-Allow-Headers"))
		})
	}
}
