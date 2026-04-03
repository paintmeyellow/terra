package server

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc"
)

type ServiceMock struct {
	mock.Mock
}

func (m *ServiceMock) RegisterGRPC(srv *grpc.Server) {
	m.Called(srv)
}

func TestGRPCServer_Register_WithMock(t *testing.T) {
	m := &ServiceMock{}
	m.On("RegisterGRPC", mock.Anything).Return()

	s := NewGRPCServer("0")
	s.Register(m)

	m.AssertExpectations(t)
}

func TestNewGRPCServer(t *testing.T) {
	port := "0"
	s := NewGRPCServer(port, grpc.MaxRecvMsgSize(1024))

	assert.NotNil(t, s.grpcServer)
	assert.Equal(t, port, s.port)
}
